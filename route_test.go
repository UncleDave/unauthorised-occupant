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
