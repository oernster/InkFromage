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
