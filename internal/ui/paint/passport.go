package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/theme"
)

// Passport draws what the reader has tasted (FR-090) with a page of its stamps.
func (p *Painter) Passport(h worded.Head, of application.PassportPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Passport
	border, taken := float32(atlas.NearBorder), []image.Rectangle(nil)
	if of.Part != nil {
		border = atlas.FarBorder
	}
	lands := s.Mapped(at.Map, of.Map, border, func(code string) color.RGBA {
		if of.Map.Counts[code] > 0 {
			return theme.Tasted
		}
		return theme.White
	})
	if of.Part != nil {
		taken = s.Part(at.Map, of.Map, *of.Part)
	}
	s.MapNumbers(at.Map, of.Map, lands, atlas.LeastNumbered, taken...)
	s.Spot(at.Map, OnPassport, 0)
	for i, t := range of.Totals {
		s.total(at.Totals[i], t)
	}
	for i, m := range of.Milks {
		s.milk(at.Milks[i], m)
	}
	s.told(of.Note, at.Note)
	turn := atlas.PlaceIn(len(of.Stamps), len(at.Stamps), max(page, 0), 0)
	s.Barred(s.Turned(at.Bar, turn, atlas.Turn), "First tasted")
	for i, st := range of.Stamps[turn.From:turn.To] {
		s.stamp(at.Stamps[i], st, turn.From+i)
	}
	own := []atlas.Button{{Label: of.Zoom, Act: ZoomPassport}, {Label: "Choose a cheese", Act: NewTasting}}
	if of.None != "" {
		s.told(of.None, at.None)
	} else {
		own = []atlas.Button{own[0], {Label: "My tastings", Act: SeeTastings}, {Label: "Copy my tastings", Act: CopyTastings}}
	}
	s.Pressed(s.g.Along(len(own)), own...)
	return s.Finish(h)
}

func (s *sheet) told(words string, at layout.Told) {
	s.Para(words, image.Pt(at.X, at.TitleY), at.Room, at.Lines, at.Px, at.Step)
}

// total draws a number large before what it is of, both about the middle of their box.
func (s *sheet) total(r image.Rectangle, of application.PassportTotal) {
	const px, whatPx, apart, down, inside = 84, atlas.AxisPx + 3, 18, 104, 24
	s.Card(r)
	n := worded.Count(of.N)
	wide := s.WidthOf(n, px, canvas.SansBold)
	what := s.Fitting(of.What, r.Dx()-inside-wide-apart, canvas.Sans, whatPx, atlas.LeastPx)
	long := wide + apart + s.WidthOf(of.What, what, canvas.Sans)
	at := image.Pt(r.Min.X+(r.Dx()-long)/2, r.Min.Y+down)
	s.Label(n, at, wide, px, canvas.SansBold, canvas.Start)
	s.Label(of.What, at.Add(image.Pt(wide+apart, 0)), r.Max.X-at.X-wide-apart, what, canvas.Sans, canvas.Start)
}

// milk draws a milk with how many cheeses of it were tasted; one of none is empty and says so.
func (s *sheet) milk(r image.Rectangle, of application.PassportMilk) {
	const edge, nameDown, countDown, inside = 4, 42, 82, 16
	fill, line, count := theme.Drunk, theme.Black, worded.Count(of.N)
	if of.N == 0 {
		fill, line, count = theme.White, theme.Grey, "not yet"
	}
	s.Panel(r, 0, edge, fill, line)
	at, room := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y), r.Dx()-inside
	s.Shrunk(of.Name, at.Add(image.Pt(0, nameDown)), room, canvas.SansBold, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
	s.Shrunk(count, at.Add(image.Pt(0, countDown)), room, canvas.Sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
}

// stamp draws that of a country, the one in place n: every other one has its corners cut, so that
// two side by side differ by more than their hue.
func (s *sheet) stamp(r image.Rectangle, of application.Stamp, n int) {
	const (
		apart, corner        = 8, 34
		outer, inner, within = 12, 4, 18
		landIn, wordsIn      = 40, 46
	)
	s.Spot(r, OpenStamp, of.At)
	hue := theme.Stamps[n%len(theme.Stamps)]
	box := r.Inset(apart)
	for _, line := range []struct{ in, wide float64 }{{0, outer}, {within, inner}} {
		cut := 0.0
		if n%2 == 1 {
			cut = corner - line.in*.4
		}
		x0, y0, x1, y1 := float64(box.Min.X)+line.in, float64(box.Min.Y)+line.in, float64(box.Max.X)-line.in, float64(box.Max.Y)-line.in
		s.Edged([][2]float64{{x0 + cut, y0}, {x1 - cut, y0}, {x1, y0 + cut}, {x1, y1 - cut}, {x1 - cut, y1}, {x0 + cut, y1}, {x0, y1 - cut}, {x0, y0 + cut}}, line.wide, hue)
	}
	at := func(down float64) image.Point {
		return image.Pt(box.Min.X+box.Dx()/2, box.Min.Y+int(down*float64(box.Dy())))
	}
	s.InTwo(of.Land, at(.29), box.Dx()-landIn, atlas.SmallPx, canvas.SansBold, canvas.Middle)
	s.Shrunk(of.Of, at(.64), box.Dx()-wordsIn, canvas.Sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
	s.Shrunk(of.Day, at(.84), box.Dx()-wordsIn, canvas.Sans, canvas.Middle, atlas.AppNamePx, atlas.LeastPx)
}

// Copied says where the copy of the tastings is (FR-091).
func (p *Painter) Copied(h worded.Head, of worded.Copied) atlas.Drawn {
	s := p.head(h)
	s.Copied(of, atlas.Button{Label: "Back to my tastings", Act: atlas.Go, At: atlas.NavFirst})
	return s.Finish(h)
}
