package releasefeed

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
)

const HelperName = "Occupant-updater.exe"

// Build-time values shared by the app and packaged helper. Do not set these
// from process environment or runtime settings. Development builds are offline.
var (
	PinnedPublicKey string
	ClientVersion   = "0.8.0"
)

func ClientKey() (ed25519.PublicKey, error) {
	p, err := hex.DecodeString(PinnedPublicKey)
	if err != nil || len(p) != ed25519.PublicKeySize || [32]byte(p) == [32]byte{} {
		return nil, ErrNoTrust
	}
	if _, err := parseVersion(ClientVersion); err != nil {
		return nil, err
	}
	return p, nil
}

// Matches prevents the helper from installing a different signed build
// if GitHub's latest release changes after the user chose Install on quit.
func (r Release) Matches(version, digest string) bool {
	return r.version != "" && r.version == version && r.Digest() == digest
}

func (r Release) Digest() string {
	if r.version == "" {
		return ""
	}
	return hex.EncodeToString(r.digest[:])
}

// LocalExecutableDigest is bounded and does not change Windows file metadata.
func LocalExecutableDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, MaxArtifactSize+1))
	if err != nil {
		return "", err
	}
	if n < 1 || n > MaxArtifactSize {
		return "", errors.New("installed executable has an unexpected size")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
