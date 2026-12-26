package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/ui/theme"
)

// largeStep is a step's drawing on its page: a few pictures side by side. In turn says that
// one leads to the next, which an arrow tells.
type largeStep struct {
	inTurn bool
	parts  []part
}

// part is one picture, drawn in a box of 270 by 330 about its middle, with what it shows in
// words that the step's sources support.
type part struct {
	words string
	draw  func(a art)
}

// largeDrawing draws a step's in at, scale times as large as it is described.
func (s *sheet) largeDrawing(id string, at image.Rectangle, scale float64) {
	s.drawing(float64(at.Min.X), float64(at.Min.Y), scale, func(a art) {
		room := float64(at.Dx()) / scale
		if id == eyesStep {
			const tall, wordsDown = 390, 48
			a.eyes(room, tall, wordsDown)
			return
		}
		a.sideBySide(largeSteps[id], room)
	})
}

func (a art) sideBySide(of largeStep, room float64) {
	const (
		middle, half, free, wide = 165, 135, 10, 6
		wordsDown, step, aside   = 380, 42, 20
		two                      = 2
	)
	each := room / float64(len(of.parts))
	for i, p := range of.parts {
		x := each * (float64(i) + 1.0/two)
		a.from(x, middle, p.draw)
		if of.inTurn && i > 0 {
			const head = 6 // reaches past the end of the line
			a.arrow(point{x - each + half + free, middle}, point{x - half - free - head, middle}, wide)
		}
		for n, line := range a.Broken(p.words, int(each)-aside, atlas.AxisPx, canvas.Sans) {
			a.Label(line, image.Pt(int(x), wordsDown+n*step), int(each)-aside, atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
	}
}

// eyesStep has a drawing of its own shape, which the subject's tile shows as well.
const eyesStep = "eyes"

// eyes draws a cheese in three states, from specks to eyes, in w by h; wordsDown is how far
// under the states their names go, 0 for none.
func (a art) eyes(w, h, wordsDown float64) {
	const (
		apart, rind, least    = 30, .06, 4
		namesTall, aside, two = 60, 24, 2
		head, clear, most     = 6, 4, 5
	)
	each := (w - two*apart) / 3
	size := min(each, h)
	if wordsDown > 0 {
		size = min(each, h-namesTall)
	}
	top := 0.0
	if wordsDown == 0 {
		top = (h - size) / two
	}
	for i, state := range []struct {
		grown float64
		name  string
	}{{.025, "Specks in the curd"}, {.07, "Gas gathers there"}, {.13, "Eyes"}} {
		x := (each+apart)*float64(i) + (each-size)/two
		a.box(x, top, size, size, theme.Ripe, outline)
		a.box(x+size*rind, top+size*rind, size*(1-two*rind), size*(1-two*rind), theme.Paste, outline)
		for _, e := range []struct{ across, down, large float64 }{{.26, .3, 1}, {.7, .24, .7}, {.52, .6, 1.15}, {.22, .74, .75}, {.8, .72, .9}} {
			ex, ey, r := x+size*e.across, top+size*e.down, max(least, size*state.grown*e.large)
			if i == 0 {
				a.Disc(ex, ey, r, theme.Black)
				continue
			}
			a.round(ex, ey, r, theme.White, outline)
		}
		if wordsDown > 0 {
			a.Label(state.name, image.Pt(int((each+apart)*float64(i)+each/two), int(size+wordsDown)), int(each+aside), atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
		if i > 0 {
			a.arrow(point{x - (each - size) - apart + clear, top + size/two}, point{x - clear - head, top + size/two}, most)
		}
	}
}

// micelle draws a ball of casein with the strands that reach out of it; charged marks them
// with the sign that keeps two of them apart.
func (a art) micelle(x, y, r float64, strands, charged bool) {
	const n, reach, wide, sign = 10, .42, 5, 7
	for i := range n {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / n)
		if strands {
			a.lines(wide, theme.Black, []point{{x + r*cos, y + r*sin}, {x + r*(1+reach)*cos, y + r*(1+reach)*sin}})
		}
	}
	a.round(x, y, r, theme.Casein, outline)
	if charged {
		a.lines(sign, theme.White, []point{{x - r/2, y}, {x + r/2, y}})
	}
}

// net draws threads of casein that cross, each a little out of straight.
func (a art) net(half, apart, wide float64) {
	const bend = 7
	for at := -half; at <= half; at += apart {
		var across, down []point
		for i, along := 0, -half; along <= half; i, along = i+1, along+apart {
			aside := bend * float64(1-i%2*2)
			across, down = append(across, point{along, at + aside}), append(down, point{at + aside, along})
		}
		a.lines(wide, theme.Casein, across, down)
	}
}

// jar draws a closed one with vapour over what is in it.
func (a art) jar(vapour ...point) {
	const drops = 11
	a.box(-110, -130, 220, 290, theme.White, outline)
	a.box(-122, -156, 244, 28, theme.Tool, outline)
	for _, v := range vapour {
		a.drop(v[0], v[1], drops, theme.Water)
	}
}

// mould draws the ring curds are pressed in, with the holes whey leaves by.
func (a art) mould(top float64) {
	const wall, side, foot, hole = 14, 118, 130, 6
	a.lines(wall, theme.Black, []point{{-side, top}, {-side, foot}, {side, foot}, {side, top}})
	for y := top + 40; y < foot; y += 40 {
		a.Disc(-side, y, hole, theme.White)
		a.Disc(side, y, hole, theme.White)
	}
}

// fat draws globules.
func (a art) fat(of ...[3]float64) {
	for _, g := range of {
		a.round(g[0], g[1], g[2], theme.Fat, outline)
	}
}
