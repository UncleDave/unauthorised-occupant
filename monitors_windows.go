package main

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	pEnumDisplays = win(user32, "EnumDisplayMonitors")
	enumDisplay   = syscall.NewCallback(func(h, _, _, _ uintptr) uintptr {
		if info, ok := readMonitor(h); ok {
			enumDisplays = append(enumDisplays, displayChoice{h, info})
		}
		return 1
	})
)

// EnumDisplayMonitors invokes its callback synchronously on the app UI
// thread. Keep the results there rather than passing a Go pointer into Win32.
var enumDisplays []displayChoice

type displayChoice struct {
	handle uintptr
	info   monitorInfo
}

func (r rect) box() displayBox { return displayBox{r.L, r.T, r.R, r.B} }

func (a *application) otherDisplay(fg uintptr, covered rect) (displayChoice, bool) {
	ok, _, _ := pEnumDisplays.Call(0, 0, enumDisplay, 0)
	list := enumDisplays
	enumDisplays = nil
	if ok == 0 {
		return displayChoice{}, false
	}
	bounds := make([]displayBox, len(list))
	for i, m := range list {
		bounds[i] = m.info.Bounds.box()
	}
	picks := alternateDisplays(bounds, monitorOf(fg).Bounds.box(), covered.box())
	if len(picks) == 0 {
		return displayChoice{}, false
	}
	return list[picks[a.rand.Intn(len(picks))]], true
}

// No claim, model, sound, or interactive event is run while fullscreen.
func (a *application) fullscreenVisit(now time.Time, fg uintptr, covered rect) {
	if now.Before(a.m.Next) || now.Before(a.screenTryNext) {
		return
	}
	a.screenTryNext = now.Add(5 * time.Second)
	m, ok := a.otherDisplay(fg, covered)
	if !ok {
		return
	}
	a.m.Next = now.Add(interval(a.rand, a.m.Rehearsal))
	a.persist()
	pTray.Call(1, uintptr(unsafe.Pointer(a.notify())))
	// Same interval as normal scenes, but many fullscreen intervals go unseen.
	if a.rand.Intn(3) == 0 {
		a.playOn(Event{Kind: "silent"}, false, nil, m, true, measurementTarget{})
	}
}

func (s *scene) monitorStillSafe(fg uintptr, blocked rect, fullscreen bool) bool {
	if s.display.handle == 0 {
		return !fullscreen
	}
	current, ok := readMonitor(s.display.handle)
	if !ok || current.Bounds != s.display.info.Bounds || current.Work != s.display.info.Work {
		return false
	}
	if !fullscreen {
		return true
	}
	return s.fullscreenVisit &&
		!current.Bounds.box().overlaps(blocked.box()) &&
		!current.Bounds.box().overlaps(monitorOf(fg).Bounds.box())
}
