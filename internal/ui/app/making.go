package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// makingPainter draws the pages of the making.
type makingPainter interface {
	Making(h worded.Head, of application.MakingPage) atlas.Drawn
	Step(h worded.Head, of application.StepPage, says string) atlas.Drawn
}

func (a *pages) making(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Making.View == application.OneStep {
		return p.Step(a.desk.Head(), a.desk.TheStep(), says)
	}
	return p.Making(a.desk.Head(), a.desk.TheMaking())
}

// makingTap answers a tap on one of them.
func (a *pages) makingTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.OpenStep:
		a.desk.OpenStep(s.At)
	case paint.NextChart:
		a.desk.NextChart()
	case paint.FollowStep:
		a.desk.FollowStep(s.At)
	}
}
