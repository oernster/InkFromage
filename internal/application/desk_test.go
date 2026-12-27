package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{own: testkit.NewOwn(), kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-001: six subjects, each opened by its own tile, in the order of the drawings.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, s.String())
		said = append(said, s.String()+": "+s.Under())
	}
	same(t, "the tiles", strings.Join(said, "; "), "Cheeses: 493 of them, by name or choice; Atlas: 74 countries on the map; How it is made: from milk to a ripe wheel; Microbes: what turns milk to flavour; History: 8,000 years of it; Tastings: yours, written by hand")
}

// FR-009: every start shows the front page.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Making})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	d.Show(World)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003: each subject's page has the word for what stands behind it and says
// where its figures are from.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{Cheeses: "Sources", World: "Sources", Making: "Schematic", Microbes: "Sources", History: "Sources", Tastings: "Yours"} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
	}
}

// FR-012: the maps and the tastings have no article; the tastings have no page beside them.
func TestPagesWithNoArticle(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range []Subject{World, Tastings} {
		d.Show(s)
		same(t, s.String()+"'s article", d.Article(), "")
	}
	before := d.Page()
	d.Move(1)
	same(t, "after the arrow", d.Page(), before)
}

// FR-004: each subject has a part of About these figures, which says what the atlas
// is not for; the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		same(t, "what it is not for", strings.HasPrefix(of[len(of)-1].Text, "This is a companion to explore with."), true)
	}
	same(t, "what the front page has over them", all, 0)
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, s.String())
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Making)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}
