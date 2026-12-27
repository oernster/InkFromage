package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/testkit"
)

// FR-033, FR-036: the ranking opens by ageing with the longest first, each by its least; what
// has no such figure stands in a count; Grana Padano is not ranked by its Riserva.
func TestTheRankingOpens(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartRanked()
	of := d.TheRanked()
	same(t, "the title", d.Head().Title, "Sorted")
	same(t, "the source", d.Head().Credit, "Figures: European Union, CC BY 4.0. Photographs: on each cheese's page.")
	same(t, "how they stand", of.Heading, "Longest first: the least time each has to age")
	same(t, "the other end", of.Turn, "Shortest first")
	first := of.Rows[0]
	same(t, "the first", fmt.Sprint(first.Name, " ", first.Value, " ", first.Part), "Parmigiano Reggiano at least 12 months 1")
	left, limited := 0, 0
	for _, c := range d.Cheeses.All() {
		if _, ranks := c.Ranks(cheeses.Ageing); !ranks {
			if left++; c.Official(cheeses.Ageing).Known() {
				limited++
			}
		}
	}
	same(t, "all told", len(of.Rows)+left, len(d.Cheeses.All()))
	same(t, "the count", of.Left, fmt.Sprintf("Not a score for quality. Not shown: %d with no such figure and %d with only a maximum.", left-limited, limited))
	same(t, "Grana Padano", slices.ContainsFunc(of.Rows, func(r RankedRow) bool { return r.ID == "grana-padano" }), false)
}

// FR-033, FR-029: each of the four figures ranks from either end, no bar longer than the
// longest; the fat is always that in dry matter.
func TestEachRankingFromEitherEnd(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartRanked()
	var labels []string
	for _, c := range d.TheRanked().Choices {
		labels = append(labels, c.Label)
		d.RankBy(cheeses.Field(c.At))
		down := d.TheRanked()
		d.TurnRanked()
		up := d.TheRanked()
		d.TurnRanked()
		same(t, c.Label+" has as many", len(up.Rows), len(down.Rows))
		same(t, c.Label+" is turned", up.Turn != down.Turn, true)
		for i := range down.Rows {
			if r := down.Rows[i]; r.Part < 0 || r.Part > 1 || i > 0 && r.Part > down.Rows[i-1].Part {
				t.Errorf("%s: %s is out of its place", c.Label, r.Name)
			}
			if i > 0 && up.Rows[i].Part < up.Rows[i-1].Part {
				t.Errorf("%s: %s is out of its place turned round", c.Label, up.Rows[i].Name)
			}
		}
	}
	same(t, "the figures", strings.Join(labels, ", "), "Ageing, Fat in dry matter, Weight, Salt")
	d.SeeCheese(d.TheRanked().Rows[2].ID)
	d.StartRanked()
	same(t, "the figure stays", d.Page().Cheeses.By, cheeses.Salt)
	same(t, "the one last looked at", d.TheRanked().Chosen, 2)
}

// FR-033: the words under a ranking count only what there is to count; a figure of nought has
// no bar.
func TestWhatIsNotRanked(t *testing.T) {
	t.Parallel()
	of := func(least, most *cheeses.Amount) cheeses.Cheese {
		return cheeses.Cheese{ID: fmt.Sprint(least, most), Name: "One", Names: []cheeses.Protected{{Figures: []cheeses.Figure{{Field: cheeses.Ageing, Stated: cheeses.Stated{Least: least, Most: most}}}}}}
	}
	none, some := &cheeses.Amount{Unit: cheeses.Days}, &cheeses.Amount{Number: figures.Decimal{Digits: 9}, Unit: cheeses.Days}
	for want, c := range map[string]cheeses.Cheese{
		"": of(none, nil), " Not shown: 1 with only a maximum.": of(nil, some), " Not shown: 1 with no such figure.": {ID: "a", Name: "A"},
	} {
		d := over(testkit.NewOwn(), c)
		d.StartRanked()
		page := d.TheRanked()
		same(t, "what is said", page.Left, "Not a score for quality."+want)
		for _, r := range page.Rows {
			same(t, "a bar of nought", r.Part, 0)
		}
	}
}
