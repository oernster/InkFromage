package speed

import (
	"log"

	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/ui/paint"
)

// comparePages are the cheeses side by side, those to pick from and the ranking over the real
// photographs; afresh is the first time a page is shown, none of them read yet.
func comparePages(d *application.Desk) []page {
	afresh := func(p *paint.Painter) *paint.Painter {
		return p.Showing(atlas.Pictures{Read: packed.Picture, Log: log.Default()})
	}
	beside := func() {
		for _, id := range []string{"stilton", "roquefort", "gorgonzola"} {
			d.StartCompare(id)
		}
	}
	return []page{
		{"front-afresh", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"compare-afresh", beside, func(p *paint.Painter) atlas.Drawn { return afresh(p).Compare(d.Head(), d.TheCompare()) }},
		{"compare-pick", d.AddCompared, func(p *paint.Painter) atlas.Drawn { return p.Pick(d.Head(), d.ThePick()) }},
		{"ranked-afresh", d.StartRanked, func(p *paint.Painter) atlas.Drawn { return afresh(p).Ranked(d.Head(), d.TheRanked()) }},
		{"inside", func() { d.SeeInside("roquefort") }, func(p *paint.Painter) atlas.Drawn { return p.Inside(d.Head(), d.TheInside()) }},
		{"ranked-inside-afresh", d.RankInside, func(p *paint.Painter) atlas.Drawn { return afresh(p).Ranked(d.Head(), d.TheRankedInside()) }},
	}
}
