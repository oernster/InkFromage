package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"inkfromage/internal/domain/foods"
)

// MostInside is how many foods stand side by side.
const MostInside = 3

// InsidePage is what 100 g of a cheese holds, a column for each food a table has of it
// (FR-092).
type InsidePage struct {
	Name string
	// Where says which of the foods these are, empty where they are all there are; More that
	// there are others.
	Where string
	More  bool
	// Rows are the names of what is told, in the order of each column's cells.
	Rows    []InsideRow
	Columns []InsideColumn
	// White says what the white of a column is, Note what the columns are of.
	White, Note string
}

// InsideRow is the name of something held; Within says that it is a share of the one before.
type InsideRow struct {
	Name   string
	Within bool
}

// InsideColumn is one food under the country of its table.
type InsideColumn struct {
	Land, Food string
	Layers     []InsideLayer
	Cells      []InsideCell
}

// InsideLayer is a share of the 100 g, from 0 to 1, with its words. The last is what is left.
type InsideLayer struct {
	Words string
	Part  float64
}

// InsideCell is a value in its table's digits; one that is not Given says so.
type InsideCell struct {
	Words string
	Given bool
}

// NotGiven stands for a value its table does not have (FR-097).
const NotGiven = "not given"

const (
	insideName  = "What is in it"
	whiteIs     = "White: what is left of 100 g, worked out."
	oneFood     = "This is the table's own food, not always the protected cheese."
	severalFood = "Each column is that table's own food, not always the protected cheese. Tables borrow from one another, so two that agree may be one measurement."
	wholeOf     = 100.0 // g
)

// insideRows are what a column tells, in the order it is told; a row of several parts tells one
// thing in several units.
var insideRows = []struct {
	InsideRow
	parts []foods.Part
}{
	{InsideRow{Name: "Water"}, []foods.Part{foods.Water}}, {InsideRow{Name: "Fat"}, []foods.Part{foods.Fat}},
	{InsideRow{Name: "of which saturated", Within: true}, []foods.Part{foods.Saturated}}, {InsideRow{Name: "Protein"}, []foods.Part{foods.Protein}},
	{InsideRow{Name: "Carbohydrate"}, []foods.Part{foods.Carbohydrate}}, {InsideRow{Name: "Salt"}, []foods.Part{foods.Salt}},
	{InsideRow{Name: "Sodium"}, []foods.Part{foods.Sodium}}, {InsideRow{Name: "Calcium"}, []foods.Part{foods.Calcium}},
	{InsideRow{Name: "Energy"}, []foods.Part{foods.Kilojoules, foods.Kilocalories}},
}

// layers are the parts drawn as shares of the 100 g.
var layers = []struct {
	name string
	of   foods.Part
}{{"Water", foods.Water}, {"Fat", foods.Fat}, {"Protein", foods.Protein}}

// told is a part in its table's digits; energy, always hundreds, is told to a whole number.
func told(e *foods.Entry, p foods.Part) string {
	a := e.Holds[p]
	if a == foods.Trace {
		return "a trace"
	}
	words := a.Digits() + " " + p.Unit()
	if v, is := a.Number(); is && (p == foods.Kilojoules || p == foods.Kilocalories) {
		words = fmt.Sprintf("%.0f %s", v, p.Unit())
	}
	if bound, less := strings.CutPrefix(words, "<"); less {
		return "less than " + bound
	}
	return words
}

// toldAll is one thing in each unit its table gives it in; empty where it gives none.
func toldAll(e *foods.Entry, of []foods.Part) string {
	var words []string
	for _, p := range of {
		if e.Holds[p].Given() {
			words = append(words, told(e, p))
		}
	}
	return strings.Join(words, ", ")
}

// TheInside is that page.
func (d *Desk) TheInside() InsidePage {
	c, all, from := d.cheese(), d.insideOf(), d.page.Cheeses.Foods
	some := all[from:min(from+MostInside, len(all))]
	page := InsidePage{Name: c.Name, More: len(all) > MostInside, White: whiteIs, Note: oneFood}
	if len(some) > 1 {
		page.Note = severalFood
	}
	if page.More {
		page.Where = fmt.Sprintf("Foods %d to %d of %d", from+1, from+len(some), len(all))
		if len(some) == 1 {
			page.Where = fmt.Sprintf("Food %d of %d", from+1, len(all))
		}
	}
	for _, r := range insideRows {
		page.Rows = append(page.Rows, r.InsideRow)
	}
	for i := range some {
		page.Columns = append(page.Columns, d.column(&some[i]))
	}
	return page
}

func (d *Desk) insideOf() []foods.Entry { return d.Foods.Of(d.page.Cheeses.Cheese) }

func (d *Desk) column(e *foods.Entry) InsideColumn {
	of := InsideColumn{Land: d.Foods.Table(e.Table).Land, Food: e.Name}
	held := 0.0
	for _, l := range layers {
		v, _ := e.Holds[l.of].Number()
		held += v
		of.Layers = append(of.Layers, InsideLayer{Words: l.name + " " + told(e, l.of), Part: v})
	}
	rest := max(0, wholeOf-held)
	of.Layers = append(of.Layers, InsideLayer{Words: fmt.Sprintf("The rest %.1f g", rest), Part: rest})
	for i := range of.Layers { // rounded values can come to a little more than the whole
		of.Layers[i].Part /= held + rest
	}
	for _, r := range insideRows {
		words := toldAll(e, r.parts)
		of.Cells = append(of.Cells, InsideCell{Words: cmp.Or(words, NotGiven), Given: words != ""})
	}
	return of
}

// insideCredit credits each table of the page once.
func (d *Desk) insideCredit() string {
	all, from := d.insideOf(), d.page.Cheeses.Foods
	var of []string
	for _, e := range all[from:min(from+MostInside, len(all))] {
		if c := creditOf(d.Foods.Table(e.Table)); !slices.Contains(of, c) {
			of = append(of, c)
		}
	}
	return strings.Join(of, "; ") + "."
}

func creditOf(t *foods.Table) string { return t.Short + ", " + t.Licence }

// SeeInside shows what is in a cheese, from its first food on; it is offered only where a table
// has one (FR-097).
func (d *Desk) SeeInside(id string) {
	d.SeeCheese(id)
	d.page.Cheeses.View, d.page.Cheeses.Foods = InsideCheese, 0
}

// MoreFoods shows the next of them, after the last the first.
func (d *Desk) MoreFoods() {
	at := &d.page.Cheeses
	if at.Foods += MostInside; at.Foods >= len(d.insideOf()) {
		at.Foods = 0
	}
}

// tableRanking is a part that the cheeses of one table are ranked by.
type tableRanking struct {
	label string
	part  foods.Part
}

// tableRankings are in the order of their buttons. What is kept has their places, so a new one
// goes at the end.
var tableRankings = []tableRanking{
	{"Water", foods.Water}, {"Fat", foods.Fat}, {"Protein", foods.Protein}, {"Salt", foods.Salt}, {"Energy", foods.Kilojoules},
}

// officialLabel is the button to the rankings by the figures of the official documents;
// tablesLabel and nextTable stand beside a ranking's heading.
const (
	officialLabel = "Official"
	tablesLabel   = "In 100 g"
	nextTable     = "Another table"
)

// TheRankedInside is the cheeses of one table by what 100 g of them holds (FR-094).
func (d *Desk) TheRankedInside() RankedPage {
	at := d.page.Cheeses
	of, table := tableRankings[at.Part], d.Foods.Table(at.Table)
	page := RankedPage{InTable: true, Heading: fmt.Sprintf(leastOfForm, lower(of.label)), Turn: fmt.Sprintf(mostOfForm, lower(of.label))}
	if at.Most {
		page.Heading, page.Turn = page.Turn, page.Heading
	}
	page.Heading += ", by " + table.Called
	for i, r := range tableRankings {
		page.Choices = append(page.Choices, RankedChoice{r.label, i == at.Part, i})
	}
	page.Choices = append(page.Choices, RankedChoice{Label: officialLabel, At: len(tableRankings)})
	if d.tableFor(at.Part, d.afterTable(at.Table)) != at.Table {
		page.Other = nextTable
	}
	for i, c := range d.Cheeses.All() {
		if e := d.Foods.In(at.Table, c.ID); e != nil {
			if v, is := e.Holds[of.part].Number(); is {
				page.Rows = append(page.Rows, RankedRow{ID: c.ID, Name: c.Name, Value: told(e, of.part), Held: c.Picture != nil, Part: v, At: i})
			}
		}
	}
	page.Left = fmt.Sprintf("%s The figures are of 100 g. %d cheeses have one here.", notQuality, len(page.Rows))
	page.order(at)
	return page
}

// figuresIn counts the cheeses a table can rank by a part.
func (d *Desk) figuresIn(table string, part int) (n int) {
	for _, c := range d.Cheeses.All() {
		if e := d.Foods.In(table, c.ID); e != nil {
			if _, is := e.Holds[tableRankings[part].part].Number(); is {
				n++
			}
		}
	}
	return n
}

// afterTable is the table after one, after the last the first; that is so of one it does not
// know as well.
func (d *Desk) afterTable(id string) string {
	all := d.Foods.Tables()
	i := slices.IndexFunc(all, func(t foods.Table) bool { return t.ID == id })
	return all[(i+1)%len(all)].ID
}

// tableFor is a table that has cheeses to rank by a part: from, else the next that does. Where
// none has it is from.
func (d *Desk) tableFor(part int, from string) string {
	const least = 2
	id := from
	for range d.Foods.Tables() {
		if d.figuresIn(id, part) >= least {
			return id
		}
		id = d.afterTable(id)
	}
	return from
}

// RankInside ranks by the part last chosen in the table of the first food showing.
func (d *Desk) RankInside() {
	at := &d.page.Cheeses
	at.Table = d.insideOf()[at.Foods].Table
	d.rankInTables()
}

func (d *Desk) rankInTables() {
	at := &d.page.Cheeses
	if d.Foods.Table(at.Table) == nil {
		at.Table = d.afterTable(at.Table)
	}
	at.View, at.Most, at.Table = RankedInside, true, d.tableFor(at.Part, at.Table)
}

// RankByPart chooses what the cheeses of a table are ranked by; after the last of them stand
// the rankings by the official figures.
func (d *Desk) RankByPart(i int) {
	if i >= len(tableRankings) {
		d.StartRanked()
		return
	}
	at := &d.page.Cheeses
	at.Part, at.Table = i, d.tableFor(i, at.Table)
}

// OtherRanking answers the button beside a ranking's heading: from the official figures to the
// tables, from one of those to the next.
func (d *Desk) OtherRanking() {
	at := &d.page.Cheeses
	if at.View != RankedInside {
		d.rankInTables()
		return
	}
	at.Table = d.tableFor(at.Part, d.afterTable(at.Table))
}

// mendInside puts back what a page kept from before has of these pages and no longer holds.
func (d *Desk) mendInside(at *CheesesAt) {
	of := len(d.Foods.Of(at.Cheese))
	if at.View == InsideCheese && of == 0 {
		at.View = OneCheese
	}
	if at.Foods < 0 || at.Foods >= of || at.Foods%MostInside != 0 {
		at.Foods = 0
	}
	if at.Part < 0 || at.Part >= len(tableRankings) {
		at.Part = 0
	}
	if at.View == RankedInside {
		if d.Foods.Table(at.Table) == nil {
			at.Table = d.afterTable(at.Table)
		}
		at.Table = d.tableFor(at.Part, at.Table)
	}
}

// aroundInside is what stands round one of these pages; false for the other pages of the
// cheeses.
func (d *Desk) aroundInside() (Around, bool) {
	switch at := d.page.Cheeses; at.View {
	case InsideCheese:
		name := d.cheese().Name
		return Around{name, d.insideCredit(), insideName + ": " + name}, true
	case RankedInside:
		table := d.Foods.Table(at.Table)
		return Around{sortedName, "Figures: " + creditOf(table) + ". " + photographsFrom, fmt.Sprintf(sortedForm, lower(tableRankings[at.Part].label)) + ", " + table.Short}, true
	}
	return Around{}, false
}

// insideBehind is what About these figures says of the tables of foods.
func (d *Desk) insideBehind() []string {
	var of []string
	for i := range d.Foods.Tables() {
		of = append(of, creditOf(&d.Foods.Tables()[i]))
	}
	return []string{
		"What 100 g of a cheese holds is from the tables of foods of several countries: " + strings.Join(of, "; ") + ". A column is one food of one table with that table's name for it and its digits; one with more than two decimals is rounded to one; energy is rounded to a whole number. A food is taken only where its name is the cheese's; none is smoked, flavoured or made with less fat or salt than usual.",
		"A value that a table does not give is said not to be given; salt is never worked out from sodium. The cheeses are sorted within one table at a time, since each measures in its own way; the order is that of the figure and no cheese is judged better. Where a table has several foods of one cheese, the order takes the first.",
	}
}
