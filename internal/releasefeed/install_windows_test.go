package releasefeed

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestWindowsSwapRetainsBackupAndInternetZone(t *testing.T) {
	dir := t.TempDir()
	current, candidate, backup := filepath.Join(dir, "current.exe"), filepath.Join(dir, "candidate.stage"), filepath.Join(dir, "previous.exe")
	old, next := []byte("old fixture, not runnable"), []byte("new fixture, not runnable")
	if err := os.WriteFile(current, old, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(candidate, next, 0600); err != nil {
		t.Fatal(err)
	}
	if err := markInternetFile(candidate); err != nil {
		t.Fatalf("test requires a Windows volume supporting Zone.Identifier: %v", err)
	}
	if err := replaceWindowsExecutable(current, candidate, backup); err != nil {
		t.Fatal(err)
	}
	wantBinary(t, current, next)
	wantBinary(t, backup, old)
	mark, err := os.ReadFile(current + ":Zone.Identifier")
	if err != nil || !strings.Contains(string(mark), "ZoneId=3") {
		t.Fatalf("internet zone marker did not survive the swap: %q, %v", mark, err)
	}
}

func TestWindowsPublisherCheckRejectsUnsignedFile(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 && (unsafe.Sizeof(trustFileInfo{}) != 32 || unsafe.Sizeof(trustData{}) != 88) {
		t.Fatal("incorrect x64 WinVerifyTrust structure size")
	}
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The Go test runner builds this executable without signing it.
	if verifyWindowsPublisher(path) == nil {
		t.Fatal("Windows unexpectedly trusted the unsigned test binary")
	}
}

// Exercise the actual opt-in entry point on NTFS using an ephemeral signing
// key and temporary bytes. No network, installed app, or process launch.
func TestWindowsInstallOnQuitSignedFixture(t *testing.T) {
	release, dir, old, next := installFixture(t)
	current := filepath.Join(dir, installedName)
	digest, err := LocalExecutableDigest(current)
	if err != nil {
		t.Fatal(err)
	}
	result, err := release.InstallOnQuitWindows(dir, next, digest)
	if err != nil {
		t.Fatal(err)
	}
	wantBinary(t, current, next)
	wantBinary(t, result.Backup, old)
	mark, err := os.ReadFile(current + ":Zone.Identifier")
	if err != nil || !strings.Contains(string(mark), "ZoneId=3") {
		t.Fatalf("internet zone marker missing after install: %q, %v", mark, err)
	}
}

func TestWindowsInstallOnQuitRefusesChangedFiles(t *testing.T) {
	release, dir, old, next := installFixture(t)
	current := filepath.Join(dir, installedName)
	digest, err := LocalExecutableDigest(current)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append(append([]byte(nil), next...), '!')
	if _, err := release.InstallOnQuitWindows(dir, tampered, digest); err == nil {
		t.Fatal("installed bytes not covered by the signature")
	}
	wantBinary(t, current, old)
	changed := []byte("changed since accepting the update")
	if err := os.WriteFile(current, changed, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := release.InstallOnQuitWindows(dir, next, digest); err == nil {
		t.Fatal("overwrote a copy that changed after approval")
	}
	wantBinary(t, current, changed)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != installedName {
		t.Fatalf("a refused update left files behind: %v, %v", entries, err)
	}
}
