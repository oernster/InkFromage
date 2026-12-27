package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/ui/paint"
)

// comparePainter draws the cheeses side by side and ranked.
type comparePainter interface {
	Compare(h worded.Head, of application.ComparePage) atlas.Drawn
	Pick(h worded.Head, of application.PickPage) atlas.Drawn
	Ranked(h worded.Head, of application.RankedPage) atlas.Drawn
	Inside(h worded.Head, of application.InsidePage) atlas.Drawn
}

// compared draws the one of these pages that is showing; false for any other of the cheeses.
func (a *pages) compared(p Painter) (atlas.Drawn, bool) {
	switch h := a.desk.Head(); a.desk.Page().Cheeses.View {
	case application.SideBySide:
		return p.Compare(h, a.desk.TheCompare()), true
	case application.PickCheese:
		of := a.desk.ThePick()
		of.Page = max(0, a.view.page)
		return p.Pick(h, of), true
	case application.RankedCheeses:
		of := a.desk.TheRanked()
		of.Page = a.view.page
		return p.Ranked(h, of), true
	case application.RankedInside:
		of := a.desk.TheRankedInside()
		of.Page = a.view.page
		return p.Ranked(h, of), true
	case application.InsideCheese:
		return p.Inside(h, a.desk.TheInside()), true
	}
	return atlas.Drawn{}, false
}

// compareTap answers a tap on the cheeses side by side or on the cheese of the day. What it
// leads to opens at its first page.
func (a *pages) compareTap(p Painter, s atlas.Spot, at image.Point) {
	a.Leave()
	switch s.Act {
	case paint.TapCompared:
		a.desk.TapCompared(s.At)
	case paint.AddCompared:
		a.desk.AddCompared()
	case paint.ChangeOne:
		a.desk.AskCompared(application.WhichChanges)
	case paint.TakeOneOut:
		a.desk.AskCompared(application.WhichGoes)
	case paint.BackToCompare:
		a.desk.BackToCompare()
	case paint.PickCompared:
		a.desk.PickCompared(s.At)
	case paint.SeeDay:
		a.desk.SeeCheese(a.desk.Cheeses.All()[s.At].ID)
	default:
		a.rankedTap(p, s, at)
	}
}

// rankedTap answers a tap on a ranking or on what is in a cheese.
func (a *pages) rankedTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.StartRanked:
		a.desk.StartRanked()
	case paint.RankBy:
		a.desk.RankBy(cheeses.Field(s.At))
	case paint.TurnRanked:
		a.desk.TurnRanked()
	case paint.MoreFoods:
		a.desk.MoreFoods()
	case paint.RankInside:
		a.desk.RankInside()
	case paint.RankByPart:
		a.desk.RankByPart(s.At)
	case paint.OtherRanking:
		a.desk.OtherRanking()
	case paint.SeeRanked:
		a.desk.SeeCheese(a.desk.Cheeses.All()[s.At].ID)
	}
}
