package main

import (
	"errors"
	"strings"
	"unicode/utf16"
)

// Windows Run accepts a command line of at most 260 characters.
// Register only a quoted local executable path, never a shell or arguments.
func startupCommand(exe string) (string, error) {
	if len(exe) < 8 || !((exe[0] >= 'A' && exe[0] <= 'Z') || (exe[0] >= 'a' && exe[0] <= 'z')) ||
		exe[1:3] != `:\` || !strings.EqualFold(exe[len(exe)-4:], ".exe") ||
		strings.ContainsAny(exe, "\x00\r\n\"") {
		return "", errors.New("move Occupant.exe to a regular local folder before enabling startup")
	}
	cmd := "\"" + exe + "\""
	if len(utf16.Encode([]rune(cmd))) > 260 {
		return "", errors.New("the path is too long for Windows sign-in; move Occupant.exe to a shorter path")
	}
	return cmd, nil
}
