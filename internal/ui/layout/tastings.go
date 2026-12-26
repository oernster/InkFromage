package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"
)

// Tastings is where the parts of the pages of the tastings sit: the list with the cheeses to try,
// the way to a cheese of the reader's own and the pad of one tasting with its strip.
type Tastings struct {
	Bar, TryBar image.Rectangle
	Rows        []TastingRow
	Try         []TryPlace
	// None and NoneToTry are where the words stand in place of either.
	None, NoneToTry atlas.Column
	Other           Other
	Pad             writing.Geometry
	Strip           TastingStrip
}

// TastingRow is a line of the list. Rounds is the middle of a rating's first round.
type TastingRow struct {
	Box, Photo, Yours, Hand image.Rectangle
	Name                    atlas.Column
	DateY                   int
	Rounds                  image.Point
}

// TryPlace is that of a cheese to try; its words are Middled under its photograph or start
// beside it.
type TryPlace struct {
	Box, Photo image.Rectangle
	Name       atlas.Column
	FromY      int
	Middled    bool
}

// Other is the way to a tasting of a cheese that is not in the atlas, over the keys.
type Other struct {
	Asked atlas.Column
	Open  image.Rectangle
	Note  atlas.Column
}

// TastingStrip is what stands over the paper of a tasting. Rates are the ratings, none first; Asks
// is the question before it is deleted with its answers, in place of the rest.
type TastingStrip struct {
	Photo, Yours   image.Rectangle
	Name, Date     atlas.Column // the date about its X
	Earlier, Later image.Rectangle
	Rating         image.Point
	Rates          []image.Rectangle
	Delete         image.Rectangle
	Asks           atlas.Column
	Yes, No        image.Rectangle
}

func (g *Geometry) tastings() {
	t := &g.Tastings
	g.tastingList(t)
	g.toTry(t)
	const under, buttonUnder, buttonTall, noteUnder = 80, 120, 110, 310
	typed := g.Lists.Typed
	t.Other = Other{
		Asked: atlas.Column{X: typed.Min.X, Room: typed.Dx(), TitleY: typed.Max.Y + under},
		Open:  rect(typed.Min.X, typed.Max.Y+buttonUnder, typed.Dx(), buttonTall),
		Note:  atlas.Column{X: typed.Min.X, Room: typed.Dx(), TitleY: typed.Max.Y + noteUnder},
	}
	g.strip(t)
}

// tastingList places the tastings under their heading.
func (g *Geometry) tastingList(t *Tastings) {
	const (
		rows               = 6
		wide, wideRoom     = atlas.Margin, 1380
		tallEnd            = 1330
		photoWide, inside  = 220, 8
		yoursIn, yoursWide = 40, 140
		yoursDown          = 14
		nameIn, nameRoom   = 244, 380
		roundsIn, handIn   = 640, 920
	)
	x, w, end := wide, wideRoom, g.End()
	if !g.Wide() {
		x, w, end = atlas.Side, atlas.SideRoom, tallEnd
	}
	t.Bar = rect(x, atlas.PageTop, w, atlas.HeadBar)
	y := t.Bar.Max.Y
	step := (end - y) / rows
	part := func(of float64) int { return int(of * float64(step)) }
	for range rows {
		t.Rows = append(t.Rows, TastingRow{
			Box: rect(x, y, w, step), Photo: rect(x, y+inside, photoWide, step-inside-inside),
			Yours: rect(x+yoursIn, y+yoursDown, yoursWide, step-yoursDown-yoursDown),
			Hand:  image.Rect(x+handIn, y+part(.26), x+w, y+part(.96)),
			Name:  atlas.Column{X: x + nameIn, Room: nameRoom, TitleY: y + part(.42)}, DateY: y + part(.76),
			Rounds: image.Pt(x+roundsIn, y+step/2),
		})
		y += step
	}
	const down = 90
	t.None = atlas.Column{X: x, Room: w, TitleY: t.Bar.Max.Y + down}
}

// toTry places the cheeses to try: beside the list, else under it.
func (g *Geometry) toTry(t *Tastings) {
	const cells, down, inside = 4, 70, 10
	if g.Wide() {
		const x, w, photoWide, nameIn, fromDown = 1460, 660, 290, 316, 48
		t.TryBar = rect(x, atlas.PageTop, w, atlas.HeadBar)
		top := t.TryBar.Max.Y
		each := (g.End() - top) / cells
		for i := range cells {
			y := top + i*each
			t.Try = append(t.Try, TryPlace{
				Box: rect(x, y, w, each), Photo: rect(x, y+inside, photoWide, each-inside-inside),
				Name: atlas.Column{X: x + nameIn, Room: w - nameIn, TitleY: y + each/2}, FromY: y + each/2 + fromDown,
			})
		}
	} else {
		const apart, words, nameUp, fromUp = 24, 124, 64, 20
		list := t.Rows[len(t.Rows)-1].Box
		t.TryBar = rect(list.Min.X, list.Max.Y+apart, list.Dx(), atlas.HeadBar)
		row := image.Rect(list.Min.X, t.TryBar.Max.Y, list.Max.X, g.End())
		for _, b := range atlas.Grid(row, cells, 1, 0) {
			t.Try = append(t.Try, TryPlace{
				Box: b, Photo: rect(b.Min.X+inside, b.Min.Y+inside, b.Dx()-inside-inside, b.Dy()-words),
				Name:  atlas.Column{X: b.Min.X + b.Dx()/2, Room: b.Dx() - inside - inside, TitleY: b.Max.Y - nameUp},
				FromY: b.Max.Y - fromUp, Middled: true,
			})
		}
	}
	t.NoneToTry = atlas.Column{X: t.TryBar.Min.X, Room: t.TryBar.Dx(), TitleY: t.TryBar.Max.Y + down}
}

// strip places a tasting's own parts between the tools of the shared pad and its paper. A page is
// as tall as the upright screen shows under them, so that no half of it has to be turned to there.
func (g *Geometry) strip(t *Tastings) {
	const (
		page, first       = 1500, 100
		left, top, side   = 54, 172, 84
		photoW, photoH    = 330, 230
		yoursW            = 230
		x, y              = 414, 292 // of what stands beside the photograph
		nameUp, dateDown  = 68, 55
		dateRoom          = 460 // between the arrows
		each, none, wider = 98, 14, 190
		labelUp           = 20
		labelIn, labelY   = 260, 56 // of the rating in a row of its own
		rateX, rateDown   = 1180, 140
		askUp, yes, no    = 78, 400, 190
		yesDown           = 26
	)
	s := &t.Strip
	s.Photo = rect(left, top, photoW, photoH)
	s.Yours = rect(left+(photoW-yoursW)/2, top, yoursW, photoH)
	room := g.Width - left - x
	s.Name = atlas.Column{X: x, Room: room, TitleY: y - nameUp}
	s.Earlier, s.Later = rect(x, y, side, side), rect(x+side+dateRoom, y, side, side)
	s.Date = atlas.Column{X: x + side + dateRoom/2, Room: dateRoom, TitleY: y + dateDown}
	s.Delete = rect(g.Width-left-wider, y, wider, side)
	s.Asks = atlas.Column{X: x, Room: room, TitleY: y - askUp}

	rate, tall, answers := image.Pt(rateX, y), 270, y+yesDown
	s.Rating = image.Pt(rateX, y-labelUp)
	if g.Wide() {
		s.Delete.Max.X = g.Width - atlas.Margin
		s.Delete.Min.X = s.Delete.Max.X - wider
	} else {
		rate, tall, answers = image.Pt(left+labelIn, y+rateDown), 390, y+rateDown
		s.Rating = image.Pt(left, rate.Y+labelY)
	}
	s.Rates = []image.Rectangle{rect(rate.X+5*each+none, rate.Y, wider, side)}
	for i := range 5 {
		s.Rates = append(s.Rates, rect(rate.X+i*each, rate.Y, side, side))
	}
	s.Yes, s.No = rect(x, answers, yes, side), rect(x+yes+atlas.Between, answers, no, side)
	t.Pad = writing.For(g.Geometry.Geometry, g.MenuControl).Under(tall, page, first)
}
