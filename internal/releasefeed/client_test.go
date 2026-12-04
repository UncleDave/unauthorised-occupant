package releasefeed

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestClientWithoutPinnedKeyStaysOffline(t *testing.T) {
	old := PinnedPublicKey
	defer func() { PinnedPublicKey = old }()
	for _, s := range []string{"", "garbage", strings.Repeat("00", 32)} {
		PinnedPublicKey = s
		if _, err := ClientKey(); !errors.Is(err, ErrNoTrust) {
			t.Fatal("missing or invalid trust was accepted", err)
		}
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	PinnedPublicKey = hex.EncodeToString(pub)
	key, err := ClientKey()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Sign(priv, "0.9.0", []byte("test only"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := VerifyManifest(key, "0.8.0", b)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Matches("0.9.0", r.Digest()) || r.Matches("0.9.1", r.Digest()) || r.Matches("0.9.0", strings.Repeat("f", 64)) {
		t.Fatal("did not require the exact update approved in the tray")
	}
}
