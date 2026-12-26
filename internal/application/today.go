package application

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"remarkablepro-common/domain/dates"

	"inkfromage/internal/domain/cheeses"
)

// DayTile is the cheese of the day as the front page shows it: At is its place in the atlas,
// Look the sentences of its look and taste that have to stand there and More those that
// may. Its name is empty where no cheese has all it takes.
type DayTile struct {
	ID, Name, Under string
	Look, More      []string
	At              int
}

// DayHeading stands over it.
const DayHeading = "Cheese of the day"

// enoughOfTheDay is how many letters have to be told of a cheese to fill its place there.
const enoughOfTheDay = 160

// toldOfTheDay are the sentences of a cheese's look and taste and those that follow them.
func toldOfTheDay(c *cheeses.Cheese) (look, more []string) {
	return c.Words[cheeses.Taste], slices.Concat(c.Words[cheeses.Made], c.Words[cheeses.Past])
}

// canHaveADay reports whether a cheese has all its place there takes: a photograph, a country,
// a sentence of its look or taste and enough told in all.
func (d *Desk) canHaveADay(c *cheeses.Cheese) bool {
	look, more := toldOfTheDay(c)
	letters := utf8.RuneCountInString(strings.Join(slices.Concat(look, more), " "))
	return c.Kind != cheeses.Related && c.Picture != nil && len(d.landsOf(c)) > 0 && len(look) > 0 && letters >= enoughOfTheDay
}

// cheeseOfTheDay is one of those that can. It goes by the date alone, so it stays all day and
// changes at midnight (FR-019).
func (d *Desk) cheeseOfTheDay() DayTile {
	var of []*cheeses.Cheese
	for i := range d.Cheeses.All() {
		if c := &d.Cheeses.All()[i]; d.canHaveADay(c) {
			of = append(of, c)
		}
	}
	if len(of) == 0 {
		return DayTile{}
	}
	// By their IDs: a name mended in the data does not change the order of the days.
	slices.SortFunc(of, func(p, q *cheeses.Cheese) int { return cmp.Compare(p.ID, q.ID) })
	c := of[turnOf(d.own.Today(), len(of))]
	under := allOf(d.landsOf(c))
	if c.Milks != 0 {
		var of []string
		for _, m := range milksOf(c) {
			of = append(of, m+"'s")
		}
		under += ", " + allOf(of) + " milk"
	}
	look, more := toldOfTheDay(c)
	return DayTile{ID: c.ID, Name: c.Name, Under: under, Look: look, More: more, At: d.Cheeses.Place(c.ID)}
}

// turnOf is which of n has its turn on a day: every one has had one before any has a second.
// Neighbours in the order of the letters do not follow one another.
func turnOf(day dates.Date, n int) int {
	const (
		aDay          = 24 * 60 * 60
		golden, parts = 618, 1000 // the share of n that lands farthest from the days before
	)
	step := max(1, n*golden/parts)
	for common(step, n) != 1 { // else some would never come
		step++
	}
	days := int(time.Date(day.Year, day.Month, day.Day, 0, 0, 0, 0, time.UTC).Unix() / aDay)
	return ((days%n + n) % n) * step % n // a clock may stand before 1970
}

// common is the greatest number that divides both.
func common(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
