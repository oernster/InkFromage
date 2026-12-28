package application

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"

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
	c := of[d.own.Today().Turn(len(of))]
	under := atlas.InARow(d.landsOf(c))
	if c.Milks != 0 {
		var of []string
		for _, m := range milksOf(c) {
			of = append(of, m+"'s")
		}
		under += ", " + atlas.InARow(of) + " milk"
	}
	look, more := toldOfTheDay(c)
	return DayTile{ID: c.ID, Name: c.Name, Under: under, Look: look, More: more, At: d.Cheeses.Place(c.ID)}
}
