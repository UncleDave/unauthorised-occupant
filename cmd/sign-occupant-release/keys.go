package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func writeNewSeedFile(path string) (string, error) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		return "", err
	}
	defer clear(private)
	seed := private.Seed()
	defer clear(seed)
	encoded := make([]byte, hex.EncodedLen(len(seed)))
	defer clear(encoded)
	hex.Encode(encoded, seed)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(encoded)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		if err != nil {
			return "", err
		}
		return "", closeErr
	}
	return hex.EncodeToString(public), nil
}

func decodeMatchingSeed(in io.Reader, expected string) ([]byte, error) {
	public, err := hex.DecodeString(expected)
	if err != nil || len(public) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid expected public key")
	}
	raw, err := io.ReadAll(io.LimitReader(in, 65))
	defer clear(raw)
	if err != nil || len(raw) != 64 {
		return nil, fmt.Errorf("expected exactly 64 hex characters on standard input")
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := hex.Decode(seed, raw); err != nil {
		clear(seed)
		return nil, fmt.Errorf("invalid hex signing seed")
	}
	private := ed25519.NewKeyFromSeed(seed)
	defer clear(private)
	if subtle.ConstantTimeCompare(private[ed25519.SeedSize:], public) != 1 {
		clear(seed)
		return nil, fmt.Errorf("signing seed does not match the pinned public key")
	}
	return seed, nil
}

func signHexSeed(publicKey, version, executable string, in io.Reader, out io.Writer) error {
	seed, err := decodeMatchingSeed(in, publicKey)
	if err != nil {
		return err
	}
	defer clear(seed)
	return run(version, executable, bytes.NewReader(seed), out)
}
