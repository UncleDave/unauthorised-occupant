package main

import "testing"

func TestWindowsScaleRounding(t *testing.T) {
	for _, tc := range []struct {
		dpi  uiScale
		want int32
	}{{0, 44}, {96, 44}, {120, 55}, {144, 66}, {192, 88}, {288, 132}} {
		if got := tc.dpi.px(44); got != tc.want {
			t.Fatalf("%v DPI: got %d, want %d", tc.dpi, got, tc.want)
		}
		if got := tc.dpi.px(-44); got != -tc.want {
			t.Fatalf("negative rounded incorrectly: %v", got)
		}
		if got := tc.dpi.units(tc.want); got != 44 {
			t.Fatalf("round trip: %v", got)
		}
	}
}

func TestBeanScalesAndStaysInsideWorkArea(t *testing.T) {
	a := beanPosition(1920, 1040, baseDPI)
	b := beanPosition(0, 2100, 192)
	if a.width != 44 || b.width != 88 || b.height != a.height*2 {
		t.Fatalf("unexpected bean size at 100%% vs 200%%: %+v %+v", a, b)
	}
	if a.x+a.width != 1920-18 || b.x+b.width != -36 ||
		a.y+a.height != 1040-10 || b.y+b.height != 2100-20 {
		t.Fatalf("bean does not preserve logical inset at monitor edges: %+v %+v", a, b)
	}
}

func TestScaledReplyStaysAboveActorAndFitsHighDPI(t *testing.T) {
	s := uiScale(192)
	for _, actor := range []struct{ x, y int32 }{{-3750, 0}, {-106, 2013}, {-200, 400}} {
		p := placeReplyScaled(-3840, -50, 0, 2110, actor.x, actor.y, s)
		if p.width != 832 || p.height != 284 || p.x < -3840 || p.x+p.width > 0 || p.y < -50 || p.y+p.height > 2110 {
			t.Fatalf("panel escaped the work area: %+v", p)
		}
		if actor.y-6-284 >= -50 && p.y+p.height != actor.y-6 {
			t.Fatalf("panel lost its gap above the resident: %+v", p)
		}
	}
}
