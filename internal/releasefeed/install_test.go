package releasefeed

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func installFixture(t *testing.T) (Release, string, []byte, []byte) {
	t.Helper()
	prev, next := []byte("old test only"), []byte("new test only")
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Sign(priv, "0.9.0", next)
	if err != nil {
		t.Fatal(err)
	}
	r, err := VerifyManifest(pub, "0.8.0", m)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, installedName), prev, 0600); err != nil {
		t.Fatal(err)
	}
	return r, dir, prev, next
}

func wantBinary(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s: wrong binary %q (%v)", path, got, err)
	}
}

func TestOfflineSwapRetainsOldExecutable(t *testing.T) {
	r, dir, old, next := installFixture(t)
	tagged := false
	ops := installOps{
		tagInternet: func(string) error { tagged = true; return nil },
		trustedByWindows: func(string) error {
			if !tagged {
				t.Fatal("no security marker")
			}
			return nil
		},
		replace: func(current, candidate, backup string) error {
			wantBinary(t, current, old)
			wantBinary(t, candidate, next)
			if err := os.Rename(current, backup); err != nil {
				return err
			}
			return os.Rename(candidate, current)
		},
		restore: os.Rename,
	}
	result, err := r.applyOffline(dir, next, ops)
	if err != nil {
		t.Fatal(err)
	}
	wantBinary(t, filepath.Join(dir, installedName), next)
	wantBinary(t, result.Backup, old)
}

func TestOfflineSwapDoesNotProceedOnTrustFailureOrTampering(t *testing.T) {
	for _, mode := range []string{"zone-marker", "publisher", "tamper", "partial"} {
		t.Run(mode, func(t *testing.T) {
			r, dir, old, next := installFixture(t)
			ops := installOps{
				tagInternet: func(string) error {
					if mode == "zone-marker" {
						return errors.New("no zone stream")
					}
					return nil
				},
				trustedByWindows: func(path string) error {
					if mode == "publisher" {
						return errors.New("untrusted")
					}
					if mode == "tamper" {
						return os.WriteFile(path, bytes.Repeat([]byte{0}, len(next)), 0600)
					}
					return nil
				},
				replace: func(string, string, string) error { t.Fatal("replaced installed copy despite rejection"); return nil },
				restore: os.Rename,
			}
			if mode == "partial" {
				next = next[:5]
			}
			if _, err := r.applyOffline(dir, next, ops); err == nil {
				t.Fatal("accepted rejected binary")
			}
			wantBinary(t, filepath.Join(dir, installedName), old)
			if d, err := os.ReadDir(dir); err != nil || len(d) != 1 {
				t.Fatalf("stray transaction files %v (%v)", d, err)
			}
		})
	}
}

func TestOfflineSwapRecoversInterruptedMoveOrRetainsBackup(t *testing.T) {
	for _, restoreWorks := range []bool{false, true} {
		r, dir, old, next := installFixture(t)
		succeed := func(string) error { return nil }
		ops := installOps{tagInternet: succeed, trustedByWindows: succeed,
			replace: func(current, candidate, backup string) error {
				if err := os.Rename(current, backup); err != nil {
					return err
				}
				return errors.New("rename of candidate failed")
			},
			restore: func(backup, current string) error {
				if !restoreWorks {
					return errors.New("restore also blocked")
				}
				return os.Rename(backup, current)
			},
		}
		result, err := r.applyOffline(dir, next, ops)
		if err == nil {
			t.Fatal("reported success after a failed swap")
		}
		if restoreWorks {
			wantBinary(t, filepath.Join(dir, installedName), old)
		} else {
			wantBinary(t, result.Backup, old)
		}
	}
}

func TestOfflineSwapLockLeavesOldCopyAlone(t *testing.T) {
	r, dir, old, next := installFixture(t)
	succeed := func(string) error { return nil }
	ops := installOps{tagInternet: succeed, trustedByWindows: succeed, replace: func(string, string, string) error { return errors.New("file in use") }, restore: os.Rename}
	if _, err := r.applyOffline(dir, next, ops); err == nil {
		t.Fatal("did not report file in use")
	}
	wantBinary(t, filepath.Join(dir, installedName), old)
}
