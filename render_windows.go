package main

import "unsafe"

const transKey = 0x00ff00ff

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

var palette = map[byte]uint32{
	'#': 0x00241c1b,
	'H': 0x00424727,
	'h': 0x005a6944,
	's': 0x008ec5a6,
	'S': 0x006a987a,
	'W': 0x00d1f6fc,
	'B': 0x004b3734,
	'b': 0x00675347,
	'T': 0x005681cd,
}
var pixels = []string{
	"....#####....",
	"...#HHHHh#...",
	"..#HHHHHhh#..",
	".###########.",
	"...#ssss#....",
	"..#sWssWS#...",
	"..#s#ss#S##..",
	".##sssssSS#..",
	".#B#sssS##...",
	".#BB####B#...",
	"..#BbTTBb#...",
	"..#BBBBb#....",
	"...#####.....",
	"....#.#......",
}

func fill(dc uintptr, r rect, c uint32) {
	b, _, _ := pBrush.Call(uintptr(c))
	if b == 0 {
		return
	}
	pFill.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	pDel.Call(b)
}
func rounded(dc uintptr, r rect, c uint32, curve uintptr) {
	b, _, _ := pBrush.Call(uintptr(c))
	if b == 0 {
		return
	}
	prev, _, _ := pSelect.Call(dc, b)
	np, _, _ := pStock.Call(8)
	pp, _, _ := pSelect.Call(dc, np)
	pRound.Call(dc, coord(r.L), coord(r.T), coord(r.R), coord(r.B), curve, curve)
	pSelect.Call(dc, pp)
	pSelect.Call(dc, prev)
	pDel.Call(b)
}
func (a *application) paint(h uintptr) {
	var ps paintStruct
	dc, _, _ := pBegin.Call(h, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer pEnd.Call(h, uintptr(unsafe.Pointer(&ps)))
	var bounds rect
	pGetClient.Call(h, uintptr(unsafe.Pointer(&bounds)))
	if bounds.w() < 1 || bounds.h() < 1 {
		return
	}
	mem, _, _ := pDC.Call(dc)
	bmp, _, _ := pBitmap.Call(dc, coord(bounds.w()), coord(bounds.h()))
	draw := dc
	var old uintptr
	if mem != 0 && bmp != 0 {
		old, _, _ = pSelect.Call(mem, bmp)
		draw = mem
	}
	fill(draw, bounds, transKey)
	scale := a.beanScale
	if h != a.bean && a.scene != nil {
		scale = a.scene.scale
	}
	used, restore := logicalDC(draw, scale)
	logical := rect{0, 0, used.units(bounds.w()), used.units(bounds.h())}
	switch h {
	case a.bean:
		a.paintBean(draw)
	case a.secondary:
		if a.scene != nil && a.scene.event.Kind == "horse" {
			paintHorse(draw, a.horseGait)
		} else {
			a.paintCreature(draw, logical, true)
		}
	default:
		a.paintCreature(draw, logical, h == a.secondary)
	}
	restore()
	if draw == mem {
		pBlt.Call(dc, 0, 0, coord(bounds.w()), coord(bounds.h()), mem, 0, 0, 0x00cc0020)
		pSelect.Call(mem, old)
	}
	if bmp != 0 {
		pDel.Call(bmp)
	}
	if mem != 0 {
		pDelDC.Call(mem)
	}
}
func (a *application) paintBean(dc uintptr) {
	rounded(dc, rect{4, 10, 39, 27}, rgb(50, 34, 32), 15)
	rounded(dc, rect{5, 6, 40, 24}, rgb(238, 157, 90), 17)
	rounded(dc, rect{7, 8, 38, 22}, rgb(166, 77, 44), 14)
	rounded(dc, rect{11, 9, 24, 13}, rgb(255, 195, 129), 7)
}
func (a *application) paintCreature(dc uintptr, b rect, impostor bool) {
	h := b.h()
	x := int32(8)
	y := h - 81
	if a.scene != nil && !impostor {
		x = a.scene.actorX
	}
	if a.showBubble && !impostor {
		x = max(8, min(x, b.R-69))
		var off int32
		below := a.scene != nil && a.scene.bubbleBelow
		if below {
			y, off = 2, 82
		}
		rounded(dc, rect{9, off + 9, b.R - 2, off + 96}, rgb(25, 21, 31), 15)
		rounded(dc, rect{5, off + 4, b.R - 7, off + 91}, rgb(30, 27, 36), 15)
		rounded(dc, rect{7, off + 6, b.R - 9, off + 89}, rgb(255, 244, 215), 13)
		if below {
			fill(dc, rect{x + 15, off, x + 22, off + 10}, rgb(30, 27, 36))
			fill(dc, rect{x + 16, off + 3, x + 20, off + 10}, rgb(255, 244, 215))
		} else {
			fill(dc, rect{x + 15, 86, x + 22, 95}, rgb(30, 27, 36))
			fill(dc, rect{x + 16, 86, x + 20, 91}, rgb(255, 244, 215))
		}
		pBk.Call(dc, 1)
		pColor.Call(dc, uintptr(rgb(113, 64, 43)))
		drawText(dc, "THE OCCUPANT", rect{18, off + 13, b.R - 18, off + 30}, -12, 700, 0x24)
		pColor.Call(dc, uintptr(rgb(38, 32, 34)))
		drawText(dc, a.currentText, rect{18, off + 30, b.R - 18, off + 81}, -17, 500, 0x10|0x800)
	}
	if a.scene != nil && a.scene.tapeVisible && !impostor {
		end := x + tapeHandX - 8
		anchor := min(end, a.scene.tapeAnchor)
		fill(dc, rect{anchor, y + 31, end + 4, y + 37}, rgb(51, 34, 32))
		fill(dc, rect{anchor, y + 32, end + 4, y + 36}, rgb(248, 192, 87))
		// Cap tick count as the overlay can span a 4K monitor.
		step := max(10, (end-anchor)/42)
		for i := anchor + step; i < end; i += step {
			fill(dc, rect{i, y + 32, i + 1, y + 35}, rgb(111, 65, 41))
		}
		fill(dc, rect{anchor - 2, y + 29, anchor + 2, y + 40}, rgb(242, 211, 147))
	}
	shadow := rgb(36, 31, 37)
	if a.hiding && !impostor {
		x = 29
	}
	rounded(dc, rect{x + 7, y + 71, x + 61, y + 78}, shadow, 5)
	flip := false
	if a.scene != nil {
		flip = !a.scene.left && !a.scene.arrived || a.scene.arrived && !a.showBubble && !a.scene.left
	}
	if impostor {
		flip = !flip
	}
	for yy, row := range pixels {
		if a.hiding && !impostor && yy > 7 {
			continue
		}
		for xx, k := range row {
			c, ok := palette[byte(k)]
			if !ok {
				continue
			}
			if k == 'H' || k == 'h' {
				switch a.hat {
				case "rust", "Rust":
					c = rgb(146, 65, 41)
					if k == 'h' {
						c = rgb(195, 98, 63)
					}
				case "Mauve":
					c = rgb(128, 74, 136)
					if k == 'h' {
						c = rgb(167, 107, 169)
					}
				case "Municipal beige":
					c = rgb(163, 143, 112)
					if k == 'h' {
						c = rgb(197, 171, 127)
					}
				}
				if impostor {
					c = rgb(103, 67, 130)
				}
			}
			if (k == 'W' || k == '#') && yy == 6 && a.frame == 5 && xx >= 4 && xx <= 7 {
				c = palette['S']
			}
			ix := xx
			if flip {
				ix = 12 - ix
			}
			px, py := x+int32(ix*5), y+int32(yy*5)
			if yy >= 12 && a.frame < 4 {
				extra := int32(a.frame%3)*2 - 2
				if ix < 6 {
					px -= extra
				} else {
					px += extra
				}
			}
			fill(dc, rect{px, py, px + 5, py + 5}, c)
		}
	}
	if a.scene == nil {
		return
	}
	if a.style == "file" && a.scene.arrived && !impostor {
		fill(dc, rect{x + 53, y + 43, x + 86, y + 70}, rgb(47, 30, 39))
		fill(dc, rect{x + 55, y + 45, x + 84, y + 68}, rgb(246, 219, 168))
		fill(dc, rect{x + 59, y + 51, x + 79, y + 53}, rgb(119, 74, 58))
		fill(dc, rect{x + 59, y + 57, x + 76, y + 59}, rgb(119, 74, 58))
	}
	if a.style == "measure" && a.scene.arrived && !impostor && a.scene.tape != nil {
		rounded(dc, rect{x + 44, y + 27, x + 60, y + 43}, rgb(69, 52, 49), 5)
		rounded(dc, rect{x + 46, y + 29, x + 58, y + 41}, rgb(223, 149, 58), 4)
	}
}
func drawText(dc uintptr, s string, r rect, height int32, weight, flags uintptr) {
	font, _, _ := pFont.Call(coord(height), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	var old uintptr
	if font != 0 {
		old, _, _ = pSelect.Call(dc, font)
	}
	pDraw.Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
	if font != 0 {
		pSelect.Call(dc, old)
		pDel.Call(font)
	}
}
