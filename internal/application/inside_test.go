package application_test

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/foods"
	"inkfromage/testkit"
)

// FR-092, FR-097: Roquefort's foods with their tables' own digits; what a table does not give is
// said not to be and salt is not worked out from sodium.
func TestWhatIsInACheese(t *testing.T) {
	t.Parallel()
	d := opened()
	d.on("roquefort")
	d.SeeAlso(0)
	same(t, "the title", d.Head().Title, "Roquefort")
	same(t, "the sources", d.Head().Credit, "Anses, Ciqual 2025, CC BY 4.0; CoFID 2021, OGL 3.0; Matvaretabellen 2026, CC BY 4.0.")
	same(t, "notes are of the cheese", d.Head().Notes != "", true)
	page := d.TheInside()
	same(t, "which", page.Where, "Foods 1 to 3 of 5")
	has(t, "the note", page.Note, "Tables borrow from one another")
	var rows []string
	for i, r := range page.Rows {
		words := r.Name
		for _, c := range page.Columns {
			if words += " | " + c.Cells[i].Words; c.Cells[i].Given == (c.Cells[i].Words == NotGiven) {
				t.Errorf("%s: %+v", r.Name, c.Cells[i])
			}
		}
		rows = append(rows, words)
	}
	same(t, "the rows", strings.Join(rows, "\n"), `Water | 41.9 g | 41.3 g | 50 g
Fat | 33.9 g | 32.9 g | 31 g
of which saturated | 24.9 g | 20.70 g | 20.2 g
Protein | 19.5 g | 19.7 g | 19 g
Carbohydrate | a trace | a trace | 0 g
Salt | 3.22 g | not given | 4 g
Sodium | 1290 mg | 1670 mg | 1600 mg
Calcium | 660 mg | 530 mg | 608 mg
Energy | 1590 kJ, 384 kcal | 1552 kJ, 375 kcal | 1470 kJ, 355 kcal`)
	same(t, "a column", page.Columns[1].Land+": "+page.Columns[1].Food, "United Kingdom: Cheese, Roquefort")
	same(t, "what is left", page.Columns[1].Layers[3].Words, "The rest 6.1 g")
	d.MoreFoods()
	same(t, "the others", d.TheInside().Where, "Foods 4 to 5 of 5")
	d.MoreFoods()
	same(t, "round again", d.TheInside().Where, page.Where)
}

// FR-092: the shares of every food make the whole and no more; one alone is told as one.
func TestTheSharesOfEveryFood(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range d.Cheeses.All() {
		of := len(d.Foods.Of(c.ID))
		if of == 0 {
			continue
		}
		d.SeeInside(c.ID)
		for seen := 0; seen < of; d.MoreFoods() {
			page := d.TheInside()
			seen += len(page.Columns)
			same(t, c.Name+" has more", page.More, of > MostInside)
			for _, column := range page.Columns {
				all := 0.0
				for _, l := range column.Layers {
					all += l.Part
				}
				if all < .999 || all > 1.001 {
					t.Errorf("%s, %s: the shares come to %v", c.Name, column.Food, all)
				}
			}
		}
	}
	d.SeeInside("comte")
	same(t, "one food", d.TheInside().Where+d.TheInside().Note, "This is the table's own food, not always the protected cheese.")
	d.SeeInside("stilton")
	same(t, "all there are", d.TheInside().Where, "")
}

// foodsOf is a desk of two cheeses with some foods of theirs.
func foodsOf(tables []foods.Table, entries ...foods.Entry) *Desk {
	from := testkit.Sources()
	from.Cheeses = cheeses.New([]cheeses.Cheese{{ID: "a", Name: "Alpha"}, {ID: "b", Name: "Beta"}})
	from.Foods = foods.New(tables, entries)
	return Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// FR-092, FR-097: a bound is told as one, energy in the unit there is; two foods of one table are
// credited once and a last one is told to be one.
func TestFoodsOfFewWords(t *testing.T) {
	t.Parallel()
	e := foods.Entry{Cheese: "a", Table: "t"}
	e.Holds[foods.Water], e.Holds[foods.Fat], e.Holds[foods.Protein], e.Holds[foods.Kilojoules] = "60", "<0.1", "50", "900.123"
	d := foodsOf([]foods.Table{{ID: "t", Land: "Here", Short: "T", Licence: "CC0"}}, e, e, e, e)
	d.SeeInside("a")
	same(t, "the credit", d.Head().Credit, "T, CC0.")
	c := d.TheInside().Columns[0]
	same(t, "a bound", c.Cells[1].Words, "less than 0.1 g")
	same(t, "energy", c.Cells[8].Words, "900 kJ")
	same(t, "none is left", c.Layers[3].Part, 0.0)
	d.MoreFoods()
	same(t, "the last", d.TheInside().Where, "Food 4 of 4")
}

// FR-094: France's table by salt, from either end, then the next table that gives salt.
func TestRankedWithinOneTable(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeInside("roquefort")
	d.RankInside()
	salt := 3
	d.RankByPart(salt)
	same(t, "the title", d.Head().Title, "Sorted")
	same(t, "the source", d.Head().Credit, "Figures: Anses, Ciqual 2025, CC BY 4.0. Photographs: on each cheese's page.")
	page := d.TheRankedInside()
	same(t, "the heading", page.Heading+" | "+page.Turn, "Most salt first, by France's table | Least salt first")
	same(t, "the count", page.Left, fmt.Sprintf("Not a score for quality. The figures are of 100 g. %d cheeses have one here.", len(page.Rows)))
	same(t, "the first", page.Rows[0].Name+" "+page.Rows[0].Value, "Bleu des Causses 3.4 g")
	same(t, "the one looked at", page.Rows[page.Chosen].ID, "roquefort")
	d.TurnRanked()
	same(t, "turned", d.TheRankedInside().Turn, "Most salt first")
	for first := d.Page().Cheeses.Table; ; {
		d.OtherRanking()
		at := d.Page().Cheeses.Table
		if at == first {
			break
		}
		rows := d.TheRankedInside().Rows
		same(t, at+" ranks some", len(rows) > 1, true)
		for _, r := range rows {
			if e := d.Foods.In(at, r.ID); e == nil || !e.Holds[foods.Salt].Given() {
				t.Errorf("%s: %s has no salt there", at, r.Name)
			}
		}
	}
	d.RankByPart(0)
	d.OtherRanking()
	d.OtherRanking()
	same(t, "a table without salt", d.Page().Cheeses.Table, "frida")
	d.RankByPart(salt)
	same(t, "gives way", d.Page().Cheeses.Table != "frida", true)
	choices := d.TheRankedInside().Choices
	d.RankByPart(choices[len(choices)-1].At)
	same(t, "the official figures", d.Page().Cheeses.View, RankedCheeses)
	same(t, "lead back", d.TheRanked().Other, "In 100 g")
	d.OtherRanking()
	same(t, "to the tables", d.TheRankedInside().Heading[:15], "Most salt first")
}

// FR-094: with one table to rank by none other is offered; where no table can, the page has no rows.
func TestOneTableAlone(t *testing.T) {
	t.Parallel()
	a, b := foods.Entry{Cheese: "a", Table: "t"}, foods.Entry{Cheese: "b", Table: "t"}
	a.Holds[foods.Water], b.Holds[foods.Water] = "60", "0"
	d := foodsOf([]foods.Table{{ID: "s"}, {ID: "t"}}, a, b)
	d.StartRanked()
	d.OtherRanking()
	page := d.TheRankedInside()
	same(t, "its table", d.Page().Cheeses.Table, "t")
	same(t, "none other", page.Other, "")
	same(t, "the rows", fmt.Sprint(len(page.Rows), page.Rows[0].Part, page.Rows[1].Part), "2 1 0")
	d.RankByPart(1)
	same(t, "none by fat", len(d.TheRankedInside().Rows), 0)
}

// FR-008, FR-009: a page kept from before that has what is no longer held shows what is.
func TestKeptPagesOfFoods(t *testing.T) {
	t.Parallel()
	kept := func(at CheesesAt) CheesesAt {
		d := opened(Page{Subject: Cheeses, Cheeses: at})
		d.Return(0)
		return d.Page().Cheeses
	}
	same(t, "a cheese no table has", kept(CheesesAt{View: InsideCheese, Cheese: "cabrales"}).View, OneCheese)
	same(t, "no cheese", kept(CheesesAt{View: InsideCheese}).View, AllCheeses)
	same(t, "too far on", kept(CheesesAt{View: InsideCheese, Cheese: "roquefort", Foods: 9}).Foods, 0)
	same(t, "the second page", kept(CheesesAt{View: InsideCheese, Cheese: "roquefort", Foods: 3}).Foods, 3)
	at := kept(CheesesAt{View: RankedInside, Part: 9, Table: "gone"})
	same(t, "a table and a part", fmt.Sprint(at.Part, at.Table), "0ciqual")
}
