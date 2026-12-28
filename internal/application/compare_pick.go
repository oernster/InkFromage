package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/letters"
)

// ComparedChoice is a cheese to pick by its place in the atlas.
type ComparedChoice struct {
	Name string
	At   int
}

// ComparedLetter is a letter the names start with; First is the first of them.
type ComparedLetter struct {
	Letter string
	First  int
}

// PickPage asks which cheese stands beside the others: all that do not yet, by their names.
type PickPage struct {
	Asks    string
	Of      []ComparedChoice
	Letters []ComparedLetter
	Page    int
}

// ThePick is that page.
func (d *Desk) ThePick() PickPage {
	at := &d.page.Cheeses
	of := d.compared(at)
	var names []string
	for _, c := range of {
		names = append(names, c.Name)
	}
	page := PickPage{Asks: "Which cheese stands beside " + atlas.InARow(names) + "?"}
	if at.Place < len(of) {
		page.Asks = "Which cheese takes the place of " + names[at.Place] + "?"
	}
	for i, c := range d.Cheeses.All() {
		if slices.Contains(of, d.Cheeses.Cheese(c.ID)) {
			continue
		}
		for _, r := range letters.Fold(c.Name) {
			if l := strings.ToUpper(string(r)); len(page.Letters) == 0 || page.Letters[len(page.Letters)-1].Letter != l {
				page.Letters = append(page.Letters, ComparedLetter{l, len(page.Of)})
			}
			break
		}
		page.Of = append(page.Of, ComparedChoice{Name: c.Name, At: i})
	}
	return page
}
