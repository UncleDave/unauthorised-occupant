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
	if !ok || w.start+49 != 310 || w.end+49 != 1090 {
		t.Fatalf("wrong actor endpoints: %+v", w)
	}
	x, anchor, visible, walk := w.frame(.1)
	if x != w.start || anchor != w.start || !visible || walk {
		t.Fatal("hooking has to happen before the walk")
	}
	x, anchor, visible, walk = w.frame(.35 + w.walk/2)
	if x <= w.start || x >= w.end || anchor != w.start || !visible || !walk {
		t.Fatal("the tape should extend from a stationary hook")
	}
	x, anchor, visible, walk = w.frame(w.duration() - .12)
	if x != w.end || anchor <= w.start || anchor >= w.end || !visible || walk {
		t.Fatal("the hook should reel in while the actor stays at the far end")
	}
	x, anchor, visible, walk = w.frame(w.duration() + .1)
	if x != w.end || anchor != w.end || visible || walk {
		t.Fatal("the exit begins at the far edge with the tape gone")
	}
}

func TestTapeClipsToMonitorAndSkipsTinySpans(t *testing.T) {
	s := uiScale(192)
	w, ok := makeTapeWalk(-4500, 100, -3840, 0, s)
	if !ok || w.start < -3840 || w.end+s.px(77) > 0 {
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
	if !ok || y+36 != 188 || walk.start+57 != 484 || walk.end+57 != 1821 {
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
