package main

import (
	"strings"
	"testing"
)

func TestStartupCommandQuotesExecutable(t *testing.T) {
	exe := `C:\Users\Dave\An Unauthorised Occupant\Occupant.exe`
	got, err := startupCommand(exe)
	if err != nil || got != `"`+exe+`"` {
		t.Fatalf("got %q, %v", got, err)
	}
}
func TestStartupCommandRefusesUnsafePaths(t *testing.T) {
	for _, path := range []string{
		`Occupant.exe`, `C:Occupant.exe`, `\\server\share\Occupant.exe`,
		`C:\temp\occupant.exe" --x "`, `C:\temp\occupant.cmd`,
		`C:\` + strings.Repeat("🫘", 130) + `.exe`,
	} {
		if _, err := startupCommand(path); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}
