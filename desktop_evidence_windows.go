package main

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	desktopKnownFolder = syscall.GUID{Data1: 0xb4bfcc3a, Data2: 0xdb2c, Data3: 0x424c, Data4: [8]byte{0xb0, 0x29, 0x7f, 0xe9, 0x9a, 0x87, 0xc6, 0x41}}
	pKnownFolder       = win(shell32, "SHGetKnownFolderPath")
	pFreeKnownFolder   = win(syscall.NewLazyDLL("ole32.dll"), "CoTaskMemFree")
)

func windowsDesktop() (string, error) {
	if pKnownFolder.Find() != nil {
		return "", fmt.Errorf("Windows Desktop is unavailable")
	}
	var raw *uint16
	hr, _, _ := pKnownFolder.Call(uintptr(unsafe.Pointer(&desktopKnownFolder)), 0, 0, uintptr(unsafe.Pointer(&raw)))
	if raw != nil {
		defer pFreeKnownFolder.Call(uintptr(unsafe.Pointer(raw)))
	}
	if hr != 0 || raw == nil {
		return "", fmt.Errorf("could not locate Windows Desktop (0x%08x)", uint32(hr))
	}
	var chars []uint16
	terminated := false
	for i := 0; i < 32768; i++ {
		c := *(*uint16)(unsafe.Add(unsafe.Pointer(raw), i*2))
		if c == 0 {
			terminated = true
			break
		}
		chars = append(chars, c)
	}
	dir := syscall.UTF16ToString(chars)
	if !terminated || !filepath.IsAbs(dir) {
		return "", fmt.Errorf("Windows Desktop is not an absolute path")
	}
	return dir, nil
}

func (a *application) leavePrinterReport() {
	if !a.m.DesktopEvidence {
		return
	}
	desktop, err := windowsDesktop()
	if err == nil {
		_, err = writePrinterReport(desktop)
	}
	if err != nil {
		a.audit("Desktop evidence", "Could not leave Ian's test print.", "")
		return
	}
	a.audit("Desktop evidence", "Ian left a test page on the Desktop.", "Delete the OCCUPANT test-page text file when you're done.")
	a.currentText = "Ian has printed something. Don't read it in front of him."
}
