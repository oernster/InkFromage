package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/tastings"
)

// What the way to a new tasting says.
const (
	ChooseTitle = "Which cheese did you taste?"
	NameTitle   = "A cheese that is not listed here"
	// NameAsked is said over the button that opens the tasting.
	NameAsked = "Enter its name or leave it out and write it with the pen."

	askForm = "Delete the tasting of %s on %s? What you wrote goes with it."
)

// TastingPage is one tasting: what stands over its paper. Asks is what is asked before it is
// deleted, once that is asked for (FR-083).
type TastingPage struct {
	TastingLine
	Asks string
}

// TheTasting is the one showing; false on any other page.
func (d *Desk) TheTasting() (TastingPage, bool) {
	t, ok := d.tasting()
	if !ok {
		return TastingPage{}, false
	}
	return TastingPage{TastingLine: d.line(t)}, true
}

// AskDelete is what is asked before the tasting showing is deleted.
func (d *Desk) AskDelete() string {
	t, _ := d.tasting()
	return fmt.Sprintf(askForm, d.called(t), t.Date.Format(dayForm))
}

// tasting is what is recorded of it.
func (d *Desk) tasting() (tastings.Tasting, bool) {
	i := d.place(d.page.Tastings.Tasting)
	if d.page.Subject != Tastings || d.page.Tastings.View != OneTasting || i < 0 {
		return tastings.Tasting{}, false
	}
	return d.tastings.Entries()[i], true
}

// WriteTasting is the notebook of the tasting showing, open to be written in with the pens every
// notebook shares.
func (d *Desk) WriteTasting() *notebook.Notebook {
	t, _ := d.tasting()
	return d.Kit().Open(d.called(t), notebook.Place{
		Read:  func() (ink.Book, error) { return d.own.Books.Read(t.N) },
		Write: func(b ink.Book) error { return d.own.Books.Write(t.N, b) },
	})
}

// LeaveTasting goes back to where the tasting was opened from: the page of a cheese, the passport, else the
// list.
func (d *Desk) LeaveTasting() {
	delete(d.written, d.page.Tastings.Tasting)
	at := d.page.Tastings
	at.View = AllTastings
	if d.page = d.back; d.page.Subject == Front {
		d.page.Subject = Tastings
	}
	if d.page.Subject == Tastings && d.page.Tastings.View == Passport {
		at.View = Passport
	}
	d.page.Tastings = at
}

// MoveTasting moves the tasting's date by days, to a later one than today's too: the tablet's
// clock may be wrong. RateTasting rates it from 1 to 5, else takes the rating off (FR-083).
// Each answers what to tell the reader, empty where there is nothing to say.
func (d *Desk) MoveTasting(days int) (note string) {
	return d.change(func(t *tastings.Tasting) { t.Date = t.Date.AddDays(days) })
}

func (d *Desk) RateTasting(rating int) (note string) {
	return d.change(func(t *tastings.Tasting) { t.Rating = min(max(rating, tastings.Unrated), tastings.Best) })
}

func (d *Desk) change(how func(*tastings.Tasting)) string {
	t, _ := d.tasting()
	how(&t)
	if _, note, saved := d.tastings.Keep(t, t.Date); !saved {
		return note
	}
	return ""
}

// DropTasting deletes the tasting with what is written of it. Where it cannot, all of it stays and
// note says so.
func (d *Desk) DropTasting() (note string, dropped bool) {
	t, _ := d.tasting()
	return d.tastings.Remove(t)
}

// TasteOther records a tasting of a cheese that is not in the atlas and shows it (FR-081). Its
// name may be left out.
func (d *Desk) TasteOther(name string) (note string) {
	return d.taste(tastings.Tasting{Name: text.Capital(strings.TrimSpace(name))})
}

// FindCheese lists the atlas's cheeses with a name's word starting with what was typed; with
// nothing typed those to try, then all of them.
func (d *Desk) FindCheese(typed string) atlas.Search {
	s := atlas.Search{Typed: typed}
	for _, at := range d.finds(typed) {
		c := d.Cheeses.All()[at]
		s.Rows = append(s.Rows, atlas.Listed{At: at, Name: c.Name, Under: d.from(c.Lands)})
	}
	return s.Told()
}

func (d *Desk) finds(typed string) (places []int) {
	if strings.TrimSpace(typed) != "" {
		var names atlas.Names
		for i, c := range d.Cheeses.All() {
			names.Add(i, append([]string{c.Name, c.Native}, c.Also...)...)
		}
		return names.Find(typed)
	}
	for _, id := range d.toTry {
		places = append(places, d.Cheeses.Place(id))
	}
	for i := range d.Cheeses.All() {
		if !slices.Contains(places, i) {
			places = append(places, i)
		}
	}
	return places
}

// TasteFound records a tasting of the cheese that a row of FindCheese stands for.
func (d *Desk) TasteFound(at int) (note string) { return d.Taste(d.Cheeses.All()[at].ID) }
