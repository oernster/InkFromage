package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// gap is between two buttons or two tiles of a page.
const gap = 16

// Compare is where the cheeses side by side sit: a column for each with its photograph over
// its name in Heads. Side is what is left of them, over the names of the rows; Rows is the
// table.
type Compare struct {
	Heads      []image.Rectangle
	Photo      int // how tall the photograph of a head is
	NameY      int
	Side, Rows image.Rectangle
	Pick       Pick
}

// Pick is where another cheese is asked for: the question, the letters names start with and a
// page of names.
type Pick struct {
	Asks           atlas.Column
	Letters, Names []image.Rectangle
}

func (g *Geometry) compare() {
	const (
		most               = 3
		wideLabel, label   = 330, 290
		widePhoto, photo   = 290, 330
		nameDown, rowsDown = 52, 76
	)
	x, w := g.Across()
	left, tall := label, photo
	if g.Wide() {
		left, tall = wideLabel, widePhoto
	}
	c := &g.Compare
	c.Photo, c.NameY = tall, atlas.PageTop+tall+nameDown
	c.Heads = atlas.Grid(rect(x+left, atlas.PageTop, w-left, tall+rowsDown), most, 1, 0)
	c.Side = rect(x, atlas.PageTop, left, tall+rowsDown)
	c.Rows = image.Rect(x, c.Side.Max.Y, x+w, g.End())
	g.pick()
}

func (g *Geometry) pick() {
	const (
		titleDown, lettersDown   = 48, 76
		alphabet, rows, button   = 13, 2, 96
		namesDown                = 24 // from the letters to the names
		wideAcross, wideDown     = 4, 7
		narrowAcross, narrowDown = 3, 12
	)
	x, w := g.Across()
	p := &g.Compare.Pick
	p.Asks = atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + titleDown}
	letters := rect(x, atlas.PageTop+lettersDown, w, rows*button+gap)
	p.Letters = atlas.Grid(letters, alphabet, rows, gap)
	across, down := narrowAcross, narrowDown
	if g.Wide() {
		across, down = wideAcross, wideDown
	}
	p.Names = atlas.Grid(image.Rect(x, letters.Max.Y+namesDown, x+w, g.End()), across, down, gap)
}
