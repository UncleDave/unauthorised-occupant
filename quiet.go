package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const maxQuietApps = 32

func quietAppKey(executablePath string) string {
	executablePath = strings.TrimSpace(executablePath)
	if executablePath == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.ToLower(executablePath)))
	return hex.EncodeToString(sum[:])
}

// Never save full paths or window titles in the profile.
func (m *Memory) toggleQuietApp(key, display string) bool {
	if key == "" || display == "" {
		return false
	}
	if _, found := m.QuietApps[key]; found {
		delete(m.QuietApps, key)
		return true
	}
	if len(m.QuietApps) >= maxQuietApps {
		return false
	}
	if m.QuietApps == nil {
		m.QuietApps = make(map[string]string)
	}
	m.QuietApps[key] = display
	return true
}

func (m *Memory) quietAppBlocks(key string, hasWindow bool) bool {
	if !hasWindow || len(m.QuietApps) == 0 {
		return false
	}
	// Once configured, err on the quiet side for windows that cannot be
	// identified (e.g. some elevated processes). No privilege escalation.
	if key == "" {
		return true
	}
	_, found := m.QuietApps[key]
	return found
}
