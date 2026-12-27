package application_test

import (
	"testing"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/testkit"
)

// FR-091: the copy holds every tasting, the latest first, with what is told of each and what was
// written; the page says where it is.
func TestCopyingTheTastings(t *testing.T) {
	t.Parallel()
	d := recorded(tastings.Tasting{Name: "Farm cheese", Date: december(1)}, tastings.Tasting{Cheese: "comte", Date: december(20), Rating: 4})
	d.SeeTasting(2)
	d.writes(t)
	same(t, "copying", d.CopyTastings(), "")
	of := d.own.Copies.Last.Tastings
	same(t, "all of them", len(of), 2)
	same(t, "the latest", of[0].Called, "Comté")
	same(t, "its day", of[0].Rows[0].Value, "20 December 2026")
	same(t, "its rating", of[0].Rows[1].Value, "4 of 5")
	same(t, "what was written", len(of[0].Written.Pages), 1)
	same(t, "no rating", of[1].Called+", "+of[1].Rows[1].Value, "Farm cheese, "+NoRating)
	page := d.TheCopied()
	same(t, "where", page.Where+" "+page.Path, "All 2 tastings are in one file on this tablet: "+testkit.CopyPath)
	same(t, "nothing is missing", page.Short, "")
	has(t, "its credit", d.Head().Credit, "Nothing of it leaves the tablet")

	d.First()
	same(t, "the way back", d.Page().Tastings.View, AllTastings)
	one := recorded(tastings.Tasting{Cheese: "comte", Date: december(1)})
	one.CopyTastings()
	same(t, "one alone", one.TheCopied().Where, "Your tasting is in a file on this tablet:")
}

// The page of a copy is not there after a restart, since what it says is no longer known.
func TestACopyIsNotKept(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Tastings, Tastings: TastingsAt{View: CopiedTastings}})
	d.Return(0)
	same(t, "the list", d.Page().Tastings.View, AllTastings)
}

// FR-096: a copy that cannot be written is said so on the list with the tastings as they were;
// handwriting that cannot be read is counted.
func TestACopyThatFails(t *testing.T) {
	t.Parallel()
	d := recorded(tastings.Tasting{Cheese: "comte", Date: december(1)}, tastings.Tasting{Cheese: "feta", Date: december(2)})
	d.own.Copies.Err = errFull
	d.SeePassport()
	has(t, "the note", d.CopyTastings(), "not written")
	same(t, "the page", d.Page().Tastings.View, AllTastings)
	same(t, "the tastings", len(d.own.Tastings.State), 2)
	same(t, "the log", d.log.Says("copying"), true)
	d.own.Copies.Err = nil
	d.own.Books.Set(errFull, nil, nil)
	same(t, "with no handwriting", d.CopyTastings(), "")
	same(t, "it is said", d.TheCopied().Short, "The handwriting of 2 tastings could not be read. It is not in the file.")
}
