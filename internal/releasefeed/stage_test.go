package releasefeed

import (
	"bytes"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestStagingNeverTouchesInstalledBinary(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	old := []byte("running binary fixture")
	next := []byte("next binary fixture")
	manifest, err := Sign(priv, "0.9.0", next)
	if err != nil {
		t.Fatal(err)
	}
	r, err := VerifyManifest(pub, "0.8.0", manifest)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "Occupant.exe")
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	if f, err := r.Stage(dir, next[:5]); err == nil || f != "" {
		t.Fatal("partial staging accepted")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("failure left a file: %v %v", entries, err)
	}
	file, err := r.Stage(dir, next)
	if err != nil || filepath.Ext(file) != ".stage" {
		t.Fatalf("stage %q: %v", file, err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, old) {
		t.Fatal("installed executable was changed")
	}
	if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, next) {
		t.Fatal("staged artifact was changed")
	}
}
