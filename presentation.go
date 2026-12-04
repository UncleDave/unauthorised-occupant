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

// Face-first tray portrait, authored at native 16px with no tiny highlights
// or body detail. Square eyes, wide brim and pale chin read at a glance.
var trayGlyph = [...]string{
	"................",
	".....KKKKKK.....",
	"....KHHHHhhK....",
	"...KHHHHHHhhK...",
	"...KHHHHHHHhK...",
	".KKKKKKKKKKKKKK.",
	".KhhhhhhhhhhhhK.",
	".KKKKKKKKKKKKKK.",
	"..KsssWsssWssK..",
	"..KssWWssWWsSK..",
	"..KssKKssKKsSK..",
	"..KssssssssSSK..",
	"...KssKKKsSSK...",
	"...KssssSSSK....",
	"....KKKKKKK.....",
	"................",
}

var trayPalette = map[byte]uint32{
	'H': 0x003e6852,
	'h': 0x0075a482,
	'K': 0x001d2b24,
	's': 0x00b8e4b7,
	'S': 0x008fba8f,
	'W': 0x00fff7dc,
}

func trayBitmap(size int) []uint32 {
	pix := make([]uint32, size*size)
	for y := range size {
		for x := range size {
			if rgb, ok := trayPalette[trayGlyph[y*16/size][x*16/size]]; ok {
				pix[y*size+x] = 0xff000000 | rgb
			}
		}
	}
	return pix
}
