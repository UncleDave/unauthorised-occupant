package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"unauthorised-occupant/internal/releasefeed"
)

type updateResult struct {
	release releasefeed.Release
	err     error
}

type updateState struct {
	inFlight chan updateResult
	next     time.Time
	found    releasefeed.Release
	label    string
}

func updateHelper(exe string) string {
	if !strings.EqualFold(filepath.Base(exe), "Occupant.exe") {
		return ""
	}
	path := filepath.Join(filepath.Dir(exe), releasefeed.HelperName)
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return ""
	}
	return path
}

func (a *application) checkForRelease() {
	key, err := releasefeed.ClientKey()
	if err != nil || a.update.inFlight != nil {
		return
	}
	c := make(chan updateResult, 1)
	a.update.inFlight = c
	a.update.next = time.Now().Add(12 * time.Hour)
	a.update.label = "Checking for an update…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		r, err := releasefeed.Check(ctx, key, releasefeed.ClientVersion)
		c <- updateResult{r, err}
	}()
}

func (a *application) updateTick() {
	select {
	case next := <-a.update.inFlight:
		a.update.inFlight = nil
		a.update.found = next.release
		switch {
		case next.err == nil:
			a.update.label = "Update v" + next.release.Version() + " available"
		case errors.Is(next.err, releasefeed.ErrNotNewer):
			a.update.label = "No newer update"
		case errors.Is(next.err, releasefeed.ErrNoPublishedBuild):
			a.update.label = "No signed release published yet"
		default:
			a.update.label = "Could not verify an update"
		}
	default:
	}
	if a.m.UpdateChecks && a.update.inFlight == nil && time.Now().After(a.update.next) {
		a.checkForRelease()
	}
}

func (a *application) addUpdateMenu(item func(int, string, bool), sep func()) {
	if _, err := releasefeed.ClientKey(); err != nil {
		return
	}
	exe, _ := os.Executable()
	if updateHelper(exe) == "" {
		item(0, "Updates need the packaged companion executable", false)
		return
	}
	item(menuUpdateChecks, toggle(a.m.UpdateChecks, "Stop checking for updates automatically", "Check for updates automatically"), true)
	item(menuUpdateCheck, "Check for a signed update now", a.update.inFlight == nil)
	if a.update.label != "" {
		item(0, a.update.label, false)
	}
	if version := a.update.found.Version(); version != "" {
		item(menuInstallOnQuit, "Install v"+version+" on quit…", a.update.inFlight == nil)
	}
	sep()
}

func (a *application) installOnQuit() {
	r := a.update.found
	if r.Version() == "" || r.Digest() == "" || a.update.inFlight != nil {
		return
	}
	if _, err := releasefeed.ClientKey(); err != nil {
		return
	}
	exe, err := os.Executable()
	helper := updateHelper(exe)
	if err != nil || helper == "" {
		a.alert("Could not find the packaged update companion.")
		return
	}
	old, err := releasefeed.LocalExecutableDigest(exe)
	if err != nil {
		a.alert("Could not verify the currently installed executable.")
		return
	}
	msg := "Quit and install v" + r.Version() + "? The update keeps a copy of the old executable. It won't restart the app or change Windows security settings."
	if messageBox(a.host, appName, msg, 0x00000124) != 6 {
		return
	}
	cmd := exec.Command(helper, "install-on-quit", strconv.Itoa(os.Getpid()), releasefeed.ClientVersion, r.Version(), r.Digest(), old)
	cmd.Dir = filepath.Dir(helper)
	if err := cmd.Start(); err != nil {
		a.alert("The update companion could not start: " + err.Error())
		return
	}
	_ = cmd.Process.Release()
	pDestroy.Call(a.host)
}
