// Package app is the atlas's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkFromage hit a problem"

// Painter draws the atlas's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	cheesesPainter
	comparePainter
	worldPainter
	makingPainter
	microbesPainter
	historyPainter
	tastingsPainter
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// view is what is showing with all it needs to be drawn again as it was left:
// the page of a list, what could not be done on the page and a tasting being named.
type view struct {
	page     int
	note     string
	tastings tastingsView
}

// pages are the atlas's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page = page }
func (a *pages) Leave()        { a.view = view{} }

// Page is what is showing, drawn; says is what came of asking for its article.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p := a.painters.For(l)
	switch a.desk.Page().Subject {
	case application.Cheeses:
		return a.cheeses(p, says)
	case application.World:
		return a.world(p, says)
	case application.Making:
		return a.making(p, says)
	case application.Microbes:
		return a.microbes(p, says)
	case application.History:
		return a.history(p, says)
	case application.Tastings:
		return a.tastings(p, says)
	}
	return p.Front(a.desk.TheFront())
}

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p := a.painters.For(l)
	switch s.Act.Block() {
	case paint.CheesesActs:
		a.cheesesTap(p, s, at)
	case paint.WorldActs:
		a.worldTap(p, s, at)
	case paint.MakingActs:
		a.makingTap(p, s, at)
	case paint.MicrobesActs:
		a.microbesTap(p, s, at)
	case paint.HistoryActs:
		a.historyTap(p, s, at)
	case paint.TastingsActs:
		a.tastingsTap(p, s, at)
	case paint.CompareActs:
		a.compareTap(p, s, at)
	}
}
