package releasefeed

import (
	"fmt"
	"os"
)

// Stage keeps a verified binary separate from the installed executable. It
// does not modify the installed copy, mark a download as trusted by Windows,
// or give it an executable filename. The caller owns cleanup of the staged file.
func (r Release) Stage(dir string, data []byte) (string, error) {
	if err := r.VerifyArtifact(data); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "occupant-"+r.version+"-*.stage")
	if err != nil {
		return "", fmt.Errorf("create staging file: %w", err)
	}
	name := f.Name()
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(name)
		return "", fmt.Errorf("finish staging file: %w", err)
	}
	return name, nil
}
