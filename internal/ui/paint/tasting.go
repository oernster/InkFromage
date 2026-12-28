package paint

import (
	"image"
	"strconv"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
)

// The acts of the strip over a tasting's paper. The comment beside one that needs it says what its
// At is.
const (
	Rate          = writing.Own + iota // the rating, 0 for none
	MoveDate                           // by how many days
	AskDelete                          // before anything is deleted
	DeleteTasting                      // once asked
	KeepTasting                        // once asked
)

// Tasting draws the pad of the tasting that of answers, asked each time its strip is drawn.
func (p *Painter) Tasting(of func() application.TastingPage) writing.Drawer {
	return atlas.Stripped(writing.New(p.g.Tastings.Pad, p.fonts), func(part *image.RGBA) *atlas.Sheet {
		s := p.over(p.Over(part))
		p.tasting(s, of())
		return s.Sheet
	})
}

// tasting draws the photograph, the name, the date with its arrows and the rating, else the question
// before all of it is deleted (FR-080, FR-083).
func (p *Painter) tasting(s *sheet, of application.TastingPage) {
	const askMost, toFit = 3, 34
	g := p.g.Tastings.Strip
	s.Photographs(p.photographs, true, false, s.shown(of.TastingLine, g.Photo, g.Yours))
	if of.Asks != "" {
		s.Passage(of.Asks, image.Pt(g.Asks.X, g.Asks.TitleY), g.Asks.Room, askMost)
		s.Choice(g.Yes, "Delete it", false, atlas.Act(DeleteTasting), 0)
		s.Choice(g.No, "No", false, atlas.Act(KeepTasting), 0)
		return
	}
	s.Shrunk(of.Name, image.Pt(g.Name.X, g.Name.TitleY), g.Name.Room, canvas.SerifBold, canvas.Start, atlas.NamePx, toFit)
	s.Arrow(g.Earlier, -1, true, atlas.Act(MoveDate), -1)
	s.Label(of.Date, image.Pt(g.Date.X, g.Date.TitleY), g.Date.Room, atlas.LabelPx, canvas.Sans, canvas.Middle)
	s.Arrow(g.Later, 1, true, atlas.Act(MoveDate), 1)
	s.Label("Your rating", g.Rating, g.Rates[0].Max.X-g.Rating.X, atlas.SmallPx, canvas.Sans, canvas.Start)
	for i, r := range g.Rates {
		label := "None"
		if i > 0 {
			label = strconv.Itoa(i)
		}
		s.Choice(r, label, i == of.Rating, atlas.Act(Rate), i)
	}
	s.Choice(g.Delete, "Delete", false, atlas.Act(AskDelete), 0)
}
