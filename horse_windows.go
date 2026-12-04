package main

import "math"

// A not-very-convincing printer: mane, tail, hooves and an IAN name badge.
var horsePixels = [...]string{
	"....................##.#....",
	"...................#mn#n#...",
	"..................#mmnnnn#..",
	".................#mmnnwnn##.",
	"...............###mnnnnnnnn#",
	"...###.......##mmnnnn#######",
	"..#mmm########nnnnnn#.......",
	".#mm##nnnnnnnnnnnnnn#.......",
	"#mm#.##nwwwwwnnnnnn#........",
	"###..#nnwwwwwnnnnn##........",
	".....#nnwwwwwnnnn#..........",
	".....#nnnnnnnnnnn#..........",
	"......############..........",
	"......#n#.#n#.#n#.#n#.......",
	"......#n#.#n#.#n#.#n#.......",
	"......#m#.#m#.#m#.#m#.......",
	"......###.###.###.###.......",
}

func paintHorse(dc uintptr, gait int) {
	colors := map[byte]uint32{'#': rgb(32, 25, 30), 'm': rgb(86, 54, 46), 'n': rgb(178, 112, 76), 'w': rgb(255, 239, 191)}
	rounded(dc, rect{28, 107, 129, 113}, rgb(36, 31, 37), 6)
	for y, row := range horsePixels {
		for x := 0; x < len(row); x++ {
			col, ok := colors[row[x]]
			if !ok {
				continue
			}
			px, py := int32(7+x*5), int32(15+y*5)
			if y >= 13 {
				step := int32(gait-1) * int32(y-12)
				if x%8 >= 4 {
					step = -step
				}
				px += step
			}
			fill(dc, rect{px, py, px + 5, py + 5}, col)
		}
	}
	pBk.Call(dc, 1)
	pColor.Call(dc, uintptr(rgb(49, 37, 39)))
	drawText(dc, "IAN", rect{46, 58, 72, 72}, -9, 800, 0x25)
}

func (a *application) animateHorse(s *scene, elapsed float64) {
	progress, visible, reveal := horseBeat(elapsed)
	if reveal {
		a.currentText = "That was Ian. Ian is a printer."
	}
	if !visible {
		if yes(pVisible, a.secondary) {
			pShow.Call(a.secondary, swHide)
		}
		return
	}
	d := s.scale.px
	w, h := d(157), d(117)
	if s.work.w() < w || s.work.h() < h+d(5) {
		return
	}
	from := max(s.work.L, s.target.X-d(255))
	to := min(s.work.R-w, s.target.X+d(235))
	if to <= from {
		return
	}
	x := lerp(from, to, progress)
	y := max(s.work.T+d(4), min(s.target.Y-d(38), s.work.B-h-d(5)))
	y -= int32(math.Abs(math.Sin(elapsed*18)) * float64(d(4)))
	a.horseGait = int(elapsed*11) % 3
	pPosition.Call(a.secondary, ^uintptr(0), coord(x), coord(y), coord(w), coord(h), noActivate)
	if !yes(pVisible, a.secondary) {
		pShow.Call(a.secondary, swNoActivate)
	}
	pInvalidate.Call(a.secondary, 0, 0)
}
