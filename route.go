package main

import "math"

type routePoint struct{ x, y float64 }

func sceneRoute(start, target routePoint, t float64) routePoint {
	t = min(1, max(0, t))
	ease := t * t * (3 - 2*t)
	// Cover horizontal ground first; climb, fall or descend only on approach.
	rise := min(1, max(0, (t-.23)/.77))
	rise = rise * rise * (3 - 2*rise)
	return routePoint{start.x + (target.x-start.x)*ease, start.y + (target.y-start.y)*rise - math.Abs(math.Sin(t*math.Pi*3))*4}
}

// Give fast, late, and tray answers one continuous exit from the original
// arrival point rather than restarting or disposing of the scene.
func answeredQuestionHold(entrance, answeredAt float64) float64 {
	return max(0, answeredAt-entrance) + .75
}

type tapeWalk struct {
	start, end int32
	walk       float64
}

func makeTapeWalk(windowL, windowR, workL, workR int32, scale uiScale) (tapeWalk, bool) {
	d := scale.px
	left := max(workL+d(5), windowL+d(10)-d(49))
	right := min(workR-d(77), windowR-d(10)-d(49))
	width := right - left
	if width < d(95) {
		return tapeWalk{}, false
	}
	run := min(4.7, max(2.2, float64(scale.units(width))/330))
	return tapeWalk{left, right, run}, true
}

func (w tapeWalk) duration() float64 { return .35 + w.walk + .55 + .48 }

func (w tapeWalk) frame(t float64) (actor, anchor int32, visible, walking bool) {
	actor, anchor = w.start, w.start
	switch {
	case t < 0:
		return actor, anchor, false, false
	case t < .35:
		return actor, anchor, true, false
	case t < .35+w.walk:
		f := (t - .35) / w.walk
		return w.start + int32(float64(w.end-w.start)*f), anchor, true, true
	case t < .35+w.walk+.55:
		return w.end, anchor, true, false
	case t < w.duration():
		f := (t - .35 - w.walk - .55) / .48
		return w.end, w.start + int32(float64(w.end-w.start)*f), true, false
	default:
		return w.end, w.end, false, false
	}
}

// These are the Windows shell surfaces that can grab the foreground during
// tray interaction. The desktop itself must never become a tape target.
func measurementSurface(class string) string {
	switch class {
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "NotifyIconOverflowWindow", "TopLevelWindowForOverflowXamlIsland", "#32768":
		return "tray"
	case "", "Progman", "WorkerW":
		return "desktop"
	default:
		return "window"
	}
}

func placeTapeWalk(window, work displayBox, scale uiScale) (tapeWalk, int32, bool) {
	d := scale.px
	top, bottom := max(window.top, work.top), min(window.bottom, work.bottom)
	// Reject surfaces too short to hold a line (most notably the taskbar).
	// Keep the drawn tape on the visible upper edge of the target window.
	// The renderer puts the line's center 36 logical pixels below actor Y.
	lineY := max(top+d(5), work.top+d(44))
	if bottom-top < d(64) || lineY >= bottom || lineY > work.bottom-d(10) {
		return tapeWalk{}, 0, false
	}
	walk, ok := makeTapeWalk(window.left, window.right, work.left, work.right, scale)
	return walk, lineY - d(36), ok
}
