package paint

import (
	"image"
	"image/color"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// What a tap on a page of the world asks for. The comment says what a Spot's At is.
const (
	OnMap       = WorldActs + iota // the map itself: TheMap or TheWhole
	ZoomMap                        // 1 for closer, -1 for wider
	ToEurope                       //
	SeeList                        // of the countries
	OpenCountry                    // its place in the atlas
	NextCountry                    //
	FromCountry                    // the place of a cheese in the atlas
	EveryCheese                    // of the country, not those of one mark
	ToWorld                        // from a country
)

// The maps of a page: the one that moves and the whole world over it.
const (
	TheMap = iota
	TheWhole
)

// said is a number as a label.
func said(n int) string { return strconv.Itoa(n) }

// zooms are the buttons that draw a map closer and wider, grey where it goes no further.
func zooms(closer, wider bool) []atlas.Button {
	return []atlas.Button{{Label: "Closer", Act: ZoomMap, At: 1, Idle: !closer}, {Label: "Wider", Act: ZoomMap, At: -1, Idle: !wider}}
}

// World draws the page the subject opens on: the map (FR-040, FR-041).
func (p *Painter) World(h worded.Head, of application.WorldPage) atlas.Drawn {
	const step, most = 50, 3
	s, at := p.head(h), p.g.World
	border := float32(nearBorder)
	if of.Part != nil && of.Above == nil { // the whole world shows here
		border = farBorder
	}
	lands := s.counted(at.Map, of.Map, border)
	if of.Above == nil {
		var taken []image.Rectangle
		if of.Part != nil {
			taken = s.part(at.Map, of.Map, *of.Part)
		}
		s.numbered(at.Map, of.Map, lands, taken...)
	} else {
		s.numbered(at.Map, of.Map, lands)
		whole := s.counted(at.Above, *of.Above, farBorder)
		s.numbered(at.Above, *of.Above, whole, s.part(at.Above, *of.Above, *of.Part)...)
		s.Spot(at.Above, OnMap, TheWhole)
	}
	s.Spot(at.Map, OnMap, TheMap)
	s.tintKey(at.KeyX, at.KeyY)
	s.Para(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, most, atlas.KeyPx, step)
	for i, r := range at.Most[:min(len(at.Most), len(of.Most))] {
		s.country(r, of.Most[i], atlas.AxisPx)
	}
	s.Pressed(s.g.Along(4), append(zooms(of.Closer, of.Wider), atlas.Button{Label: "Europe", Act: ToEurope}, atlas.Button{Label: "Countries", Act: SeeList})...)
	return s.Finish(h)
}

// tintKey says what the colours of the countries stand for.
func (s *sheet) tintKey(x, baseline int) {
	const w, h, up, edge, toWords, apart, px = 54, 42, 34, 3, 70, 40, 36
	for _, t := range theme.Tints {
		s.Panel(screens.Rect(x, baseline-up, w, h), 0, edge, t.Col, theme.Black)
		x = s.Label(t.Words, image.Pt(x+toWords, baseline), s.g.Width, px, canvas.Sans, canvas.Start) + apart
	}
}

// country draws a line of a list of countries: its name and its number, which open it.
func (s *sheet) country(r image.Rectangle, of application.CountryRow, px int) {
	const apart = 16
	n, y := said(of.Count), r.Min.Y+r.Dy()/2+screens.LabelDrop(px)
	s.Say(n, image.Pt(r.Max.X, y), px, canvas.SansBold, theme.Black, canvas.End)
	s.Shrunk(of.Name, image.Pt(r.Min.X, y), r.Dx()-s.WidthOf(n, px, canvas.SansBold)-apart, canvas.Sans, canvas.Start, px, atlas.LeastPx)
	s.Spot(r, OpenCountry, of.At)
}

// Countries draws the list of all of them (FR-045).
func (p *Painter) Countries(h worded.Head, of []application.CountryRow, page int) atlas.Drawn {
	const w, half, toName, edge = 40, 18, 56, 3
	s, at := p.head(h), p.g.World
	t := atlas.PlaceIn(len(of), len(at.Countries), page, 0)
	for i, c := range of[t.From:t.To] {
		r := at.Countries[i]
		mid := r.Min.Y + r.Dy()/2
		s.Panel(image.Rect(r.Min.X, mid-half, r.Min.X+w, mid+half), 0, edge, theme.Counted(c.Count), theme.Black)
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y-2)
		name := r
		name.Min.X += toName
		s.country(name, c, atlas.KeyPx)
		s.Spots[len(s.Spots)-1].Box = r // the colour beside it answers too
	}
	s.Turning(t)
	if t.Pages == 1 {
		const most, step = 2, 46
		s.Para(application.MapWords, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, most, atlas.KeyPx, step)
	}
	return s.Finish(h)
}

// Country draws a country's map with the marks of its cheeses and their list (FR-042 to
// FR-044).
func (p *Painter) Country(h worded.Head, of application.CountryPage, page int) atlas.Drawn {
	const countPx = 48
	s, at := p.head(h), p.g.World
	s.mapped(at.Near, of.Map, nearBorder, func(code string) color.RGBA {
		if code == of.Map.Here {
			return theme.Here
		}
		return theme.White
	})
	for _, m := range of.Marks {
		if m.Shown {
			s.mark(image.Pt(m.X, m.Y).Add(at.Near.Min), m.Number, application.MapMarkWide/2, atlas.AxisPx)
		}
	}
	s.Spot(at.Near, OnMap, TheMap)
	c := at.Cheeses
	s.Label(of.Count, image.Pt(c.X, c.TitleY), c.Room, countPx, canvas.SansBold, canvas.Start)
	s.markKey(at.Key, of)
	t := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, 0)
	for i, r := range of.Rows[t.From:t.To] {
		s.fromCountry(at.Rows[i], r)
	}
	own := zooms(of.Closer, true)
	if !of.Wider { // beyond the widest map of a country lies the world (FR-047)
		own[len(own)-1] = atlas.Button{Label: "World map", Act: ToWorld}
	}
	own = append(own, atlas.Button{Label: "Next country", Act: NextCountry})
	if of.Every != "" {
		own = append(own, atlas.Button{Label: of.Every, Act: EveryCheese})
	}
	s.Turning(t, own...)
	return s.Finish(h)
}

// markKey says under a country's map what its numbers are, beside one as they are drawn
// (FR-046).
func (s *sheet) markKey(at atlas.Column, of application.CountryPage) {
	const most, step, toWords = 3, 44, 70
	if len(of.Marks) == 0 {
		s.Para(of.Key, image.Pt(at.X, at.TitleY), at.Room, most, atlas.AxisPx, step)
		return
	}
	const reach = application.MapMarkWide / 2
	s.mark(image.Pt(at.X+reach, at.TitleY-screens.LabelDrop(atlas.AxisPx)), of.Marks[0].Number, reach, atlas.AxisPx)
	s.Para(of.Key, image.Pt(at.X+toWords, at.TitleY), at.Room-toWords, most, atlas.AxisPx, step)
}

// mark draws the round of a mark with its number.
func (s *sheet) mark(at image.Point, number, reach, px int) {
	const edge = 3
	x, y := float64(at.X), float64(at.Y)
	s.Disc(x, y, float64(reach), theme.Black)
	s.Disc(x, y, float64(reach-edge), theme.Marked)
	s.Say(said(number), image.Pt(at.X, at.Y+screens.LabelDrop(px)), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// fromCountry draws a line of a country's list: a cheese after the number of its mark, if it
// has one.
func (s *sheet) fromCountry(r image.Rectangle, of application.CheeseRow) {
	const reach, toName = 22, 60
	mid := image.Pt(r.Min.X+reach+mapEdge, r.Min.Y+r.Dy()/2)
	if of.Mark > 0 {
		s.mark(mid, of.Mark, reach, atlas.LeastPx)
	}
	at, room := image.Pt(r.Min.X+toName, mid.Y), r.Dx()-toName
	if px := s.Fitting(of.Name, room, canvas.Sans, atlas.KeyPx, atlas.LeastPx); s.WidthOf(of.Name, px, canvas.Sans) <= room {
		s.Label(of.Name, at.Add(image.Pt(0, screens.LabelDrop(px))), room, px, canvas.Sans, canvas.Start)
	} else {
		s.InTwo(of.Name, at, room, atlas.KeyPx, canvas.Sans, canvas.Start)
	}
	s.Spot(r, FromCountry, of.At)
}
