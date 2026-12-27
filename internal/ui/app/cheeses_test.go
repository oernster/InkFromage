package app

import (
	"errors"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/reader"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) Cheeses(h worded.Head, of application.CheesesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Cheeses(h, of, page), "cheeses: %d, page %d. %s%s", len(of.Of), page, of.Said, of.None)
}

func (p drawn) Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Choose(h, of, page), "choose: %s, page %d", of.Show, page)
}

func (p drawn) Cheese(h worded.Head, of application.CheesePage, note, says string) atlas.Drawn {
	return p.Said(p.Painter.Cheese(h, of, note, says), "cheese: %s, wanted %v, %s%s", of.Name, of.Wanted, note, says)
}

func (p drawn) CheeseFigures(h worded.Head, of application.CheeseSheet, page int, says string) atlas.Drawn {
	return p.Said(p.Painter.CheeseFigures(h, of, page, says), "figures: %s, page %d, %s", of.Name, page, says)
}

// place is where a cheese stands among the atlas's.
func place(id string) int { return testkit.Sources().Cheeses.Place(id) }

// opensCheese goes from the front page to a cheese by way of the list.
func (r *rig) opensCheese(id, name string) {
	const each = 12 // cards on a page of the list in portrait
	for page := range place(id) / each {
		r.Does(atlas.Turn, page+1)
		r.Sees("cheeses: ")
	}
	r.Does(paint.OpenCheese, place(id))
	r.Sees("cheese: " + name)
}

// FR-001, FR-008, FR-020: the subject opens from its tile, turns with the tablet and leads back
// to the front page; its list turns and comes back to the cheese last looked at.
func TestTheCheesesOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cheeses)
	r.Sees("cheeses: 493, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("cheeses: 493, page 0")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("cheeses: ")
	r.opensCheese("banon", "Banon")
	r.Does(atlas.Move, 1)
	r.Sees("cheese: " + testkit.Sources().Cheeses.All()[place("banon")+1].Name)
	r.Does(atlas.Move, -1)
	r.Sees("cheese: Banon")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("cheeses: 493, page -1")
	r.Box(paint.OpenCheese, place("banon"))
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-008, FR-022, FR-023: a choice leaves the page of choices as it is, a page of countries too;
// the list they lead to says them, offers to change them where nothing fits and to clear them.
func TestTheCheesesAreChosen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cheeses)
	r.Sees("cheeses: ")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: Show the 493 cheeses, page 0")
	r.Does(paint.ChooseMilk, int(cheeses.Yak))
	r.Sees("choose: Show the 2 cheeses, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("choose: Show the 2 cheeses, page 0")
	r.Does(paint.ChooseTexture, int(cheeses.Hard))
	r.Sees("choose: ")
	r.Does(paint.ChooseTexture, int(cheeses.Hard))
	r.Sees("choose: ")
	r.Does(paint.ChooseProtected, application.IsUnfound)
	r.Sees("choose: Show the 2 cheeses")
	r.Does(paint.ChooseYours, application.IsTasted)
	r.Sees("choose: No cheese fits")
	r.Does(paint.ChooseYours, application.IsTasted)
	r.Sees("choose: ")
	r.Does(atlas.Turn, 1)
	r.Sees("choose: Show the 2 cheeses, page 1")
	r.Does(paint.ChooseLand, 0)
	r.Sees("choose: No cheese fits, page 1")
	r.Does(paint.ShowThem, 0)
	r.Sees("cheeses: 0", "No cheese fits: yak; Albania")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: No cheese fits, page 0")
	r.Does(paint.ShowThem, 0)
	r.Sees("cheeses: 0")
	r.Does(paint.ClearAll, 0)
	r.Sees("cheeses: 493")
	r.Does(paint.ToCountries, 0)
	r.Sees("countries: ")
}

// FR-008, FR-012, FR-013, FR-026, FR-032 to FR-034: a cheese is marked, says when that cannot be
// kept, leads to all its figures and back, to others beside it, to the ranking, to its article
// and to other pages.
func TestOnACheese(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cheeses)
	r.Sees("cheeses: ")
	r.opensCheese("manchego", "Manchego")
	r.Does(paint.WantToTry, 0)
	r.Sees("cheese: Manchego, wanted true")
	r.own.ToTry.Err = errors.New("the disk is full")
	r.Does(paint.WantToTry, 0)
	r.Sees("wanted true, " + application.NoteNotMarked)
	r.own.ToTry.Err = nil
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("cheese: Manchego", application.NoteNotMarked)
	r.Does(paint.ItsFigures, 0)
	r.Sees("figures: Manchego, page 0, ")
	r.Does(atlas.Turn, 1)
	r.Sees("figures: Manchego, page 1")
	r.Does(paint.BackToIt, 0)
	r.Sees("cheese: Manchego, wanted true, ")
	r.Web.Set(func(w *commonkit.Web) { w.Err = errors.New("no network") })
	r.Does(atlas.Read, 0)
	r.Sees("cheese: Manchego", reader.SaysFetching)
	r.Sees("cheese: Manchego", reader.SaysOffline)
	r.Does(paint.SeeAlso, 0)
	r.Sees("inside: Manchego, ")
	r.Does(paint.BackToIt, 0)
	r.Sees("cheese: Manchego")
	r.Does(paint.SeeAlso, 1)
	r.Sees("country Spain")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, 0)
	r.Sees("cheeses: ")
	r.Does(paint.ToRank, 0)
	r.Sees("ranked")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("cheeses: 493, page -1")
	r.Does(paint.OpenCheese, place("manchego"))
	r.Sees("cheese: Manchego")
	r.Does(paint.CompareIt, 0)
	r.Sees("beside: Manchego. ")
}

// FR-080, FR-081: "I tasted this" records a tasting and shows it; one that cannot be kept leaves
// the page as it is and says so.
func TestTastingFromACheese(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Cheeses)
	r.Sees("cheeses: ")
	r.Does(paint.OpenCheese, 0)
	r.Sees("cheese: ")
	r.own.Tastings.Err = errors.New("the disk is full")
	r.Does(paint.TasteIt, 0)
	r.Sees("cheese: ", journal.NoteNotKept)
	r.own.Tastings.Err = nil
	r.Does(paint.TasteIt, 0)
	r.Sees("notebook Abbaye de Belloc")
}
