package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// compareShots are the cheeses side by side as their drawing has them, one of them being
// changed, the names to pick from and the ranking.
func compareShots(add adds, p *paint.Painter, d *application.Desk) {
	for _, id := range []string{"stilton", "roquefort", "gorgonzola"} {
		d.StartCompare(id)
	}
	add("compare", p.Compare(d.Head(), d.TheCompare()))
	d.AskCompared(application.WhichChanges)
	add("compare-change", p.Compare(d.Head(), d.TheCompare()))
	d.TapCompared(1)
	add("compare-pick", p.Pick(d.Head(), d.ThePick()))
	d.StartRanked()
	add("ranked", p.Ranked(d.Head(), d.TheRanked()))
}
