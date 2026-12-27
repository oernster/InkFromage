package app

import (
	"fmt"
	"image"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/places"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

// seen says what part of a map shows.
func seen(of application.MapChart) string {
	return fmt.Sprintf("step %d at %.1f, %.1f", of.Zoom, of.Middle.Lon, of.Middle.Lat)
}

func (p drawn) World(h worded.Head, of application.WorldPage) atlas.Drawn {
	return p.Said(p.Painter.World(h, of), "world: %s", seen(of.Map))
}

func (p drawn) Country(h worded.Head, of application.CountryPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Country(h, of, page), "country %s: %s; %s; page %d", h.Title, of.Count, seen(of.Map), page)
}

func (p drawn) Countries(h worded.Head, of []application.CountryRow, page int) atlas.Drawn {
	return p.Said(p.Painter.Countries(h, of, page), "countries: %d", len(of))
}

// wide opens the world on its side, where all of it shows.
func wide(t *testing.T) *rig {
	r := opened(t, application.World)
	r.Sees("world: step 2 at 17.0, 48.5")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("world: step 0")
	return r
}

// beside is a desk of the test's own over the same data.
func beside(r *rig) *application.Desk {
	return application.Open(testkit.Sources(), testkit.NewOwn().Kept(), &commonkit.Kept[worded.State[application.Page]]{}, &commonkit.Notebooks[string]{}, r.Log)
}

// at is where a place is on the screen when the map in a box shows view.
func at(e geography.Extent, v geography.View, box image.Rectangle, lon, lat float64) image.Point {
	x, y := e.On(v, box.Dx(), box.Dy()).Pixel(geography.Place{Lon: lon, Lat: lat})
	return box.Min.Add(image.Pt(int(x), int(y)))
}

// theWorld is the extent of the map, as the application has it.
var theWorld = geography.Extent{West: -170, South: -56, East: 180, North: 78, Squeeze: 1, MostZoom: 6}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to
// the front page.
func TestTheWorldOpen(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-040: a tap on Italy opens Italy, in portrait on the whole world over the map too.
func TestATapOnACountryOpensIt(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Screen.Tap(at(theWorld, theWorld.Whole(), layout.Landscape.World.Map, 12, 43))
	r.Sees("country Italy: 57 cheeses")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("world: ")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("world: ")
	r.Screen.Tap(at(theWorld, theWorld.Whole(), layout.Portrait.World.Above, -100, 40))
	r.Sees("country United States: 20 cheeses")
}

// FR-040: the two buttons, Europe and a drag move the map. A drag off it is a tap where the
// finger lifts.
func TestTheMapMoves(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(paint.ZoomMap, 1)
	r.Sees("world: step 1")
	r.Does(paint.ZoomMap, -1)
	r.Sees("world: step 0")
	r.Does(paint.ToEurope, 0)
	r.Sees("world: step 2 at 17.0, 48.5")
	on := layout.Landscape.World.Map.Min.Add(image.Pt(900, 400))
	r.Screen.Drag(surface.Drag{From: on, To: on.Add(image.Pt(200, 0))})
	r.Sees("world: step 2 at 8.6, 48.5")
	list := r.Box(paint.SeeList, 0)
	r.Screen.Drag(surface.Drag{From: list.Min.Add(image.Pt(5, 5)), To: list.Max.Sub(image.Pt(5, 5))})
	r.Sees("countries: 74")
	first := r.Box(paint.OpenCountry, 0)
	r.Screen.Drag(surface.Drag{From: on, To: first.Min.Add(image.Pt(5, 5))})
	r.Sees("country Albania")
}

// FR-042, FR-045: a country opens from the list; its map moves, its list turns, the next
// country opens at its first page and a cheese opens.
func TestACountrysPage(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Does(paint.SeeList, 0)
	r.Sees("countries: 74")
	d := beside(r)
	r.Does(paint.OpenCountry, slices.IndexFunc(d.Places.Countries(), func(c places.Country) bool { return c.Code == "FR" }))
	r.Sees("country France: 78 cheeses; step 2", "page 0")
	r.Does(paint.ZoomMap, 1)
	r.Sees("country France", "step 3")
	r.Does(atlas.Turn, 1)
	r.Sees("country France", "page 1")
	r.Does(paint.ZoomMap, -1)
	r.Sees("country France", "step 2", "page 1")
	on := layout.Landscape.World.Near.Min.Add(image.Pt(400, 400))
	r.Screen.Drag(surface.Drag{From: on, To: on.Add(image.Pt(0, 90))})
	r.Sees("country France", "step 2", "page 1")
	r.Does(paint.NextCountry, 0)
	r.Sees("country Georgia", "page 0")
	d.SeeCountry("GE")
	r.Does(paint.FromCountry, d.TheCountry(application.MapRoom{Map: image.Pt(1, 1)}).Rows[0].At)
	r.Sees("cheese: ")
}

// FR-047: where a country's map goes no wider, the button leads to the map of the world.
func TestWiderThanACountry(t *testing.T) {
	t.Parallel()
	r := wide(t)
	r.Screen.Tap(at(theWorld, theWorld.Whole(), layout.Landscape.World.Map, 10, 51))
	r.Sees("country Germany: 12 cheeses; step 2")
	r.Does(paint.ZoomMap, -1)
	r.Sees("country Germany", "step 1")
	r.Does(paint.ZoomMap, -1)
	r.Sees("country Germany", "step 0")
	r.Does(paint.ToWorld, 0)
	r.Sees("world: step 0")
}

// FR-042: a mark of several cheeses lists them alone and a button shows all again.
func TestAMarkOfSeveral(t *testing.T) {
	t.Parallel()
	r := wide(t)
	d := beside(r)
	d.SeeCountry("FR")
	near := layout.Landscape.World.Near
	of := d.TheCountry(application.MapRoom{Map: near.Size()})
	r.Screen.Tap(at(theWorld, theWorld.Whole(), layout.Landscape.World.Map, 2, 47))
	r.Sees("country France: 78 cheeses")
	for _, m := range of.Marks {
		if m.Cheeses > 1 {
			r.Screen.Tap(near.Min.Add(image.Pt(m.X, m.Y)))
			r.Sees(fmt.Sprintf("country France: %d cheeses at %d;", m.Cheeses, m.Number))
			r.Does(paint.EveryCheese, 0)
			r.Sees("country France: 78 cheeses;")
			return
		}
	}
	t.Error("no mark has several cheeses")
}
