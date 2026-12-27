package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// Ranked draws a page of the cheeses by one figure, with a bar for each (FR-033).
func (p *Painter) Ranked(h worded.Head, of application.RankedPage) atlas.Drawn {
	const inside, countPx = 4, 36
	s, at := p.head(h), p.g.Ranked
	choices, act := at.Choices, RankBy
	if of.InTable {
		choices, act = at.Parts, RankByPart
	}
	for i, c := range of.Choices {
		s.Choice(choices[i], c.Label, c.On, act, c.At)
	}
	if of.Other != "" {
		s.Choice(at.Other, of.Other, false, OtherRanking, 0)
	}
	s.Shrunk(of.Heading, image.Pt(at.Heading.X, at.Heading.TitleY), at.Heading.Room, canvas.SansBold, canvas.Start, atlas.FigurePx, atlas.LeastPx)
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), of.Page, of.Chosen)
	rows := of.Rows[turn.From:turn.To]
	shown := make([]atlas.Shown, len(rows))
	for i, row := range rows {
		r := at.Rows[i]
		shown[i] = atlas.Shown{Key: row.ID, Held: row.Held, Box: image.Rect(r.Min.X, r.Min.Y+inside, r.Min.X+at.Photo, r.Max.Y-inside), Otherwise: s.withoutPhotograph}
	}
	s.Photographs(p.photographs, true, false, shown...)
	for i, row := range rows {
		s.rankedRow(row, at.Rows[i])
	}
	s.Shrunk(of.Left, image.Pt(at.Left.X, at.Left.TitleY), at.Left.Room, canvas.Sans, canvas.Start, countPx, atlas.LeastPx)
	s.Turning(turn, atlas.Button{Label: of.Turn, Act: TurnRanked})
	return s.Finish(h)
}

// rankedRow is a cheese's name, its bar and its figure after that.
func (s *sheet) rankedRow(row application.RankedRow, r image.Rectangle) {
	const barIn, after, nameEnd, short = 14, 16, 14, 4 // short is the bar of the least of all
	at := s.g.Ranked
	mid := r.Min.Y + r.Dy()/2
	s.InTwo(row.Name, image.Pt(r.Min.X+at.NameIn, mid), at.BarIn-at.NameIn-nameEnd, atlas.LabelPx, canvas.SansBold, canvas.Start)
	x := r.Min.X + at.BarIn
	end := x + max(short, int(row.Part*float64(r.Max.X-at.Value-x)))
	bar := image.Rect(x, r.Min.Y+barIn, end, r.Max.Y-barIn)
	s.Fill(bar, theme.Black)
	if in := bar.Inset(screens.ButtonEdge); in.Dx() > 0 {
		s.Fill(in, theme.Ranked)
	}
	px := s.Fitting(row.Value, r.Max.X-end-after, canvas.SansBold, atlas.KeyPx, atlas.LeastPx)
	s.Label(row.Value, image.Pt(end+after, mid+screens.LabelDrop(px)), r.Max.X-end-after, px, canvas.SansBold, canvas.Start)
	s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
	s.Spot(r, SeeRanked, row.At)
}
