package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// Front draws the front page: the cheese of the day (FR-019) and a tile for each subject with
// a drawing of its own (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, underPx, aside = 4, 54, 35, 20
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	p.day(s, of.Day)
	for i, subject := range application.Subjects {
		t := s.g.Front[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Cheeses:
			p.cheesesTile(s, t.Art, of.Cheeses)
		case application.World:
			p.worldTile(s, t.Art, of.World)
		case application.Making:
			p.makingTile(s, t.Art, of.Making)
		case application.Microbes:
			p.microbesTile(s, t.Art, of.Microbes)
		case application.History:
			p.historyTile(s, t.Art, of.History)
		case application.Tastings:
			p.tastingsTile(s, t.Art, of.Tastings)
		}
		mid, room := t.Box.Min.X+t.Box.Dx()/2, t.Box.Dx()-aside
		s.Label(subject.String(), image.Pt(mid, t.NameY), room, namePx, canvas.SansBold, canvas.Middle)
		s.Label(subject.Under(), image.Pt(mid, t.UnderY), room, underPx, canvas.Sans, canvas.Middle)
		s.Spot(t.Box, atlas.Open, i)
	}
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}

// day draws the cheese of the day in its box, all of which opens its page.
func (p *Painter) day(s *sheet, of application.DayTile) {
	at, a := s.g.Day, canvas.Start
	if at.Middle {
		a = canvas.Middle
	}
	s.Card(at.Box)
	line := func(words string, c atlas.Column, px int, st canvas.Style) { // on two where it is long
		s.InTwo(words, image.Pt(c.X, c.TitleY-screens.LabelDrop(px)), c.Room, px, st, a)
	}
	line(application.DayHeading, at.Heading, atlas.SmallPx, canvas.SansBold)
	if of.Name == "" {
		return
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: true, Box: at.Photo})
	line(of.Name, at.Name, atlas.TitlePx, canvas.SerifBold)
	line(of.Under, at.Under, atlas.KeyPx, canvas.Sans)
	s.Passages(append(of.Look[:len(of.Look):len(of.Look)], of.More...), 1, at.Told)
	s.Spot(at.Box, SeeDay, of.At)
}
