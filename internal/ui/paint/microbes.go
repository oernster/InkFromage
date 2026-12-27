package paint

import (
	"fmt"
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
)

// What a tap on a page of the microbes asks for.
const (
	OpenMicrobe   atlas.Act = MicrobesActs + iota // the one in place At of them all
	MicrobeCheese                                 // that in place At of the ones its sources name
	MicrobeStep                                   // the step in place At of those it works in
)

// Microbes draws a page of the microbes by group, the one that has the microbe last looked at
// where page is less than nought (FR-060).
func (p *Painter) Microbes(h worded.Head, of application.MicrobesPage, page int) atlas.Drawn {
	s := p.head(h)
	var sizes []int
	for _, g := range of.Groups {
		sizes = append(sizes, len(g.Of))
	}
	pages := p.g.Microbes.Pages(sizes)
	tile := func(t layout.Shelved) application.MicrobeTile { return of.Groups[t.Group].Of[t.Of] }
	chosen := slices.IndexFunc(pages, func(on layout.ShelfPage) bool {
		return slices.ContainsFunc(on.Tiles, func(t layout.Shelved) bool { return tile(t).At == of.Chosen })
	})
	turn := atlas.PlaceIn(len(pages), 1, page, max(0, chosen))
	on := pages[turn.Page]
	for _, b := range on.Bars {
		s.Barred(b.Box, of.Groups[b.Group].Title)
	}
	const inside, words = 10, 142
	shown := make([]atlas.Shown, len(on.Tiles))
	for i, t := range on.Tiles {
		s.Card(t.Box)
		place := t.Box.Inset(inside)
		place.Max.Y = t.Box.Max.Y - words
		shown[i] = s.looks(tile(t).MicrobeLook, place)
	}
	s.Photographs(p.photographs, true, false, shown...)
	for _, t := range on.Tiles {
		s.microbeNamed(tile(t), t.Box)
		s.Spot(t.Box, OpenMicrobe, tile(t).At)
	}
	if turn.Pages > 1 {
		s.Turning(turn)
	}
	return s.Finish(h)
}

// microbeNamed draws a microbe's name on two lines over its role along the foot of its tile.
func (s *sheet) microbeNamed(of application.MicrobeTile, r image.Rectangle) {
	const (
		firstUp, thenUp, roleUp = 100, 58, 18
		namePx, rolePx, edge    = atlas.KeyPx, atlas.AppNamePx, 14
	)
	genus, kind, _ := strings.Cut(of.Name, " ")
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-edge
	s.Shrunk(genus, image.Pt(mid, r.Max.Y-firstUp), room, canvas.SerifItalic, canvas.Middle, namePx, atlas.LeastPx)
	s.Shrunk(kind, image.Pt(mid, r.Max.Y-thenUp), room, canvas.SerifItalic, canvas.Middle, namePx, atlas.LeastPx)
	s.Shrunk(of.Role, image.Pt(mid, r.Max.Y-roleUp), room, canvas.Sans, canvas.Middle, rolePx, atlas.LeastPx)
}

// looks is what shows a microbe in r: its picture, else the words that there is none with the
// shape of its sort (FR-062).
func (s *sheet) looks(of application.MicrobeLook, r image.Rectangle) atlas.Shown {
	return atlas.Shown{Key: of.Key, Held: of.Pictured, Box: r, Otherwise: func(r image.Rectangle) {
		const least = 160 // under which a shape with its words is too small to tell
		if r.Dy() < least {
			of.Shape = application.NoShape
		}
		if of.Shape == application.NoShape {
			s.Word(of.NoPicture(), r)
			return
		}
		const step = 34
		lines := s.Broken(of.NoPicture(), r.Dx(), atlas.LeastPx, canvas.Sans)
		art := r
		art.Max.Y -= len(lines) * step
		s.shape(of.Shape, art)
		for i, l := range lines {
			s.Label(l, image.Pt(r.Min.X+r.Dx()/2, art.Max.Y+(i+1)*step-step/4), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
		}
	}}
}

// Microbe draws one microbe (FR-061). says is what came of asking for its article, empty for
// nothing; page is which of its cheeses show where the band has no room for all.
func (p *Painter) Microbe(h worded.Head, of application.MicrobePage, page int, says string) atlas.Drawn {
	const rolePx, groupDown = atlas.ReadPx, 56
	s, at := p.head(h), p.g.Microbes.One
	look := s.looks(of.MicrobeLook, at.Photo)
	if of.Shape != application.NoShape { // the credit under it says what it is
		look.Otherwise = func(r image.Rectangle) { s.shape(of.Shape, r) }
	}
	s.Credited(p.photographs, look, of.Credit, at.Photo)
	s.Shrunk(of.Role, image.Pt(at.What.X, at.What.TitleY), at.What.Room, canvas.SansBold, canvas.Start, rolePx, atlas.AxisPx)
	s.Shrunk(of.Group, image.Pt(at.What.X, at.What.TitleY+groupDown), at.What.Room, canvas.Sans, canvas.Start, atlas.AsidePx, atlas.LeastPx)
	said := []atlas.Said{{Words: atlas.Legible(strings.Join(of.Words, " "), p.has)}}
	if of.Older != "" {
		said = append(said, atlas.Said{Words: of.Older, Aside: true})
	}
	words := at.Words
	if s.g.Wide() { // shorter words leave the band under them larger pictures
		const lift = 90
		words.Foot -= lift
		if end := s.FlowEnd(said, words, atlas.SmallPx); end > words.Foot {
			words = at.Words
		}
	}
	end := s.Flowed(said, words, atlas.ReadPx, atlas.AxisPx)
	p.band(s, of, max(0, page), at, end)

	var buttons []atlas.Button
	if len(of.Steps) > at.Stepped {
		s.worksIn(of.Steps, at)
	} else {
		for i, step := range of.Steps {
			buttons = append(buttons, atlas.Button{Label: step.Short, Act: MicrobeStep, At: i})
		}
	}
	s.ways(buttons, of.Read, says)
	return s.Finish(h)
}

// worksIn draws every step a microbe works in, which are more than the strip has room for.
func (s *sheet) worksIn(steps []application.WorksIn, at layout.Microbe) {
	const gap = 16
	s.Label("Where it works", image.Pt(at.Links.Min.X, at.LinksY), at.Links.Dx(), atlas.AsidePx, canvas.SansBold, canvas.Start)
	for i, r := range atlas.Grid(at.Links, len(steps), 1, gap) {
		s.Linked(r, steps[i].Title, MicrobeStep, i)
	}
}

// bandTile is one in the band under a microbe's words.
type bandTile struct {
	name  string
	style canvas.Style
	shown func(r image.Rectangle) atlas.Shown
	act   atlas.Act
	at    int
}

// band draws the cheeses a microbe's sources name; where those are few or none the others of
// its group stand beside them. It starts under end, the foot of what is over it.
func (p *Painter) band(s *sheet, of application.MicrobePage, page int, at layout.Microbe, end int) {
	const over, tallest = 24, 560
	r := at.Band
	if len(of.Steps) <= at.Stepped && at.Links.Dy() > 0 {
		r.Max.Y = at.Links.Max.Y
	}
	r.Min.Y = max(end+over, at.Photo.Max.Y+over, r.Max.Y-tallest)

	most := at.Across
	named := min(len(of.Cheeses), most)
	left := 0 // how many of its group
	switch {
	case named == 0:
		left = most
	case named <= at.Named:
		left = most - at.Named
	}
	left = min(left, len(of.Others))
	cheeses, others := r, r
	if named > 0 && left > 0 {
		const apart = 14
		cheeses.Max.X = r.Min.X + (r.Dx()-apart)*at.Named/most
		others.Min.X = cheeses.Max.X + apart
	}
	if named > 0 {
		p.tiled(s, "Cheeses its sources name", s.cheeseTiles(of.Cheeses, most, page), cheeses)
	}
	if left > 0 {
		var tiles []bandTile
		for _, o := range of.Others[:left] {
			tiles = append(tiles, bandTile{o.Name, canvas.SerifItalic, func(r image.Rectangle) atlas.Shown { return s.looks(o.MicrobeLook, r) }, OpenMicrobe, o.At})
		}
		p.tiled(s, of.More, tiles, others)
	}
}

// cheeseTiles are a page of the cheeses: all where they have room, else as many as leave a
// place that turns to the next of them.
func (s *sheet) cheeseTiles(of []application.NamedCheese, most, page int) (out []bandTile) {
	turn := atlas.Place{Pages: 1, To: len(of)}
	if len(of) > most {
		turn = atlas.PlaceIn(len(of), most-1, page, 0)
	}
	for _, c := range of[turn.From:turn.To] {
		out = append(out, bandTile{c.Name, canvas.SansBold, func(r image.Rectangle) atlas.Shown {
			return atlas.Shown{Key: c.Key, Held: c.Pictured, Box: r, Otherwise: func(r image.Rectangle) { s.Word(application.NoPhotograph, r) }}
		}, MicrobeCheese, c.At})
	}
	if turn.Pages > 1 {
		next, words := turn.Page+1, "The first ones"
		if n := len(of) - turn.To; n > 0 {
			words = fmt.Sprintf("%d more", n)
		} else {
			next = 0
		}
		out = append(out, bandTile{name: words, act: atlas.Turn, at: next})
	}
	return out
}

// tiled draws tiles side by side under a heading that fill r.
func (p *Painter) tiled(s *sheet, title string, of []bandTile, r image.Rectangle) {
	const inside, words, edge, px = 10, 82, 16, atlas.KeyPx
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), title)
	r.Min.Y += atlas.HeadBar
	boxes := atlas.Grid(r, len(of), 1, 0)
	var shown []atlas.Shown
	for i, t := range of {
		if t.shown == nil {
			s.Choice(boxes[i], t.name, false, t.act, t.at)
			continue
		}
		s.Card(boxes[i])
		place := boxes[i].Inset(inside)
		place.Max.Y = boxes[i].Max.Y - words
		shown = append(shown, t.shown(place))
	}
	s.Photographs(p.photographs, true, false, shown...)
	for i, t := range of {
		if t.shown != nil {
			s.InTwo(t.name, image.Pt(boxes[i].Min.X+boxes[i].Dx()/2, boxes[i].Max.Y-words/2), boxes[i].Dx()-edge, px, t.style, canvas.Middle)
			s.Spot(boxes[i], t.act, t.at)
		}
	}
}
