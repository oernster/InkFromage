package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// microbesPainter draws the pages of the microbes.
type microbesPainter interface {
	Microbes(h worded.Head, of application.MicrobesPage, page int) atlas.Drawn
	Microbe(h worded.Head, of application.MicrobePage, page int, says string) atlas.Drawn
}

func (a *pages) microbes(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Microbes.View == application.OneMicrobe {
		return p.Microbe(a.desk.Head(), a.desk.TheMicrobe(), a.view.page, says)
	}
	return p.Microbes(a.desk.Head(), a.desk.TheMicrobes(), a.view.page)
}

// microbesTap answers a tap on one of them. What it leads to opens at its first page.
func (a *pages) microbesTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.OpenMicrobe:
		a.desk.SeeMicrobeAt(s.At)
	case paint.MicrobeCheese:
		a.desk.CheeseOfMicrobe(s.At)
	case paint.MicrobeStep:
		a.desk.StepOfMicrobe(s.At)
	}
}
