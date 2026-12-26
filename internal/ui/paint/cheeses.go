package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/theme"
)

// What a tap on a page of the cheeses asks for.
const (
	OpenCheese atlas.Act = CheesesActs + iota // the one in place At of the atlas's
	ToChoose
	ToRank
	ToCountries
	ShowThem // the cheeses that fit the choices
	ClearAll
	ChooseMilk // At is which, as for those after it
	ChooseTexture
	ChooseProtected
	ChooseYours
	ChooseLand
	WantToTry
	SeeAlso // the way At
	ItsFigures
	CompareIt
	TasteIt
	BackToIt
)

// The buttons that several pages have.
const (
	chooseLabel  = "Choose"
	clearLabel   = "Clear all"
	compareLabel = "Compare"
)

// Cheeses draws a page of the list, the one with the cheese last looked at where page is less
// than nought (FR-020, FR-021).
func (p *Painter) Cheeses(h worded.Head, of application.CheesesPage, page int) atlas.Drawn {
	const saidStep, saidLines, noneLines = 40, 3, 8
	s, at := p.head(h), p.g.Cheeses
	if of.None != "" {
		s.Para(of.None, image.Pt(at.None.X, at.None.TitleY), at.None.Room, noneLines, atlas.ReadPx, atlas.TitlePx)
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Change the choices", Act: ToChoose}, atlas.Button{Label: clearLabel, Act: ClearAll})
		return s.Finish(h)
	}
	cards := at.List
	if of.Said != "" {
		cards = at.Noted
		s.Para(of.Said, image.Pt(at.Said.X, at.Said.TitleY), at.Said.Room, saidLines, atlas.AxisPx, saidStep)
	}
	turn := atlas.PlaceIn(len(of.Of), len(cards), page, of.First)
	p.carded(s, of.Of[turn.From:turn.To], cards, OpenCheese)
	s.Turning(turn, atlas.Button{Label: chooseLabel, Act: ToChoose}, atlas.Button{Label: "Rank", Act: ToRank}, atlas.Button{Label: "Countries", Act: ToCountries})
	return s.Finish(h)
}

// carded draws cheeses as cards, each asking for act at its place among the atlas's.
func (p *Painter) carded(s *sheet, of []application.CheeseCard, at []layout.CheeseCard, act atlas.Act) {
	const aside = 8
	var photos []atlas.Shown
	for i, c := range of {
		box, mid := at[i].Box, at[i].Box.Min.X+at[i].Box.Dx()/2
		s.Card(box)
		photos = append(photos, s.photo(c.ID, c.Held, at[i].Photo))
		room := box.Dx() - aside - aside
		s.InTwo(c.Name, image.Pt(mid, at[i].NameY), room, atlas.LabelPx, canvas.SansBold, canvas.Middle)
		under := c.Under[len(c.Under)-1]
		for _, u := range c.Under {
			if s.WidthOf(u, atlas.LeastPx, canvas.Sans) <= room {
				under = u
				break
			}
		}
		s.Shrunk(under, image.Pt(mid, at[i].LineY), room, canvas.Sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
		s.Spot(box, act, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
}

// photo is a cheese's photograph in a place, which says so where none is held (FR-021).
func (s *sheet) photo(id string, held bool, box image.Rectangle) atlas.Shown {
	return atlas.Shown{Key: id, Held: held, Box: box, Otherwise: s.withoutPhotograph}
}

// Choose draws what the list is chosen by; the pages after the first are all the countries
// (FR-022).
func (p *Painter) Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	const (
		words = "Any of the choices under one heading will do; each heading chosen has to fit. Not found: in the registers of the European Union, the United Kingdom and Japan."
		lines = 4
	)
	s, at := p.head(h), p.g.Cheeses.Choose
	show := atlas.Button{Label: of.Show, Act: ShowThem}
	if each := len(at.Countries.Of); page > 0 {
		turn := atlas.PlaceIn(len(of.Lands), each, page-1, 0)
		s.options("Country", at.Countries, of.Lands[turn.From:turn.To], ChooseLand)
		s.Turning(atlas.Place{Page: turn.Page + 1, Pages: turn.Pages + 1}, show)
		return s.Finish(h)
	}
	s.options("Milk", at.Milk, of.Milks, ChooseMilk)
	s.options("Texture", at.Texture, of.Textures, ChooseTexture)
	s.options("Protected name", at.Protected, of.Protected, ChooseProtected)
	s.options("Yours", at.Yours, of.Yours, ChooseYours)
	last := len(at.Country.Of) - 1
	s.options("Country", at.Country, of.Few(last), ChooseLand)
	s.option(at.Country.Of[last], application.Option{Name: of.All, Count: noCount, At: 1}, atlas.Turn)
	s.Note(words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, lines, atlas.AxisPx)
	strip := s.g.Along(2)
	s.Pressed(strip, atlas.Button{Label: clearLabel, Act: ClearAll})
	s.Choice(strip[1], show.Label, true, show.Act, 0)
	return s.Finish(h)
}

// options draws some choices under their heading.
func (s *sheet) options(title string, at layout.Options, of []application.Option, act atlas.Act) {
	s.Barred(at.Bar, title)
	for i, o := range of {
		s.option(at.Of[i], o, act)
	}
}

// noCount is the count of what is no choice of its own but the way to more.
const noCount = -1

// option draws one choice with how many cheeses it lists; one that is chosen is white on black.
func (s *sheet) option(r image.Rectangle, o application.Option, act atlas.Act) {
	const inside, apart, edge = 16, 12, 3
	paper, ink := theme.White, theme.Black
	if o.On {
		paper, ink = ink, paper
	}
	s.Panel(r, 0, edge, paper, theme.Black)
	room, y := r.Dx()-inside-inside, r.Min.Y+r.Dy()/2
	count := ""
	if o.Count != noCount {
		count = worded.Count(o.Count)
		room -= s.WidthOf(count, countPx, canvas.Sans) + apart
		s.Say(count, image.Pt(r.Max.X-inside, y+screens.LabelDrop(countPx)), countPx, canvas.Sans, ink, canvas.End)
	}
	px := s.Fitting(o.Name, room, canvas.SansBold, atlas.SmallPx, atlas.LeastPx)
	if s.WidthOf(o.Name, px, canvas.SansBold) > room {
		s.Cut = append(s.Cut, o.Name)
	}
	s.Say(o.Name, image.Pt(r.Min.X+inside, y+screens.LabelDrop(px)), px, canvas.SansBold, ink, canvas.Start)
	s.Spot(r, act, o.At)
}

// countPx is the size of how many cheeses a choice lists.
const countPx = 36

// cheesesTile draws the subject's tile: three cheeses side by side.
func (p *Painter) cheesesTile(s *sheet, r image.Rectangle, of application.CheesesTile) {
	const apart = 20
	var photos []atlas.Shown
	for i, box := range atlas.Grid(r, len(of.Of), 1, apart) {
		photos = append(photos, atlas.Shown{Key: of.Of[i].ID, Held: of.Of[i].Held, Box: box})
	}
	s.Photographs(p.photographs, true, false, photos...)
}
