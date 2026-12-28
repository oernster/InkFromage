package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkfromage/internal/domain/cheeses"
)

// ranking is a figure to sort by: each cheese stands by its least, which the heading says after
// the order (FR-033). least and most are the buttons that put that end first.
type ranking struct {
	by                cheeses.Field
	what, least, most string
}

// sortedName is what the reader sees such a page called: an order by one figure, no judgement.
const (
	sortedName  = "Sorted"
	notQuality  = "Not a score for quality."
	sortedForm  = "Sorted by %s"
	mostOfForm  = "Most %s first"
	leastOfForm = "Least %s first"
)

// rankings are in the order of their buttons.
var rankings = []ranking{
	{cheeses.Ageing, "the least time each has to age", "Shortest first", "Longest first"},
	{cheeses.FatInDryMatter, "the least fat in its dry matter", "Leanest first", "Richest first"},
	{cheeses.Weight, "the least each weighs", "Lightest first", "Heaviest first"},
	{cheeses.Salt, "the least each has", "Least salt first", "Most salt first"},
}

const (
	photographsFrom = "Photographs: on each cheese's page."
	rankedFrom      = "Figures: " + official + ". " + photographsFrom
)

func rankingOf(f cheeses.Field) *ranking {
	if i := slices.IndexFunc(rankings, func(r ranking) bool { return r.by == f }); i >= 0 {
		return &rankings[i]
	}
	return nil
}

// RankedChoice is a figure to rank by: At is its number among the official ones, its place among
// those of a table of foods.
type RankedChoice struct {
	Label string
	On    bool
	At    int
}

// RankedRow is a cheese with its figure. Part is how long its bar is, from 0 to 1 for the
// longest; At is its place in the atlas.
type RankedRow struct {
	ID, Name, Value string
	Held            bool // that there is a photograph of it
	Part            float64
	At              int
}

// RankedPage is the cheeses by one figure, InTable by one that a table of foods has.
type RankedPage struct {
	InTable bool
	Choices []RankedChoice
	Heading string
	Other   string // the button beside the heading, empty for none
	Rows    []RankedRow
	// Left says how many are not shown and why. Turn is the button that puts the other end
	// first.
	Left, Turn string
	// Chosen is the row of the cheese last looked at; Page the page of the list to draw.
	Chosen, Page int
}

// TheRanked is that page (FR-033).
func (d *Desk) TheRanked() RankedPage {
	at := d.page.Cheeses
	of := rankingOf(at.By)
	page := RankedPage{Heading: of.least, Turn: of.most, Other: tablesLabel}
	if at.Most {
		page.Heading, page.Turn = page.Turn, page.Heading
	}
	for _, r := range rankings {
		page.Choices = append(page.Choices, RankedChoice{r.by.String(), r.by == at.By, int(r.by)})
	}
	none, mostAlone := 0, 0
	for i, c := range d.Cheeses.All() {
		s, ranks := c.Ranks(at.By)
		if !ranks {
			if c.Official(at.By).Known() {
				mostAlone++
			} else {
				none++
			}
			continue
		}
		least, _ := s.Start()
		page.Rows = append(page.Rows, RankedRow{ID: c.ID, Name: c.Name, Value: s.String(), Held: c.Picture != nil, Part: least.Size(), At: i})
	}
	page.order(at)
	page.Heading += ": " + of.what
	page.Left = strings.TrimSpace(notQuality + " " + notRanked(none, mostAlone))
	return page
}

// order sorts the rows, each Part still in its own unit; then it makes that a share of
// the longest.
func (page *RankedPage) order(at CheesesAt) {
	longest := 0.0
	for _, r := range page.Rows {
		longest = max(longest, r.Part)
	}
	slices.SortStableFunc(page.Rows, func(p, q RankedRow) int { // equal ones stay by their names
		if at.Most {
			p, q = q, p
		}
		return cmp.Compare(p.Part, q.Part)
	})
	for i := range page.Rows {
		if longest > 0 {
			page.Rows[i].Part /= longest
		}
		if page.Rows[i].ID == at.Cheese {
			page.Chosen = i
		}
	}
}

// notRanked counts the cheeses that are not shown.
func notRanked(none, mostAlone int) string {
	var of []string
	if none > 0 {
		of = append(of, fmt.Sprintf("%d with no such figure", none))
	}
	if mostAlone > 0 {
		of = append(of, fmt.Sprintf("%d with only a maximum", mostAlone))
	}
	if len(of) == 0 {
		return ""
	}
	return "Not shown: " + atlas.InARow(of) + "."
}

// StartRanked shows the ranking by the figure it was last by with the most first.
func (d *Desk) StartRanked() {
	d.page.Subject = Cheeses
	d.page.Cheeses.View, d.page.Cheeses.Most = RankedCheeses, true
}

// RankBy chooses the figure; TurnRanked puts the other end first.
func (d *Desk) RankBy(f cheeses.Field) { d.page.Cheeses.By = f }
func (d *Desk) TurnRanked()            { d.page.Cheeses.Most = !d.page.Cheeses.Most }
