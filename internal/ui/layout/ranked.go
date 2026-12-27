package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Ranked is where the parts of a ranking sit. In each row the photograph is Photo wide, the
// name starts NameIn from its left and the bar BarIn from there; Value is what is kept free
// after the longest bar.
type Ranked struct {
	Choices, Parts       []image.Rectangle // Parts are the choices of a table of foods
	Heading, Left        atlas.Column
	Other                image.Rectangle // beside the heading
	Rows                 []image.Rectangle
	Photo, NameIn, BarIn int
	Value                int
}

func (g *Geometry) ranked() {
	const (
		choices, parts      = 4, 6
		choiceTall          = 84
		otherW, otherH      = 400, 60
		otherY              = 246
		headingY, rowsTop   = 288, 318
		rowsUp, leftUp      = 60, 8 // from what stands over the buttons
		wideRows, rows      = 11, 17
		wideBar, bar, value = 700, 560, 330
		photo, nameIn       = 116, 136
	)
	x, w := g.Across()
	r := Ranked{
		Choices: atlas.Grid(rect(x, atlas.PageTop, w, choiceTall), choices, 1, gap),
		Parts:   atlas.Grid(rect(x, atlas.PageTop, w, choiceTall), parts, 1, gap),
		Other:   rect(x+w-otherW, otherY, otherW, otherH),
		Heading: atlas.Column{X: x, Room: w - otherW - gap, TitleY: headingY}, Left: atlas.Column{X: x, Room: w, TitleY: g.End() - leftUp},
		Photo: photo, NameIn: nameIn, BarIn: bar, Value: value,
	}
	n := rows
	if g.Wide() {
		n, r.BarIn = wideRows, wideBar
	}
	tall := g.End() - rowsUp - rowsTop
	for i := range n { // the rows share what does not come out even
		r.Rows = append(r.Rows, image.Rect(x, rowsTop+tall*i/n, x+w, rowsTop+tall*(i+1)/n))
	}
	g.Ranked = r
}
