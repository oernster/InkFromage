package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// makingShots are the pages of the making: the path and the step the drawings show.
func makingShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Making)
	add("steps", p.Making(d.Head(), d.TheMaking()))
	d.SeeStep("eyes")
	add("step", p.Step(d.Head(), d.TheStep(), ""))
}
