package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// span is the side of the square each shape is drawn in, about its middle.
const span = 250

// shape draws what a sort of microbe looks like in r.
func (s *sheet) shape(of application.MicrobeShape, r image.Rectangle) {
	c := s.Centred(r, span)
	switch of {
	case application.Bacteria:
		bacteria(c)
	case application.Yeast:
		yeast(c)
	case application.Mould:
		mould(c)
	}
}

// round is a cell with an edge.
func round(c canvas.Canvas, x, y, r, edge float64, col color.Color) {
	c.Disc(x, y, r, col)
	c.Ring(x, y, r+edge/2, edge, theme.Black)
}

// bacteria draws a chain of round ones over three rods.
func bacteria(c canvas.Canvas) {
	const cells, apart, radius, wave = 6, 36, 19, 12
	for i := range cells {
		round(c, -90+float64(i)*apart, -78+wave*math.Sin(float64(i)), radius, 4, theme.Rounds)
	}
	const half, thick, inner = 34, 34, 25
	for _, rod := range []struct{ x, y, turn float64 }{{-70, 2, .3}, {25, 40, -.4}, {-50, 88, .1}} {
		dx, dy := half*math.Cos(rod.turn), half*math.Sin(rod.turn)
		c.Line(rod.x-dx, rod.y-dy, rod.x+dx, rod.y+dy, thick, theme.Black)
		c.Line(rod.x-dx, rod.y-dy, rod.x+dx, rod.y+dy, inner, theme.Rods)
	}
}

// yeast draws a cell with two buds.
func yeast(c canvas.Canvas) {
	for _, cell := range [][3]float64{{-20, 20, 56}, {-20, -68, 31}, {56, 78, 33}} {
		round(c, cell[0], cell[1], cell[2], 5, theme.Budding)
	}
}

// mould draws the brush some moulds bear their spores on.
func mould(c canvas.Canvas) {
	const foot, fork, arms, spores = 112, -4, 2, 3
	c.Line(0, foot, 0, fork, 9, theme.Black)
	for i := -arms; i <= arms; i++ {
		side := float64(i)
		x, y := 26*side, -54+6*math.Abs(side)
		c.Line(0, fork, x, y, 6, theme.Black)
		for k := range spores {
			round(c, x+5*side*float64(k), y-20*float64(k), 9, 3, theme.Spores)
		}
	}
}

// microbesTile draws the shapes of the sorts on the subject's tile.
func (p *Painter) microbesTile(s *sheet, r image.Rectangle, _ application.MicrobesTile) {
	const sorts = 3
	for i, of := range [sorts]application.MicrobeShape{application.Bacteria, application.Yeast, application.Mould} {
		part := r
		part.Min.X, part.Max.X = r.Min.X+i*r.Dx()/sorts, r.Min.X+(i+1)*r.Dx()/sorts
		s.shape(of, part)
	}
}
