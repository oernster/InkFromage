package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

func (p drawn) Making(h worded.Head, of application.MakingPage) atlas.Drawn {
	return p.Said(p.Painter.Making(h, of), "making: %d stages", len(of.Stages))
}

func (p drawn) Step(h worded.Head, of application.StepPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Step(h, of, says), "step: %s, chart %d of %d", h.Title, of.Chart, of.Charts)
}

// eyes is the place of the eyes on the path.
const eyes = 14

// FR-001, FR-008, FR-050: the path opens from its tile, turns with the tablet and leads back
// to the front page; a tap on a step opens it.
func TestThePathOpensItsSteps(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Making)
	r.Sees("making: 4 stages")
	r.Does(paint.OpenStep, 0)
	r.Sees("step: Milk, chart 0 of 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("making: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("making: ")
	r.Does(paint.OpenStep, eyes)
	r.Sees("step: Eyes, chart 1 of ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-051, FR-052: a step's page shows its next chart, keeps it when the tablet turns, leads to
// the steps beside it and to a cheese.
func TestAStepLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Making)
	r.Sees("making: ")
	r.Does(paint.OpenStep, eyes)
	r.Sees("step: Eyes, chart 1 of ")
	r.Does(paint.NextChart, 0)
	r.Sees("step: Eyes, chart 2 of ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("step: Eyes, chart 2 of ")
	r.Does(atlas.Move, 1)
	r.Sees("step: Water it can use, chart 1 of ")
	r.Does(atlas.Move, -1)
	r.Sees("step: Eyes, chart 1 of ")
	r.Does(paint.FollowStep, 0)
	r.Sees("cheese: ")
}
