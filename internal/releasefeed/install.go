package releasefeed

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const installedName = "Occupant.exe"

type installOps struct {
	tagInternet      func(string) error
	trustedByWindows func(string) error
	replace          func(current, candidate, backup string) error
	restore          func(backup, current string) error
}

type InstallResult struct {
	// Backup is returned on success and whenever the old binary was preserved
	// at a recovery path after an unsuccessful replacement.
	Backup string
}

// applyOffline is deliberately not registered with the portable v0.8 app.
// The Windows host must ensure the installed Occupant process has quit.
// Local or Windows file-policy errors never trigger a forced swap or launch.
func (r Release) applyOffline(dir string, data []byte, ops installOps) (InstallResult, error) {
	if err := r.VerifyArtifact(data); err != nil {
		return InstallResult{}, err
	}
	if !filepath.IsAbs(dir) || ops.tagInternet == nil || ops.trustedByWindows == nil || ops.replace == nil || ops.restore == nil {
		return InstallResult{}, errors.New("normal Windows trust and replacement operations are required")
	}
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil || canonical != filepath.Clean(dir) {
		return InstallResult{}, errors.New("update requires a regular installation directory")
	}
	current := filepath.Join(dir, installedName)
	old, err := os.Lstat(current)
	if err != nil || !old.Mode().IsRegular() {
		return InstallResult{}, errors.New("existing Occupant executable not found as a regular file")
	}
	record, err := os.MkdirTemp(dir, "occupant-update-"+r.version+"-")
	if err != nil {
		return InstallResult{}, fmt.Errorf("create recovery directory: %w", err)
	}
	staged, err := r.Stage(record, data)
	if err != nil {
		_ = os.Remove(record)
		return InstallResult{}, err
	}
	backup := filepath.Join(record, "previous.exe")
	defer func() {
		_ = os.Remove(staged)
		// This succeeds only when no recovery binary is present.
		_ = os.Remove(record)
	}()
	if err := ops.tagInternet(staged); err != nil {
		return InstallResult{}, fmt.Errorf("preserve Windows download security metadata: %w", err)
	}
	if err := ops.trustedByWindows(staged); err != nil {
		return InstallResult{}, fmt.Errorf("Windows publisher trust was not established: %w", err)
	}
	f, err := os.Open(staged)
	if err != nil {
		return InstallResult{}, errors.New("could not reopen the staged file")
	}
	check, err := io.ReadAll(io.LimitReader(f, r.size+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || r.VerifyArtifact(check) != nil {
		return InstallResult{}, errors.New("staged file failed its last integrity check")
	}
	if err := ops.replace(current, staged, backup); err != nil {
		if b, readErr := os.Lstat(backup); readErr == nil && b.Mode().IsRegular() {
			if _, readErr := os.Lstat(current); os.IsNotExist(readErr) {
				if restoreErr := ops.restore(backup, current); restoreErr != nil {
					return InstallResult{Backup: backup}, fmt.Errorf("swap failed and automatic restore could not finish: %w", restoreErr)
				}
				return InstallResult{}, fmt.Errorf("swap failed; previous executable restored: %w", err)
			}
			return InstallResult{Backup: backup}, fmt.Errorf("swap failed; previous executable kept: %w", err)
		}
		return InstallResult{}, fmt.Errorf("swap refused: %w", err)
	}
	if b, err := os.Lstat(backup); err != nil || !b.Mode().IsRegular() {
		return InstallResult{}, errors.New("swap did not leave the expected recovery copy; do not launch the replacement")
	}
	return InstallResult{Backup: backup}, nil
}
