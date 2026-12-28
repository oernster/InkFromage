// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what every atlas shares, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front    []atlas.FrontTile
	Day      Day
	Cheeses  Cheeses
	Compare  Compare
	Ranked   Ranked
	Inside   Inside
	Passport Passport
	World    World
	Making   Making
	Microbes Microbes
	History  History
	Tastings Tastings
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	g.day()
	g.Front = g.SixBeside()
	g.cheeses()
	g.compare()
	g.ranked()
	g.inside()
	g.passport()
	g.world()
	g.making()
	g.microbes()
	g.history()
	g.tastings()
	return g
}
