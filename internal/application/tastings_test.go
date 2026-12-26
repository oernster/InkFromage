package application_test

import (
	"errors"
	"testing"
	"time"

	"remarkablepro-common/application/journal"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

var errFull = errors.New("the disk is full")

// december is a day of the month every test is in.
func december(day int) dates.Date {
	return dates.Date{Year: 2026, Month: time.December, Day: day}
}

// recorded is the desk on the tastings with some recorded, numbered in their order.
func recorded(of ...tastings.Tasting) desk {
	d := opened()
	for i, t := range of {
		d.own.Tastings.State = append(d.own.Tastings.State, t.Numbered(i+1))
	}
	d.reopen()
	d.Show(Tastings)
	return d
}

// reopen is the app started again over what is kept.
func (d *desk) reopen() {
	d.Desk = Open(d.Sources, d.own.Kept(), d.kept, nil, d.log)
}

// writes puts one stroke in the notebook of the tasting showing.
func (d desk) writes(t *testing.T) {
	t.Helper()
	n := d.WriteTasting()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	if err := n.Saving()(); err != nil {
		t.Fatal(err)
	}
}

// FR-082: the latest first, each with its date, cheese, rating and the first of the writing. A
// cheese the atlas no longer has is called by its ID; one of the reader's own by its name, else
// as theirs (FR-081).
func TestTheListOfTastings(t *testing.T) {
	t.Parallel()
	d := recorded(
		tastings.Tasting{Cheese: "comte", Date: december(20), Rating: 4},
		tastings.Tasting{Cheese: "roquefort", Date: december(24)},
		tastings.Tasting{Name: "Farm cheese", Date: december(19)},
		tastings.Tasting{Date: december(18)},
		tastings.Tasting{Cheese: "an-old-cheese", Date: december(17)},
		tastings.Tasting{Cheese: "comte", Date: december(16)},
	)
	p := d.TheTastings()
	want := []struct {
		name, date string
		rating     int
		own        bool
	}{
		{"Roquefort", "24 December 2026", 0, false}, {"Comté", "20 December 2026", 4, false}, {"Farm cheese", "19 December 2026", 0, true},
		{"A cheese of yours", "18 December 2026", 0, true}, {"An old cheese", "17 December 2026", 0, true}, {"Comté", "16 December 2026", 0, false},
	}
	for i, w := range want {
		l := p.Lines[i]
		same(t, "a name", l.Name, w.name)
		same(t, "its date", l.Date, w.date)
		same(t, "its rating", l.Rating, w.rating)
		same(t, "a cheese of the reader's own", l.Own, w.own)
		same(t, "a photograph", l.Held, !w.own)
	}
	same(t, "all of them", p.Tasted, "Tasted: 6 tastings of 3 cheeses and 2 of your own")
	same(t, "nothing is said", p.None+p.Note, "")

	same(t, "nothing is written", len(p.Lines[0].Writing()), 0)
	d.SeeTasting(p.Lines[0].Number)
	d.writes(t)
	d.LeaveTasting()
	same(t, "its writing", len(d.TheTastings().Lines[0].Writing()), 1)
	same(t, "the one last looked at", d.TheTastings().Chosen, 0)
	d.reopen()
	same(t, "after a restart", len(d.TheTastings().Lines[0].Writing()), 1)
}

// FR-082: what is counted, in words.
func TestCountingTastings(t *testing.T) {
	t.Parallel()
	comte, own := tastings.Tasting{Cheese: "comte"}, tastings.Tasting{Name: "Farm cheese"}
	for want, of := range map[string][]tastings.Tasting{
		"Tasted: 1 tasting of 1 cheese":                    {comte},
		"Tasted: 2 tastings of 1 cheese":                   {comte, comte},
		"Tasted: 2 tastings of 1 cheese of your own":       {own, own},
		"Tasted: 3 tastings of 1 cheese and 2 of your own": {comte, own, {}},
	} {
		same(t, "the heading", recorded(of...).TheTastings().Tasted, want)
	}
}

// FR-085: with nothing recorded the page says how to record one; a list that could not be read is
// said to be unreadable.
func TestNoTastings(t *testing.T) {
	t.Parallel()
	d := recorded()
	p := d.TheTastings()
	same(t, "the heading", p.Tasted, "Tasted")
	same(t, "how to record one", p.None != "" && p.NoneToTry != "" && p.Note == "", true)
	d.own.Tastings.Err = errFull
	d.reopen()
	same(t, "one that cannot be read", d.TheTastings().Note, journal.NoteNotRead)
}

// FR-034, FR-082: the cheeses to try stand beside the list with where they are from, the last
// marked first.
func TestToTry(t *testing.T) {
	t.Parallel()
	d := recorded()
	for _, id := range []string{"cottage-cheese", "feta", "comte"} {
		same(t, "marking", d.Want(id), "")
	}
	of := d.TheTastings().ToTry
	same(t, "the first", of[0], ToTry{ID: "comte", Name: "Comté", From: "France", Held: true})
	same(t, "one of no country", of[2].From, NotKnown)
	same(t, "none is said to be there", d.TheTastings().NoneToTry, "")
	d.toTry(t, "quesillo", "Nicaragua and 2 more")
}

func (d desk) toTry(t *testing.T, id, from string) {
	t.Helper()
	d.Want(id)
	of := d.TheTastings().ToTry[0]
	first := d.Places.Country(d.Cheeses.Cheese(id).Lands[0]).Name
	same(t, "from several", of.From, first+from[len("Venezuela"):])
}

// FR-080, FR-083: a tasting's date and rating change and are there after a restart; the clock of
// the tablet limits neither. Two of one cheese stay two.
func TestChangingATasting(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Taste("comte")
	d.LeaveTasting()
	d.Taste("comte")
	same(t, "both are kept", len(d.own.Tastings.State), 2)
	same(t, "rating", d.RateTasting(tastings.Best+1), "")
	same(t, "moving", d.MoveTasting(2), "")
	of, showing := d.TheTasting()
	same(t, "it shows", showing, true)
	same(t, "its rating", of.Rating, tastings.Best)
	same(t, "its date", of.Date, "28 December 2026")
	d.RateTasting(tastings.Unrated)
	d.MoveTasting(-3)
	d.reopen()
	d.SeeTasting(2)
	of, _ = d.TheTasting()
	same(t, "after a restart", of.Date, "25 December 2026")
	same(t, "with no rating", of.Rating, tastings.Unrated)
}

// FR-084: a change that cannot be kept is said not to be and the tasting stays as it was; so does
// one that cannot be deleted.
func TestATastingThatCannotBeKept(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Taste("comte")
	d.writes(t)
	d.own.Tastings.Err = errFull
	same(t, "rating", d.RateTasting(3), journal.NoteNotKept)
	same(t, "moving", d.MoveTasting(1), journal.NoteNotKept)
	note, dropped := d.DropTasting()
	same(t, "deleting", note, journal.NoteNotKept)
	same(t, "it stays", dropped, false)
	of, _ := d.TheTasting()
	same(t, "its date", of.Date, "26 December 2026")
	same(t, "its writing", len(of.Writing()), 1)
	d.LeaveTasting()
	same(t, "another of a name", d.TasteOther("Farm cheese"), journal.NoteNotKept)
	same(t, "the page stays", d.Page().Tastings.View, AllTastings)
	d.own.Tastings.Err = nil
	d.own.Books.Set(errFull, nil, nil)
	d.reopen()
	d.Show(Tastings)
	d.TheTastings().Lines[0].Writing()
	same(t, "the log", d.log.Says("notebook"), true)
}

// FR-083: what is asked names the cheese and the date; once deleted nothing of it is left.
func TestDeletingATasting(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Taste("comte")
	d.writes(t)
	same(t, "asked", d.AskDelete(), "Delete the tasting of Comté on 26 December 2026? What you wrote goes with it.")
	_, dropped := d.DropTasting()
	same(t, "deleted", dropped, true)
	same(t, "none is left", len(d.own.Tastings.State)+len(d.own.Books.Names()), 0)
	_, showing := d.TheTasting()
	same(t, "none shows", showing, false)
	same(t, "no longer tasted", d.Tasted("comte"), false)
}

// Done goes back to where the tasting was opened from: the page of a cheese or the list. A page
// of a tasting that is gone opens as the list.
func TestLeavingATasting(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheese("comte")
	d.Taste("comte")
	d.LeaveTasting()
	same(t, "the cheese", d.Page().Subject == Cheeses && d.Page().Cheeses.Cheese == "comte", true)
	d.Show(Tastings)
	d.SeeTasting(1)
	d.First()
	same(t, "the way to the list", d.Page().Tastings, TastingsAt{Tasting: 1})
	d.Contents()
	d.SeeTasting(1)
	d.LeaveTasting()
	same(t, "from the front page", d.Page().Subject, Tastings)
	same(t, "to the list", d.Page().Tastings.View, AllTastings)

	one := Page{Subject: Tastings, Tastings: TastingsAt{View: OneTasting, Tasting: 7}}
	gone := opened(one)
	gone.Return(0)
	same(t, "one that is gone", gone.Page().Tastings.View, AllTastings)
}

// FR-080, FR-081: a cheese is found by a word of any of its names, with nothing entered those to
// try come first. One that is not in the atlas has the name entered, if any.
func TestTheWayToATasting(t *testing.T) {
	t.Parallel()
	d := recorded()
	d.Want("stilton")
	all := d.FindCheese("")
	same(t, "all of them", len(all.Rows), len(d.Cheeses.All()))
	same(t, "the one to try first", all.Rows[0].Name, "Stilton")
	found := d.FindCheese("comte")
	same(t, "found", found.Rows[0].Name+", "+found.Rows[0].Under, "Comté, France")
	same(t, "nothing found", d.FindCheese("zzz").None, "Nothing here is called zzz.")
	same(t, "tasting it", d.TasteFound(found.Rows[0].At), "")
	same(t, "what is recorded", d.own.Tastings.State[0].Cheese, "comte")
	d.LeaveTasting()
	same(t, "another", d.TasteOther(" farm cheese "), "")
	of, _ := d.TheTasting()
	same(t, "its name", of.Name, "Farm cheese")
	d.LeaveTasting()
	same(t, "one with no name", d.TasteOther(""), "")
	of, _ = d.TheTasting()
	same(t, "it is called", of.Name, "A cheese of yours")
}

// FR-002, FR-004: what stands round the pages; the part of About these figures says whose they are.
func TestTheTastingsAreYours(t *testing.T) {
	t.Parallel()
	d := recorded()
	same(t, "the kind of figure", d.Head().Kind, "Yours")
	same(t, "nothing to write notes in", d.Head().Notes, "")
	same(t, "its heading", d.Figures().Body[0].Text, "Tastings")
	same(t, "the tile", d.TheFront().Tastings.Rating, 4)
}
