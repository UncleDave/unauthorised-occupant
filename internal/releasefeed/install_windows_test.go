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
