package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// microbesShots are the pages of the microbes: the list, the one of the approved drawing and one
// with no picture and no cheeses.
func microbesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Microbes)
	add("microbes", p.Microbes(d.Head(), d.TheMicrobes(), 0))
	for name, id := range map[string]string{"microbe": "penicillium-roqueforti", "microbe-drawn": "vibrio-casei"} {
		d.SeeMicrobe(id)
		add(name, p.Microbe(d.Head(), d.TheMicrobe(), 0, ""))
	}
}
