package main

type displayBox struct{ left, top, right, bottom int32 }

func (a displayBox) overlaps(b displayBox) bool {
	return b.right > b.left && b.bottom > b.top && a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top
}

func (a displayBox) contains(b displayBox) bool {
	return a.left <= b.left && a.top <= b.top && a.right >= b.right && a.bottom >= b.bottom
}

func alternateDisplays(all []displayBox, active, covered displayBox) []int {
	var out []int
	for i, b := range all {
		// Exclude cloned displays and layouts overlapping the active monitor.
		if b.right > b.left && b.bottom > b.top && !b.overlaps(active) && !b.overlaps(covered) {
			out = append(out, i)
		}
	}
	return out
}

func canRoam(kind string) bool {
	switch kind {
	case "silent", "speak", "peek":
		return true
	default:
		return false
	}
}

func overlayOnDisplay(display, overlay displayBox) bool {
	return overlay.right > overlay.left && overlay.bottom > overlay.top && display.contains(overlay)
}
