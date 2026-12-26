package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// historyPainter draws the pages of the history.
type historyPainter interface {
	History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn
	Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn
}

func (a *pages) history(p Painter, says string) atlas.Drawn {
	if a.desk.Page().History.View == application.OneMoment {
		return p.Moment(a.desk.Head(), a.desk.TheMoment(), says)
	}
	return p.History(a.desk.Head(), a.desk.TheHistory(), a.view.page)
}

// historyTap answers a tap on one of them. What it leads to opens at its first page; the
// list about a moment at the page that has it.
func (a *pages) historyTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.OpenMoment:
		a.desk.SeeMomentAt(s.At)
	case paint.MomentsAbout:
		a.desk.SeeAround(s.At)
		a.Turn(loop.LastLookedAt)
	case paint.ChoosePart:
		a.desk.ChoosePart(s.At)
	case paint.MomentCheese:
		a.desk.CheeseOfMoment()
	}
}
