package app

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"sync/atomic"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) Tastings(h worded.Head, of application.TastingsPage, page int) atlas.Drawn {
	var lines []string
	for _, l := range of.Lines {
		lines = append(lines, fmt.Sprintf("%s on %s rated %d with %d strokes", l.Name, l.Date, l.Rating, len(l.Writing())))
	}
	return p.Said(p.Painter.Tastings(h, of, page), "tastings page %d: %s%s", page, strings.Join(lines, "; "), of.Warns)
}

func (p drawn) ChooseTasted(of worded.Search, page int, note string) atlas.Drawn {
	return p.Said(p.Painter.ChooseTasted(of, page, note), "choose %q, page %d, %d found: %s", of.Typed, page, len(of.Rows), note)
}

func (p drawn) NameTasted(typed, note string) atlas.Drawn {
	return p.Said(p.Painter.NameTasted(typed, note), "name %q: %s", typed, note)
}

func (p drawn) Tasting(of func() application.TastingPage) writing.Drawer {
	return strip{p.Writes(p.Painter.Tasting(of)), of, p.strip}
}

// said is what a strip said last, noted by the loop for the test.
type said struct{ atomic.Value }

// strip notes what the strip over a tasting said when it was last drawn, once what of it answers
// a tap can be found.
type strip struct {
	writing.Drawer
	of   func() application.TastingPage
	says *said
}

func (s strip) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	d := s.Drawer.Page(n, l)
	s.note(n)
	return d
}

func (s strip) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	d := s.Drawer.Part(frame, n, l, part)
	s.note(n)
	return d
}

func (s strip) note(n *notebook.Notebook) {
	of := s.of()
	s.says.Store(fmt.Sprintf("%s on %s rated %d; %s%s", of.Name, of.Date, of.Rating, of.Asks, n.Note()))
}

// tells waits until the strip says so.
func (r *rig) tells(want string) {
	r.T.Helper()
	commonkit.Eventually(r.T, want, func() bool { return r.strip.Load() == any(want) })
}

// writes puts a stroke on the paper of the tasting showing and waits until it is kept or refused.
func (r *rig) writes(until func() bool) {
	r.T.Helper()
	paper := layout.Portrait.Tastings.Pad.Area
	r.Screen.Stroke(surface.Plain, paper.Min.Add(image.Pt(200, 200)), paper.Min.Add(image.Pt(500, 400)))
	commonkit.Eventually(r.T, "the stroke", until)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads
// back to the front page.
func TestTheTastingsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Tastings)
	r.Sees("tastings page 0: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("tastings page 0: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-080, FR-082, FR-083: a new tasting of a cheese that was looked for opens with today's date; it
// is written about, rated and moved to another day, then stands in the list so.
func TestRecordingATasting(t *testing.T) {
	t.Parallel()
	r, board := opened(t, application.Tastings), layout.Portrait.Lists.Keys
	r.Sees("tastings")
	r.Does(paint.NewTasting, 0)
	r.Sees(`choose "", page 0`)
	r.Does(atlas.Turn, 1)
	r.Sees(`choose "", page 1`)
	for _, l := range "com" {
		r.Press(paint.TypeTasting, board, string(l), keys.Typing)
		r.Sees("choose", "page 0")
	}
	r.Press(paint.TypeTasting, board, "", keys.Delete)
	r.Sees(`choose "co"`)
	r.Press(paint.TypeTasting, board, "m", keys.Typing)
	r.Press(paint.TypeTasting, board, "t", keys.Typing)
	r.Sees(`choose "com"`)
	r.Sees(`choose "comt"`)
	r.Does(paint.TasteFound, cheese("comte"))
	r.Sees("notebook Comté, 0 strokes")
	r.tells("Comté on 26 December 2026 rated 0; ")
	r.Pens(paint.Rate, 4)
	r.tells("Comté on 26 December 2026 rated 4; ")
	r.Pens(paint.MoveDate, -1)
	r.tells("Comté on 25 December 2026 rated 4; ")
	r.writes(func() bool { return r.own.Books.Writes() > 0 })
	r.Pens(writing.Finish, 0)
	r.Sees("Comté on 25 December 2026 rated 4 with 1 strokes")
	r.Does(paint.OpenTasting, 1)
	r.Sees("notebook Comté, 1 strokes")
}

// cheese is the place of a cheese among all of them.
func cheese(id string) int {
	for i, c := range testkit.Sources().Cheeses.All() {
		if c.ID == id {
			return i
		}
	}
	return -1
}

// FR-081: a cheese that is not in the atlas is recorded under the name entered; Back leaves the
// name for the list.
func TestRecordingAnotherCheese(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Tastings)
	r.Sees("tastings")
	r.Does(paint.OtherCheese, 0)
	r.Sees(`name ""`)
	r.Does(atlas.Back, 0)
	r.Sees("tastings page 0")
	r.Does(paint.OtherCheese, 0)
	r.Sees(`name ""`)
	r.Press(paint.TypeTasting, layout.Portrait.Lists.Keys, "f", keys.Typing)
	r.Sees(`name "f"`)
	r.own.Tastings.Err = errors.New("the disk is full")
	r.Does(paint.TasteOther, 0)
	r.Sees(`name "f": ` + journal.NoteNotKept)
	r.own.Tastings.Err = nil
	r.Does(paint.TasteOther, 0)
	r.Sees("notebook F, 0 strokes")
	r.Pens(writing.Finish, 0)
	r.Sees("F on 26 December 2026 rated 0 with 0 strokes")
}

// tasted is the app with a tasting recorded, on the list.
func tasted(t *testing.T) *rig {
	r := newRig(t)
	r.own.Tastings.State = []tastings.Tasting{{N: 1, Cheese: "comte", Date: testkit.Today}}
	r.own.ToTry.State = []string{"feta"}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, len(application.Subjects)-1)
	r.Sees("tastings", "Comté")
	return r
}

// FR-083: deleting asks first, naming the cheese and the date; No leaves everything as it was.
func TestDeletingATasting(t *testing.T) {
	t.Parallel()
	const at, asks = "Comté on 26 December 2026 rated 0; ", "Delete the tasting of Comté on 26 December 2026? What you wrote goes with it."
	r := tasted(t)
	r.Does(paint.OpenTasting, 1)
	r.Sees("notebook Comté")
	r.Pens(paint.AskDelete, 0)
	r.tells(at + asks)
	r.Pens(paint.KeepTasting, 0)
	r.tells(at)
	r.Pens(paint.AskDelete, 0)
	r.tells(at + asks)
	r.Pens(paint.DeleteTasting, 0)
	r.Sees("tastings page -1: ")
	if left := len(r.own.Tastings.State); left != 0 {
		t.Errorf("%d are left", left)
	}
}

// FR-084: a change that cannot be kept is said not to be until one is; a stroke stays on the paper.
func TestATastingThatIsNotKept(t *testing.T) {
	t.Parallel()
	const at = "Comté on 26 December 2026 rated 0; "
	r := tasted(t)
	r.Does(paint.OpenTasting, 1)
	r.Sees("notebook Comté")
	r.own.Tastings.Err = errors.New("the disk is full")
	r.Pens(paint.Rate, 3)
	r.tells(at + journal.NoteNotKept)
	r.own.Tastings.Err = nil
	r.Pens(paint.Rate, 0)
	r.tells(at)
	r.own.Books.Set(nil, errors.New("the disk is full"), nil)
	r.writes(func() bool { return r.strip.Load() == any(at+notebook.NotKept) })
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("notebook Comté, 1 strokes: " + notebook.NotKept)
}

// FR-082: a cheese to try opens its page.
func TestACheeseToTryOpens(t *testing.T) {
	t.Parallel()
	r := tasted(t)
	r.Does(paint.OpenToTry, 0)
	r.Sees("cheese: Feta, wanted true")
}
