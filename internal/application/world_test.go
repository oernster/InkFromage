package application_test

import (
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"

	. "inkfromage/internal/application"
)

// The rooms of a map alone, of one with the whole world over it and of a country's.
var (
	alone   = MapRoom{Map: image.Pt(2080, 850)}
	under   = MapRoom{Map: image.Pt(1500, 780), Above: image.Pt(1500, 620)}
	country = MapRoom{Map: image.Pt(1080, 1112)}
)

// pixel is where a place is drawn on a map.
func pixel(f geography.Frame, lon, lat float64) image.Point {
	x, y := f.Pixel(geography.Place{Lon: lon, Lat: lat})
	return image.Pt(int(x), int(y))
}

// onItaly and onSea are places on the map.
var onItaly, onSea = [2]float64{12, 43}, [2]float64{-45, 35}

// FR-040: the map has each country's number and says how many are of Europe; a tap on Italy
// opens Italy. One on the sea or on a country with no cheeses opens nothing.
func TestTheWorld(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	same(t, "what stands round it", d.Head(), atlas.Head{Subject: int(World), Title: "Atlas", Kind: "Sources",
		Credit: "Countries: Wikipedia, CC BY-SA 4.0. Outlines: Natural Earth, public domain."})
	of := d.TheWorld(alone)
	same(t, "France's number", of.Map.Counts["FR"], 78)
	same(t, "the part marked", of.Part.Label, "Europe 353")
	same(t, "the first of the most", of.Most[0], CountryRow{At: slices.IndexFunc(d.TheCountries(), func(c CountryRow) bool { return c.Name == "France" }), Name: "France", Count: 78})
	same(t, "how many are named", len(of.Most), 12)
	same(t, "a map over it", of.Above == nil, true)
	for _, at := range [][2]float64{onSea, {134, -25}} { // Australia has none
		d.OpenAt(pixel(of.Map.Frame, at[0], at[1]), of.Map)
		same(t, "what a tap on nothing opens", d.Page().World.View, WorldMap)
	}
	d.OpenAt(pixel(of.Map.Frame, onItaly[0], onItaly[1]), of.Map)
	same(t, "what a tap on Italy opens", d.Head().Title, "Italy")
	d.First()
	same(t, "back on the map", d.Page().World.View, WorldMap)
}

// FR-040: closer from the whole world goes to Europe and stops at the closest; wider goes
// back to the whole world. A drag moves the map and its edge stops it.
func TestMovingTheMap(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	whole := d.TheWorld(alone)
	same(t, "the whole world goes closer", whole.Closer, true)
	same(t, "the whole world goes wider", whole.Wider, false)
	d.DragMap(image.Pt(100, 100), alone)
	same(t, "the whole world dragged", d.TheWorld(alone).Map.Frame, whole.Map.Frame)
	d.ZoomMap(1, alone)
	closer := d.TheWorld(alone)
	italy := pixel(closer.Map.Frame, onItaly[0], onItaly[1])
	same(t, "Italy is in view", italy.In(image.Rectangle{Max: alone.Map}), true)
	same(t, "the part marked", closer.Part == nil, true)
	d.DragMap(image.Pt(-120, -40), alone)
	after := pixel(d.TheWorld(alone).Map.Frame, onItaly[0], onItaly[1]).Sub(italy)
	const scale = 3 // what the scale of the map changes with the latitude of its middle
	same(t, "how far it was dragged", max(after.X+120, -after.X-120, after.Y+40, -after.Y-40) <= scale, true)
	for d.TheWorld(alone).Closer {
		d.ZoomMap(1, alone)
	}
	closest := d.Page()
	d.ZoomMap(1, alone)
	same(t, "closer than the closest", d.Page(), closest)
	for d.TheWorld(alone).Wider {
		d.ZoomMap(-1, alone)
	}
	same(t, "wider again", d.TheWorld(alone).Map.Frame, whole.Map.Frame)
	d.ToEurope()
	same(t, "Europe", d.Page().World.Map.Zoom, 2)
}

// FR-040: with the whole world over it, the map opens on Europe and shows no more than a part,
// which is marked above.
func TestAPartUnderTheWorld(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	of := d.TheWorld(under)
	same(t, "the step it opens at", of.Map.Zoom, 2)
	same(t, "the whole world is over it", of.Above.Zoom, 0)
	same(t, "the part marked", of.Part.NorthWest, of.Map.Place(0, 0))
	d.ZoomMap(-1, under)
	d.ZoomMap(-1, under)
	of = d.TheWorld(under)
	same(t, "the widest", of.Map.Zoom, 1)
	same(t, "goes wider", of.Wider, false)
	d.OpenAt(pixel(of.Above.Frame, onItaly[0], onItaly[1]), *of.Above)
	same(t, "what a tap on the world above opens", d.Head().Title, "Italy")
}

// FR-041: the map and About these figures say what the numbers are not.
func TestACountIsNotAHarvest(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(World)
	const says = "not all that a country has nor how much it makes"
	same(t, "the map", strings.Contains(d.TheWorld(alone).Words, says), true)
	var all []string
	for _, b := range d.Figures().Body {
		all = append(all, b.Text)
	}
	figures := strings.Join(all, " ")
	for _, want := range []string{says, "4 of the 493 have no country", "179 of the 493", "not the address of a maker", "public domain"} {
		same(t, want, strings.Contains(figures, want), true)
	}
}

// FR-045: every country opens from the list with as many cheeses as the list says.
func TestTheCountriesInAList(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountries()
	same(t, "its title", d.Head().Title, "Countries")
	same(t, "its credit", d.Head().Credit, "Countries: Wikipedia, CC BY-SA 4.0.")
	all := d.TheCountries()
	same(t, "how many", len(all), 74)
	d.Move(1)
	same(t, "nothing stands after a list", d.Head().Title, "Countries")
	for _, c := range all {
		d.OpenCountry(c.At)
		same(t, "the country", d.Head().Title, c.Name)
		same(t, c.Name, len(d.TheCountry(country).Rows), c.Count)
		same(t, "it has cheeses", c.Count > 0, true)
	}
}

// FR-014: a country is found by its names, those of the map's own maker included.
func TestFindingACountry(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]string{"ital": "Italy", "cze": "Czech Republic", "turk": "Turkey", "south kor": "South Korea"} {
		d := opened()
		for _, r := range d.Find(typed).Rows {
			if r.Name == want {
				same(t, "under it", strings.HasPrefix(r.Under, "Atlas: "), true)
				d.Look(r.At)
			}
		}
		same(t, typed+" opens", d.Head().Title, want)
	}
}

// FR-006: a page kept whose country, mark or map is no longer so shows what it can.
func TestAKeptMapIsMended(t *testing.T) {
	t.Parallel()
	far := geography.View{Middle: geography.Place{Lon: 900, Lat: 900}, Zoom: 90}
	for _, c := range []struct {
		name  string
		kept  WorldAt
		view  WorldView
		title string
	}{
		{"a view there is not", WorldAt{View: 99, Map: far}, WorldMap, "Atlas"},
		{"a country there is not", WorldAt{View: OneCountry, Country: "XX", Near: far, Mark: "none"}, WorldMap, "Atlas"},
		{"the list with such a country", WorldAt{View: CountryList, Country: "XX"}, CountryList, "Countries"},
		{"a country's map far away", WorldAt{View: OneCountry, Country: "FR", Near: far, Mark: "none"}, OneCountry, "France"},
	} {
		d := opened(Page{Subject: World, World: c.kept})
		d.Return(0)
		at := d.Page().World
		same(t, c.name, at.View, c.view)
		same(t, c.name, d.Head().Title, c.title)
		same(t, "its mark", at.Mark, "")
		if at.Map.Zoom > 6 || at.Near.Zoom > 5 || at.Near.Middle.Lon > 180 {
			t.Errorf("%s: the map shows %v and %v", c.name, at.Map, at.Near)
		}
	}
}

// FR-001: the subject's tile shows Europe filled by the same numbers as the map.
func TestTheTileOfTheWorld(t *testing.T) {
	t.Parallel()
	d := opened()
	const w, h = 620, 440
	of := d.TheFront().World.On(image.Pt(w, h))
	same(t, "Italy is on it", pixel(of.Frame, onItaly[0], onItaly[1]).In(image.Rect(0, 0, w, h)), true)
	same(t, "Italy's number", of.Counts["IT"], d.TheWorld(alone).Map.Counts["IT"])
}
