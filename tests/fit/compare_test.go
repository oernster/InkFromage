package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
)

// beside is the page of some cheeses side by side, none of those before them left.
func (r rig) beside(ids ...string) application.ComparePage {
	for range application.MostBeside { // each takes the place of the one longest there
		for _, id := range ids {
			r.StartCompare(id)
		}
	}
	return r.TheCompare()
}

func (r rig) comparing(what string) {
	r.Helper()
	page := r.TheCompare()
	r.Letters(what, page.Key+page.Asks+r.Head().Credit)
	for _, row := range page.Rows {
		r.Letters(what, row.Name+strings.Join(row.Cells, ""))
	}
	r.Fits(what, r.p.Compare(r.Head(), page))
}

// FR-032: every cheese stands beside others in each place; one to three of them do, also while
// one of them is asked for.
func TestSideBySideFits(t *testing.T) {
	over(t, func(r rig) {
		r.StartCompare("stilton")
		r.comparing("one alone")
		r.StartCompare("roquefort")
		r.comparing("two")
		for i := range r.Cheeses.All() {
			r.StartCompare(r.Cheeses.All()[i].ID)
			r.comparing(r.Cheeses.All()[i].ID + " beside others")
		}
		for _, asks := range []application.Asking{application.WhichChanges, application.WhichGoes} {
			r.AskCompared(asks)
			r.comparing("a question")
		}
	})
}

// FR-032: the three that need the most room of all stand side by side.
func TestTheLongestSideBySideFit(t *testing.T) {
	over(t, func(r rig) {
		// For each row the three cheeses that say the most in it.
		for row := range r.beside("stilton").Rows {
			var longest [application.MostBeside]struct {
				id   string
				long int
			}
			for i := range r.Cheeses.All() {
				id := r.Cheeses.All()[i].ID
				r.StartCompare(id)
				page := r.TheCompare()
				long := len(page.Rows[row].Cells[len(page.Of)-1])
				for j := range longest {
					if long > longest[j].long {
						longest[j].id, id = id, longest[j].id
						longest[j].long, long = long, longest[j].long
					}
				}
			}
			r.beside(longest[0].id, longest[1].id, longest[2].id)
			r.comparing(longest[0].id + " beside " + longest[1].id + " beside " + longest[2].id)
		}
	})
}

// FR-032: every page of the names to pick from holds them; each letter leads to the page with
// its first name.
func TestThePickingFits(t *testing.T) {
	over(t, func(r rig) {
		r.beside("stilton", "formai-de-mut-dellalta-valle-brembana", "roquefort")
		r.AskCompared(application.WhichChanges)
		r.TapCompared(1)
		of := r.ThePick()
		r.EachPage("the names", func(page int) atlas.Drawn {
			of.Page = page
			return r.p.Pick(r.Head(), of)
		})
		for i, l := range of.Letters {
			if i >= len(r.p.Geometry().Compare.Pick.Letters) {
				r.Fatalf("no place for %s", l.Letter)
			}
		}
	})
}

// NFR-USE: the buttons of these pages are no smaller than the shared atlas's own strip.
func TestTheButtonsOfComparingAreLargeEnough(t *testing.T) {
	const least = 96
	over(t, func(r rig) {
		r.beside("stilton", "roquefort", "gorgonzola")
		all := r.p.Compare(r.Head(), r.TheCompare()).Spots
		r.AddCompared()
		for _, s := range append(all, r.p.Pick(r.Head(), r.ThePick()).Spots...) {
			if size := s.Box.Size(); s.Act >= atlas.Own && (size.X < least || size.Y < least) {
				t.Errorf("%d is %v", s.Act, size)
			}
		}
	})
}
