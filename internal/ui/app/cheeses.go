package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/ui/paint"
)

// cheesesPainter draws the pages of the cheeses.
type cheesesPainter interface {
	Cheeses(h worded.Head, of application.CheesesPage, page int) atlas.Drawn
	Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn
	Cheese(h worded.Head, of application.CheesePage, note, says string) atlas.Drawn
	CheeseFigures(h worded.Head, of application.CheeseSheet, page int, says string) atlas.Drawn
}

func (a *pages) cheeses(p Painter, says string) atlas.Drawn {
	if of, ok := a.compared(p); ok {
		return of
	}
	h := a.desk.Head()
	switch a.desk.Page().Cheeses.View {
	case application.Choosing:
		return p.Choose(h, a.desk.TheChoices(), a.view.page)
	case application.OneCheese:
		return p.Cheese(h, a.desk.TheCheese(), a.view.note, says)
	case application.CheeseFigures:
		return p.CheeseFigures(h, a.desk.TheCheeseFigures(), a.view.page, says)
	}
	return p.Cheeses(h, a.desk.TheCheeses(), a.view.page)
}

// cheesesTap answers a tap on one of them. A choice leaves its page as it is; every other
// opens at the first page of what it leads to.
func (a *pages) cheesesTap(p Painter, s atlas.Spot, at image.Point) {
	switch s.Act {
	case paint.ChooseMilk:
		a.desk.ChooseMilk(cheeses.Milk(s.At))
		return
	case paint.ChooseTexture:
		a.desk.ChooseTexture(cheeses.Texture(s.At))
		return
	case paint.ChooseProtected:
		a.desk.ChooseProtected(s.At)
		return
	case paint.ChooseYours:
		a.desk.ChooseYours(s.At)
		return
	case paint.ChooseLand:
		a.desk.ChooseLand(s.At)
		return
	}
	a.Leave()
	here := a.desk.Page().Cheeses.Cheese
	switch s.Act {
	case paint.OpenCheese:
		a.desk.SeeCheeseAt(s.At)
	case paint.ToChoose:
		a.desk.SeeCheeses(application.Choosing)
	case paint.ToRank:
		a.desk.StartRanked()
	case paint.ToCountries:
		a.desk.SeeCountries()
	case paint.ShowThem:
		a.desk.SeeCheeses(application.AllCheeses)
	case paint.ClearAll:
		a.desk.ClearChoices()
	case paint.WantToTry:
		a.view.note = a.desk.Want(here)
	case paint.SeeAlso:
		a.desk.SeeAlso(s.At)
	case paint.ItsFigures:
		a.desk.SeeCheeses(application.CheeseFigures)
	case paint.CompareIt:
		a.desk.StartCompare(here)
	case paint.TasteIt:
		a.view.note = a.desk.Taste(here)
	case paint.BackToIt:
		a.desk.SeeCheeses(application.OneCheese)
	}
}
