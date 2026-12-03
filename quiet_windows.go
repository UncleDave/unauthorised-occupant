package main

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var (
	pOpenProcess  = win(kernel32, "OpenProcess")
	pProcessImage = win(kernel32, "QueryFullProcessImageNameW")
)

type quietLookup struct {
	window    uintptr
	pid       uint32
	key, name string
	until     time.Time
}

func (a *application) quietIdentity(h uintptr) (key, name string) {
	if h == 0 || pProcessImage.Find() != nil {
		return "", ""
	}
	pid := pid(h)
	if pid == 0 || pid == uint32(os.Getpid()) {
		return "", ""
	}
	c := a.quietCache
	now := time.Now()
	if c.window == h && c.pid == pid && now.Before(c.until) {
		return c.key, c.name
	}
	defer func() {
		a.quietCache = quietLookup{h, pid, key, name, now.Add(time.Second)}
	}()
	process, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if process == 0 {
		return "", ""
	}
	defer pCloseHandle.Call(process)
	var buf [2048]uint16
	n := uint32(len(buf))
	ok, _, _ := pProcessImage.Call(process, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || n == 0 || n >= uint32(len(buf)) {
		return "", ""
	}
	path := filepath.Clean(syscall.UTF16ToString(buf[:n]))
	if !filepath.IsAbs(path) {
		return "", ""
	}
	return quietAppKey(path), filepath.Base(path)
}

func (a *application) quiet(h uintptr) bool {
	if h == 0 || len(a.m.QuietApps) == 0 || pid(h) == uint32(os.Getpid()) {
		return false
	}
	key, _ := a.quietIdentity(h)
	return a.m.quietAppBlocks(key, true)
}

func (a *application) blockedHere(h uintptr) bool {
	return fullScreen(h) || a.quiet(h)
}
