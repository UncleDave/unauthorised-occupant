package main

// Return a horizontal nudge that leaves the entire window on the same display.
// A window spanning a display edge, or with no room to move, gets skipped.
func surpriseNudgeX(left, top, right, bottom, workL, workT, workR, workB, distance int32, preferRight bool) (int32, bool) {
	if left < workL || top < workT || right > workR || bottom > workB ||
		right <= left || bottom <= top || distance <= 0 {
		return 0, false
	}
	a, b := distance, -distance
	if !preferRight {
		a, b = b, a
	}
	for _, d := range []int32{a, b} {
		if left+d >= workL && right+d <= workR {
			return left + d, true
		}
	}
	return 0, false
}

func eligibleWindowState(minimized, maximized, fullscreen, closing bool) bool {
	return !minimized && !fullscreen && (!maximized || closing)
}
