package main

import (
	"os"
	"time"
)

var (
	pWindowStyle   = win(user32, "GetWindowLongPtrW")
	pRelatedWindow = win(user32, "GetWindow")
	pSystemMenu    = win(user32, "GetSystemMenu")
	pMenuState     = win(user32, "GetMenuState")
)

func surpriseTarget(h uintptr, closing bool) (*arm, rect, bool) {
	if h == 0 || !yes(pVisible, h) || !eligibleWindowState(yes(pIconic, h), yes(pZoomed, h), fullScreen(h), closing) {
		return nil, rect{}, false
	}
	c, name, p := cls(h), title(h), pid(h)
	if c == "" || name == "" || p == 0 || p == uint32(os.Getpid()) {
		return nil, rect{}, false
	}
	switch c {
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "Progman", "WorkerW", "#32768", "#32770", "Windows.UI.Core.CoreWindow":
		return nil, rect{}, false
	}
	style, _, _ := pWindowStyle.Call(h, coord(-16))
	ex, _, _ := pWindowStyle.Call(h, coord(-20))
	owner, _, _ := pRelatedWindow.Call(h, 4) // GW_OWNER; no dialogs or owned tool windows.
	const normal = 0x00c40000                // WS_CAPTION | WS_THICKFRAME
	if style&normal != normal || style&0x40000000 != 0 || ex&(exTool|exNoActivate|exTop) != 0 || owner != 0 {
		return nil, rect{}, false
	}
	b, ok := winRect(h)
	if !ok {
		return nil, rect{}, false
	}
	return &arm{H: h, P: p, Class: c, Title: name, Expires: time.Now().Add(4 * time.Second)}, b, true
}

const systemClose = 0xf060 // SC_CLOSE

func normalCloseEnabled(h uintptr) bool {
	menu, _, _ := pSystemMenu.Call(h, 0)
	if menu == 0 {
		return false
	}
	state, _, _ := pMenuState.Call(menu, systemClose, 0)
	return uint32(state) != 0xffffffff && state&3 == 0
}

func (a *application) playSurpriseWindow(e Event, automatic bool) {
	h := a.desktopForeground()
	closing := e.Kind == "surpriseClose"
	x, b, ok := surpriseTarget(h, closing)
	enabled := a.m.SurpriseNudges
	if closing {
		enabled = a.m.SurpriseCloses && automatic && ok && normalCloseEnabled(h)
	}
	if !enabled || !ok || a.quiet(h) {
		a.play(Event{Kind: "speak", Text: "I have decided to leave the dimensions as they are."}, automatic, nil)
		return
	}
	a.play(e, automatic, x)
	if a.scene != nil {
		a.scene.nudgeFrom = b
	}
}

func (a *application) applySurpriseWindow(s *scene) {
	x := s.targetArm
	if x == nil || !x.valid() || time.Now().After(x.Expires) || foreground() != x.H || a.quiet(x.H) {
		a.currentText = "I no longer have jurisdiction."
		return
	}
	closing := s.event.Kind == "surpriseClose"
	_, b, ok := surpriseTarget(x.H, closing)
	if !ok || b != s.nudgeFrom {
		a.currentText = "The evidence has moved of its own accord."
		return
	}
	if closing {
		if !a.m.SurpriseCloses || !normalCloseEnabled(x.H) {
			a.currentText = "I have withdrawn the notice to vacate."
			return
		}
		if result, _, _ := pPost.Call(x.H, 0x0112, systemClose, 0); result != 0 { // WM_SYSCOMMAND
			a.audit("Surprise window close", "Sent a normal title-bar Close request.", "The target app handles saving and reopening.")
		} else {
			a.currentText = "The notice to vacate could not be served."
		}
		return
	}
	if !a.m.SurpriseNudges {
		return
	}
	work := monitorOf(x.H).Work
	left, ok := surpriseNudgeX(b.L, b.T, b.R, b.B, work.L, work.T, work.R, work.B, s.scale.px(18), a.rand.Intn(2) == 0)
	if !ok {
		a.currentText = "There is no room in the budget for moving this."
		return
	}
	r, _, _ := pPosition.Call(x.H, 0, coord(left), coord(b.T), 0, 0, noSize|noZ|noActivate|asyncPos)
	if r == 0 {
		a.currentText = "It has refused the proposed adjustment."
		return
	}
	a.undo = &moved{Target: *x, Before: b, After: rect{left, b.T, left + b.w(), b.B}}
	a.audit("Surprise window nudge", "Windows accepted a small move request.", "Undo last nudge.")
}
