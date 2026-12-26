package application_test

import (
	"errors"
	"testing"

	"remarkablepro-common/application/journal"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/testkit"
)

// FR-034: a mark is there after a restart; a second tap takes it off. One that cannot be kept is
// said not to be.
func TestCheesesToTry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.own.ToTry.State = []string{"comte", "no such cheese"}
	again := func() *Desk { return Open(testkit.Sources(), d.own.Kept(), d.kept, nil, d.log) }
	kept := again()
	same(t, "kept from before", kept.Wanted("comte"), true)
	same(t, "marking", kept.Want("stilton"), "")
	same(t, "after a restart", again().Wanted("stilton"), true)
	same(t, "no tasting", kept.Tasted("stilton"), false)
	same(t, "unmarking", kept.Want("stilton"), "")
	same(t, "unmarked", kept.Wanted("stilton"), false)
	d.own.ToTry.Err = errors.New("the disk is full")
	same(t, "marking", kept.Want("stilton"), NoteNotMarked)
	same(t, "not marked", kept.Wanted("stilton"), false)
	same(t, "the log", d.log.Says("the disk is full"), true)
	same(t, "marks that cannot be read", again().Wanted("comte"), false)
}

// FR-080, FR-084: a tasting of today is recorded and shown; one that cannot be is said not to be
// and the page stays.
func TestTasting(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheese("comte")
	same(t, "tasting", d.Taste("comte"), "")
	same(t, "what is recorded", d.own.Tastings.State[0], tastings.Tasting{N: 1, Cheese: "comte", Date: testkit.Today})
	same(t, "tasted", d.Tasted("comte"), true)
	same(t, "what is showing", d.Page().Tastings, TastingsAt{View: OneTasting, Tasting: 1})
	d.SeeCheese("comte")
	d.own.Tastings.Err = errors.New("the disk is full")
	same(t, "tasting", d.Taste("comte"), journal.NoteNotKept)
	same(t, "what is showing", d.Page().Subject, Cheeses)
}

// The pages one subject leads to in another.
func TestSeeing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheese("comte")
	same(t, "a cheese", d.Page().Of() == Cheeses && d.Page().Cheeses.View == OneCheese && d.Page().Cheeses.Cheese == "comte", true)
	d.SeeCountry("FR")
	same(t, "a country", d.Page().Of() == World && d.Page().World.View == OneCountry && d.Page().World.Country == "FR", true)
	d.SeeCountries()
	same(t, "the countries", d.Page().World.View, CountryList)
	d.SeeStep("eyes")
	same(t, "a step", d.Page().Making, MakingAt{View: OneStep, Step: "eyes"})
	d.SeeMicrobe("acarus-siro")
	same(t, "a microbe", d.Page().Microbes, MicrobesAt{View: OneMicrobe, Microbe: "acarus-siro"})
	d.SeeMoment("brick-cheese")
	same(t, "a moment", d.Page().History, HistoryAt{View: OneMoment, Moment: "brick-cheese"})
}
