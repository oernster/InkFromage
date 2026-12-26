package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// History is where the parts of the pages of the history sit: the buttons of the parts of the
// world, the moments of a page of the list and one moment's page.
type History struct {
	Parts image.Rectangle
	Rows  []image.Rectangle
	Down  int // how many of those stand in one column
	One   Moment
}

// Moment is one moment's page with a photograph: what stands beside or under it. Without one
// the words start at the top and have the whole width.
type Moment struct {
	Photo image.Rectangle
	Date  atlas.Column
	// Line is the baseline of what is said over the line of time where there is a photograph.
	Line int
}

func (g *Geometry) history() {
	const partsH = 80
	x, w := g.Across()
	h := History{Parts: rect(x, atlas.PageTop, w, partsH)}
	h.Down = 6
	top, step, columns, apart := 248, 168, 2, 60
	h.One = Moment{Photo: rect(x, atlas.PageTop, 820, 600), Date: atlas.Column{X: 900, Room: 1220, TitleY: 226}, Line: 838}
	if !g.Wide() {
		h.Down, top, step, columns, apart = 9, 256, 172, 1, 0
		h.One = Moment{Photo: rect(x, atlas.PageTop, w, 800), Date: atlas.Column{X: x, Room: w, TitleY: 76}, Line: 1416}
	}
	for _, c := range atlas.Grid(rect(x, top, w, step*h.Down), columns, 1, apart) {
		h.Rows = append(h.Rows, atlas.Grid(c, 1, h.Down, 0)...)
	}
	g.History = h
}

// Finger is how wide a place on the line of time is that a finger can tell from the next.
const Finger = 64

// Axis is a line of time from X over Room, on it the years From to To.
type Axis struct{ X, Room, Y, From, To int }

// At is how far across a year stands.
func (a Axis) At(year int) int {
	return a.X + a.Room*(year-a.From)/max(1, a.To-a.From)
}

// Reach is a place on the line that answers a tap: that of the mark in place Of; where
// others stand too near for a finger to tell them apart, a part of their crowd with the mark
// nearest to its middle.
type Reach struct {
	Box   image.Rectangle
	Of    int
	Crowd bool
}

// Reaches are the places of marks at some years, the first first. None lies over another.
func (a Axis) Reaches(years []int) (out []Reach) {
	const over, under = 56, 24 // what of the line's height answers
	for i := 0; i < len(years); {
		last := i
		for last+1 < len(years) && a.At(years[last+1])-a.At(years[last]) < Finger {
			last++
		}
		r := image.Rect(a.At(years[i])-Finger/2, a.Y-over, a.At(years[last])+Finger/2, a.Y+under)
		boxes := atlas.Grid(r, r.Dx()/Finger, 1, 0)
		for _, b := range boxes {
			out = append(out, Reach{Box: b, Of: a.nearest(years, b.Min.X+b.Dx()/2), Crowd: last > i})
		}
		i = last + 1
	}
	return out
}

func (a Axis) nearest(years []int, x int) (of int) {
	far := func(i int) int { return max(a.At(years[i])-x, x-a.At(years[i])) }
	for i := range years {
		if far(i) < far(of) {
			of = i
		}
	}
	return of
}
