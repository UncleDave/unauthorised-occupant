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
	return placeReplyAtHeight(left, top, right, bottom, actorX, actorY, s, 142)
}

func placeReplyAtHeight(left, top, right, bottom, actorX, actorY int32, s uiScale, height int32) replyLayout {
	d := s.px
	w, h := min(d(416), right-left), min(d(height), bottom-top)
	return replyLayout{
		max(left, min(actorX-d(18), right-w)),
		max(top, min(actorY-h-d(3), bottom-h)),
		w, h,
	}
}

type replyControls struct {
	buttons        []replyLayout
	footer, height int32
}

func layoutReplyControls(width int32, choices int) replyControls {
	if choices < 1 {
		return replyControls{footer: 119, height: 142}
	}
	const margin, gap, top, buttonHeight int32 = 14, 6, 84, 48
	n := int32(choices)
	w := (width - 2*margin - gap*(n-1)) / n
	controls := replyControls{buttons: make([]replyLayout, choices)}
	stack := w < 116
	lastBottom := top + buttonHeight
	for i := range controls.buttons {
		if stack {
			y := top + int32(i)*(buttonHeight+gap)
			controls.buttons[i] = replyLayout{margin, y, width - 2*margin, buttonHeight}
			lastBottom = y + buttonHeight
		} else {
			controls.buttons[i] = replyLayout{margin + int32(i)*(w+gap), top, w, buttonHeight}
		}
	}
	controls.footer = lastBottom + 6
	controls.height = controls.footer + 23
	return controls
}

// Authored at the smallest common tray size, then each cell is doubled
// for CreateIcon. The light edge keeps his teal hat visible on dark bars.
var trayGlyph = [...]string{
	"................",
	".....LLLL.......",
	"....LHHHhL......",
	"...LHHHHhhL.....",
	"..LHHHHHHhhL....",
	".LHHHHHHHHhhLL..",
	".LKKKKKKKKKKKLL.",
	"..LLKssssKLLL...",
	"...KsWssWsK.....",
	"...KsKssKsK.....",
	"...KssssSsK.....",
	"...KKssSSKK.....",
	"....KssSSK......",
	".....KKKK.......",
	"................",
	"................",
}

var trayPalette = map[byte]uint32{
	'L': 0x008ec6ad, // rim mint
	'H': 0x00485c24, // dark teal
	'h': 0x006e8848,
	'K': 0x00312b1c,
	's': 0x00a3dac1, // face mint
	'S': 0x007db18f,
	'W': 0x00dcfaff,
}

func trayPixel(x, y int) (uint32, bool) {
	if x < 0 || y < 0 || x >= 32 || y >= 32 {
		return 0, false
	}
	color, opaque := trayPalette[trayGlyph[y/2][x/2]]
	return color, opaque
}
