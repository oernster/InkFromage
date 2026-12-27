package paint

import (
	"cmp"
	"image"
	"strings"
	"sync"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/scrawl"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/theme"
)

// The subject's own acts. The comment beside one that needs it says what its At is.
const (
	OpenTasting atlas.Act = TastingsActs + iota // the tasting's number
	OpenToTry                                   // the place of the cheese among those to try
	NewTasting                                  // choose the cheese of one
	OtherCheese                                 // one of a cheese that is not in the atlas
	TypeTasting                                 // the key
	TasteFound                                  // the cheese
	TasteOther
	// Those of the passport and of the copy.
	SeePassport
	SeeTastings
	OnPassport // its map
	ZoomPassport
	OpenStamp // the place of its country
	CopyTastings
)

// rounds is how many a rating is out of.
const rounds = 5

// tastingEdge is round the box that stands for a photograph of the reader's own cheese.
const tastingEdge = 3

// Tastings draws a page of the list beside the cheeses to try (FR-082, FR-085). Both turn together
// by the arrows over the one with more pages.
func (p *Painter) Tastings(h worded.Head, of application.TastingsPage, page int) atlas.Drawn {
	const noneMost, tryMost, noteDown = 6, 3, 84
	s, g := p.head(h), p.g.Tastings
	lines := atlas.PlaceIn(len(of.Lines), len(g.Rows), page, of.Chosen)
	tries := atlas.PlaceIn(len(of.ToTry), len(g.Try), max(page, 0), 0)
	bar, tryBar := g.Bar, g.TryBar
	if tries.Pages > lines.Pages {
		tryBar = s.Turned(tryBar, tries, atlas.Turn)
	} else {
		bar = s.Turned(bar, lines, atlas.Turn)
	}
	s.Barred(bar, cmp.Or(of.Warns, of.Tasted))
	s.Barred(tryBar, "To try")

	at := image.Pt(g.None.X, g.None.TitleY)
	if of.Note != "" { // which is said only while there are none
		s.Warn(of.Note, at, g.None.Room, 1)
		at.Y += noteDown
	}
	if of.None != "" {
		s.Passage(of.None, at, g.None.Room, noneMost)
	}
	if of.NoneToTry != "" {
		s.Passage(of.NoneToTry, image.Pt(g.NoneToTry.X, g.NoneToTry.TitleY), g.NoneToTry.Room, tryMost)
	}
	var shown []atlas.Shown
	for i, l := range of.Lines[lines.From:lines.To] {
		shown = append(shown, s.tasting(g.Rows[i], l))
	}
	for i, c := range of.ToTry[tries.From:tries.To] {
		shown = append(shown, s.toTry(g.Try[i], c, tries.From+i))
	}
	s.Photographs(p.photographs, true, false, shown...)
	own := []atlas.Button{{Label: "New tasting", Act: NewTasting}, {Label: "Other cheese", Act: OtherCheese}, {Label: "Passport", Act: SeePassport}}
	if len(of.Lines) > 0 {
		own = append(own, atlas.Button{Label: "Copy them", Act: CopyTastings})
	}
	s.Pressed(s.g.Along(len(own)), own...)
	return s.Finish(h)
}

// tasting draws a line of the list; it answers what its photograph is.
func (s *sheet) tasting(r layout.TastingRow, l application.TastingLine) atlas.Shown {
	const radius, apart, ratingDown = 20, 50, 12
	const least, most = .38, .6 // pixels to a unit of its page
	s.named(l.Name, r.Name, atlas.LongPx, canvas.SansBold, canvas.Start)
	s.Label(l.Date, image.Pt(r.Name.X, r.DateY), r.Name.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
	if l.Rating > 0 {
		s.rated(image.Pt(r.Rounds.X+radius, r.Rounds.Y), l.Rating, radius, apart)
	} else {
		s.Label(application.NoRating, r.Rounds.Add(image.Pt(0, ratingDown)), r.Hand.Min.X-r.Rounds.X, atlas.KeyPx, canvas.Sans, canvas.Start)
	}
	if of := l.Writing(); len(of) > 0 {
		s.Hand(r.Hand, of, least, most)
	}
	s.Ruled(r.Box.Min.X, r.Box.Max.X, r.Box.Max.Y)
	s.Spot(r.Box, OpenTasting, l.Number)
	return s.shown(l, r.Photo, r.Yours)
}

// shown is the photograph of a tasting's cheese; a box that says so for one of the reader's own.
func (s *sheet) shown(l application.TastingLine, photo, yours image.Rectangle) atlas.Shown {
	return atlas.Shown{Key: l.Cheese, Held: l.Held, Box: photo, Otherwise: func(r image.Rectangle) {
		if !l.Own {
			s.InTwo(application.NoPhotograph, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), r.Dx(), atlas.SmallPx, canvas.Sans, canvas.Middle)
			return
		}
		s.Panel(yours, 0, tastingEdge, theme.White, theme.Grey)
		s.Word(application.OfYourOwn, yours)
	}}
}

// named draws a name on the baseline of c, on two lines about it where one has no room; a word
// the reader entered that is longer than that is broken.
func (s *sheet) named(name string, c atlas.Column, px int, st canvas.Style, a canvas.Anchor) {
	const up = 15 // from the baseline to the middle of the letters
	name = strings.Join(s.Parted(name, c.Room, atlas.LeastPx, st), " ")
	s.InTwo(name, image.Pt(c.X, c.TitleY-up), c.Room, px, st, a)
}

// rated draws a rating as rounds, filled as far as it goes, from the middle of the first.
func (s *sheet) rated(at image.Point, rating, radius, apart int) {
	const edge = 3
	for i := range rounds {
		x, y, fill := float64(at.X+i*apart), float64(at.Y), theme.White
		if i < rating {
			fill = theme.Rated
		}
		s.Disc(x, y, float64(radius), theme.Black)
		s.Disc(x, y, float64(radius-edge), fill)
	}
}

// toTry draws a cheese to try, the one in the place at among them.
func (s *sheet) toTry(r layout.TryPlace, c application.ToTry, at int) atlas.Shown {
	const side = screens.ButtonEdge / 2
	a := canvas.Start
	if r.Middled {
		a = canvas.Middle
		s.Card(image.Rect(r.Box.Min.X-side, r.Box.Min.Y, r.Box.Max.X+side, r.Box.Max.Y)) // so that two share an edge
	} else {
		s.Ruled(r.Box.Min.X, r.Box.Max.X, r.Box.Max.Y)
	}
	s.named(c.Name, r.Name, atlas.LabelPx, canvas.SansBold, a)
	s.named(c.From, atlas.Column{X: r.Name.X, Room: r.Name.Room, TitleY: r.FromY}, atlas.KeyPx, canvas.Sans, a)
	s.Spot(r.Box, OpenToTry, at)
	return atlas.Shown{Key: c.ID, Held: c.Held, Box: r.Photo, Otherwise: func(r image.Rectangle) { s.Word(application.NoPhotograph, r) }}
}

// ChooseTasted draws the choice of the cheese a new tasting is of, as the search is drawn; note
// says what came of the last choice, if anything has to be said.
func (p *Painter) ChooseTasted(of worded.Search, page int, note string) atlas.Drawn {
	if note != "" {
		of.Rows, of.None = nil, note
	}
	return p.Searching(application.ChooseTitle, of, page, TasteFound, TypeTasting)
}

// NameTasted draws the way to a tasting of a cheese that is not in the atlas (FR-081).
func (p *Painter) NameTasted(typed, note string) atlas.Drawn {
	const askedMost, noteMost = 1, 2
	s, g := p.over(p.Titled(application.NameTitle)), p.g.Tastings.Other
	keys.Typed(s.Canvas, p.g.Lists.Typed, typed, keys.Px)
	s.Passage(application.NameAsked, image.Pt(g.Asked.X, g.Asked.TitleY), g.Asked.Room, askedMost)
	s.Choice(g.Open, "Open the tasting", false, TasteOther, 0)
	if note != "" {
		s.Warn(note, image.Pt(g.Note.X, g.Note.TitleY), g.Note.Room, noteMost)
	}
	s.Board(TypeTasting)
	s.Bar(0, 1)
	return s.MenuAlone()
}

// tasted are the words on the subject's tile, by hand.
var tasted = sync.OnceValue(func() []ink.Stroke {
	n := notebook.NewKit(nil, func(notebook.Tools) {}, nil).Jot(nil)
	scrawl.Says(n, "Salty, sharp, creamy", 0, 0)
	return n.Strokes()
})

// tastingsTile draws the subject's tile: a rating over a few words by hand.
func (p *Painter) tastingsTile(s *sheet, r image.Rectangle, of application.TastingsTile) {
	const down, radius, apart, foot, wide, least = 68, 34, 82, 40, .86, 5
	mid := r.Min.X + r.Dx()/2
	s.rated(image.Pt(mid-(rounds-1)*apart/2, r.Min.Y+down), of.Rating, radius, apart)
	box := ink.Covered(tasted())
	scale := wide * float64(r.Dx()) / (box.X1 - box.X0)
	left, top := float64(mid)-scale*(box.X1-box.X0)/2, float64(r.Max.Y-foot)-scale*(box.Y1-box.Y0)
	for _, st := range tasted() {
		writing.Ink(s.Img, st, func(q ink.Point) ink.Point {
			return ink.Point{X: left + (q.X-box.X0)*scale, Y: top + (q.Y-box.Y0)*scale, W: max(least, q.W*scale)}
		})
	}
}
