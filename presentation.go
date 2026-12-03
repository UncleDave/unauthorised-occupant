package main

// Alternate between several ledges in the current monitor's work area.
// Targeted scenes still approach the window or desktop edge they act on.
var stopZones = [][2]int32{{16, 79}, {38, 89}, {57, 68}, {79, 83}, {29, 66}, {68, 91}}

func variedStop(draw, last int) int {
	if draw == last {
		return (draw + 1) % len(stopZones)
	}
	return draw
}

func desktopStop(width, height int32, zone int) (x, y int32) {
	f := stopZones[zone]
	return max(0, min(width*f[0]/100, width-100)), max(0, min(height*f[1]/100, height-96))
}

type replyLayout struct {
	x, y, width, height int32
}

func placeReply(left, top, right, bottom, actorX, actorY int32) replyLayout {
	return placeReplyScaled(left, top, right, bottom, actorX, actorY, baseDPI)
}

func placeReplyScaled(left, top, right, bottom, actorX, actorY int32, s uiScale) replyLayout {
	d := s.px
	w, h := min(d(416), right-left), min(d(142), bottom-top)
	return replyLayout{
		max(left, min(actorX-d(18), right-w)),
		max(top, min(actorY-h-d(3), bottom-h)),
		w, h,
	}
}

func trayPixel(x, y int) (uint32, bool) {
	// Head-only badge: use the whole system slot, with a bright silhouette
	// and large eyes that survive Explorer downsampling it to 16 px.
	dx, dy := 2*x-31, 2*y-31
	if dx*dx+dy*dy > 31*31 {
		return 0, false
	}
	var c uint32 = 0x001d222c // warm yellow rim over dark teal
	switch {
	case dx*dx+dy*dy >= 25*25:
		c = 0x0044caff
	case y >= 9 && y < 13 && x >= 5 && x < 27:
		c = 0x004fe8ff
	case y >= 4 && y < 10 && x >= 10 && x < 22:
		c = 0x0044caff
	case y >= 16 && y < 22 && (x >= 9 && x < 14 || x >= 18 && x < 23):
		c = 0x00ffffff
	case y >= 13 && y < 25 && x >= 8 && x < 24:
		c = 0x0053bf9a
	case y >= 24 && y < 28 && x >= 12 && x < 20:
		c = 0x0053bf9a
	}
	return c, true
}
