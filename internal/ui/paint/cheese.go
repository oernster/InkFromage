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

// Cheese draws one cheese (FR-025). note is what could not be done on it and says what came of
// asking for its article, each empty for nothing.
func (p *Painter) Cheese(h worded.Head, of application.CheesePage, note, says string) atlas.Drawn {
	const (
		notePx, noteStep, noteLines = atlas.AxisPx, 42, 4
		noteUnder, wordsUnder       = 30, 62 // from what is over each
		alsoPx, warnLines           = 36, 1
		tasteAside                  = 30 // what its label leaves free
		wordsAlone                  = 22 // lower than the note would be
	)
	s, at := p.head(h), p.g.Cheeses.One
	of = p.LegibleCheese(of)
	s.Credited(p.photographs, s.photo(of.ID, of.Held, image.Rectangle{}), of.Credit, at.Photo)
	s.landed(of)
	facts := at.Facts
	s.Rows(of.Rows, facts.Column, facts.TitleY, at.Step, facts.Foot, facts.Px)
	y := at.NoteY
	if y == 0 {
		y = facts.Foot + noteUnder
	}
	if of.Told != "" {
		y = s.Para(of.Told, image.Pt(at.Words.X, y), at.Words.Room, noteLines, notePx, noteStep) + wordsUnder - noteStep
	} else {
		y += wordsAlone
	}
	words := at.Words
	words.TitleY = y
	s.Passages(of.Words, 1, words)
	if len(of.Also) > 0 {
		s.Label("See also", image.Pt(at.Words.X, at.AlsoY), at.Words.Room, alsoPx, canvas.SansBold, canvas.Start)
	}
	for i, w := range of.Also {
		s.way(at.Also[i], w, i)
	}
	if note != "" {
		s.Warn(note, image.Pt(at.Beside.X, at.Beside.TitleY), at.Beside.Room, warnLines)
	}
	taste := atlas.Button{Label: "I tasted this", Act: TasteIt}
	buttons := []atlas.Button{{Label: "All its figures", Act: ItsFigures}, {Label: compareLabel, Act: CompareIt}, taste}
	s.Stepped(buttons, says)
	_, _, strip := s.g.Stepped(len(buttons) + 1)
	screens.ButtonOn(s.Canvas, strip[len(buttons)-1], taste.Label, s.Fitting(taste.Label, strip[len(buttons)-1].Dx()-tasteAside, canvas.SansBold, atlas.LongPx, atlas.LeastPx))
	return s.Finish(h)
}

// landed draws where a cheese is from, what it is where that has to be said and the button that
// marks it as one to try (FR-034).
func (s *sheet) landed(of application.CheesePage) {
	const (
		largest, least, under = 52, atlas.SmallPx, 48
		step, most            = 56, 3
		markDown              = 38 // from the last of the words over it
		waits                 = "Marked cheeses wait under Tastings."
		waitsDown, waitsStep  = 44, 40
		waitsLines            = 2
	)
	at := s.g.Cheeses.One
	title := at.Title
	place := image.Pt(title.X, title.TitleY)
	label := "Want to try"
	if s.g.Wide() {
		if one := joined(of.Lands, of.Region); of.Kind == "" && s.WidthOf(one, least, canvas.SansBold) <= title.Room {
			s.Shrunk(one, place, title.Room, canvas.SansBold, canvas.Start, largest, least)
		} else {
			s.InTwo(of.Lands, image.Pt(place.X, place.Y-under*2/3), title.Room, atlas.LongPx, canvas.SansBold, canvas.Start)
			second := joined(of.Kind, of.Region)
			if s.WidthOf(second, atlas.LeastPx, canvas.Sans) > title.Room {
				if second = of.Kind; second == "" {
					second = regionBelow
				}
			}
			s.Shrunk(second, image.Pt(place.X, place.Y+under*2/3), title.Room, canvas.Sans, canvas.Start, atlas.SmallPx, atlas.LeastPx)
		}
		s.Choice(at.Mark, label, of.Wanted, WantToTry, 0)
		return
	}
	lines := s.Broken(of.Lands, title.Room, largest, canvas.SansBold)
	for _, l := range lines {
		s.Label(l, place, title.Room, largest, canvas.SansBold, canvas.Start)
		place.Y += step
	}
	for _, words := range []string{of.Region, of.Kind} {
		if words == "" {
			continue
		}
		if len(s.Broken(words, title.Room, atlas.SmallPx, canvas.Sans)) > most {
			words = regionBelow
		}
		place.Y = s.Para(words, place, title.Room, most, atlas.SmallPx, under)
	}
	mark := at.Mark.Add(image.Pt(0, place.Y-step+markDown))
	s.Choice(mark, label, of.Wanted, WantToTry, 0)
	if last := s.Para(waits, image.Pt(title.X, mark.Max.Y+waitsDown), title.Room, waitsLines, atlas.AxisPx, waitsStep); last > at.Facts.TitleY {
		s.Cut = append(s.Cut, "what stands beside the photograph")
	}
}

// regionBelow stands for a region with more words than there is room for.
const regionBelow = "Region: see all its figures"

func joined(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + ", " + b
}

// way draws the button to another page by its name, in short where that has no room.
func (s *sheet) way(r image.Rectangle, w application.Way, at int) {
	const inside, onward, wide = 20, 44, 12 // onward is what the sign that it leads on takes
	room, y := r.Dx()-inside-onward, r.Min.Y+r.Dy()/2
	label := w.Name
	if s.WidthOf(label, atlas.KeyPx, canvas.Sans) > room {
		label = w.Short
	}
	s.Card(r)
	s.InTwo(label, image.Pt(r.Min.X+inside, y), room, atlas.SmallPx, canvas.Sans, canvas.Start)
	tip := r.Max.X - inside
	for _, end := range []int{-wide, wide} {
		s.Line(float64(tip-wide), float64(y+end), float64(tip), float64(y), atlas.SignStroke, theme.Black)
	}
	s.Spot(r, SeeAlso, at)
}

// CheeseFigures draws a page of every figure of a cheese (FR-026).
func (p *Painter) CheeseFigures(h worded.Head, of application.CheeseSheet, page int, says string) atlas.Drawn {
	const step, says3 = 58, 370 // says3 is the room for what comes of asking for an article
	s := p.head(h)
	of = p.LegibleSheet(of)
	pages := s.Grouped(of.Groups, p.g.Cheeses.Figures, s.g.End(), step, page)
	strip := s.g.Along(3)
	if pages > 1 {
		s.Pager(page, pages)
		rest := s.g.Pager.Rest
		last := rest
		last.Min.X = last.Max.X - says3
		strip = append(atlas.Row(rest.Min.X, rest.Min.Y, last.Min.X-atlas.Between-rest.Min.X, rest.Dy(), 2), last)
	}
	s.Press(strip[0], BackToIt, 0, "Back to "+of.Name, "Back")
	s.Pressed(strip[1:2], atlas.Button{Label: compareLabel, Act: CompareIt})
	s.ReadIt(strip[2], says)
	return s.Finish(h)
}
