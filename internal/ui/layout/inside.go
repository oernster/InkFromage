package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Inside is where what is in a cheese sits. The names of the rows are in Names; the columns
// share Columns, from their heads down to the last row. Of a column its layers start at Layers
// and are Tall in all, the first row's baseline is Rows and Step is from one to the next.
type Inside struct {
	Title, White, Names      atlas.Column
	Columns                  image.Rectangle
	LandY, FoodY             int
	Layers, Tall, Rows, Step int
	NoteDown                 int // from where the next row would be to the note
}

func (g *Geometry) inside() {
	const (
		titleY, top        = 206, 236
		landDown, foodDown = 40, 84
		whiteDown, nameEnd = 44, 40
		wideNames, names   = 420, 330
		wideHead, head     = 136, 172
		wideTall, tall     = 310, 640
		wideStep, step     = 51, 68
		wideFirst, first   = 44, 56
		wideNote, note     = 8, 20
	)
	x, w := g.Across()
	named, headed, layers, row, down := names, head, tall, step, first
	i := Inside{Title: atlas.Column{X: x, Room: w, TitleY: titleY}, LandY: top + landDown, FoodY: top + foodDown, NoteDown: note}
	if g.Wide() {
		named, headed, layers, row, down, i.NoteDown = wideNames, wideHead, wideTall, wideStep, wideFirst, wideNote
	}
	i.Layers, i.Tall, i.Step = top+headed, layers, row
	i.Rows = i.Layers + layers + down
	i.Names = atlas.Column{X: x, Room: named - nameEnd}
	i.White = atlas.Column{X: x, Room: named - nameEnd, TitleY: i.Layers + whiteDown}
	i.Columns = image.Rect(x+named, top, x+w, g.End())
	g.Inside = i
}
