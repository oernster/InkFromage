package application

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"

	"inkfromage/internal/domain/cheeses"
)

const (
	// The key to the numbers (FR-046): aboutWhere says what one is (FR-044), shareOne why
	// several cheeses have the same, partThem what may part those and unplaced why some have
	// none. noPlaces stands there for a country with no number.
	aboutWhere = "A number shows about where a cheese is from."
	shareOne   = " Cheeses close together share one"
	partThem   = "; Closer may part them"
	unplaced   = " No number: no one place here was found for it."
	noPlaces   = "No numbers: no one place here was found."

	// MapMarkWide is how wide a mark is: cheeses whose places are nearer than that share one.
	MapMarkWide = 50
	// markReach is how far from its middle a tap finds it: a finger is wider than a mark.
	markReach = 44
	// onCoast is how far off a country's outline a place in it may be, in degrees: the
	// outline is drawn more coarsely than the places are given.
	onCoast = 0.25
)

// MapMark is where cheeses of a country are from, in pixels from the corner of its map. ID is
// the first of them; Shown says that all of the mark is on the map.
type MapMark struct {
	Number, X, Y int
	ID           string
	Cheeses      int
	Shown        bool
}

// CheeseRow is a cheese in a country's list: At is its place in the atlas, Mark the number of its
// mark; 0 for one with no one place there (FR-043).
type CheeseRow struct {
	At   int
	Name string
	Mark int
}

// CountryPage is a country with its cheeses (FR-042). Key says what the numbers are. Every is the button to all of them
// where those of one mark alone are listed; empty where all are.
type CountryPage struct {
	Map           atlas.MapChart
	Marks         []MapMark
	Count, Key    string
	Rows          []CheeseRow
	Every         string
	Closer, Wider bool
}

// TheCountry is that page.
func (d *Desk) TheCountry(room MapRoom) CountryPage {
	at := d.page.World
	e, f, _ := d.mapShowing(room)
	page := CountryPage{
		Map:    atlas.MapChart{Frame: f, Outlines: d.Outlines, Counts: d.countryCounts(), Here: at.Country},
		Closer: f.Zoom < e.MostZoom, Wider: f.Zoom > 0,
	}
	marks, of := d.mapMarks(f)
	page.Marks = marks
	only := of[at.Mark]
	for _, c := range d.cheesesFrom(at.Country) {
		if n := of[c.ID]; only == 0 || n == only {
			page.Rows = append(page.Rows, CheeseRow{At: d.Cheeses.Place(c.ID), Name: c.Name, Mark: n})
		}
	}
	if page.Count = cheesesSaid(len(page.Rows)); only > 0 {
		page.Count += fmt.Sprintf(" at %d", only)
		page.Every = "All " + cheesesSaid(page.Map.Counts[at.Country])
	}
	page.Key = page.key()
	return page
}

// key says what the numbers of the page are (FR-046): only what holds of those showing.
func (p CountryPage) key() string {
	if len(p.Marks) == 0 {
		return noPlaces
	}
	says := aboutWhere
	if slices.ContainsFunc(p.Marks, func(m MapMark) bool { return m.Cheeses > 1 }) {
		says += shareOne
		if p.Closer {
			says += partThem
		}
		says += "."
	}
	if slices.ContainsFunc(p.Rows, func(r CheeseRow) bool { return r.Mark == 0 }) {
		says += unplaced
	}
	return says
}

// cheesesFrom are the cheeses of a country in the order of their names.
func (d *Desk) cheesesFrom(code string) (some []*cheeses.Cheese) {
	all := d.Cheeses.All()
	for i := range all {
		if slices.Contains(all[i].Lands, code) {
			some = append(some, &all[i])
		}
	}
	return some
}

// placedCheese is a cheese with a place in the country showing.
type placedCheese struct {
	id string
	at geography.Place
}

// markedCheeses are the cheeses of the country showing that a source names a place in it for. A
// place elsewhere, as the middle of a region of several countries may be, gives no mark
// (FR-043).
func (d *Desk) markedCheeses() (some []placedCheese) {
	land := d.Outlines.Land(d.page.World.Country)
	for _, c := range d.cheesesFrom(d.page.World.Country) {
		for _, s := range c.Spots {
			if p := (geography.Place{Lon: s.Lon, Lat: s.Lat}); d.isIn(land, p, c.Lands) {
				some = append(some, placedCheese{c.ID, p})
				break
			}
		}
	}
	return some
}

// isIn reports whether a place of a cheese of those countries is in land: on it or just off its
// outline, unless it lies in another of them.
func (d *Desk) isIn(land *countries.Land, p geography.Place, of []string) bool {
	in := d.Outlines.At(p, onCoast, func(code string) bool { return code == land.Code })
	if in == nil || in == land {
		return in == land
	}
	return !slices.Contains(of, in.Code) && d.Outlines.Near(land, p, onCoast)
}

// mapMarks are the marks of the country showing as f draws it, numbered from the north, with
// each cheese's number by its ID. Those that would lie over each other are one.
func (d *Desk) mapMarks(f geography.Frame) (all []MapMark, of map[string]int) {
	at := map[string]string{} // the first cheese at each one's mark
	for _, p := range d.markedCheeses() {
		x, y := f.Pixel(p.at)
		m := MapMark{X: int(math.Round(x)), Y: int(math.Round(y)), ID: p.id}
		i := slices.IndexFunc(all, func(o MapMark) bool { return max(m.X-o.X, o.X-m.X, m.Y-o.Y, o.Y-m.Y) < MapMarkWide })
		if i < 0 {
			i, all = len(all), append(all, m)
		}
		all[i].Cheeses++
		at[p.id] = all[i].ID
	}
	slices.SortFunc(all, func(a, b MapMark) int { return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X)) })
	first, of := map[string]int{}, map[string]int{}
	for i := range all {
		m := &all[i]
		m.Number, m.Shown = i+1, min(m.X, m.Y, f.Width-m.X, f.Height-m.Y) >= MapMarkWide/2
		first[all[i].ID] = i + 1
	}
	for id, by := range at {
		of[id] = first[by]
	}
	return all, of
}

const (
	// countryOpensAt is how many times a country's map can go wider than it opens;
	// countryClosest how close it goes.
	countryOpensAt, countryClosest = 2, 5
	// leastCountrySpan is the least a country's map shows, in degrees; mapMargin what it
	// leaves free round the country, as a share of it.
	leastCountrySpan, mapMargin = 1.5, 0.08
)

// countryExtent is what the map of the country showing may show: it opens on the country's main
// part with its marks and goes out to several times that.
func (d *Desk) countryExtent() geography.Extent {
	const unit, half, halfTurn = geography.UnitsPerDegree, 2, 180
	b := d.Outlines.Main(d.Outlines.Land(d.page.World.Country))
	for _, p := range d.markedCheeses() {
		x, y := p.at.Units()
		b = b.Join(geography.Box{West: x, South: y, East: x, North: y})
	}
	middle := geography.Place{Lon: (b.West + b.East) / half / unit, Lat: (b.South + b.North) / half / unit}
	reach := func(span float64) float64 {
		return max(leastCountrySpan, span/unit*(1+mapMargin)) * math.Exp2(countryOpensAt) / half
	}
	lon, lat := reach(b.East-b.West), reach(b.North-b.South)
	return geography.Extent{
		West: middle.Lon - lon, East: middle.Lon + lon, South: middle.Lat - lat, North: middle.Lat + lat,
		Squeeze: math.Cos(middle.Lat * math.Pi / halfTurn), MostZoom: countryClosest,
	}
}

// countryView is the part of the country's map showing.
func (d *Desk) countryView() geography.View {
	if v := d.page.World.Near; v != (geography.View{}) {
		return v
	}
	v := d.countryExtent().Whole()
	v.Zoom = countryOpensAt
	return v
}

// TapCountry answers a tap at a pixel of a country's map. A mark with one cheese opens it; one
// with several lists them alone. Elsewhere it opens the neighbour that is there.
func (d *Desk) TapCountry(at image.Point, of CountryPage) {
	nearest, reach := -1, markReach*markReach
	for i, m := range of.Marks {
		if x, y := m.X-at.X, m.Y-at.Y; m.Shown && x*x+y*y < reach {
			nearest, reach = i, x*x+y*y
		}
	}
	if nearest < 0 {
		d.OpenAt(at, of.Map)
		return
	}
	if m := of.Marks[nearest]; m.Cheeses == 1 {
		d.SeeCheese(m.ID)
	} else {
		d.page.World.Mark = m.ID
	}
}

// EveryCheese lists all of the country's cheeses again.
func (d *Desk) EveryCheese() { d.page.World.Mark = "" }
