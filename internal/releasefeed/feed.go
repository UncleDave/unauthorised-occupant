// Package releasefeed verifies the Occupant Windows update channel. It does
// not install or execute downloads. Signing keys are not stored in the repo.
package releasefeed

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	Base            = "https://github.com/UncleDave/unauthorised-occupant/releases"
	ManifestName    = "occupant-windows-x64.manifest.json"
	AssetName       = "Occupant-windows-x64.exe"
	product         = "unauthorised-occupant/windows-amd64/v1"
	maxManifest     = 8 << 10
	MaxArtifactSize = 32 << 20
)

var (
	ErrNoTrust          = errors.New("no trusted Occupant release signing key")
	ErrNotNewer         = errors.New("release is not newer than the running build")
	ErrNoPublishedBuild = errors.New("no update has been published")
)

type manifest struct {
	Product string `json:"product"`
	Version string `json:"version"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
}

type signedManifest struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

type Release struct {
	version string
	size    int64
	digest  [sha256.Size]byte
}

func (r Release) Version() string    { return r.version }
func (r Release) releaseURL() string { return Base + "/download/v" + r.version + "/" + AssetName }

func parseVersion(s string) ([3]uint32, error) {
	var v [3]uint32
	fields := strings.Split(s, ".")
	if len(fields) != len(v) {
		return v, fmt.Errorf("unsupported release version")
	}
	for i, field := range fields {
		n, err := strconv.ParseUint(field, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != field {
			return v, fmt.Errorf("unsupported release version")
		}
		v[i] = uint32(n)
	}
	return v, nil
}

func compare(next, current [3]uint32) int {
	for i := range next {
		if next[i] < current[i] {
			return -1
		}
		if next[i] > current[i] {
			return 1
		}
	}
	return 0
}

func decodeStrict(data []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return errors.New("unexpected manifest data")
	}
	// The signer uses canonical Go struct JSON. Comparing it after parsing
	// also rejects duplicate fields and alternate encodings.
	canonical, err := json.Marshal(into)
	if err != nil || !bytes.Equal(bytes.TrimSpace(data), canonical) {
		return errors.New("non-canonical manifest data")
	}
	return nil
}

// Sign creates a manifest for one Windows x64 artifact. The private key
// belongs to a separately secured release process, never the application.
func Sign(priv ed25519.PrivateKey, version string, artifact []byte) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize || len(artifact) < 1 || len(artifact) > MaxArtifactSize {
		return nil, errors.New("invalid key or release artifact size")
	}
	if _, err := parseVersion(version); err != nil {
		return nil, err
	}
	digest := sha256.Sum256(artifact)
	payload, err := json.Marshal(manifest{Product: product, Version: version, Size: int64(len(artifact)), SHA256: hex.EncodeToString(digest[:])})
	if err != nil {
		return nil, err
	}
	return json.Marshal(signedManifest{Payload: payload, Signature: ed25519.Sign(priv, payload)})
}

func VerifyManifest(pub ed25519.PublicKey, current string, data []byte) (Release, error) {
	if len(pub) != ed25519.PublicKeySize {
		return Release{}, ErrNoTrust
	}
	if len(data) == 0 || len(data) > maxManifest {
		return Release{}, errors.New("invalid manifest size")
	}
	var env signedManifest
	if err := decodeStrict(data, &env); err != nil {
		return Release{}, fmt.Errorf("invalid update envelope: %w", err)
	}
	if !ed25519.Verify(pub, env.Payload, env.Signature) {
		return Release{}, errors.New("release signature is not trusted")
	}
	var m manifest
	if err := decodeStrict(env.Payload, &m); err != nil {
		return Release{}, fmt.Errorf("invalid signed update: %w", err)
	}
	if m.Product != product || m.Size < 1 || m.Size > MaxArtifactSize {
		return Release{}, errors.New("wrong product or invalid size")
	}
	next, err := parseVersion(m.Version)
	if err != nil {
		return Release{}, err
	}
	now, err := parseVersion(current)
	if err != nil {
		return Release{}, err
	}
	if compare(next, now) <= 0 {
		return Release{}, ErrNotNewer
	}
	hash, err := hex.DecodeString(m.SHA256)
	if err != nil || len(hash) != sha256.Size || hex.EncodeToString(hash) != m.SHA256 {
		return Release{}, errors.New("invalid release digest")
	}
	var digest [sha256.Size]byte
	copy(digest[:], hash)
	return Release{version: m.Version, size: m.Size, digest: digest}, nil
}

func (r Release) VerifyArtifact(data []byte) error {
	if r.version == "" || int64(len(data)) != r.size {
		return errors.New("incomplete or oversized release download")
	}
	if sha256.Sum256(data) != r.digest {
		return errors.New("release binary does not match signed digest")
	}
	return nil
}

func redirectAllowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Hostname() != u.Host || u.Fragment != "" {
		return false
	}
	switch u.Host {
	case "github.com":
		return strings.HasPrefix(u.Path, "/UncleDave/unauthorised-occupant/releases/download/")
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	default:
		return false
	}
}

func transport() *http.Client {
	return &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !redirectAllowed(req.URL) {
			return errors.New("update redirect left the known GitHub release locations")
		}
		return nil
	}}
}

type requester interface {
	Do(*http.Request) (*http.Response, error)
}

func download(ctx context.Context, client requester, address string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/octet-stream")
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("could not download GitHub release asset")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, ErrNoPublishedBuild
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub release returned HTTP %d", res.StatusCode)
	}
	if res.ContentLength > limit {
		return nil, errors.New("release asset exceeds expected size")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("could not read bounded release asset")
	}
	return data, nil
}

// Check uses only the fixed public release endpoint, with no credentials.
func Check(ctx context.Context, pub ed25519.PublicKey, current string) (Release, error) {
	return check(ctx, transport(), pub, current)
}

func check(ctx context.Context, client requester, pub ed25519.PublicKey, current string) (Release, error) {
	if len(pub) != ed25519.PublicKeySize {
		return Release{}, ErrNoTrust
	}
	data, err := download(ctx, client, Base+"/latest/download/"+ManifestName, maxManifest)
	if err != nil {
		return Release{}, err
	}
	return VerifyManifest(pub, current, data)
}

// Download verifies all bytes before returning an executable to the caller.
func Download(ctx context.Context, r Release) ([]byte, error) {
	return fetch(ctx, transport(), r)
}

func fetch(ctx context.Context, client requester, r Release) ([]byte, error) {
	if r.version == "" || r.size < 1 || r.size > MaxArtifactSize {
		return nil, errors.New("release verification is required before download")
	}
	data, err := download(ctx, client, r.releaseURL(), r.size)
	if err != nil {
		return nil, err
	}
	if err := r.VerifyArtifact(data); err != nil {
		return nil, err
	}
	return data, nil
}
