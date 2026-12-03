package main

import (
	"strings"
	"testing"
	"time"
)

func TestOrdinaryStopsVaryAndFit(t *testing.T) {
	seen := map[[2]int32]bool{}
	for last := -1; last < len(stopZones); last++ {
		for draw := range stopZones {
			zone := variedStop(draw, last)
			if zone == last {
				t.Fatal("immediate repeat")
			}
			x, y := desktopStop(1920, 1080, zone)
			if x < 0 || y < 0 || x+100 > 1920 || y+96 > 1080 {
				t.Fatalf("stop outside the work area: %d,%d", x, y)
			}
			seen[[2]int32{x, y}] = true
		}
	}
	if len(seen) != len(stopZones) {
		t.Fatal("some zones cannot be visited")
	}
}

func TestReplyPanelFitsAtMonitorEdges(t *testing.T) {
	for _, a := range [][2]int32{{-1880, -180}, {-105, 820}, {-1880, 820}, {-105, -180}} {
		r := placeReply(-1920, -200, 0, 880, a[0], a[1])
		if r.x < -1920 || r.y < -200 || r.x+r.width > 0 || r.y+r.height > 880 {
			t.Fatalf("reply panel crosses the monitor edge: %+v", r)
		}
	}
	r := placeReply(0, 0, 360, 260, 350, 240)
	if r.x != 0 || r.width != 360 {
		t.Fatalf("narrow display wasn't respected: %+v", r)
	}
}

func TestTrayGlyphFillsSystemSlot(t *testing.T) {
	for _, p := range [][2]int{{0, 0}, {31, 31}} {
		if _, ok := trayPixel(p[0], p[1]); ok {
			t.Fatal("corner should be transparent")
		}
	}
	rim, ok := trayPixel(16, 1)
	eye, eyeOK := trayPixel(10, 18)
	if !ok || !eyeOK || rim == eye {
		t.Fatal("badge should have a visible rim and distinct eyes")
	}
}

func TestTypedReplyIsBoundedAndSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	m, err := loadMemory(dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	m.Question = "geese"
	if m.answerText("no", now, rng()) {
		t.Fatal("free text accepted for a multiple-choice question")
	}
	m.Question = "department"
	for _, bad := range []string{"  ", "you\nme", "yes\x00", strings.Repeat("ø", 61)} {
		if m.answerText(bad, now, rng()) {
			t.Fatalf("accepted invalid answer %q", bad)
		}
	}
	if m.answer(0, now, rng()) {
		t.Fatal("accepted a choice for a free-text question")
	}
	if !m.answerText("  Bureau of Missing Spoons 🥄  ", now, rng()) {
		t.Fatal("valid text rejected")
	}
	if m.answerText("second reply", now, rng()) {
		t.Fatal("duplicate response was accepted")
	}
	if err := saveMemory(dir, m); err != nil {
		t.Fatal(err)
	}
	m, err = loadMemory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.Question != "" || len(m.Queue) != 2 || !m.Queue[0].At.After(now) ||
		m.Answers["department"] != "Bureau of Missing Spoons 🥄" {
		t.Fatalf("reply or its callback was lost: %+v", m)
	}
	name, body := m.document(m.Queue[1])
	if name != "DEPARTMENT_CHARTER.txt" || !strings.Contains(body, "Bureau of Missing Spoons 🥄") {
		t.Fatal("payoff didn't use the saved reply")
	}
}
