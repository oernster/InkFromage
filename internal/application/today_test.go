package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/testkit"
)

// mild is enough told of a cheese for it to have its day.
var mild = strings.Repeat("It is mild and firm. ", 8)

// FR-019: every cheese with a photograph, a country and enough told of its look or taste comes
// once before any comes twice, whatever the clock says; a date gives the same one on every
// start.
func TestTheCheeseOfTheDay(t *testing.T) {
	t.Parallel()
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		d := opened()
		able := map[string]bool{}
		for _, c := range d.Cheeses.All() {
			if c.Kind != cheeses.Related && c.Picture != nil && len(c.Lands) > 0 && len(c.Words[cheeses.Taste]) > 0 && len([]rune(strings.Join(slices.Concat(c.Words[cheeses.Taste], c.Words[cheeses.Made], c.Words[cheeses.Past]), " "))) >= 160 {
				able[c.ID] = true
			}
		}
		seen := map[string]bool{}
		for n := range len(able) {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := d.TheFront().Day; again.ID != of.ID {
				t.Fatalf("%v has %s and %s", d.own.Day, of.ID, again.ID)
			}
			if !able[of.ID] || seen[of.ID] {
				t.Fatalf("%v: %q cannot come or comes again", d.own.Day, of.ID)
			}
			seen[of.ID] = true
			same(t, "where it stands", d.Cheeses.All()[of.At].ID, of.ID)
			same(t, "a sentence of it", len(of.Look) > 0, true)
		}
		same(t, "how many came", len(seen), len(able))
	}
}

// FR-019: however many there are, each has its day before any has a second.
func TestEachHasItsDay(t *testing.T) {
	t.Parallel()
	const most = 40
	var all []cheeses.Cheese
	for n := 1; n <= most; n++ {
		c := cheeses.Cheese{ID: fmt.Sprint(n), Name: fmt.Sprint(n), Lands: []string{"FR"}, Picture: &cited.Picture{}}
		c.Words[cheeses.Taste] = []string{mild}
		all = append(all, c)
		own, seen := testkit.NewOwn(), map[string]bool{}
		d := over(own, all...)
		for range n {
			seen[d.TheFront().Day.ID] = true
			own.Day = own.Day.AddDays(1)
		}
		same(t, "how many came", len(seen), n)
	}
}

// FR-019: what is told of it; where no cheese has all it takes there is none.
func TestWhatIsToldOfTheDay(t *testing.T) {
	t.Parallel()
	c := cheeses.Cheese{ID: "a", Name: "A", Lands: []string{"FR", "IT"}, Picture: &cited.Picture{}}
	c.Words[cheeses.Taste] = []string{mild}
	c.Words[cheeses.Made] = []string{"It is made at night."}
	d := over(testkit.NewOwn(), c)
	same(t, "with no milk known", d.TheFront().Day.Under, "France and Italy")
	c.Milks = cheeses.Set[cheeses.Milk](0).With(cheeses.Cow).With(cheeses.Goat)
	of := over(testkit.NewOwn(), c).TheFront().Day
	same(t, "with its milks", of.Under, "France and Italy, cow's and goat's milk")
	same(t, "its look", of.Look[0]+" "+of.More[0], mild+" It is made at night.")
	c.Words[cheeses.Taste] = []string{"It is mild."}
	same(t, "with little told", over(testkit.NewOwn(), c).TheFront().Day.Name, "")
	c.Words[cheeses.Taste] = []string{mild}
	c.Lands = []string{"??"}
	same(t, "with no country", over(testkit.NewOwn(), c).TheFront().Day.Name, "")
}
