package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewKeyCanSignAndWillNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seed")
	public, err := writeNewSeedFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeNewSeedFile(path); err == nil {
		t.Fatal("overwrote the existing key")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := decodeMatchingSeed(strings.NewReader(string(data)), public)
	if err != nil {
		t.Fatal(err)
	}
	clear(seed)
}

func TestRefusesInvalidOrMismatchedSeed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seed")
	public, err := writeNewSeedFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", strings.Repeat("z", 64), strings.Repeat("0", 64), strings.Repeat("0", 65)} {
		if seed, err := decodeMatchingSeed(strings.NewReader(bad), public); err == nil || seed != nil {
			t.Fatal("accepted a malformed or mismatched seed")
		}
	}
}
