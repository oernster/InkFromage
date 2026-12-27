package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Passport is where what the reader has tasted sits: the map over the totals and the milks, the
// stamps under Bar.
type Passport struct {
	Map           image.Rectangle
	Totals, Milks []image.Rectangle
	Note          Told
	Bar           image.Rectangle
	Stamps        []image.Rectangle
	None          Told
}

// Told is where a passage sits: its lines at most, its size and its step.
type Told struct {
	atlas.Column
	Lines, Px, Step int
}

func (g *Geometry) passport() {
	const (
		totals, milks, gap   = 3, 6, 16
		totalTall, milkTall  = 150, 96
		under, between, next = 26, 24, 42
		wideMap, wideTall    = 1380, 610
		barX, barWide        = 1460, 660
		tall, barY           = 620, 1174
		stampsUnder, noneIn  = 6, 60
	)
	x, w := g.Across()
	p := Passport{Map: rect(x, atlas.PageTop, w, tall), Bar: rect(x, barY, w, atlas.HeadBar)}
	across, down := 4, 3
	p.Note = Told{Lines: 3, Px: atlas.AxisPx, Step: 42}
	if g.Wide() {
		p.Map, p.Bar = rect(x, atlas.PageTop, wideMap, wideTall), rect(barX, atlas.PageTop, barWide, atlas.HeadBar)
		across, down = 2, 5
		p.Note = Told{Lines: 3, Px: atlas.AxisPx + 2, Step: 46}
	}
	at := image.Rect(p.Map.Min.X, p.Map.Max.Y+under, p.Map.Max.X, p.Map.Max.Y+under+totalTall)
	p.Totals = atlas.Grid(at, totals, 1, gap)
	at.Min.Y = at.Max.Y + between
	at.Max.Y = at.Min.Y + milkTall
	p.Milks = atlas.Grid(at, milks, 1, gap)
	p.Note.Column = atlas.Column{X: at.Min.X, Room: at.Dx(), TitleY: at.Max.Y + next}
	p.Stamps = atlas.Grid(image.Rect(p.Bar.Min.X, p.Bar.Max.Y+stampsUnder, p.Bar.Max.X, g.End()), across, down, 0)
	p.None = Told{atlas.Column{X: p.Bar.Min.X, Room: p.Bar.Dx(), TitleY: p.Bar.Max.Y + noneIn}, 5, atlas.SmallPx, 54}
	g.Passport = p
}
