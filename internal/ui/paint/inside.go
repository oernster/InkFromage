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

// Inside draws what 100 g of a cheese holds, a column for each food (FR-092).
func (p *Painter) Inside(h worded.Head, of application.InsidePage) atlas.Drawn {
	const (
		titlePx            = 52
		whiteStep, noteTo  = 44, 40
		whiteLines, noteIn = 4, 2
		within, ruleDown   = 30, 14
		inside             = 12 // between two columns
	)
	s, at := p.head(h), p.g.Inside
	s.Label("What is in 100 g", image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	s.Label(of.Where, image.Pt(at.Title.X+at.Title.Room, at.Title.TitleY), at.Title.Room/2, atlas.SmallPx, canvas.Sans, canvas.End)
	s.Para(of.White, image.Pt(at.White.X, at.White.TitleY), at.White.Room, whiteLines, atlas.AxisPx, whiteStep)
	y := at.Rows
	for _, r := range of.Rows {
		if r.Within {
			s.Shrunk(r.Name, image.Pt(at.Names.X+within, y), at.Names.Room-within+inside+inside, canvas.Sans, canvas.Start, atlas.AxisPx, atlas.LeastPx)
		} else {
			s.Label(r.Name, image.Pt(at.Names.X, y), at.Names.Room, atlas.KeyPx, canvas.Sans, canvas.Start)
		}
		s.Ruled(at.Title.X, at.Title.X+at.Title.Room, y+ruleDown)
		y += at.Step
	}
	for i, r := range atlas.Grid(at.Columns, len(of.Columns), 1, inside) {
		s.insideColumn(of.Columns[i], r)
	}
	if end := s.Para(of.Note, image.Pt(at.Title.X, y+at.NoteDown), at.Title.Room, noteIn, atlas.AxisPx, noteTo); end-noteTo > s.g.End() {
		s.Cut = append(s.Cut, of.Note)
	}
	strip := s.g.Along(2)
	if of.More {
		strip = s.g.Along(3)
		s.Pressed(strip[1:], atlas.Button{Label: "More foods", Act: MoreFoods})
	}
	s.Press(strip[0], BackToIt, 0, "Back to "+of.Name, "Back")
	s.Pressed(strip[len(strip)-1:], atlas.Button{Label: "Sort cheeses", Act: RankInside})
	return s.Finish(h)
}

// insideColumn draws one food: whose it is, its layers and its values under those.
func (s *sheet) insideColumn(of application.InsideColumn, r image.Rectangle) {
	const foodStep, foodLines, air, least = 38, 2, 24, 34 // least is the lowest layer with words in it
	at := s.g.Inside
	s.Shrunk(of.Land, image.Pt(r.Min.X, at.LandY), r.Dx()-air, canvas.SansBold, canvas.Start, atlas.LabelPx, atlas.LeastPx)
	lines, px := s.InLines(of.Food, r.Dx(), atlas.AppNamePx, atlas.LeastPx, foodLines)
	for i, l := range lines {
		s.Label(l, image.Pt(r.Min.X, at.FoodY+i*foodStep), r.Dx(), px, canvas.Sans, canvas.Start)
	}
	top, held, mid := at.Layers, 0.0, r.Min.X+r.Dx()/2
	for i, l := range of.Layers {
		held += l.Part
		foot := at.Layers + int(held*float64(at.Tall))
		box := image.Rect(r.Min.X, top, r.Max.X, foot)
		if foot > top {
			s.Fill(box, theme.Layers[i])
			s.Outline(box, thin, theme.Black)
		}
		if box.Dy() >= least {
			px := s.Fitting(l.Words, r.Dx()-air, canvas.SansBold, min(atlas.KeyPx, max(atlas.LeastPx, box.Dy()-air)), atlas.LeastPx)
			s.Label(l.Words, image.Pt(mid, top+box.Dy()/2+screens.LabelDrop(px)), r.Dx()-air, px, canvas.SansBold, canvas.Middle)
		}
		top = foot
	}
	s.Outline(image.Rect(r.Min.X, at.Layers, r.Max.X, at.Layers+at.Tall), screens.ButtonEdge, theme.Black)
	for i, c := range of.Cells {
		st := canvas.SansBold
		if !c.Given {
			st = canvas.Sans
		}
		s.Shrunk(c.Words, image.Pt(mid, at.Rows+i*at.Step), r.Dx(), st, canvas.Middle, atlas.KeyPx, atlas.LeastPx)
	}
}
