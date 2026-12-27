package application

import (
	"slices"

	"remarkablepro-common/application/journal"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"

	"inkfromage/internal/domain/tastings"
)

// Books are the notebooks of the tastings by their numbers.
type Books interface {
	journal.Notebooks
	Read(number int) (ink.Book, error)
	Write(number int, b ink.Book) error
}

// Marks keeps the IDs of the cheeses to try. Read answers none when there are none.
type Marks interface {
	Read() ([]string, error)
	Write([]string) error
}

// Own is where what the reader records is kept. Today is the day by the tablet's clock.
type Own struct {
	Tastings journal.Store[tastings.Tasting]
	Books    Books
	ToTry    Marks
	Copier   Copier
	Today    func() dates.Date
}

// NoteNotMarked is said when a mark could not be kept.
const NoteNotMarked = "The mark could not be saved."

// openOwn reads what was recorded before.
func (d *Desk) openOwn() {
	d.tastings = journal.Open(d.own.Tastings, d.own.Books, d.log)
	kept, err := d.own.ToTry.Read()
	if err != nil {
		d.log.Printf("the cheeses to try: %v", err)
		return
	}
	for _, id := range kept {
		if d.Cheeses.Cheese(id) != nil {
			d.toTry = append(d.toTry, id)
		}
	}
}

// Wanted says that a cheese is marked as one to try (FR-034).
func (d *Desk) Wanted(id string) bool { return slices.Contains(d.toTry, id) }

// Want marks a cheese as one to try; a marked one no more. It answers what to tell the
// reader, empty where there is nothing to say.
func (d *Desk) Want(id string) (note string) {
	now := slices.DeleteFunc(slices.Clone(d.toTry), func(o string) bool { return o == id })
	if len(now) == len(d.toTry) {
		now = slices.Insert(now, 0, id)
	}
	if err := d.own.ToTry.Write(now); err != nil {
		d.log.Printf("the cheeses to try: %v", err)
		return NoteNotMarked
	}
	d.toTry = now
	return ""
}

// Tasted says that a tasting of a cheese is recorded, which alone counts as one (FR-034).
func (d *Desk) Tasted(id string) bool {
	return slices.ContainsFunc(d.tastings.Entries(), func(t tastings.Tasting) bool { return t.Cheese == id })
}

// Taste records a tasting of today of a cheese, empty for one not in the atlas, then shows it
// (FR-080, FR-081). Where it cannot be kept the page stays; note says so.
func (d *Desk) Taste(id string) (note string) {
	return d.taste(tastings.Tasting{Cheese: id})
}

func (d *Desk) taste(t tastings.Tasting) (note string) {
	t.Date = d.own.Today()
	kept, note, saved := d.tastings.Keep(t, t.Date)
	if !saved {
		return note
	}
	d.SeeTasting(kept.Number())
	return ""
}
