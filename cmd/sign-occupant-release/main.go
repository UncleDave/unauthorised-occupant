// sign-occupant-release reads a raw 32-byte Ed25519 seed on standard input,
// never from command-line arguments, then writes a signed manifest to stdout.
package main

import (
	"bytes"
	"crypto/ed25519"
	"debug/pe"
	"fmt"
	"io"
	"os"
	"unauthorised-occupant/internal/releasefeed"
)

func run(version, executable string, secret io.Reader, out io.Writer) error {
	f, err := os.Open(executable)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, releasefeed.MaxArtifactSize+1))
	if err != nil {
		return err
	}
	if len(data) < 2 || len(data) > releasefeed.MaxArtifactSize || string(data[:2]) != "MZ" {
		return fmt.Errorf("expected a bounded Windows executable")
	}
	peFile, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("invalid Windows PE: %w", err)
	}
	defer peFile.Close()
	if peFile.Machine != pe.IMAGE_FILE_MACHINE_AMD64 ||
		peFile.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 ||
		peFile.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return fmt.Errorf("expected a Windows x64 executable, not a DLL or another architecture")
	}
	seed, err := io.ReadAll(io.LimitReader(secret, ed25519.SeedSize+1))
	if err != nil || len(seed) != ed25519.SeedSize {
		clear(seed)
		return fmt.Errorf("expected exactly 32 raw key bytes on standard input")
	}
	defer clear(seed)
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	m, err := releasefeed.Sign(key, version, data)
	if err != nil {
		return err
	}
	_, err = out.Write(append(m, '\n'))
	return err
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: sign-occupant-release VERSION WINDOWS_X64_EXECUTABLE")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
