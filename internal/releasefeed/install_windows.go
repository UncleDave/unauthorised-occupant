package releasefeed

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	trustDll     = syscall.NewLazyDLL("wintrust.dll")
	winReplace   = k32.NewProc("ReplaceFileW")
	winMove      = k32.NewProc("MoveFileExW")
	winVerify    = trustDll.NewProc("WinVerifyTrust")
	verifyAction = syscall.GUID{Data1: 0x00aac56b, Data2: 0xcd44, Data3: 0x11d0, Data4: [8]byte{0x8c, 0xc2, 0x00, 0xc0, 0x4f, 0xc2, 0x95, 0xee}}
)

type trustFileInfo struct {
	size    uint32
	path    *uint16
	handle  uintptr
	subject *syscall.GUID
}

type trustData struct {
	size                                    uint32
	policyData, sipData                     uintptr
	uiChoice, revocationChecks, unionChoice uint32
	file                                    *trustFileInfo
	stateAction                             uint32
	stateData                               uintptr
	urlReference                            *uint16
	providerFlags, uiContext                uint32
	signatureSettings                       uintptr
}

// InstallWindowsOffline only stages and replaces a signed executable. It
// does not start either copy. Call it from a separate updater after Occupant
// has exited and explicit opt-in has been checked.
func (r Release) InstallWindowsOffline(dir string, verifiedBinary []byte) (InstallResult, error) {
	return r.applyOffline(dir, verifiedBinary, installOps{
		tagInternet: markInternetFile, trustedByWindows: verifyWindowsPublisher,
		replace: replaceWindowsExecutable, restore: restoreWindowsExecutable,
	})
}

func markInternetFile(path string) error {
	// Keep the replacement subject to ordinary Windows download policies.
	// If the destination cannot hold the zone stream, do not install.
	return os.WriteFile(path+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
}

func verifyWindowsPublisher(path string) error {
	if err := winVerify.Find(); err != nil {
		return err
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	file := trustFileInfo{path: p}
	file.size = uint32(unsafe.Sizeof(file))
	d := trustData{
		uiChoice:         2, // WTD_UI_NONE
		revocationChecks: 1, // WTD_REVOKE_WHOLECHAIN
		unionChoice:      1, // WTD_CHOICE_FILE
		file:             &file,
		stateAction:      1,             // WTD_STATEACTION_VERIFY
		providerFlags:    0x80 | 0x2000, // Revocation except root; disable MD2/MD4.
	}
	d.size = uint32(unsafe.Sizeof(d))
	status, _, _ := winVerify.Call(^uintptr(0), uintptr(unsafe.Pointer(&verifyAction)), uintptr(unsafe.Pointer(&d)))
	d.stateAction = 2 // WTD_STATEACTION_CLOSE even when verification fails.
	winVerify.Call(^uintptr(0), uintptr(unsafe.Pointer(&verifyAction)), uintptr(unsafe.Pointer(&d)))
	runtime.KeepAlive(file)
	runtime.KeepAlive(d)
	if status != 0 {
		return fmt.Errorf("WinVerifyTrust returned 0x%08x", uint32(status))
	}
	return nil
}

func replaceWindowsExecutable(current, staged, original string) error {
	a, err := syscall.UTF16PtrFromString(current)
	if err != nil {
		return err
	}
	b, err := syscall.UTF16PtrFromString(staged)
	if err != nil {
		return err
	}
	c, err := syscall.UTF16PtrFromString(original)
	if err != nil {
		return err
	}
	// No ignored ACL/merge errors: leave Windows security metadata in force.
	ok, _, err := winReplace.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(c)), 0, 0, 0)
	if ok == 0 {
		return err
	}
	return nil
}

func restoreWindowsExecutable(backup, current string) error {
	a, err := syscall.UTF16PtrFromString(backup)
	if err != nil {
		return err
	}
	b, err := syscall.UTF16PtrFromString(current)
	if err != nil {
		return err
	}
	// Explicitly do not replace or clobber an existing destination.
	ok, _, err := winMove.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 0)
	if ok == 0 {
		return err
	}
	return nil
}

// InstallOnQuitWindows is for an explicitly accepted update, not background
// self-restarts. The signed release is checked again by applyOffline, the
// Internet zone marker is mandatory, and neither executable is launched here.
// Windows performs its usual checks when the owner opens the new copy.
func (r Release) InstallOnQuitWindows(dir string, verifiedBinary []byte, expectedOld string) (InstallResult, error) {
	return r.applyOffline(dir, verifiedBinary, installOps{
		tagInternet: markInternetFile,
		trustedByWindows: func(string) error {
			return nil // No publisher preflight in the manual-launch flow.
		},
		replace: func(current, candidate, backup string) error {
			digest, err := LocalExecutableDigest(current)
			if err != nil || digest != expectedOld {
				return fmt.Errorf("the installed executable changed since the update was accepted")
			}
			return replaceWindowsExecutable(current, candidate, backup)
		},
		restore: restoreWindowsExecutable,
	})
}
