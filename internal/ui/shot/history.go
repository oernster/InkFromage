package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// historyShots are the pages of the history: the part of the list the approved drawing has, its
// moment, one about no cheese and a legend with no date.
func historyShots(add adds, p *paint.Painter, d *application.Desk) {
	const third = 2 // the page with 1022 on it
	d.Show(application.History)
	add("history", p.History(d.Head(), d.TheHistory(), third))
	for name, id := range map[string]string{"moment": "roquefort-s-monopoly", "moment-alone": "cheese-of-saqqara", "moment-legend": "the-shepherd-of-roquefort"} {
		d.SeeMoment(id)
		add(name, p.Moment(d.Head(), d.TheMoment(), ""))
	}
}
