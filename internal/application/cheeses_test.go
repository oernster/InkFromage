package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
)

// land is the place of a country among the atlas's.
func (d desk) land(t *testing.T, name string) int {
	t.Helper()
	i := slices.IndexFunc(d.TheChoices().Lands, func(o atlas.Option) bool { return o.Name == name })
	if i < 0 {
		t.Fatalf("no cheese is from %s", name)
	}
	return d.TheChoices().Lands[i].At
}

func has(t *testing.T, what, all, part string) {
	t.Helper()
	if !strings.Contains(all, part) {
		t.Errorf("%s: %q has no %q", what, all, part)
	}
}

// FR-020, FR-021: at least 480 cheeses from at least 70 countries, each with its country and
// milk; one with no photograph is marked so.
func TestTheList(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range d.TheFront().Cheeses.Of {
		same(t, "a photograph on the tile", c.Held, true)
	}
	d.Show(Cheeses)
	page := d.TheCheeses()
	same(t, "at least 480", len(page.Of) >= 480, true)
	same(t, "at least 70 countries", len(d.TheChoices().Lands) >= 70, true)
	same(t, "nothing is said of a choice", page.Said+page.None, "")
	at := func(id string) CheeseCard { return page.Of[d.Cheeses.Place(id)] }
	same(t, "a card", at("mallorca"), CheeseCard{At: d.Cheeses.Place("mallorca"), ID: "mallorca", Held: true, Name: "Mallorca", Under: [3]string{"Spain, cow, sheep and goat", "Spain, cow, sheep and goat", "Spain"}})
	has(t, "several countries", at("kashkaval").Under[2], "Bulgaria and 3 more")
	same(t, "one with no photograph", at("maredsous").Held, false)
	d.SeeCheese("feta")
	same(t, "the one last looked at", page.Of[d.TheCheeses().First].ID, "feta")
}

// FR-022: goat's or sheep's milk with France lists only French cheeses of either milk.
func TestChoosing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheeses(Choosing)
	d.ChooseMilk(cheeses.Goat)
	d.ChooseMilk(cheeses.Sheep)
	d.ChooseLand(d.land(t, "France"))
	offered := d.TheChoices()
	page := d.TheCheeses()
	same(t, "how many fit shows before", offered.Found, len(page.Of))
	same(t, "on the button", offered.Show, "Show the "+strings.Split(page.Said, ":")[0])
	for _, c := range page.Of {
		of := d.Cheeses.Cheese(c.ID)
		if !slices.Contains(of.Lands, "FR") || !of.Milks.Has(cheeses.Goat) && !of.Milks.Has(cheeses.Sheep) {
			t.Errorf("%s is listed", c.Name)
		}
	}
	has(t, "said", page.Said, " cheeses: sheep or goat; France.")
	d.ChooseLand(d.land(t, "France"))
	same(t, "a country chosen twice", d.Page().Cheeses.Choice.Lands, "")
}

// FR-022: a protected name and the reader's marks are choices too, alone and together.
func TestChoosingByNameAndMark(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeCheeses(Choosing)
	all := len(d.Cheeses.All())
	d.ChooseProtected(IsProtected)
	held := d.TheChoices().Found
	d.ChooseProtected(IsUnfound)
	same(t, "in a register or not", d.TheChoices().Found, all)
	d.ChooseProtected(IsProtected)
	same(t, "in none", d.TheChoices().Found, all-held)
	has(t, "said", d.TheCheeses().Said, "not found in the registers")
	d.ChooseProtected(IsUnfound)
	same(t, "nothing chosen", d.Page().Cheeses.Choice, Choice{})
	d.Want("feta")
	d.Taste("brie")
	d.ChooseYours(IsToTry)
	same(t, "to try", d.TheChoices().Show, "Show the 1 cheese")
	d.ChooseYours(IsTasted)
	same(t, "either", d.TheCheeses().Said, "2 cheeses: to try or tasted.")
	d.ChooseProtected(IsProtected)
	same(t, "both", d.TheCheeses().Said, "1 cheese: protected; to try or tasted.")
	d.ClearChoices()
	same(t, "cleared", len(d.TheCheeses().Of), all)
}

// FR-022: the first page offers the countries with the most cheeses with every one chosen.
func TestTheCountriesOffered(t *testing.T) {
	t.Parallel()
	d := opened()
	few := func(n int) (names []string) {
		for _, o := range d.TheChoices().Few(n) {
			names = append(names, o.Name)
		}
		return names
	}
	same(t, "the most first", strings.Join(few(3), ", "), "France, Italy, United Kingdom")
	d.ChooseLand(d.land(t, "Japan"))
	d.ChooseLand(d.land(t, "Italy"))
	same(t, "with one chosen", strings.Join(few(3), ", "), "France, Italy, Japan")
	same(t, "with no more room than those", strings.Join(few(1), ", "), "Italy")
	same(t, "all of them", len(few(1000)), len(d.TheChoices().Lands))
	for _, l := range []string{"France", "Spain", "Greece"} {
		d.ChooseLand(d.land(t, l))
	}
	has(t, "many countries", d.TheCheeses().Said, "any of 5 countries")
}

// FR-023: buffalo's milk with Norway shows that nothing fits and keeps the choices.
func TestNothingFits(t *testing.T) {
	t.Parallel()
	d := opened()
	d.ChooseMilk(cheeses.Buffalo)
	d.ChooseLand(d.land(t, "Norway"))
	page := d.TheCheeses()
	same(t, "listed", len(page.Of), 0)
	has(t, "said", page.None, "No cheese fits: buffalo; Norway.")
	has(t, "said", page.None, "The choices are kept")
	same(t, "the button", d.TheChoices().Show, "No cheese fits")
	same(t, "the choices", d.Page().Cheeses.Choice != Choice{}, true)
}

// FR-024: the count under a list by texture equals the cheeses with none given. One that would
// not fit for another reason is not counted.
func TestNotKnownIsNotANo(t *testing.T) {
	t.Parallel()
	d := opened()
	var untold, french, noMilk int
	for _, c := range d.Cheeses.All() {
		if c.Textures == 0 {
			untold++
			if slices.Contains(c.Lands, "FR") {
				french++
			}
		}
		if c.Milks == 0 {
			noMilk++
		}
	}
	d.ChooseTexture(cheeses.Hard)
	has(t, "by texture", d.TheCheeses().Said, " Left out: "+atlas.Count(untold)+" with no texture given.")
	d.ChooseLand(d.land(t, "France"))
	has(t, "in France", d.TheCheeses().Said, " Left out: "+atlas.Count(french)+" with no texture given.")
	d.ChooseLand(d.land(t, "France"))
	d.ChooseMilk(cheeses.Cow)
	has(t, "by both", d.TheCheeses().Said, " with no milk given and ")
	d.ChooseTexture(cheeses.Hard)
	has(t, "by milk", d.TheCheeses().Said, " Left out: "+atlas.Count(noMilk)+" with no milk given.")
}

// FR-009: goat's milk is still chosen after the front page; a cheese found or kept changes no
// choice and one kept from another list brings that list's own.
func TestTheChoicesStay(t *testing.T) {
	t.Parallel()
	goat := Choice{Milks: cheeses.Set[cheeses.Milk](0).With(cheeses.Goat)}
	d := opened(
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: OneCheese, Cheese: "feta"}},
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: SideBySide, Beside: [MostBeside]string{"feta", "brie"}, Place: 1}},
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: RankedCheeses, By: cheeses.Weight, Most: true}},
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: InsideCheese, Cheese: "roquefort", Foods: 3}},
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: RankedInside, Part: 3, Table: "bls"}},
		Page{Subject: Cheeses, Cheeses: CheesesAt{View: AllCheeses}},
	)
	d.Show(Cheeses)
	d.ChooseMilk(cheeses.Goat)
	d.Contents()
	d.Show(Cheeses)
	same(t, "after the front page", d.Page().Cheeses.Choice, goat)
	want := CheesesAt{Choice: goat}
	for i, change := range []func(){
		func() { want.View, want.Cheese = OneCheese, "feta" },
		func() { want.View, want.Beside, want.Place = SideBySide, [MostBeside]string{"feta", "brie"}, 1 },
		func() { want.View, want.By, want.Most = RankedCheeses, cheeses.Weight, true },
		func() { want.View, want.Cheese, want.Foods = InsideCheese, "roquefort", 3 },
		func() { want.View, want.Part, want.Table, want.Most = RankedInside, 3, "bls", false },
		func() { want.View, want.Choice = AllCheeses, Choice{} },
	} {
		change()
		d.Return(i)
		same(t, "a page kept", d.Page().Cheeses, want)
	}
}

// FR-025: the arrows go to the cheeses before and after, round the end; through those that are
// chosen, from one that is not chosen through all.
func TestTheArrows(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Cheeses.All()
	d.SeeCheese(all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Cheeses.Cheese, all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Cheeses.Cheese, all[0].ID)
	d.ChooseMilk(cheeses.Yak)
	yak := d.TheCheeses().Of
	d.SeeCheeseAt(yak[0].At)
	d.Move(1)
	same(t, "the next that is chosen", d.Page().Cheeses.Cheese, yak[1].ID)
	d.SeeCheese(all[0].ID)
	d.Move(1)
	same(t, "from one that is not", d.Page().Cheeses.Cheese, all[1].ID)
	d.SeeCheeses(CheeseFigures)
	d.Move(1)
	same(t, "its figures have no arrows", d.Page().Cheeses.Cheese, all[1].ID)
}

// A page kept by an older or a damaged file is mended: what the atlas does not hold is left out.
func TestMending(t *testing.T) {
	t.Parallel()
	kept := func(at CheesesAt) CheesesAt {
		d := opened(Page{Subject: Cheeses, Cheeses: at})
		d.Return(0)
		return d.Page().Cheeses
	}
	same(t, "a page there is not", kept(CheesesAt{View: 99}).View, AllCheeses)
	same(t, "a cheese there is not", kept(CheesesAt{View: OneCheese, Cheese: "no"}), CheesesAt{})
	same(t, "a list with such a cheese", kept(CheesesAt{View: Choosing, Cheese: "no"}).View, Choosing)
	same(t, "choices", kept(CheesesAt{Choice: Choice{Milks: 1 << 15, Textures: 1 << 15, Protected: 1 << 15, Lands: "XX IT FR IT"}}).Choice, Choice{Lands: "FR IT"})
	same(t, "side by side", kept(CheesesAt{View: SideBySide, Beside: [MostBeside]string{"no", "brie", "brie"}, Place: 9}), CheesesAt{View: SideBySide, Beside: [MostBeside]string{"brie"}, Place: 1})
	same(t, "none of them", kept(CheesesAt{View: SideBySide}).View, AllCheeses)
	same(t, "ranked by no figure", kept(CheesesAt{View: RankedCheeses, By: 99}).By, cheeses.Ageing)
}
