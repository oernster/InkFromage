package application

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"remarkablepro-common/domain/geography"

	"inkfromage/internal/domain/places"
)

// MapWords stand under the map (FR-041).
const MapWords = "The numbers count the cheeses held here: not all that a country has nor how much it makes."

// The map of the world and the view of Europe on it, where most of the cheeses are from.
var (
	worldExtent = geography.Extent{West: -170, South: -56, East: 180, North: 78, Squeeze: 1, MostZoom: 6}
	europe      = geography.View{Middle: geography.Place{Lon: 17, Lat: 48.5}, Zoom: 2}
	// The corners of Europe as the whole world has it marked.
	europeWest, europeEast = geography.Place{Lon: -12, Lat: 66}, geography.Place{Lon: 42, Lat: 35}
	// The part the tile shows.
	tileExtent = geography.Extent{West: -25, South: 30, East: 60, North: 62, Squeeze: 0.695}
)

const (
	europeName = "Europe"
	// mostListed is how many countries are named under the map.
	mostListed = 12
)

// MapRoom is how large a page's map is drawn in pixels. Above is the size of the map of the
// whole world over it; a layout with no room for that has none.
type MapRoom struct{ Map, Above image.Point }

// least is the furthest the map goes out: where the whole world shows over it, only a part
// is worth showing.
func (r MapRoom) least() int {
	if r.Above == (image.Point{}) {
		return 0
	}
	return 1
}

// MapChart is a map ready to be drawn: Counts are the cheeses of each country by its code, Here
// the code of the one it is of; empty for a map of all.
type MapChart struct {
	geography.Frame
	*places.Outlines
	Counts map[string]int
	Here   string
}

// MapPart is a part of a map with a line round it: its corners and what is written over it.
type MapPart struct {
	NorthWest, SouthEast geography.Place
	Label                string
}

// CountryRow is a country in a list with its number of cheeses. At is its place in the atlas.
type CountryRow struct {
	At    int
	Name  string
	Count int
}

// WorldTile is what the subject's tile shows.
type WorldTile struct {
	outlines *places.Outlines
	counts   map[string]int
}

func (d *Desk) worldTile() WorldTile { return WorldTile{d.Outlines, d.countryCounts()} }

// On is the tile's map in a room.
func (t WorldTile) On(room image.Point) MapChart {
	return MapChart{Frame: tileExtent.On(tileExtent.Whole(), room.X, room.Y), Outlines: t.outlines, Counts: t.counts}
}

// WorldPage is the map (FR-040). Above is the whole world over it where there is room; Part
// is marked on the map of the whole world, whichever that is, where one shows.
type WorldPage struct {
	Map   MapChart
	Above *MapChart
	Part  *MapPart
	Words string
	Most  []CountryRow
	// Closer and Wider say that the map can be drawn so.
	Closer, Wider bool
}

// TheWorld is that page.
func (d *Desk) TheWorld(room MapRoom) WorldPage {
	view, counts := d.worldView(room), d.countryCounts()
	page := WorldPage{
		Map:   MapChart{Frame: worldExtent.On(view, room.Map.X, room.Map.Y), Outlines: d.Outlines, Counts: counts},
		Words: "Tap a country to open it. " + MapWords, Closer: view.Zoom < worldExtent.MostZoom, Wider: view.Zoom > room.least(),
	}
	if room.least() > 0 {
		page.Above = &MapChart{Frame: worldExtent.On(worldExtent.Whole(), room.Above.X, room.Above.Y), Outlines: d.Outlines, Counts: counts}
		page.Part = &MapPart{NorthWest: page.Map.Place(0, 0), SouthEast: page.Map.Place(float64(room.Map.X), float64(room.Map.Y))}
	} else if view.Zoom == 0 {
		page.Part = europePart(d.ofEurope())
	}
	most := d.TheCountries()
	slices.SortStableFunc(most, func(a, b CountryRow) int { return cmp.Compare(b.Count, a.Count) })
	page.Most = most[:min(len(most), mostListed)]
	return page
}

// europePart is Europe as the whole world has it marked, with a number over it.
func europePart(n int) *MapPart {
	return &MapPart{NorthWest: europeWest, SouthEast: europeEast, Label: fmt.Sprintf("%s %d", europeName, n)}
}

// ofEurope is how many cheeses are from a country there.
func (d *Desk) ofEurope() (n int) {
	for i := range d.Cheeses.All() {
		if d.fromEurope(&d.Cheeses.All()[i]) {
			n++
		}
	}
	return n
}

// TheCountries are all of them by name (FR-045).
func (d *Desk) TheCountries() (all []CountryRow) {
	counts := d.countryCounts()
	for i, c := range d.Places.Countries() {
		all = append(all, CountryRow{At: i, Name: c.Name, Count: counts[c.Code]})
	}
	return all
}

// worldView is the part of the world the map shows in a room. The one that says the whole
// world is Europe where that shows over it.
func (d *Desk) worldView(room MapRoom) geography.View {
	if v := d.page.World.Map; v.Zoom >= room.least() {
		return v
	}
	return europe
}

// mapShowing is the map showing with the part of the page that keeps its view.
func (d *Desk) mapShowing(room MapRoom) (e geography.Extent, f geography.Frame, kept *geography.View) {
	at := &d.page.World
	if at.View == OneCountry {
		e = d.countryExtent()
		return e, e.On(d.countryView(), room.Map.X, room.Map.Y), &at.Near
	}
	return worldExtent, worldExtent.On(d.worldView(room), room.Map.X, room.Map.Y), &at.Map
}

// ZoomMap draws the map showing by steps closer about its middle; steps below nought are wider. The
// first step from the whole world goes to Europe, where most of the cheeses are from.
func (d *Desk) ZoomMap(by int, room MapRoom) {
	e, f, kept := d.mapShowing(room)
	about := f.Middle
	if e == worldExtent && f.Zoom == 0 {
		about = europe.Middle
	}
	if v, ok := e.Zoomed(f.View, by, about); ok && v.Zoom >= room.least() {
		*kept = e.On(v, room.Map.X, room.Map.Y).View
	}
}

// DragMap pulls the map showing by some pixels.
func (d *Desk) DragMap(by image.Point, room MapRoom) {
	e, f, kept := d.mapShowing(room)
	*kept = e.Dragged(f, by.X, by.Y)
}

// ToEurope shows Europe on the map of the world.
func (d *Desk) ToEurope() { d.page.World.Map = europe }

// ToWorld leaves a country for the map of the world as it opens (FR-047).
func (d *Desk) ToWorld() { d.page.World.View, d.page.World.Map = WorldMap, geography.View{} }

// tapReach is how far off a small country a tap may be to open it, in pixels.
const tapReach = 24

// OpenAt opens the country drawn at a pixel of a map. One with no cheeses has no page; the
// one whose own map it is shows already.
func (d *Desk) OpenAt(at image.Point, on MapChart) {
	opens := func(code string) bool { return on.Counts[code] > 0 && code != on.Here }
	p, off := on.Place(float64(at.X), float64(at.Y)), on.Place(float64(at.X+tapReach), float64(at.Y))
	if l := d.Outlines.At(p, off.Lon-p.Lon, opens); l != nil && opens(l.Code) {
		d.SeeCountry(l.Code)
	}
}
