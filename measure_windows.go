package main

import (
	"os"
	"time"
)

type measurementTarget struct {
	hwnd   uintptr
	pid    uint32
	bounds rect
}

// Record ordinary foreground windows separately from the tray's focus
// bookkeeping. Clicking a notification icon can foreground Explorer's shell
// surface before the app even receives the command to display its menu.
func (a *application) rememberMeasurementWindow(h uintptr) {
	surface := measurementSurface(cls(h))
	owner := pid(h)
	if surface == "tray" || owner == uint32(os.Getpid()) {
		return
	}
	if surface == "desktop" {
		a.measureFG, a.measurePID, a.measureTime = 0, 0, time.Time{}
		return
	}
	if owner != 0 && yes(pVisible, h) && !yes(pIconic, h) {
		a.measureFG, a.measurePID, a.measureTime = h, owner, time.Now()
	}
}

func (a *application) measurementWindow(fg uintptr) (measurementTarget, bool) {
	h := fg
	if h != 0 && measurementSurface(cls(h)) == "tray" && time.Since(a.measureTime) <= 10*time.Second && pid(a.measureFG) == a.measurePID {
		h = a.measureFG
	}
	if h == 0 || !yes(pIsWindow, h) || !yes(pVisible, h) || yes(pIconic, h) ||
		measurementSurface(cls(h)) != "window" || a.blockedHere(h) {
		return measurementTarget{}, false
	}
	owner := pid(h)
	if owner == 0 || owner == uint32(os.Getpid()) {
		return measurementTarget{}, false
	}
	b, ok := visibleWindowRect(h)
	return measurementTarget{h, owner, b}, ok
}

func (m measurementTarget) stillInPlace() bool {
	if !yes(pIsWindow, m.hwnd) || !yes(pVisible, m.hwnd) || yes(pIconic, m.hwnd) || pid(m.hwnd) != m.pid {
		return false
	}
	b, ok := visibleWindowRect(m.hwnd)
	return ok && b == m.bounds
}
