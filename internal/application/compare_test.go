package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/letters"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/places"
	"inkfromage/testkit"
)

// over is a desk of some cheeses alone, from two countries.
func over(own *testkit.Own, all ...cheeses.Cheese) *Desk {
	from := testkit.Sources()
	from.Cheeses = cheeses.New(all)
	from.Places = places.New([]places.Country{{Code: "FR", Name: "France"}, {Code: "IT", Name: "Italy"}})
	return Open(from, own.Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

func besides(d *Desk) string {
	var names []string
	for _, c := range d.TheCompare().Of {
		names = append(names, c.Name)
	}
	return strings.Join(names, ", ")
}

// FR-032, FR-027: Stilton, Roquefort and Gorgonzola in the rows of the one order; a figure
// of Wikipedia's is marked, what differs is and what is not known is no difference.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, id := range []string{"stilton", "roquefort", "gorgonzola"} {
		d.StartCompare(id)
	}
	same(t, "the title", d.Head().Title, "Side by side")
	same(t, "the sources", d.Head().Credit, "Figures: European Union, CC BY 4.0; (W) and words: Wikipedia, CC BY-SA 4.0.")
	same(t, "the list leads to it", d.Head().Inner, true)
	of := d.TheCompare()
	var got []string
	for _, r := range of.Rows {
		sign := ""
		if r.Differs {
			sign = atlas.Unlike
		}
		got = append(got, r.Name+sign+": "+strings.Join(r.Cells, " | "))
	}
	want := []string{
		"Country≠: United Kingdom | France | Italy", "Milk≠: Cow | Sheep | Cow", "Pasteurised≠: Yes | No | Yes",
		"Texture≠: Semi-soft, crumbly, creamier with increasing age | Semi-hard | Soft and crumbly",
		"Ageing≠: 9 weeks minimum (W) | at least 90 days | 50 to 270 days", "Fat in dry matter≠: not known | at least 52% | at least 48%",
		"Weight≠: not known | 2.5 to 3 kg | 5.5 to 13.5 kg", "Protected: PDO, White Stilton cheese / Blue Stilton cheese | PDO | PDO",
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s\nnot\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	same(t, "no more have a place", of.More, false)
	same(t, "one can go", of.Fewer, true)
	same(t, "each has a photograph", of.Of[0].Held, true)
}

// FR-029: no cell of the fat in dry matter has a fat that is not said to be one, whatever
// Wikipedia gives.
func TestTheFatIsThatInDryMatter(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, c := range d.Cheeses.All() {
		d.StartCompare(c.ID)
		of := d.TheCompare()
		row := of.Rows[slices.IndexFunc(of.Rows, func(r atlas.Compared) bool { return r.Name == "Fat in dry matter" })]
		same(t, c.ID, row.Cells[len(row.Cells)-1], c.Official(cheeses.FatInDryMatter).String())
	}
}

// FR-030, FR-031, FR-005: how names are protected: a name that differs in full, one of a kind
// of the cheese as no name of its own, one no longer registered as none. Nothing known of a
// cheese is said to be so.
func TestHowNamesAreProtected(t *testing.T) {
	t.Parallel()
	pdo := func(state cheeses.State, names ...string) []cheeses.Protected {
		return []cheeses.Protected{{Names: names, Scheme: "PDO", State: state}}
	}
	for want, c := range map[string]cheeses.Cheese{
		"PDO":                            {Name: "Épo", Names: pdo(cheeses.Registered, "Epo cheese")},
		"PDO, Zyx / Wvu":                 {Name: "Epo", Names: pdo(cheeses.Registered, "Ζυξ", "Zyx", "Wvu")},
		"PDO, Ζυξ":                       {Name: "Epo", Names: pdo(cheeses.Registered, "Ζυξ")},
		"PDO for West Country Epo alone": {Name: "Epo", Forms: pdo(cheeses.Registered, "West Country Epo")},
		"not in the registers read":      {Name: "Epo", Names: pdo(cheeses.Cancelled, "Epo"), Forms: pdo(cheeses.Applied, "Blue Epo")},
	} {
		c.ID = "epo"
		d := over(testkit.NewOwn(), c)
		d.StartCompare("epo")
		rows := d.TheCompare().Rows
		same(t, "protected", rows[len(rows)-1].Cells[0], want)
		for _, r := range rows[:len(rows)-1] {
			same(t, r.Name, r.Cells[0], NotKnown)
			same(t, r.Name+" differs", r.Differs, false)
		}
	}
}

// FR-032: one is put beside the others, gives way to another, goes and opens its own page;
// with no place left the one longest there gives way.
func TestChangingThoseSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartCompare("nothing")
	same(t, "a cheese there is none of", d.Page().Subject, Front)
	d.StartCompare("feta")
	same(t, "one alone", besides(d.Desk), "Feta")
	same(t, "it stays", d.TheCompare().Fewer, false)
	d.AddCompared()
	same(t, "what is asked", d.ThePick().Asks, "Which cheese stands beside Feta?")
	same(t, "the title", d.Head().Title, "Choose a cheese")
	d.PickCompared(d.Cheeses.Place("brie"))
	d.StartCompare("edam")
	d.StartCompare("feta")
	same(t, "three", besides(d.Desk), "Feta, Brie, Edam")
	d.AskCompared(WhichChanges)
	same(t, "a question", d.TheCompare().Asks, "Which one gives way? Tap it.")
	d.TapCompared(1)
	pick := d.ThePick()
	same(t, "what is asked", pick.Asks, "Which cheese takes the place of Brie?")
	same(t, "all but those there", len(pick.Of), len(d.Cheeses.All())-MostBeside)
	same(t, "the first letter", pick.Letters[0], ComparedLetter{"A", 0})
	for _, l := range pick.Letters {
		if n := letters.Fold(pick.Of[l.First].Name); !strings.EqualFold(n[:1], l.Letter) {
			t.Errorf("%s leads to %s", l.Letter, n)
		}
	}
	d.PickCompared(d.Cheeses.Place("edam"))
	same(t, "one that stands there already", besides(d.Desk), "Feta, Brie, Edam")
	d.AskCompared(WhichChanges)
	d.TapCompared(1)
	d.PickCompared(d.Cheeses.Place("gouda"))
	same(t, "another in its place", besides(d.Desk), "Feta, Gouda, Edam")
	d.AskCompared(WhichGoes)
	same(t, "a question", d.TheCompare().Asks, "Which one goes? Tap it.")
	d.TapCompared(2)
	same(t, "one gone", besides(d.Desk), "Feta, Gouda")
	same(t, "nothing asked", d.TheCompare().Asks, "")
	d.StartCompare("edam")
	d.StartCompare("brie")
	same(t, "no place left", besides(d.Desk), "Gouda, Edam, Brie")
	d.TapCompared(0)
	same(t, "its page", d.Page().Cheeses.Cheese, "gouda")
	same(t, "shown", d.Page().Cheeses.View, OneCheese)
}

// FR-006: a kept page of these is named and shown again; what it names and is no longer there
// is left out, down to the list.
func TestKeepingThem(t *testing.T) {
	t.Parallel()
	side := func(ids ...string) Page {
		p := Page{Subject: Cheeses, Cheeses: CheesesAt{View: SideBySide, Asks: WhichGoes, Place: 9, By: cheeses.Moisture}}
		copy(p.Cheeses.Beside[:], ids)
		return p
	}
	ranked := Page{Subject: Cheeses, Cheeses: CheesesAt{View: RankedCheeses, By: cheeses.Weight}}
	picking := side("feta")
	picking.Cheeses.View = PickCheese
	d := opened(side("feta", "gone", "feta"), side("gone"), ranked, picking)
	rows, _ := d.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	same(t, "their names", strings.Join(names, "; "), "Side by side: Feta; Cheeses; Sorted by weight; Choose a cheese to compare")
	d.Return(0)
	same(t, "those left", besides(d.Desk), "Feta")
	same(t, "nothing asked", d.TheCompare().Asks, "")
	same(t, "the place asked for", d.Page().Cheeses.Place, 1)
	same(t, "a figure none is ranked by", d.Page().Cheeses.By, cheeses.Ageing)
	d.Return(1)
	same(t, "none left", d.Page().Cheeses.View, AllCheeses)
}
