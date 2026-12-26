package speed

import (
	"fmt"

	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

// worldPages are the map at each of its steps, three large countries and the list of all.
func worldPages(d *application.Desk) (all []page) {
	world := func(p *paint.Painter) atlas.Drawn {
		at := p.Geometry().World
		return p.World(d.Head(), d.TheWorld(application.MapRoom{Map: at.Map.Size(), Above: at.Above.Size()}))
	}
	country := func(p *paint.Painter) atlas.Drawn {
		return p.Country(d.Head(), d.TheCountry(application.MapRoom{Map: p.Geometry().World.Near.Size()}), 0)
	}
	const steps = 6
	for step := range steps + 1 {
		all = append(all, page{fmt.Sprintf("world-%d", step), func() {
			d.Show(application.World)
			d.ToEurope()
			d.ZoomMap(step-d.Page().World.Map.Zoom, application.MapRoom{Map: layout.Landscape.World.Map.Size()})
		}, world})
	}
	for _, code := range []string{"FR", "RU", "CA"} {
		all = append(all, page{"country-" + code, func() { d.SeeCountry(code) }, country})
	}
	return append(all, page{"countries", d.SeeCountries, func(p *paint.Painter) atlas.Drawn { return p.Countries(d.Head(), d.TheCountries(), 0) }})
}
