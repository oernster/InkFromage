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
	add("country", p.Country(d.Head(), d.TheCountry(application.MapRoom{Map: g.Near.Size()}), 0))
	d.SeeCountries()
	add("countries", p.Countries(d.Head(), d.TheCountries(), 0))
}
