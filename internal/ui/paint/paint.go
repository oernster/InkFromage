// Package paint draws the atlas's own frames in one layout, each with the places
// on it that answer a tap, so that what is drawn and what answers cannot differ.
// The frames every atlas has are the shared painter's, which this one embeds. It
// places what the application worded; it words nothing itself but its own
// buttons and the labels of its drawings.
package paint

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/ui/layout"
)

// Credits are what About says the atlas ships from others (FR-003).
var Credits = []screens.Credit{
	{Project: "Cheeses, steps, microbes and history: Wikipedia", Terms: "CC BY-SA 4.0"},
	{Project: "Protected names: European Union, eAmbrosia", Terms: "CC BY 4.0"},
	{Project: "Protected names: UK public sector information", Terms: "Open Government Licence v3.0"},
	{Project: "What is in a cheese: national tables of foods", Terms: "Each named with its licence under its figures"},
	{Project: "Photographs: Wikimedia Commons and open papers", Terms: "Credited under each"},
	{Project: "Places: Wikidata and Natural Earth", Terms: "Public domain"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	*atlas.Painter
	g           layout.Geometry
	fonts       *canvas.Fonts
	photographs *atlas.Photographs // nil where there are none to show
	has         func(rune) bool    // the letters the fonts have
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About) *Painter {
	return &Painter{Painter: atlas.New(g.Geometry, fonts, about, firsts), g: g, fonts: fonts, has: atlas.Has(fonts)}
}

// Showing is p with photographs to show; they are read when they are first shown.
func (p *Painter) Showing(from atlas.Pictures) *Painter {
	p.photographs = atlas.NewPhotographs(from)
	return p
}

// Geometry is where everything sits.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// sheet is a frame being drawn.
type sheet struct {
	*atlas.Sheet
	g layout.Geometry
}

func (p *Painter) over(s *atlas.Sheet) *sheet { return &sheet{Sheet: s, g: p.g} }

// head is a page with its icon, its title over the app's name and the word for its
// kind of figure (FR-002).
func (p *Painter) head(of worded.Head) *sheet { return p.over(p.Head(of)) }
