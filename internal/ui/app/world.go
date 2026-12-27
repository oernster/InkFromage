package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

// worldPainter draws the pages of the world.
type worldPainter interface {
	World(h worded.Head, of application.WorldPage) atlas.Drawn
	Country(h worded.Head, of application.CountryPage, page int) atlas.Drawn
	Countries(h worded.Head, of []application.CountryRow, page int) atlas.Drawn
}

func (a *pages) world(p Painter, _ string) atlas.Drawn {
	h := a.desk.Head()
	room, _ := a.mapRoom(p.Geometry())
	switch a.desk.Page().World.View {
	case application.OneCountry:
		return p.Country(h, a.desk.TheCountry(room), a.view.page)
	case application.CountryList:
		return p.Countries(h, a.desk.TheCountries(), a.view.page)
	}
	return p.World(h, a.desk.TheWorld(room))
}

// mapRoom is the room the page showing has for its map and where that stands.
func (a *pages) mapRoom(g layout.Geometry) (application.MapRoom, image.Rectangle) {
	if a.desk.Page().World.View == application.OneCountry {
		return application.MapRoom{Map: g.World.Near.Size()}, g.World.Near
	}
	return application.MapRoom{Map: g.World.Map.Size(), Above: g.World.Above.Size()}, g.World.Map
}

// worldTap answers a tap on one of them. A country and a list open at their first page.
func (a *pages) worldTap(p Painter, s atlas.Spot, at image.Point) {
	room, _ := a.mapRoom(p.Geometry())
	if s.Act == paint.ZoomMap {
		a.desk.ZoomMap(s.At, room)
		return
	}
	a.Leave()
	switch s.Act {
	case paint.OnMap:
		at = at.Sub(s.Box.Min)
		if a.desk.Page().World.View == application.OneCountry {
			a.desk.TapCountry(at, a.desk.TheCountry(room))
			return
		}
		of := a.desk.TheWorld(room)
		on := of.Map
		if s.At == paint.TheWhole {
			on = *of.Above
		}
		a.desk.OpenAt(at, on)
	case paint.ToEurope:
		a.desk.ToEurope()
	case paint.ToWorld:
		a.desk.ToWorld()
	case paint.SeeList:
		a.desk.SeeCountries()
	case paint.OpenCountry:
		a.desk.OpenCountry(s.At)
	case paint.NextCountry:
		a.desk.Move(1)
	case paint.FromCountry:
		a.desk.SeeCheese(a.desk.Cheeses.All()[s.At].ID)
	case paint.EveryCheese:
		a.desk.EveryCheese()
	}
}

// Drag moves a map with the finger (FR-040); on every other page the drag is a tap.
func (a *pages) Drag(l surface.Layout, d surface.Drag) (moved bool) {
	at := a.desk.Page()
	if at.Subject != application.World || at.World.View == application.CountryList {
		return false
	}
	room, on := a.mapRoom(a.painters.For(l).Geometry())
	if !d.From.In(on) {
		return false
	}
	a.desk.DragMap(d.By(), room)
	return true
}
