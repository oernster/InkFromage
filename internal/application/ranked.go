package application

import (
	"cmp"
	"fmt"
	"slices"

	"inkfromage/internal/domain/cheeses"
)

// ranking is a figure to rank by: each cheese stands by its least, which the heading says
// (FR-033). least and most are the buttons that put that end first.
type ranking struct {
	by                   cheeses.Field
	heading, least, most string
}

// rankings are in the order of their buttons.
var rankings = []ranking{
	{cheeses.Ageing, "The least time each cheese has to age", "Shortest first", "Longest first"},
	{cheeses.FatInDryMatter, "The least fat each cheese has in its dry matter", "Leanest first", "Richest first"},
	{cheeses.Weight, "The least each cheese weighs", "Lightest first", "Heaviest first"},
	{cheeses.Salt, "The least salt each cheese has", "Least first", "Most first"},
}

const rankedFrom = "Figures: " + official + ". Photographs: on each cheese's page."

func rankingOf(f cheeses.Field) *ranking {
	if i := slices.IndexFunc(rankings, func(r ranking) bool { return r.by == f }); i >= 0 {
		return &rankings[i]
	}
	return nil
}

// RankedChoice is a figure to rank by.
type RankedChoice struct {
	Label string
	On    bool
	By    cheeses.Field
}

// RankedRow is a cheese with its figure. Part is how long its bar is, from 0 to 1 for the
// longest; At is its place in the atlas.
type RankedRow struct {
	ID, Name, Value string
	Held            bool // that there is a photograph of it
	Part            float64
	At              int
}

// RankedPage is the cheeses by one figure.
type RankedPage struct {
	Choices []RankedChoice
	Heading string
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
	page := RankedPage{Heading: of.heading, Turn: of.most}
	if at.Most {
		page.Turn = of.least
	}
	for _, r := range rankings {
		page.Choices = append(page.Choices, RankedChoice{r.by.String(), r.by == at.By, r.by})
	}
	longest, none, mostAlone := 0.0, 0, 0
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
		longest = max(longest, least.Size())
		page.Rows = append(page.Rows, RankedRow{ID: c.ID, Name: c.Name, Value: s.String(), Held: c.Picture != nil, Part: least.Size(), At: i})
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
	page.Left = notRanked(none, mostAlone)
	return page
}

// notRanked counts the cheeses that are not shown.
func notRanked(none, mostAlone int) string {
	var of []string
	if none > 0 {
		of = append(of, fmt.Sprintf("%d with no such figure of the whole cheese", none))
	}
	if mostAlone > 0 {
		of = append(of, fmt.Sprintf("%d with only an upper limit", mostAlone))
	}
	if len(of) == 0 {
		return ""
	}
	return "Not shown: " + allOf(of) + "."
}

// StartRanked shows the ranking by the figure it was last by with the most first.
func (d *Desk) StartRanked() {
	d.page.Subject = Cheeses
	d.page.Cheeses.View, d.page.Cheeses.Most = RankedCheeses, true
}

// RankBy chooses the figure; TurnRanked puts the other end first.
func (d *Desk) RankBy(f cheeses.Field) { d.page.Cheeses.By = f }
func (d *Desk) TurnRanked()            { d.page.Cheeses.Most = !d.page.Cheeses.Most }
