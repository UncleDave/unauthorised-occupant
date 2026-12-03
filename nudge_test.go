package main

import "testing"

func TestSurpriseNudgeStaysOnScreen(t *testing.T) {
	for _, c := range []struct {
		l, t, r, b, want int32
		ok               bool
	}{
		{10, 10, 810, 610, 28, true},
		{1100, 10, 1920, 610, 1082, true},
		{-1, 10, 800, 610, 0, false},
		{0, 10, 1920, 610, 0, false},
		{10, 760, 800, 1100, 0, false},
	} {
		got, ok := surpriseNudgeX(c.l, c.t, c.r, c.b, 0, 0, 1920, 1040, 18, true)
		if got != c.want || ok != c.ok {
			t.Fatalf("%+v => %d,%v", c, got, ok)
		}
	}
}

func TestMaximizedEligibleOnlyForClose(t *testing.T) {
	if eligibleWindowState(false, true, false, false) ||
		!eligibleWindowState(false, true, false, true) ||
		eligibleWindowState(false, true, true, true) ||
		eligibleWindowState(false, false, true, true) ||
		eligibleWindowState(true, false, false, true) {
		t.Fatal("window state policy violated")
	}
}
