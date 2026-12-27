package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) Compare(h worded.Head, of application.ComparePage) atlas.Drawn {
	var names []string
	for _, c := range of.Of {
		names = append(names, c.Name)
	}
	return p.Said(p.Painter.Compare(h, of), "beside: %s. %s", strings.Join(names, ", "), of.Asks)
}

func (p drawn) Pick(h worded.Head, of application.PickPage) atlas.Drawn {
	return p.Said(p.Painter.Pick(h, of), "pick: %s page %d", of.Asks, of.Page)
}

func (p drawn) Ranked(h worded.Head, of application.RankedPage) atlas.Drawn {
	return p.Said(p.Painter.Ranked(h, of), "ranked: %s from %s, page %d", of.Turn, of.Rows[0].Name, of.Page)
}

func (p drawn) Inside(h worded.Head, of application.InsidePage) atlas.Drawn {
	return p.Said(p.Painter.Inside(h, of), "inside: %s, %s", of.Name, of.Where)
}

// onCompare is the app on a kept page of one cheese beside another.
func onCompare(t *testing.T) *rig {
	r := newRig(t)
	at := application.Page{Subject: application.Cheeses, Cheeses: application.CheesesAt{View: application.SideBySide}}
	at.Cheeses.Beside = [application.MostBeside]string{"feta", "brie"}
	r.store.State = worded.State[application.Page]{Bookmarks: []application.Page{at}}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks")
	r.Does(atlas.Bookmark, 0)
	r.Sees("beside: Feta, Brie. ")
	return r
}

// FR-032, FR-008: another is added, one gives way and one goes; the page turns with the
// tablet and a cheese opens from it.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	r := onCompare(t)
	r.Does(paint.AddCompared, 0)
	r.Sees("pick: Which cheese stands beside Feta and Brie? page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("page 0")
	r.Does(paint.PickCompared, place("abondance"))
	r.Sees("beside: Feta, Brie, Abondance. ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("beside: Feta, Brie, Abondance. ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.BackToCompare, 0)
	r.Sees("beside: Feta, Brie, Abondance. ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapCompared, 0)
	r.Sees("pick: Which cheese takes the place of Feta? page 0")
	r.Does(paint.PickCompared, place("akkawi"))
	r.Sees("beside: Akkawi, Brie, Abondance. ")
	r.Does(paint.TakeOneOut, 0)
	r.Sees("Which one goes?")
	r.Does(paint.TapCompared, 1)
	r.Sees("beside: Akkawi, Abondance. ")
	r.Does(paint.TapCompared, 0)
	r.Sees("cheese: Akkawi")
}

// FR-033: the ranking opens from those side by side, is turned over and round, goes by another
// figure and opens a cheese.
func TestTheRanking(t *testing.T) {
	t.Parallel()
	r := onCompare(t)
	r.Does(paint.StartRanked, 0)
	r.Sees("ranked: Shortest first from Parmigiano Reggiano, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Does(paint.TurnRanked, 0)
	r.Sees("ranked: Longest first")
	r.Does(paint.RankBy, int(cheeses.Weight))
	r.Sees("ranked: Heaviest first")
	r.Does(paint.TurnRanked, 0)
	r.Sees("ranked: Lightest first")
	r.Does(paint.RankBy, int(cheeses.Ageing))
	r.Sees("ranked: Shortest first from Parmigiano Reggiano, page 0")
	r.Does(paint.SeeRanked, place("parmigiano-reggiano"))
	r.Sees("cheese: Parmigiano Reggiano")
}

// FR-092, FR-094: the foods of a cheese are gone through; the ranking opens from them, goes by
// another part and another table, over to the official figures and back.
func TestTheFoods(t *testing.T) {
	t.Parallel()
	r := onCompare(t)
	r.Does(paint.TapCompared, 0)
	r.Sees("cheese: Feta")
	r.Does(paint.SeeAlso, 0)
	r.Sees("inside: Feta, Foods 1 to 3 of ")
	r.Does(paint.MoreFoods, 0)
	r.Sees("inside: Feta, Foods 4 to 6 of ")
	r.Does(paint.RankInside, 0)
	r.Sees("ranked: Least water first from ")
	r.Does(paint.RankByPart, 1)
	r.Sees("ranked: Least fat first from ")
	r.Does(paint.TurnRanked, 0)
	r.Sees("ranked: Most fat first from ")
	r.Does(paint.OtherRanking, 0)
	r.Sees("ranked: Most fat first from ")
	r.Does(paint.RankByPart, 5)
	r.Sees("ranked: Shortest first from Parmigiano Reggiano")
	r.Does(paint.OtherRanking, 0)
	r.Sees("ranked: Least fat first from ")
}

// FR-019: a tap on the cheese of the day opens its page.
func TestTheDayOpensItsCheese(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)
	r.start()
	r.Sees("front")
	r.Does(paint.SeeDay, d.TheFront().Day.At)
	r.Sees("cheese: " + d.TheFront().Day.Name)
}
