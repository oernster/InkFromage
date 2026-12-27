package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/geography"

	"inkfromage/internal/domain/places"
)

// WorldView is a page of this subject. What is kept has its number, so a new one goes at the end.
type WorldView int

const (
	WorldMap WorldView = iota
	OneCountry
	CountryList
	worldViews
)

// WorldAt is where the reader is on the map.
type WorldAt struct {
	View WorldView
	// Country is the code of the one last looked at; Map the part of the world shown.
	Country string
	Map     geography.View
	// Near is the part of the country's own map shown; the zero one is how it opens.
	Near geography.View
	// Mark is the ID of a cheese at the mark whose cheeses alone are listed; empty for all of
	// the country's.
	Mark string
}

const (
	countriesTitle = "Countries"

	outlinesCredit  = "Outlines: Natural Earth, public domain."
	worldCredit     = "Countries: " + wiki + ". " + outlinesCredit
	countryCredit   = "Cheeses: " + wiki + ". " + outlinesCredit
	markedCredit    = "Places: Wikidata, CC0. " + countryCredit
	countriesCredit = "Countries: " + wiki + "."
)

// worldTopic is the desk as this subject uses it.
type worldTopic struct{ plainTopic }

func (t worldTopic) Heading() string {
	switch t.page.World.View {
	case OneCountry:
		return t.country().Name
	case CountryList:
		return countriesTitle
	}
	return World.String()
}

func (t worldTopic) Basis() string { return sourced }

func (t worldTopic) Credits() string {
	switch t.page.World.View {
	case OneCountry:
		if len(t.markedCheeses()) > 0 {
			return markedCredit
		}
		return countryCredit
	case CountryList:
		return countriesCredit
	}
	return worldCredit
}

func (t worldTopic) Mend(p *Page) {
	at := &p.World
	if at.View < 0 || at.View >= worldViews {
		at.View = WorldMap
	}
	at.Map = worldExtent.Usable(at.Map)
	of := t.Places.Country(at.Country)
	if of == nil {
		at.Country, at.Near = "", geography.View{}
		if at.View == OneCountry {
			at.View = WorldMap
		}
	} else if at.Near != (geography.View{}) {
		at.Near = t.on(*p).countryExtent().Usable(at.Near)
	}
	if t.Cheeses.Cheese(at.Mark) == nil {
		at.Mark = ""
	}
}

func (t worldTopic) Enter() { t.page.World.View = WorldMap }
func (t worldTopic) Lead()  { t.page.World.View = WorldMap }

// Step goes to the next country by name, from the last one to the first.
func (t worldTopic) Step(n int) {
	if t.page.World.View != OneCountry {
		return
	}
	all := t.Places.Countries()
	for i, c := range all {
		if c.Code == t.page.World.Country {
			t.SeeCountry(all[(i+n+len(all))%len(all)].Code)
			return
		}
	}
}

func (t worldTopic) Called() string { return t.Heading() }

func (t worldTopic) Entries() (all []atlas.Findable[Page]) {
	many := t.countryCounts()
	for _, c := range t.Places.Countries() {
		all = append(all, atlas.Findable[Page]{
			Name: c.Name, Under: World.String() + ": " + cheesesSaid(many[c.Code]), Also: t.Outlines.Land(c.Code).Names,
			Page: Page{Subject: World, World: WorldAt{View: OneCountry, Country: c.Code}},
		})
	}
	return all
}

func (t worldTopic) Behind() (heading string, words []string) {
	all, placed, stateless := t.Cheeses.All(), 0, 0
	for _, c := range all {
		if len(c.Spots) > 0 {
			placed++
		}
		if len(c.Lands) == 0 {
			stateless++
		}
	}
	return World.String(), []string{
		"The countries of a cheese are those its Wikipedia article gives, CC BY-SA 4.0. One of several countries counts in each of them. " +
			fmt.Sprintf("%d of the %d have no country there and stand on no map.", stateless, len(all)),
		MapWords,
		"A cheese's place is the one that its article, its protected name or Wikidata gives; where that lies is Wikidata's, CC0 1.0. " +
			fmt.Sprintf("%d of the %d cheeses have one. The rest are listed with no mark: they are made in many places, come from a wide area or have none that was found.", placed, len(all)) +
			" A mark shows the region or the town a cheese is named for or made in. It is not the address of a maker. The mark of a region stands near its middle. A place outside the country showing has no mark on its map.",
		"The outlines are Natural Earth 5.1.2 at 1:50 million, in the public domain. They show who holds a border and not who claims it. Antarctica is left out.",
	}
}

// country is the one showing.
func (d *Desk) country() *places.Country { return d.Places.Country(d.page.World.Country) }

// OpenCountry shows the one in place i of the atlas's own.
func (d *Desk) OpenCountry(i int) { d.SeeCountry(d.Places.Countries()[i].Code) }

// countryCounts are how many cheeses are from each country by its code (FR-040).
func (d *Desk) countryCounts() map[string]int {
	many := map[string]int{}
	for _, c := range d.Cheeses.All() {
		for _, l := range c.Lands {
			many[l]++
		}
	}
	return many
}

func cheesesSaid(n int) string {
	if n == 1 {
		return "1 cheese"
	}
	return atlas.Count(n) + " cheeses"
}
