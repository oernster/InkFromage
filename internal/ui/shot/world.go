package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// worldShots are the pages of the world.
func worldShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.World)
	g := p.Geometry().World
	room := application.MapRoom{Map: g.Map.Size(), Above: g.Above.Size()}
	add("world", p.World(d.Head(), d.TheWorld(room)))
	d.ToEurope()
	add("world-europe", p.World(d.Head(), d.TheWorld(room)))
	d.SeeCountry("FR") // the country that was drawn
	near := application.MapRoom{Map: g.Near.Size()}
	add("country", p.Country(d.Head(), d.TheCountry(near), 0))
	d.SeeCountry("DE") // several cheeses at one number on its widest map
	for d.TheCountry(near).Wider {
		d.ZoomMap(-1, near)
	}
	add("country-widest", p.Country(d.Head(), d.TheCountry(near), 0))
	d.SeeCountries()
	add("countries", p.Countries(d.Head(), d.TheCountries(), 0))
}
