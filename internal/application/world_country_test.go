package application_test

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"

	. "inkfromage/internal/application"
)

func named(of CountryPage, name string) *CheeseRow {
	for i := range of.Rows {
		if of.Rows[i].Name == name {
			return &of.Rows[i]
		}
	}
	return nil
}

// FR-042: Greece's list holds Feta; Halloumi does not stand there. The next country follows
// by name and the first comes after the last.
func TestACountry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("GR")
	of := d.TheCountry(country)
	same(t, "Feta", named(of, "Feta") != nil, true)
	same(t, "Halloumi", named(of, "Halloumi") == nil, true)
	same(t, "the count", of.Count, "17 cheeses")
	same(t, "a button to all of them", of.Every, "")
	same(t, "the country filled", of.Map.Here, "GR")
	same(t, "its credit", d.Head().Credit, "Places: Wikidata, CC0. Cheeses: Wikipedia, CC BY-SA 4.0. Outlines: Natural Earth, public domain.")
	d.Move(1)
	same(t, "the next one", d.Head().Title, "Honduras")
	d.OpenCountry(len(d.TheCountries()) - 1)
	d.Move(1)
	same(t, "the one after the last", d.Head().Title, "Albania")
}

// FR-042, FR-043: every mark stands where a source puts a cheese of that country, at every
// step of its map; a cheese with no such place has none. No two marks lie over each other
// and each says how many cheeses it is of.
func TestEveryMarkHasASource(t *testing.T) {
	t.Parallel()
	d := opened()
	const onCoast = 0.3 // degrees: the outline is coarser than the places
	marked := 0
	for _, c := range d.TheCountries() {
		d.OpenCountry(c.At)
		for _, by := range []int{-1, 0, 2} {
			d.ZoomMap(by, country)
			of := d.TheCountry(country)
			listed := map[int]int{}
			for _, r := range of.Rows {
				if r.Mark == 0 {
					continue
				}
				marked++
				listed[r.Mark]++
				m, near, inside := of.Marks[r.Mark-1], math.Inf(1), false
				for _, s := range d.Cheeses.All()[r.At].Spots {
					at := geography.Place{Lon: s.Lon, Lat: s.Lat}
					inside = inside || d.Outlines.Near(d.Outlines.Land(of.Map.Here), at, onCoast)
					x, y := of.Map.Pixel(at)
					near = min(near, max(math.Abs(x-float64(m.X)), math.Abs(y-float64(m.Y))))
				}
				same(t, r.Name+": its place is in "+c.Name, inside, true)
				if near > MapMarkWide {
					t.Errorf("%s, %s: no source puts it within %v pixels of its mark", c.Name, r.Name, near)
				}
			}
			for i, m := range of.Marks {
				same(t, c.Name+": the cheeses of a mark", m.Cheeses, listed[m.Number])
				for _, o := range of.Marks[:i] {
					same(t, c.Name+": marks lie apart", max(m.X-o.X, o.X-m.X, m.Y-o.Y, o.Y-m.Y) >= MapMarkWide, true)
				}
			}
		}
	}
	if marked == 0 {
		t.Error("no cheese has a mark")
	}
}

// FR-043: a country none of whose cheeses has a place says so and credits no source of places.
func TestNoPlaceKnown(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("MT")
	of := d.TheCountry(country)
	same(t, "its marks", len(of.Marks), 0)
	same(t, "its count", of.Count, "1 cheese")
	same(t, "what is said", of.Key, "No numbers: no one place here was found.")
	same(t, "its credit", d.Head().Credit, "Cheeses: Wikipedia, CC BY-SA 4.0. Outlines: Natural Earth, public domain.")
}

// FR-043: Limburger, of three countries, is from a place in Belgium close to Germany. It has a
// number in Belgium alone.
func TestAPlaceOverTheBorder(t *testing.T) {
	t.Parallel()
	d := opened()
	for code, has := range map[string]bool{"BE": true, "DE": false, "NL": false} {
		d.SeeCountry(code)
		same(t, code, named(d.TheCountry(country), "Limburger").Mark > 0, has)
	}
}

// FR-044, FR-046: the key says what a number is, why cheeses share one and why some have none,
// each only where it holds.
func TestTheKeyToTheNumbers(t *testing.T) {
	t.Parallel()
	shared := func(of CountryPage) bool {
		return slices.ContainsFunc(of.Marks, func(m MapMark) bool { return m.Cheeses > 1 })
	}
	d := opened()
	d.SeeCountry("DE")
	d.ZoomMap(-2, country)
	of := d.TheCountry(country)
	same(t, "one number for several", shared(of), true)
	same(t, "the widest map", of.Key, "A number shows about where a cheese is from. Cheeses close together share one; Closer may part them. No number: no one place here was found for it.")
	single, stuck := false, false
	for _, c := range d.TheCountries() {
		d.OpenCountry(c.At)
		for range 9 {
			d.ZoomMap(1, country)
		}
		of := d.TheCountry(country)
		same(t, c.Name+": sharing is told", strings.Contains(of.Key, "share one."), shared(of))
		same(t, c.Name+": Closer is not named at the closest", strings.Contains(of.Key, "Closer"), false)
		stuck, single = stuck || shared(of), single || of.Key == "A number shows about where a cheese is from."
	}
	same(t, "a country with each cheese at a number of its own", single, true)
	same(t, "cheeses no step parts", stuck, true)
}

// FR-047: the way back from a country is the map of the world as it opens, wherever that was left.
func TestBackToTheWorld(t *testing.T) {
	t.Parallel()
	d := opened()
	first := d.TheWorld(alone).Map.Frame
	d.ZoomMap(2, alone)
	d.SeeCountry("DE")
	d.ToWorld()
	same(t, "the page", d.Page().World.View, WorldMap)
	same(t, "its map", d.TheWorld(alone).Map.Frame, first)
}

// FR-042: a tap on a mark opens its cheese or lists the several that share it, with a way back
// to all of them; one on a neighbour opens that and one on the country itself does nothing.
func TestTappingACountrysMap(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("FR")
	of := d.TheCountry(country)
	single := slices.IndexFunc(of.Marks, func(m MapMark) bool { return m.Cheeses == 1 })
	shared := slices.IndexFunc(of.Marks, func(m MapMark) bool { return m.Cheeses > 1 })
	m := of.Marks[shared]
	d.TapCountry(image.Pt(m.X+10, m.Y), of)
	some := d.TheCountry(country)
	same(t, "the cheeses of the mark", len(some.Rows), m.Cheeses)
	for _, r := range some.Rows {
		same(t, "a cheese of the mark", r.Mark, m.Number)
	}
	same(t, "the way back", some.Every, "All 78 cheeses")
	d.EveryCheese()
	same(t, "all of them", len(d.TheCountry(country).Rows), 78)
	before := d.Page()
	d.TapCountry(pixel(of.Map.Frame, -1.5, 47.6), of) // Brittany has no mark
	same(t, "a tap on the country itself", d.Page(), before)
	d.TapCountry(pixel(of.Map.Frame, 8, 47), of)
	same(t, "a tap on a neighbour", d.Head().Title, "Switzerland")
	d.SeeCountry("FR")
	d.TapCountry(image.Pt(of.Marks[single].X, of.Marks[single].Y), of)
	same(t, "a tap on a cheese's mark", d.Page().Subject, Cheeses)
}

// FR-042: a country's map goes closer, moves with the finger and shows another country from
// the start.
func TestMovingACountrysMap(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCountry("FR")
	first := d.TheCountry(country).Map.Frame
	d.ZoomMap(1, country)
	d.DragMap(image.Pt(50, 0), country)
	same(t, "the step", d.TheCountry(country).Map.Zoom, first.Zoom+1)
	same(t, "the world's map stays", d.Page().World.Map, geography.View{})
	d.SeeCountry("FR")
	same(t, "opened again", d.TheCountry(country).Map.Frame, first)
}
