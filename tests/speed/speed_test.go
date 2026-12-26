// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/internal/ui/shot"
	"inkfromage/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

// steps is how many the path has.
const steps = 20

var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}

// afresh is p with every photograph still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shot.Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"cheeses", func() { d.Show(application.Cheeses) }, func(p *paint.Painter) atlas.Drawn { return p.Cheeses(d.Head(), d.TheCheeses(), 0) }},
		{"cheeses, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Cheeses(d.Head(), d.TheCheeses(), 0) }},
		{"choosing", func() { d.SeeCheeses(application.Choosing) }, func(p *paint.Painter) atlas.Drawn { return p.Choose(d.Head(), d.TheChoices(), 0) }},
		{"a cheese", func() { d.SeeCheese("roquefort") }, func(p *paint.Painter) atlas.Drawn { return p.Cheese(d.Head(), d.TheCheese(), "", "") }},
		{"a cheese, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Cheese(d.Head(), d.TheCheese(), "", "") }},
		{"its figures", func() { d.SeeCheeses(application.CheeseFigures) }, func(p *paint.Painter) atlas.Drawn { return p.CheeseFigures(d.Head(), d.TheCheeseFigures(), 0, "") }},
		{"microbes", func() { d.Show(application.Microbes) }, func(p *paint.Painter) atlas.Drawn { return p.Microbes(d.Head(), d.TheMicrobes(), 0) }},
		{"microbe", func() { d.SeeMicrobe("propionibacterium-freudenreichii") }, func(p *paint.Painter) atlas.Drawn { return p.Microbe(d.Head(), d.TheMicrobe(), 0, "") }},
		{"history", func() { d.Show(application.History) }, func(p *paint.Painter) atlas.Drawn { return p.History(d.Head(), d.TheHistory(), 0) }},
		{"moment", func() { d.SeeMoment("roquefort-s-monopoly") }, func(p *paint.Painter) atlas.Drawn { return p.Moment(d.Head(), d.TheMoment(), "") }},
		{"steps", func() { d.Show(application.Making) }, func(p *paint.Painter) atlas.Drawn { return p.Making(d.Head(), d.TheMaking()) }},
	}
	for _, more := range [][]page{worldPages(d), tastingPages(d), comparePages(d)} {
		pages = append(pages, more...)
	}
	for at := range steps {
		pages = append(pages, page{fmt.Sprintf("step %d", at+1), func() { d.OpenStep(at) }, func(p *paint.Painter) atlas.Drawn { return p.Step(d.Head(), d.TheStep(), "") }})
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
