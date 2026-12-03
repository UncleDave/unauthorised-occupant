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
