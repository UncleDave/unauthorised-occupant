package releasefeed

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type stub func(*http.Request) (*http.Response, error)

func (f stub) Do(r *http.Request) (*http.Response, error) { return f(r) }

func reply(body []byte) *http.Response {
	return &http.Response{StatusCode: 200, ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body))}
}
func TestSignedReleaseRoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	exe := []byte("fixture, never executed")
	signed, err := Sign(priv, "0.10.0", exe)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	r, err := check(ctx, stub(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != Base+"/latest/download/"+ManifestName || req.Header.Get("Authorization") != "" {
			t.Fatal(req.URL)
		}
		return reply(signed), nil
	}), pub, "0.9.9")
	if err != nil || r.Version() != "0.10.0" {
		t.Fatalf("%v %v", r, err)
	}
	data, err := fetch(ctx, stub(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != Base+"/download/v0.10.0/"+AssetName {
			t.Fatal(req.URL)
		}
		return reply(exe), nil
	}), r)
	if err != nil || !bytes.Equal(data, exe) {
		t.Fatalf("valid download: %v", err)
	}
	for _, data := range [][]byte{exe[:len(exe)-1], append(bytes.Clone(exe), 0), bytes.Repeat([]byte{1}, len(exe))} {
		got, err := fetch(ctx, stub(func(*http.Request) (*http.Response, error) {
			x := reply(data)
			x.ContentLength = -1
			return x, nil
		}), r)
		if err == nil || got != nil {
			t.Fatal("partial, oversized or tampered executable accepted")
		}
	}
}

func TestManifestRejectsWrongKeyRollbackAndBadJSON(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	data, _ := Sign(priv, "1.2.3", []byte("fixture"))
	for _, version := range []string{"1.2.3", "1.2.4", "2.0.0"} {
		if _, err := VerifyManifest(pub, version, data); !errors.Is(err, ErrNotNewer) {
			t.Fatal(version, err)
		}
	}
	if _, err := VerifyManifest(other, "1.2.2", data); err == nil {
		t.Fatal("accepted wrong key")
	}
	broken := bytes.Clone(data)
	x := bytes.Index(broken, []byte(`"payload":"`)) + len(`"payload":"`)
	if broken[x] == 'A' {
		broken[x] = 'B'
	} else {
		broken[x] = 'A'
	}
	for _, b := range [][]byte{broken, append(bytes.Clone(data), []byte("true")...), append([]byte(`{"signature":"",`), data[1:]...)} {
		if _, err := VerifyManifest(pub, "1.2.2", b); err == nil {
			t.Fatal("accepted malformed or tampered manifest")
		}
	}
	if _, err := check(context.Background(), stub(func(*http.Request) (*http.Response, error) {
		t.Fatal("attempted network before establishing trust")
		return nil, nil
	}), nil, "0.8.0"); !errors.Is(err, ErrNoTrust) {
		t.Fatal(err)
	}
}
func TestRedirectsCannotLeaveGitHubReleaseHosts(t *testing.T) {
	for _, raw := range []string{
		"https://evil.example/Occupant.exe", "http://release-assets.githubusercontent.com/abc",
		"https://github.com:443/UncleDave/unauthorised-occupant/releases/download/v1/a",
		"https://name@release-assets.githubusercontent.com/abc",
		"https://github.com/other/project/releases/download/v1/a",
		"https://release-assets.githubusercontent.com.evil.example/a",
	} {
		u, _ := url.Parse(raw)
		if redirectAllowed(u) {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{Base + "/download/v1.0.0/" + AssetName, "https://release-assets.githubusercontent.com/abc?" + strings.Repeat("x", 20)} {
		u, _ := url.Parse(raw)
		if !redirectAllowed(u) {
			t.Fatal(raw)
		}
	}
}
