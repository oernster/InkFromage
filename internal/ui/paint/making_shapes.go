package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/screens"

	"inkfromage/internal/ui/theme"
)

type point = [2]float64

// art is a drawing about a place of its own: what is drawn at 0, 0 of it lands there, as many
// times as large as its scale.
type art struct {
	*sheet
	x, y, scale float64
}

// outline is how thick the edge of a shape is.
const outline = 4

// artAt is a drawing about a place on the page. What it cuts has to go back to the page's
// own sheet, which drawing does.
func (s *sheet) drawing(x, y, scale float64, draw func(a art)) {
	on := *s.Sheet
	on.Canvas = s.Within(scale, image.Pt(int(x), int(y)))
	draw(art{&sheet{Sheet: &on, g: s.g}, x, y, scale})
	s.Cut = on.Cut
}

// from is a drawing within a about x, y of it.
func (a art) from(x, y float64, draw func(a art)) {
	a.drawing(a.x+x*a.scale, a.y+y*a.scale, a.scale, draw)
}

// box draws a filled rectangle with an edge along its sides.
func (a art) box(x, y, w, h float64, fill color.Color, edge float64) {
	corners := func(by float64) []point {
		return []point{{x - by, y - by}, {x + w + by, y - by}, {x + w + by, y + h + by}, {x - by, y + h + by}}
	}
	if edge > 0 {
		a.Polygon(corners(edge/2), theme.Black)
	}
	a.Polygon(corners(-edge/2), fill)
}

// round draws a filled circle with an edge.
func (a art) round(x, y, r float64, fill color.Color, edge float64) {
	a.Disc(x, y, r+edge/2, theme.Black)
	a.Disc(x, y, r-edge/2, fill)
}

func (a art) lines(wide float64, col color.Color, of ...[]point) {
	screens.Strokes(a.Canvas, col, wide, of...)
}

// shape draws a filled shape with an edge round it.
func (a art) shape(of []point, fill color.Color, edge float64) {
	a.Polygon(of, fill)
	a.lines(edge, theme.Black, append(of[:len(of):len(of)], of[0]))
}

// vat draws an open vessel with what is in it, from level of its height down.
func (a art) vat(x, y, w, h float64, of color.Color, level float64) {
	const wall, top, inside = 6, 4, 3
	a.box(x+inside, y+h*level, w-inside-inside, h*(1-level), of, 0)
	a.lines(wall, theme.Black, []point{{x, y}, {x, y + h}, {x + w, y + h}, {x + w, y}})
	a.lines(top, theme.Black, []point{{x, y + h*level}, {x + w, y + h*level}})
}

func (a art) drop(x, y, r float64, col color.Color) {
	a.shape(screens.Curve(point{x, y - r*1.7}, [6]float64{x + r*1.5, y - r*.2, x + r, y + r, x, y + r}, [6]float64{x - r, y + r, x - r*1.5, y - r*.2, x, y - r*1.7}), col, outline)
}

func (a art) flame(x, y, r float64) {
	a.shape(screens.Curve(point{x, y - r*1.5}, [6]float64{x + r*1.3, y - r*.3, x + r, y + r, x, y + r}, [6]float64{x - r, y + r, x - r*1.1, y, x - r*.4, y - r*.5},
		[6]float64{x - r*.2, y - r*.1, x, y - r*.5, x, y - r*1.5}), theme.Flame, outline)
}

// flames draws three of them, apart from each other.
func (a art) flames(y, r, apart float64) {
	for i := -1.0; i <= 1; i++ {
		a.flame(i*apart, y, r)
	}
}

// wedge draws a cut cheese from the side, its rind round three sides.
func (a art) wedge(x, y, w, h float64, rind, paste color.Color, thick float64) {
	a.box(x, y, w, h, rind, outline)
	a.box(x+thick, y+thick, w-thick, h-thick-thick, paste, outline)
}

// arrow draws a line with a head at its end.
func (a art) arrow(from, to point, wide float64) {
	const past, back, half = 6, 22, 0.5 // of the head, from the end of the line; half its angle
	a.lines(wide, theme.Black, []point{from, to})
	t := math.Atan2(to[1]-from[1], to[0]-from[0])
	a.Polygon([]point{
		{to[0] + past*math.Cos(t), to[1] + past*math.Sin(t)}, {to[0] - back*math.Cos(t-half), to[1] - back*math.Sin(t-half)},
		{to[0] - back*math.Cos(t+half), to[1] - back*math.Sin(t+half)},
	}, theme.Black)
}

// cubes draws squares of one size with an edge, by their upper left corners.
func (a art) cubes(size float64, col color.Color, of ...point) {
	const edge = 3
	for _, p := range of {
		a.box(p[0], p[1], size, size, col, edge)
	}
}

// salt draws grains by their middles.
func (a art) salt(size float64, of ...point) {
	for _, p := range of {
		a.cubes(size, theme.Salt, point{p[0] - size/2, p[1] - size/2})
	}
}

// star draws a crystal: four lines through a middle.
func (a art) star(x, y, r, wide float64) {
	const rays = 4
	for i := range rays {
		sin, cos := math.Sincos(float64(i) * math.Pi / rays)
		a.lines(wide, theme.Black, []point{{x - r*cos, y - r*sin}, {x + r*cos, y + r*sin}})
	}
}

// veins draws a patch of blue mould about a middle.
func (a art) veins(x, y, size, wide float64, turns int) {
	const turn, more, further = 2.4, 3, 0.6
	var line []point
	for i := range turns + more {
		sin, cos := math.Sincos(float64(i) * turn)
		r := size * (float64(i)/float64(turns) + further)
		line = append(line, point{x + r*cos, y + r*sin})
	}
	a.lines(wide, theme.Mould, line)
}

// zigzag is the points of a chain that goes to the right.
func zigzag(x, y, step, high float64, n int) []point {
	line := []point{{x, y}}
	for i := 1; i < n; i++ {
		up := -high
		if i%2 == 1 {
			up = high
		}
		line = append(line, point{x + step*float64(i), y + up})
	}
	return line
}

// beads draws a chain of them.
func (a art) beads(r float64, col color.Color, at ...point) {
	const thread, edge = 4, 3
	a.lines(thread, theme.Black, at)
	for _, p := range at {
		a.round(p[0], p[1], r, col, edge)
	}
}

// fuzz draws the upright threads of a mould on a surface.
func (a art) fuzz(from, y, high, apart, wide float64, n int) {
	const lean = 4
	for i := range n {
		x := from + apart*float64(i)
		aside := -float64(lean)
		if i%2 == 1 {
			aside = lean
		}
		a.lines(wide, theme.Black, []point{{x, y}, {x + aside, y - high}})
	}
}

// ripple draws a wave of brine.
func (a art) ripple(x, y, long, high, wide float64) {
	const pieces, bends = 16, 2.2
	var line []point
	for i := range pieces {
		line = append(line, point{x + long*float64(i)/pieces, y + high*math.Sin(float64(i)/bends)})
	}
	a.lines(wide, theme.Brine, line)
}

// rod draws a bacterium lying at an angle.
func (a art) rod(x, y, long, thick, angle float64, col color.Color) {
	const edge = 4
	sin, cos := math.Sincos(angle)
	line := []point{{x - long*cos, y - long*sin}, {x + long*cos, y + long*sin}}
	a.lines(thick+edge+edge, theme.Black, line)
	a.lines(thick, col, line)
}
