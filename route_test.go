package main

import (
	"math"
	"testing"
)

func TestAnswerDepartureWaitsAndUsesSameExitRoute(t *testing.T) {
	const entrance = 1.13
	for _, at := range []float64{0.25, 3, 18, 59} {
		start := entrance + answeredQuestionHold(entrance, at)
		if math.Abs(start-max(at, entrance)-.75) > 1e-8 {
			t.Fatalf("departure after answer at %.2f starts at %.2f", at, start)
		}
	}
}

func TestTapeHooksExtendsAndRetracts(t *testing.T) {
	w, ok := makeTapeWalk(300, 1100, 0, 1800, baseDPI)
	if !ok || w.hook != 300 || w.start+w.hand != 300 || w.end+w.hand != 1098 {
		t.Fatalf("wrong actor endpoints: %+v", w)
	}
	x, anchor, visible, walk := w.frame(.1)
	if x != w.start || anchor != w.hook || !visible || walk {
		t.Fatal("hooking has to happen before the walk")
	}
	x, anchor, visible, walk = w.frame(.35 + w.walk/2)
	if x <= w.start || x >= w.end || anchor != w.hook || !visible || !walk {
		t.Fatal("the tape should extend from a stationary hook")
	}
	x, anchor, visible, walk = w.frame(w.duration() - .12)
	if x != w.end || anchor <= w.hook || anchor >= w.end+w.hand || !visible || walk {
		t.Fatal("the hook should reel in while the actor stays at the far end")
	}
	x, anchor, visible, walk = w.frame(w.duration() + .1)
	if x != w.end || anchor != w.end+w.hand || visible || walk {
		t.Fatal("the exit begins at the far edge with the tape gone")
	}
}

func TestTapeClipsToMonitorAndSkipsTinySpans(t *testing.T) {
	s := uiScale(192)
	w, ok := makeTapeWalk(-4500, 100, -3840, 0, s)
	if !ok || w.start < -3840 || w.end+s.px(77) > 0 || w.hook != -3840+s.px(2) {
		t.Fatalf("walk crossed monitor bounds: %+v", w)
	}
	if _, ok := makeTapeWalk(-400, -350, -3840, 0, s); ok {
		t.Fatal("tiny span should not make a tape scene")
	}
}

func TestMeasurementUsesVisibleWindowNotTaskbar(t *testing.T) {
	work := displayBox{0, 0, 2048, 1114}
	window := displayBox{466, 183, 1823, 868}
	walk, y, ok := placeTapeWalk(window, work, baseDPI)
	if !ok || y+36 != 188 || walk.hook != 466 || walk.start+walk.hand != 466 || walk.end+walk.hand != 1821 {
		t.Fatalf("tape should track the browser frame: %+v, lineY %d, valid %v", walk, y+36, ok)
	}
	for _, shell := range []displayBox{{0, 1114, 2048, 1151}, {0, 1050, 2048, 1095}} {
		if _, _, ok := placeTapeWalk(shell, work, baseDPI); ok {
			t.Fatal("thin shell surface must not have a tape walk")
		}
	}
	s := uiScale(144)
	w, y, ok := placeTapeWalk(displayBox{-1700, -240, -100, 850}, displayBox{-1920, -180, 0, 900}, s)
	if !ok || y+s.px(36) != -180+s.px(44) || w.start >= w.end {
		t.Fatal("partially off-screen window must measure on the visible upper edge")
	}
}

func TestMeasurementSeparatesTrayDesktopAndOrdinaryApps(t *testing.T) {
	for class, want := range map[string]string{
		"Shell_TrayWnd": "tray", "Shell_SecondaryTrayWnd": "tray",
		"NotifyIconOverflowWindow": "tray", "TopLevelWindowForOverflowXamlIsland": "tray",
		"Progman": "desktop", "WorkerW": "desktop",
		"CabinetWClass": "window", "Chrome_WidgetWin_1": "window",
	} {
		if got := measurementSurface(class); got != want {
			t.Errorf("%s is %s, want %s", class, got, want)
		}
	}
}

func TestTapeOverlayStaysFixedAndContainsWalkingFrames(t *testing.T) {
	work := displayBox{-3840, -180, 0, 1700}
	for _, scale := range []uiScale{96, 120, 144, 192} {
		w, ok := makeTapeWalk(-4000, 300, work.left, work.right, scale)
		if !ok {
			t.Fatal("expected a measurable window")
		}
		left, right := w.overlay(work, scale)
		for f := 0.0; f < w.duration(); f += .033 {
			x, hook, _, _ := w.frame(f)
			if hook-scale.px(2) < left || hook+scale.px(2) > right || x < left || x+scale.px(75) > right {
				t.Fatalf("frame would force a resize at scale %d and time %.2f: %d..%d, actor %d, hook %d", scale.dpi(), f, left, right, x, hook)
			}
		}
	}
}

func TestNeitherSpriteCanCrossAVisitMonitor(t *testing.T) {
	for _, display := range []displayBox{{-1920, -180, 0, 900}, {0, 0, 1920, 1080}} {
		for _, x := range []int32{display.left - 1, display.left, display.right - 105, display.right - 104, display.right} {
			frame := displayBox{x, display.top + 10, x + 105, display.top + 101}
			if got, want := overlayOnDisplay(display, frame), x >= display.left && x+105 <= display.right; got != want {
				t.Fatalf("overlay %+v on %+v: draw %v want %v", frame, display, got, want)
			}
		}
	}
}

func TestTapeRemarksVaryWithoutConsecutiveRepeats(t *testing.T) {
	for _, previous := range tapeRemarks {
		got := make(map[string]bool)
		for draw := 0; draw < len(tapeRemarks)-1; draw++ {
			remark := tapeRemark(previous, func(n int) int {
				if n != len(tapeRemarks)-1 {
					t.Fatalf("draw included previous remark: bound %d", n)
				}
				return draw
			})
			if remark == previous || got[remark] {
				t.Fatalf("previous %q, repeated candidate %q", previous, remark)
			}
			got[remark] = true
		}
	}
	if tapeRemark("", func(n int) int { return 0 }) != "Hmm." ||
		tapeRemark("", func(n int) int { return 1 }) != "Interesting." {
		t.Fatal("expected the two understated remarks")
	}
}
