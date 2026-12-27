package application

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

	"inkfromage/internal/domain/cheeses"
)

// PassportPage is what the reader has tasted of what the atlas holds, counted from their tastings
// alone (FR-090). Part marks Europe on the map where the whole world shows and Zoom is what the
// button that changes that says. None is said in place of the stamps where there are none.
type PassportPage struct {
	Map    atlas.MapChart
	Part   *atlas.MapPart
	Zoom   string
	Totals []PassportTotal
	Milks  []PassportMilk
	Note   string
	Stamps []Stamp
	None   string
}

// PassportTotal is how many there are of how many: N of Of What.
type PassportTotal struct {
	N    int
	What string
}

// PassportMilk is a milk with the cheeses of it that were tasted.
type PassportMilk struct {
	Name string
	N    int
}

// Stamp is a country tasted: At is its place in the atlas, Of how much of it and Day when first.
type Stamp struct {
	At            int
	Land, Of, Day string
}

const (
	passportName  = "Passport"
	passportWords = "Counted from your tastings alone. A cheese of two milks or two countries counts for each. One of your own counts for none. Tap a country or a stamp to open it."
	noStamps      = "No stamps yet. Open a cheese and tap I tasted this: its country gets a stamp here with the day you first tasted it."
	passportFrom  = "Countries and milks: " + wiki + ". Outlines: Natural Earth, public domain."

	europeCloser = "Europe closer"
	worldWhole   = "The whole world"
	stampForm    = "2 Jan 2006"
)

// SeePassport shows it, with the whole world on its map.
func (d *Desk) SeePassport() {
	d.page.Subject, d.page.Tastings.View, d.page.Tastings.Closer = Tastings, Passport, false
}

// ZoomPassport draws Europe closer on its map; if it is, the whole world.
func (d *Desk) ZoomPassport() { d.page.Tastings.Closer = !d.page.Tastings.Closer }

// tastedCheeses are the atlas's cheeses with a tasting, with the day of the first of each.
func (d *Desk) tastedCheeses() (of []*cheeses.Cheese, first map[string]dates.Date) {
	first = map[string]dates.Date{}
	for _, t := range d.tastings.Entries() {
		c := d.Cheeses.Cheese(t.Cheese)
		if c == nil {
			continue
		}
		on, known := first[c.ID]
		if !known {
			of = append(of, c)
		}
		if !known || on.After(t.Date) {
			first[c.ID] = t.Date
		}
	}
	return of, first
}

// ThePassport is that page with its map in a room.
func (d *Desk) ThePassport(room image.Point) PassportPage {
	of, first := d.tastedCheeses()
	tasted, inEurope := map[string]int{}, 0
	began := map[string]dates.Date{}
	milks := make([]PassportMilk, cheeses.Milks)
	for _, c := range of {
		for _, l := range c.Lands {
			if on, known := began[l]; !known || on.After(first[c.ID]) {
				began[l] = first[c.ID]
			}
			tasted[l]++
		}
		if d.fromEurope(c) {
			inEurope++
		}
		for m := range milks {
			if c.Milks.Has(cheeses.Milk(m)) {
				milks[m].N++
			}
		}
	}
	page := PassportPage{Map: d.passportMap(room, tasted), Zoom: europeCloser, Note: passportWords, Milks: milks, Stamps: d.stamps(tasted, began)}
	if d.page.Tastings.Closer {
		page.Zoom = worldWhole
	} else {
		page.Part = europePart(inEurope)
	}
	drunk := 0
	for m := range milks {
		if milks[m].Name = cheeses.Milk(m).String(); milks[m].N > 0 {
			drunk++
		}
	}
	page.Totals = []PassportTotal{
		{len(of), "of " + atlas.Count(len(d.Cheeses.All())) + " cheeses"}, {len(tasted), fmt.Sprintf("of %d countries", len(d.Places.Countries()))},
		{drunk, fmt.Sprintf("of %d milks", len(milks))},
	}
	if len(of) == 0 {
		page.None = noStamps
	}
	return page
}

func (d *Desk) passportMap(room image.Point, tasted map[string]int) atlas.MapChart {
	view := worldExtent.Whole()
	if d.page.Tastings.Closer {
		view = europe
	}
	return atlas.MapChart{Frame: worldExtent.On(view, room.X, room.Y), Outlines: d.Outlines, Counts: tasted}
}

// OpenTasted opens the country drawn at a pixel of the passport's map in a room, tasted or not.
func (d *Desk) OpenTasted(at, room image.Point) { d.OpenAt(at, d.passportMap(room, d.countryCounts())) }

// stamps are those of the countries tasted, the first of them first.
func (d *Desk) stamps(tasted map[string]int, began map[string]dates.Date) (all []Stamp) {
	held := d.countryCounts()
	var at []int
	countries := d.Places.Countries()
	for i, c := range countries {
		if tasted[c.Code] > 0 {
			at = append(at, i)
		}
	}
	day := func(i int) dates.Date { return began[countries[i].Code] }
	slices.SortStableFunc(at, func(a, b int) int { return cmp.Or(day(a).Compare(day(b)), cmp.Compare(a, b)) })
	for _, i := range at {
		c := countries[i]
		of := fmt.Sprintf("%d of %s", tasted[c.Code], cheesesSaid(held[c.Code]))
		all = append(all, Stamp{At: i, Land: c.Name, Of: of, Day: day(i).Format(stampForm)})
	}
	return all
}

// fromEurope says that a cheese is from a country there.
func (d *Desk) fromEurope(c *cheeses.Cheese) bool {
	return slices.ContainsFunc(c.Lands, func(code string) bool { return d.Places.Country(code).Continent == europeName })
}
