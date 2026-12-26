// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

// adds takes a screen by its name.
type adds func(name string, of atlas.Drawn)

// Draw draws the screens over from.
func Draw(from application.Sources, own application.Own, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p, d := paint.New(g, fonts, about).Showing(pictures), application.Open(from, own, shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log)
		add := func(name string, of atlas.Drawn) {
			out = append(out, shots.Of("inkfromage", name, g.Layout, of.Frame))
		}
		add("front", p.Front(d.TheFront()))
		for _, draw := range []func(adds, *paint.Painter, *application.Desk){cheesesShots, compareShots, worldShots, makingShots, microbesShots, historyShots, tastingsShots} {
			draw(add, p, d)
		}
	}
	return out, nil
}
