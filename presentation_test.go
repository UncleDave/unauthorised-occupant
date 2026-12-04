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

func TestChoiceGeometryKeepsTwoLinesAndSeparateFooter(t *testing.T) {
	for _, scale := range []uiScale{96, 120, 144, 192} {
		for _, width := range []int32{260, 340, 416} {
			p := layoutReplyControls(width, 3)
			if len(p.buttons) != 3 {
				t.Fatal("expected three native buttons")
			}
			last := p.buttons[2]
			if width == 416 && p.buttons[0].y != last.y ||
				width < 350 && p.buttons[0].y >= last.y {
				t.Fatalf("wrong row arrangement at %d: %+v", width, p)
			}
			for i, b := range p.buttons {
				if b.x < 14 || b.x+b.width > width-14 || b.y < 84 || b.height < 46 ||
					scale.px(b.y)+scale.px(b.height) >= scale.px(p.footer) {
					t.Fatalf("clipped button %d at width %d DPI %d: %+v", i, width, scale, b)
				}
			}
			r := placeReplyAtHeight(-scale.px(width), -240, 0, 800, -5, 720, scale, p.height)
			if r.x+r.width > 0 || r.y < -240 || r.y+r.height > 800 || r.height != scale.px(p.height) {
				t.Fatalf("reply panel off screen: %+v", r)
			}
		}
	}
	if typed := layoutReplyControls(416, 0); typed.footer != 119 || typed.height != 142 {
		t.Fatal("typed reply changes unexpectedly")
	}
}

func TestTrayGlyphHasSeparateEyesAndTransparentCorners(t *testing.T) {
	for y, row := range trayGlyph {
		if len(row) != 16 {
			t.Fatalf("row %d does not fill 16 pixels", y)
		}
	}
	for _, p := range [][2]int{{0, 0}, {31, 31}, {-1, 0}, {0, 32}} {
		if _, ok := trayPixel(p[0], p[1]); ok {
			t.Fatal("corner or out-of-bounds pixel should be transparent")
		}
	}
	for _, x := range []int{5, 8} {
		for _, dx := range []int{0, 1} {
			c, ok := trayPixel(2*x+dx, 16)
			if !ok || c != trayPalette['W'] {
				t.Fatal("each eye should survive direct half scaling")
			}
		}
	}
	c, ok := trayPixel(12, 16)
	if !ok || c != trayPalette['s'] {
		t.Fatal("there should be skin separating the highlights")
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
