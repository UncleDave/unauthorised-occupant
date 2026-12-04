package main

import (
	"bytes"
	"crypto/ed25519"
	"debug/pe"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unauthorised-occupant/internal/releasefeed"
)

func TestSignerProducesVerifiableEnvelope(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	// Minimal PE test fixture for static verification, never executed.
	exe := make([]byte, 96)
	copy(exe, "MZ")
	binary.LittleEndian.PutUint32(exe[0x3c:], 64)
	copy(exe[64:], "PE\x00\x00")
	binary.LittleEndian.PutUint16(exe[68:], pe.IMAGE_FILE_MACHINE_AMD64)
	binary.LittleEndian.PutUint16(exe[86:], pe.IMAGE_FILE_EXECUTABLE_IMAGE)
	p := filepath.Join(t.TempDir(), "test.exe")
	if err := os.WriteFile(p, exe, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run("0.9.0", p, bytes.NewReader(priv.Seed()), &out); err != nil {
		t.Fatal(err)
	}
	r, err := releasefeed.VerifyManifest(pub, "0.8.0", out.Bytes())
	if err != nil || r.VerifyArtifact(exe) != nil {
		t.Fatal(err)
	}
	if err := run("0.9.0", p, bytes.NewReader(nil), &out); err == nil {
		t.Fatal("accepted no signing key")
	}
	binary.LittleEndian.PutUint16(exe[68:], pe.IMAGE_FILE_MACHINE_ARM64)
	if err := os.WriteFile(p, exe, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run("0.9.0", p, bytes.NewReader(priv.Seed()), &out); err == nil {
		t.Fatal("accepted the wrong Windows architecture")
	}
}
