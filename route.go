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
