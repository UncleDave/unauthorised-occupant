package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"unauthorised-occupant/internal/releasefeed"
)

func notice(text string, warning bool) {
	ui := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	caption, _ := syscall.UTF16PtrFromString("An Unauthorised Occupant")
	msg, _ := syscall.UTF16PtrFromString(text)
	icon := uintptr(0x40)
	if warning {
		icon = 0x30
	}
	ui.Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(caption)), icon)
}

func awaitExit(pid uint32) error {
	h, err := syscall.OpenProcess(0x00100000, false, pid) // SYNCHRONIZE
	if err != nil {
		// If the parent already quit, Windows has discarded its process ID.
		// The separate file swap still refuses a locked or changed image.
		if err == syscall.Errno(87) {
			return nil
		} // ERROR_INVALID_PARAMETER
		return fmt.Errorf("could not wait for the Occupant to exit: %w", err)
	}
	defer syscall.CloseHandle(h)
	result, err := syscall.WaitForSingleObject(h, 30000)
	if result != 0 {
		return fmt.Errorf("Occupant did not exit in time (%d, %v)", result, err)
	}
	return nil
}

func doInstall(pid uint32, current, version, digest, old string) (releasefeed.InstallResult, error) {
	key, err := releasefeed.ClientKey()
	if err != nil {
		return releasefeed.InstallResult{}, err
	}
	if err := awaitExit(pid); err != nil {
		return releasefeed.InstallResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r, err := releasefeed.Check(ctx, key, current)
	if err != nil {
		return releasefeed.InstallResult{}, err
	}
	if !r.Matches(version, digest) {
		return releasefeed.InstallResult{}, fmt.Errorf("GitHub now offers a different build; check again from the tray")
	}
	b, err := releasefeed.Download(ctx, r)
	if err != nil {
		return releasefeed.InstallResult{}, err
	}
	me, err := os.Executable()
	if err != nil {
		return releasefeed.InstallResult{}, err
	}
	return r.InstallOnQuitWindows(filepath.Dir(me), b, old)
}

func main() {
	if len(os.Args) != 7 || os.Args[1] != "install-on-quit" {
		return
	}
	pid, err := strconv.ParseUint(os.Args[2], 10, 32)
	if err != nil || pid == 0 || uint32(pid) == uint32(os.Getpid()) {
		return
	}
	r, err := doInstall(uint32(pid), os.Args[3], os.Args[4], os.Args[5], os.Args[6])
	if err != nil {
		msg := "Update not completed.\r\n\r\n" + err.Error()
		if r.Backup != "" {
			msg += "\r\n\r\nPrevious copy: " + r.Backup
		}
		notice(msg, true)
		return
	}
	notice("Updated to "+os.Args[4]+". Open Occupant.exe yourself when ready.\r\n\r\nPrevious copy: "+r.Backup, false)
}
