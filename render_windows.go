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
	"..#sW#WsS#...",
	"..#sW#WsS##..",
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
	switch h {
	case a.bean:
		a.paintBean(draw)
	default:
		a.paintCreature(draw, bounds, h == a.secondary)
	}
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
	rounded(dc, rect{2, 13, 19, 21}, rgb(50, 34, 32), 7)
	rounded(dc, rect{4, 9, 21, 19}, rgb(147, 70, 44), 8)
	rounded(dc, rect{7, 10, 14, 13}, rgb(224, 149, 95), 5)
}
func (a *application) paintCreature(dc uintptr, b rect, impostor bool) {
	h := b.h()
	x := int32(11)
	y := h - 55
	if a.hiding && !impostor {
		x = 36
	}
	if a.showBubble && !impostor {
		var offset int32 = 18
		if a.scene != nil {
			offset = max(12, min(110, a.scene.target.X-(a.scene.work.R-b.w())+15))
			if a.scene.target.X < a.scene.work.R-b.w()+15 {
				offset = 14
			}
		}
		x = offset
		rounded(dc, rect{9, 9, b.R - 2, 96}, rgb(25, 21, 31), 15)
		rounded(dc, rect{5, 4, b.R - 7, 91}, rgb(30, 27, 36), 15)
		rounded(dc, rect{7, 6, b.R - 9, 89}, rgb(255, 244, 215), 13)
		fill(dc, rect{x + 15, 86, x + 22, 95}, rgb(30, 27, 36))
		fill(dc, rect{x + 16, 86, x + 20, 91}, rgb(255, 244, 215))
		pBk.Call(dc, 1)
		pColor.Call(dc, uintptr(rgb(113, 64, 43)))
		drawText(dc, "THE OCCUPANT", rect{18, 13, b.R - 18, 30}, -12, 700, 0x24)
		pColor.Call(dc, uintptr(rgb(38, 32, 34)))
		drawText(dc, a.currentText, rect{18, 30, b.R - 18, 81}, -17, 500, 0x10|0x800)
	}
	shadow := rgb(36, 31, 37)
	if a.hiding && !impostor {
		x = 42
	}
	rounded(dc, rect{x + 5, y + 46, x + 38, y + 51}, shadow, 5)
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
			px, py := x+int32(ix*3), y+int32(yy*3)
			if yy >= 12 && a.frame < 4 {
				extra := int32(a.frame%3)*2 - 2
				if ix < 6 {
					px -= extra
				} else {
					px += extra
				}
			}
			fill(dc, rect{px, py, px + 3, py + 3}, c)
		}
	}
	if a.scene == nil {
		return
	}
	if a.style == "file" && a.scene.arrived && !impostor {
		fill(dc, rect{x + 32, y + 26, x + 53, y + 44}, rgb(47, 30, 39))
		fill(dc, rect{x + 34, y + 28, x + 51, y + 42}, rgb(246, 219, 168))
		fill(dc, rect{x + 37, y + 32, x + 46, y + 34}, rgb(119, 74, 58))
		fill(dc, rect{x + 37, y + 36, x + 44, y + 38}, rgb(119, 74, 58))
	}
	if a.style == "measure" && a.scene.arrived && !impostor {
		fill(dc, rect{x + 31, y + 27, x + 64, y + 32}, rgb(213, 150, 55))
		for i := x + 33; i < x+63; i += 4 {
			fill(dc, rect{i, y + 27, i + 1, y + 30}, rgb(48, 34, 43))
		}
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
