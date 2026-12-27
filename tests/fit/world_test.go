package fit

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// rooms are those the pages of the world have for their maps.
func rooms(r rig) (world, country application.MapRoom) {
	at := r.p.Geometry().World
	return application.MapRoom{Map: at.Map.Size(), Above: at.Above.Size()}, application.MapRoom{Map: at.Near.Size()}
}

// FR-040, FR-041: the map holds its words at every step from the whole world in.
func TestTheWorldFits(t *testing.T) {
	over(t, func(r rig) {
		room, _ := rooms(r)
		r.Show(application.World)
		for step := 0; ; step++ {
			of := r.TheWorld(room)
			r.Letters("the map", of.Words)
			r.Fits(fmt.Sprintf("the map, step %d", step), r.p.World(r.Head(), of))
			if !of.Closer {
				return
			}
			r.ZoomMap(1, room)
		}
	})
}

// FR-042 to FR-045: the list and every country opened from it, with every page of its
// cheeses, all of its marks on the map and the cheeses of each mark, hold their words.
func TestEveryCountryFits(t *testing.T) {
	over(t, func(r rig) {
		_, room := rooms(r)
		r.SeeCountries()
		r.EachPage("the countries", func(page int) atlas.Drawn { return r.p.Countries(r.Head(), r.TheCountries(), page) })
		for _, c := range r.TheCountries() {
			r.OpenCountry(c.At)
			of, h := r.TheCountry(room), r.Head()
			r.Letters(c.Name, h.Title)
			for _, row := range of.Rows {
				r.Letters(c.Name, row.Name)
			}
			if h.Title != c.Name || len(of.Rows) != c.Count {
				r.Errorf("%s opens %s with %d cheeses", c.Name, h.Title, len(of.Rows))
			}
			r.EachPage(c.Name, func(page int) atlas.Drawn { return r.p.Country(h, of, page) })
			for i, m := range of.Marks {
				if !m.Shown {
					r.Errorf("%s: mark %d is off the map", c.Name, m.Number)
				}
				for _, o := range of.Marks[:i] {
					if max(m.X-o.X, o.X-m.X, m.Y-o.Y, o.Y-m.Y) < application.MapMarkWide {
						r.Errorf("%s: marks %d and %d lie over each other", c.Name, o.Number, m.Number)
					}
				}
				if m.Cheeses == 1 {
					continue
				}
				r.TapCountry(image.Pt(m.X, m.Y), of)
				some := r.TheCountry(room)
				if len(some.Rows) != m.Cheeses {
					r.Errorf("%s: mark %d lists %d cheeses of %d", c.Name, m.Number, len(some.Rows), m.Cheeses)
				}
				r.EachPage(some.Count, func(page int) atlas.Drawn { return r.p.Country(h, some, page) })
				r.EveryCheese()
			}
		}
	})
}

// FR-047: a button that leads nowhere closer does not answer; at the widest the one to the world
// stands in the place of the one for wider and every word fits.
func TestTheMapStopsAtItsEnds(t *testing.T) {
	over(t, func(r rig) {
		_, room := rooms(r)
		r.SeeCountry("MT")
		for range 9 {
			r.ZoomMap(1, room)
		}
		for _, s := range r.p.Country(r.Head(), r.TheCountry(room), 0).Spots {
			if s.Act == paint.ZoomMap && s.At > 0 {
				r.Error("the closest map goes closer")
			}
		}
		for _, c := range r.TheCountries() {
			r.OpenCountry(c.At)
			for r.TheCountry(room).Wider {
				r.ZoomMap(-1, room)
			}
			drawn, worlds := r.p.Country(r.Head(), r.TheCountry(room), 0), 0
			r.Fits(c.Name+" at its widest", drawn)
			for _, s := range drawn.Spots {
				if s.Act == paint.ToWorld {
					worlds++
				}
				if s.Act == paint.ZoomMap && s.At < 0 {
					r.Errorf("%s: the widest map goes wider", c.Name)
				}
			}
			if worlds != 1 {
				r.Errorf("%s: %d buttons lead to the world", c.Name, worlds)
			}
		}
	})
}
