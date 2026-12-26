package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/past"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn {
	return p.Said(p.Painter.History(h, of, page), "history: %d moments, page %d", len(of.Rows), page)
}

func (p drawn) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "moment: %s", h.Title)
}

// momentAt is the place of a moment among them all.
func momentAt(id string) int {
	return slices.IndexFunc(testkit.Sources().Past.Moments(), func(m past.Moment) bool { return m.ID == id })
}

// FR-001, FR-008, FR-070: the subject opens from its tile, shows a part of the world and turns
// with the tablet; a row opens its moment.
func TestTheHistoryOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	r.Sees("history: 87 moments, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("history: 87 moments, page 1")
	const africa = 1
	r.Does(paint.ChoosePart, africa)
	r.Sees("history: 3 moments, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("history: 3 moments, page 0")
	r.Does(paint.OpenMoment, momentAt("egyptian-tomb-murals"))
	r.Sees("moment: Egyptian tomb murals")
	r.Does(atlas.Move, 1)
	r.Sees("moment: Cheese of Saqqara") // the next of Africa
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("history: 3 moments, page -1")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

func isMonopoly(f worded.Findable[application.Page]) bool {
	return f.Page.History.Moment == "roquefort-s-monopoly"
}

// FR-072: a moment leads to its cheese and by its line to another; where many stand near each
// other the line leads to the list about them.
func TestWhereAMomentLeads(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	r.Sees("history: ")
	r.Does(paint.OpenMoment, 0)
	r.Sees("moment: Dairying at Barc")
	r.Does(paint.OpenMoment, momentAt("curd-vessels-of-slawecinek"))
	r.Sees("moment: Curd vessels")
	late := len(testkit.Sources().Past.Moments()) - 1
	for ; late > 0; late-- {
		if _, crowd := r.Places.Page.Has(paint.MomentsAbout, late); crowd {
			break
		}
	}
	r.Does(paint.MomentsAbout, late)
	r.Sees("history: 87 moments, page -1")
	r.Does(paint.OpenMoment, late) // the page has it
	r.Sees("moment: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("history: ")
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees("find")
	board := layout.Portrait.Lists.Keys
	r.Types(board, "monopol")
	r.Key(board, "y", keys.Typing)
	r.Sees("Roquefort's monopoly")
	r.Does(atlas.Look, slices.IndexFunc(application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log).Things(), isMonopoly))
	r.Sees("moment: Roquefort's monopoly")
	r.Does(paint.MomentCheese, 0)
	r.Sees("cheese: Roquefort")
}
