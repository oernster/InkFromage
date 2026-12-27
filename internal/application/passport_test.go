package application_test

import (
	"image"
	"testing"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

var passportRoom = image.Pt(1380, 610)

// traveller is the desk on the passport with tastings of three cheeses of the atlas, one of them twice,
// and of two that are not in it.
func traveller() desk {
	d := recorded(
		tastings.Tasting{Cheese: "feta", Date: december(9)},
		tastings.Tasting{Cheese: "comte", Date: december(20)},
		tastings.Tasting{Cheese: "comte", Date: december(3), Rating: 4},
		tastings.Tasting{Cheese: "roquefort", Date: december(12)},
		tastings.Tasting{Name: "Farm cheese", Date: december(1)},
		tastings.Tasting{Cheese: "an-old-cheese", Date: december(2)},
	)
	d.SeePassport()
	return d
}

// FR-090: a cheese counts once for each of its countries and milks however often it was tasted; one
// that is not in the atlas counts for none. A stamp has the day of the first tasting there and the
// stamps stand in the order of those days.
func TestThePassport(t *testing.T) {
	t.Parallel()
	d := traveller()
	of := d.ThePassport(passportRoom)
	same(t, "cheeses", of.Totals[0], PassportTotal{N: 3, What: "of 493 cheeses"})
	same(t, "countries", of.Totals[1], PassportTotal{N: 2, What: "of 74 countries"})
	same(t, "milks", of.Totals[2], PassportTotal{N: 3, What: "of 6 milks"})
	for i, want := range []PassportMilk{{"Cow", 1}, {"Sheep", 2}, {"Goat", 1}, {"Buffalo", 0}, {"Yak", 0}, {"Camel", 0}} {
		same(t, "a milk", of.Milks[i], want)
	}
	same(t, "how many stamps", len(of.Stamps), 2)
	first, second := of.Stamps[0], of.Stamps[1]
	same(t, "the first", first.Land+", "+first.Day, "France, 3 Dec 2026")
	same(t, "the second", second.Land+", "+second.Day, "Greece, 9 Dec 2026")
	has(t, "how much of it", first.Of, "2 of ")
	same(t, "nothing is missing", of.None, "")
	same(t, "the map", of.Map.Counts["FR"]*10+of.Map.Counts["GR"], 21)
	same(t, "the part", of.Part.Label, "Europe 3")
	d.OpenCountry(first.At)
	same(t, "a stamp opens", d.Head().Title, "France")
}

// Two countries first tasted on one day keep the order of the atlas.
func TestStampsOfOneDay(t *testing.T) {
	t.Parallel()
	d := recorded(tastings.Tasting{Cheese: "feta", Date: december(9)}, tastings.Tasting{Cheese: "comte", Date: december(9)})
	of := d.ThePassport(passportRoom).Stamps
	same(t, "in the atlas's order", of[0].At < of[1].At, true)
}

// FR-095: with no tasting of a cheese of the atlas the passport says how a stamp is earned.
func TestAnEmptyPassport(t *testing.T) {
	t.Parallel()
	d := recorded(tastings.Tasting{Name: "Farm cheese", Date: december(1)})
	d.SeePassport()
	of := d.ThePassport(passportRoom)
	has(t, "how one is earned", of.None, "I tasted this")
	same(t, "none is counted", of.Totals[0].N+of.Totals[1].N+of.Totals[2].N+len(of.Stamps), 0)
}

// FR-090: Europe draws closer with no part marked, then the world again; a tap opens the country
// under it, tasted or not, while one on the sea leaves the page.
func TestThePassportsMap(t *testing.T) {
	t.Parallel()
	d := traveller()
	far := d.ThePassport(passportRoom)
	same(t, "the button", far.Zoom, "Europe closer")
	d.ZoomPassport()
	near := d.ThePassport(passportRoom)
	same(t, "the other way", near.Zoom, "The whole world")
	same(t, "no part", near.Part == nil, true)
	d.OpenTasted(image.Pt(1, 1), passportRoom)
	same(t, "the sea", d.Page().Tastings.View, Passport)
	d.OpenTasted(pixel(near.Map.Frame, 10.5, 51), passportRoom)
	same(t, "one not tasted", d.Head().Title, "Germany")
	d.SeePassport()
	same(t, "it opens on the world", d.ThePassport(passportRoom).Zoom, "Europe closer")
	same(t, "its title", d.Head().Title, "Passport")
	has(t, "its credit", d.Head().Credit, "Natural Earth")
}

// A tasting begun from the passport leads back to it.
func TestTastingFromThePassport(t *testing.T) {
	t.Parallel()
	d := recorded()
	d.SeePassport()
	d.Taste("comte")
	d.LeaveTasting()
	same(t, "back", d.Page().Tastings.View, Passport)
	d.Move(1)
	same(t, "no page stands beside it", d.Page().Tastings.View, Passport)
	same(t, "a stamp", d.ThePassport(passportRoom).Stamps[0].Land, "France")
}
