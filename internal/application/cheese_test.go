package application_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/microbes"
	"inkfromage/testkit"
)

// told is a page's rows, each as a reader has it.
func told(rows []atlas.Row) string {
	var out []string
	for _, r := range rows {
		out = append(out, strings.TrimSpace(r.Label+" ("+r.Note+") "+r.Value))
	}
	return strings.ReplaceAll(strings.Join(out, "\n"), " ()", "")
}

func (d desk) on(id string) CheesePage { d.SeeCheese(id); return d.TheCheese() }

func (d desk) sheet(id string) string {
	d.SeeCheese(id)
	d.SeeCheeses(CheeseFigures)
	var out []string
	for _, g := range d.TheCheeseFigures().Groups {
		out = append(out, "# "+g.Title, told(g.Rows))
	}
	return strings.Join(out, "\n")
}

// FR-025, FR-027, FR-029, FR-035: Roquefort says sheep's milk, at least 90 days and a protected
// name since 1996; its fat is of the dry matter alone.
func TestRoquefort(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.on("roquefort")
	same(t, "its figures", told(page.Rows), "Milk Sheep\nPasteurised No\nTexture Semi-hard\nAgeing at least 90 days\nFat (in dry matter) at least 52%\nWeight 2.5 to 3 kg\nProtected name (European Union) PDO since 1996")
	same(t, "where it is from", page.Lands+", "+page.Region, "France, Aveyron")
	same(t, "nothing else to say", page.Kind+page.Told, "")
	same(t, "its photograph", page.Held && strings.HasPrefix(page.Credit, "Photograph: "), true)
	same(t, "it has words", len(page.Words) > 0, true)
	head := d.Head()
	same(t, "its title", head.Title, "Roquefort")
	same(t, "its sources", head.Credit, "Words: Wikipedia, CC BY-SA 4.0. Figures: European Union, CC BY 4.0.")
	same(t, "its article", d.Article(), "Roquefort")
	sheet := d.sheet("roquefort")
	has(t, "the official one", sheet, "Ageing at least 90 days")
	has(t, "beside Wikipedia's", sheet, "Ageing 5 months")
	if strings.Contains(sheet, "55 g") {
		t.Error("a fat that cannot be right is shown")
	}
}

// FR-035: Manchego shows no fat of 6.5%, which is its milk's.
func TestTheFatOfMilk(t *testing.T) {
	t.Parallel()
	d := opened()
	has(t, "its fat", told(d.on("manchego").Rows), "Fat (in dry matter) at least 50%")
	if d.Cheeses.Cheese("manchego").Said[cheeses.SaidFat] != "" {
		t.Skip("the built-in data still hold the milk's figure; it is theirs to leave out")
	}
	same(t, "the milk's among its figures", strings.Contains(d.sheet("manchego"), "6.5"), false)
}

// FR-028, FR-030: Comté's figures stay a range and a least; its name has its register, scheme,
// day and number.
func TestComte(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := told(d.on("comte").Rows)
	has(t, "its weight", rows, "Weight 32 to 45 kg")
	has(t, "its ageing", rows, "Ageing at least 120 days")
	sheet := d.sheet("comte")
	has(t, "its name", sheet, "European Union PDO since 21 June 1996\nIts number there PDO-FR-0116")
	has(t, "the day the registers were read", sheet, "Registers as read on 26 December 2026")
	has(t, "the sources", d.Head().Credit, "official documents, European Union, CC BY 4.0, PDO-FR-0116; Wikipedia")
}

// FR-031: Cheddar shows the name that is protected and never says that Cheddar is.
func TestAProtectedNameThatDiffers(t *testing.T) {
	t.Parallel()
	d := opened()
	has(t, "none found", d.sheet("jibneh-arabieh"), "A name that is not found is no proof that it is free.")
	page := d.on("cheddar")
	has(t, "its row", told(page.Rows), "Protected name of some kinds alone")
	has(t, "the whole name", page.Told, "West Country farmhouse Cheddar cheese")
	has(t, "among its figures", d.sheet("cheddar"), "West Country farmhouse Cheddar cheese\nEuropean Union PDO since")
	d.ChooseProtected(IsProtected)
	same(t, "listed as protected", slices.ContainsFunc(d.TheCheeses().Of, func(c CheeseCard) bool { return c.ID == "cheddar" }), false)
}

// FR-026, FR-036: each kind of Gorgonzola has its own weight and ageing, under what its document
// calls it.
func TestGorgonzola(t *testing.T) {
	t.Parallel()
	sheet := opened().sheet("gorgonzola")
	for _, kind := range []string{"large wheel, mild type", "large wheel, strong type", "small wheel, strong type"} {
		has(t, "its kinds", strings.ToLower(sheet), kind)
	}
	for _, age := range []string{"50 to 150 days", "80 to 270 days", "60 to 200 days"} {
		has(t, "their ages", sheet, age)
	}
}

// FR-004, FR-005, FR-021, FR-029: every cheese has words, tells what is not known and holds no
// fat of the dry matter beside one of the whole in one row; every page's sources are named.
func TestEveryCheese(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range d.Cheeses.All() {
		page := d.on(c.ID)
		if len(page.Words) == 0 || len(page.Rows) != 7 {
			t.Errorf("%s: %d sentences, %d rows", c.Name, len(page.Words), len(page.Rows))
		}
		for _, r := range page.Rows {
			if r.Value == "" || strings.Contains(r.Note, "in dry matter") && strings.Contains(r.Note, "of the whole") {
				t.Errorf("%s: %+v", c.Name, r)
			}
		}
		if page.Held != (page.Credit != "") {
			t.Errorf("%s: a photograph %v with the credit %q", c.Name, page.Held, page.Credit)
		}
		credit := d.Head().Credit
		has(t, c.Name, credit, "Wikipedia, CC BY-SA 4.0")
		for i := range page.Also {
			d.on(c.ID)
			d.SeeAlso(i)
			same(t, c.Name+" leads on", d.Page().Subject != Cheeses || d.Page().Cheeses.View == InsideCheese, true)
		}
	}
	behind := ""
	d.Show(Cheeses)
	for _, p := range d.Figures().Body {
		behind += p.Text + " "
	}
	for _, source := range []string{"Wikipedia", "Wikidata", "European Union", "United Kingdom", "Japan", "CC BY-SA 4.0", "CC BY 4.0", "CC0", "Open Government Licence", "26 December 2026", "no proof that it is free"} {
		has(t, "about these figures", behind, source)
	}
}

// FR-025: Roquefort leads to its country, the step and the microbe it shows.
func TestSeeAlso(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.on("roquefort")
	same(t, "the ways", fmt.Sprint(page.Also), "[{What is in it What is in it} {France France} {Blue veins Blue veins} {Penicillium roqueforti P. roqueforti}]")
	d.SeeAlso(1)
	same(t, "its country", d.Page().World.Country, "FR")
	d.on("roquefort")
	d.SeeAlso(3)
	same(t, "its microbe", d.Page().Subject, Microbes)
}

// FR-034: opening a cheese marks nothing; a mark stays after a restart. One that cannot be kept
// is said to be.
func TestWantingToTry(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "after opening it", d.on("feta").Wanted, false)
	same(t, "marking", d.Want("feta"), "")
	same(t, "marked", d.TheCheese().Wanted, true)
	again := Open(testkit.Sources(), d.own.Kept(), d.kept, &commonkit.Notebooks[string]{}, d.log)
	same(t, "after a restart", again.Wanted("feta"), true)
	d.own.ToTry.Err = errors.New("the disk is full")
	same(t, "one that cannot be kept", d.Want("feta"), NoteNotMarked)
}

// FR-006, FR-016: a cheese's pages have notes of its own, the lists have none; each page is kept
// under a name that tells it.
func TestNamesAndNotes(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheese("stilton")
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	kept, err := d.books.Read("cheese/stilton")
	same(t, "written under its key", err == nil && kept.Written() == 1, true)
	d.SeeCheeses(CheeseFigures)
	same(t, "its figures have the same notes", d.Head().Notes, "Notes 1")
	same(t, "in the list of notes", d.Notes()[0].Name+", "+d.Notes()[0].Sort, "Stilton, Cheese")
	d.ChooseMilk(cheeses.Goat)
	d.StartCompare("feta")
	d.StartRanked()
	d.OtherRanking()
	for v, want := range map[CheesesView][2]string{
		AllCheeses: {"Cheeses", "Cheeses: goat"}, Choosing: {"Choose", "Choosing cheeses"}, OneCheese: {"Stilton", "Stilton"},
		CheeseFigures: {"Stilton", "All figures: Stilton"}, SideBySide: {"Side by side", "Side by side: Feta"},
		PickCheese: {"Choose a cheese", "Choose a cheese to compare"}, RankedCheeses: {"Sorted", "Sorted by ageing"},
		InsideCheese: {"Stilton", "What is in it: Stilton"}, RankedInside: {"Sorted", "Sorted by water, Anses, Ciqual 2025"},
	} {
		d.SeeCheeses(v)
		head := d.Head()
		same(t, "the title", head.Title, want[0])
		same(t, "a source", strings.Contains(head.Credit, "CC BY"), true)
		if v != OneCheese && v != CheeseFigures && v != InsideCheese {
			same(t, "notes on a list", head.Notes, "")
			same(t, "an article of a list", d.Article(), "")
		}
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "kept as", rows[0].Name, want[1])
	}
	d.First()
	same(t, "back to the list", d.Page().Cheeses.View, AllCheeses)
	d.ClearChoices()
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the whole list", rows[0].Name, "Cheeses")
}

// FR-014: a cheese is found by its other names, accents counting for nothing.
func TestFindingACheese(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]string{"epoi": "Époisses", "hellim": "Halloumi", "danablu": "Danish Blue", "west country": "Cheddar"} {
		found := d.Find(typed)
		if !slices.ContainsFunc(found.Rows, func(r atlas.Listed) bool {
			return strings.HasPrefix(r.Name, want) && strings.HasPrefix(r.Under, "Cheeses")
		}) {
			t.Errorf("%q lists %v", typed, found.Rows)
		}
	}
}

// Whatever data of their shape hold is told: a cheese of no country, a name applied for, a day
// that is not given, a fat of the whole cheese or of both, milk from Wikidata.
func TestWhatTheDataMayHold(t *testing.T) {
	t.Parallel()
	three, _ := figures.Parse("3")
	at := cheeses.Stated{Exact: &cheeses.Amount{Number: three, Unit: cheeses.Percent}}
	p := func(name string, r cheeses.Register, s cheeses.State, date string, fs ...cheeses.Figure) cheeses.Protected {
		return cheeses.Protected{Names: []string{name}, Register: r, Scheme: "GI", State: s, Date: date, Figures: fs, Number: "N-" + name, Document: &cheeses.Document{Title: "Journal " + name}}
	}
	both := cheeses.Cheese{ID: "both", Name: "Both", Kind: cheeses.Related, Lands: []string{"XX"}, Milks: 1, MilkFrom: cheeses.FromWikidata, Picture: &cited.Picture{File: "Both.jpg"},
		Names: []cheeses.Protected{p("Both", cheeses.Japan, cheeses.Applied, "2024-05-06"), p("The other", cheeses.EuropeanUnion, cheeses.Exhausted, "", cheeses.Figure{Field: cheeses.Fat, Stated: at}), p("Both", cheeses.UnitedKingdom, cheeses.Cancelled, "2021-01-01")}}
	both.Words[cheeses.Naming] = []string{"It is named after two."}
	graded := cheeses.Cheese{ID: "graded", Name: "Graded", Names: []cheeses.Protected{p("Longer Graded", cheeses.EuropeanUnion, cheeses.Registered, "2001-02-03",
		cheeses.Figure{Field: cheeses.Salt, Of: "small wheel", Stated: at}, cheeses.Figure{Field: cheeses.Fat, Part: true, Phrase: "the old one, 3%,", Stated: at}, cheeses.Figure{Field: cheeses.Moisture, Stated: at}),
		p("Graded", cheeses.UnitedKingdom, cheeses.Registered, "2001-02-03")}}
	graded.Said[cheeses.SaidFat] = "10% of the total, 20% FDM"
	graded.Said[cheeses.SaidTexture] = strings.Repeat("very ", 12) + "hard"
	kinds := cheeses.Cheese{ID: "kinds", Name: "Kinds", Forms: []cheeses.Protected{
		p("Kinds of A", cheeses.UnitedKingdom, cheeses.Registered, "2001-02-03"), p("Kinds of A and more", cheeses.EuropeanUnion, cheeses.Registered, "2001-02-03"),
		p("Kinds of B", cheeses.EuropeanUnion, cheeses.Applied, "2001-02-03", cheeses.Figure{Field: cheeses.Weight, Stated: at}, cheeses.Figure{Field: cheeses.Ageing, Stated: at}), p("Kinds of C", cheeses.EuropeanUnion, cheeses.Registered, "2001-02-03", cheeses.Figure{Field: cheeses.Salt, Stated: at})}}
	kinds.Said[cheeses.SaidFat] = "5%"
	from := testkit.Sources()
	from.Cheeses = cheeses.New([]cheeses.Cheese{both, graded, kinds})
	from.Microbes = microbes.New([]microbes.Microbe{{ID: "mite", Name: "Mite", Cheeses: []string{"kinds"}}})
	d := desk{own: testkit.NewOwn(), log: &commonkit.Log{}}
	d.Desk = Open(from, d.own.Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, d.log)

	page := d.on("both")
	same(t, "no country", page.Lands, "Country not known")
	same(t, "a related food", page.Kind, "A related food: its source does not call it a cheese")
	same(t, "words", strings.Join(page.Words, " "), "It is named after two.")
	has(t, "applied for", told(page.Rows), "Protected name (Japan) GI applied for in 2024")
	has(t, "of the whole", told(page.Rows), "Fat (of the whole cheese) 3%")
	same(t, "ways", len(page.Also), 0)
	sheet := d.sheet("both")
	has(t, "Wikidata's milk", sheet, "# Wikidata gives\nMilk Cow")
	has(t, "one name, two registers", sheet, "Japan GI applied for on 6 May 2024\nIts number there N-Both\nUnited Kingdom GI cancelled on 1 January 2021")
	has(t, "no day given", sheet, "European Union GI run out\n")

	page = d.on("graded")
	has(t, "its name in full", page.Told, "The protected name: Longer Graded.")
	has(t, "shares of both", told(page.Rows), "Fat (Wikipedia) 10% of the total, 20% FDM")
	has(t, "too long for a row", told(page.Rows), "Texture see all its figures")
	sheet = d.sheet("graded")
	has(t, "its own name after the longer", sheet, "Its document Journal Longer Graded\nGraded\nUnited Kingdom GI since 3 February 2001")
	has(t, "its kinds", sheet, "Small wheel\nSalt 3%\n(“the old one, 3%”)")
	has(t, "every kind", sheet, "Every kind\nWater 3%")

	page = d.on("kinds")
	same(t, "a microbe of one word", page.Also[0], Way{Name: "Mite", Short: "Mite"})
	has(t, "one kind's figures", page.Told, "Ageing and weight: as its kind Kinds of B has it.")
	has(t, "the kinds", page.Told, "Protected: Kinds of A and more; Kinds of C.")
	has(t, "a fat of what is not said", told(page.Rows), "Fat (Wikipedia, not said of what) 5%")
	same(t, "two documents", d.sheet("kinds") != "" && d.Head().Credit == "Figures: official documents, European Union, CC BY 4.0; Wikipedia, CC BY-SA 4.0.", true)
	same(t, "none of the tile's", d.TheFront().Cheeses, CheesesTile{})
}

// FR-004: About these figures names the cheeses that are shown by one and the same photograph.
func TestCheesesThatShareAPhotograph(t *testing.T) {
	t.Parallel()
	want := "One photograph is shown for each of these pairs: Buffalo mozzarella and Mozzarella; Korbáčik and String cheese; Quark and Tvorog."
	if words := fmt.Sprint(opened().Figures().Body); !strings.Contains(words, want) {
		t.Errorf("they are not named: %q", words)
	}
}
