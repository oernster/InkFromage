package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

// opens are the places on a page that open a moment, by its own among them all.
func opens(d atlas.Drawn) map[int]bool {
	out := map[int]bool{}
	for _, s := range d.Spots {
		if s.Act == paint.OpenMoment {
			out[s.At] = true
		}
	}
	return out
}

// FR-070: every page of the list holds its words for every part of the world; every moment
// stands on one of the whole world's and on one of its own part's.
func TestTheHistoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.History)
		const pagesEach = 2
		held := map[int]int{}
		for i, part := range r.TheHistory().Parts {
			r.ChoosePart(i)
			r.EachPage(part.Name, func(page int) atlas.Drawn {
				of := r.p.History(r.Head(), r.TheHistory(), page)
				for at := range opens(of) {
					held[at]++
				}
				return of
			})
		}
		for i, m := range r.Past.Moments() {
			if held[i] != pagesEach {
				r.Errorf("%s stands on %d pages", m.ID, held[i])
			}
		}
	})
}

// FR-072: every moment's page holds its words, whatever comes of asking for its article; what
// answers on its line is as wide as a finger and leads to a moment that stands there.
func TestEveryMomentFits(t *testing.T) {
	over(t, func(r rig) {
		for i, m := range r.Past.Moments() {
			r.SeeMoment(m.ID)
			page := r.TheMoment()
			r.Letters(m.ID, paint.Legible(strings.Join(page.Words, " "), atlas.Has(r.Fonts))+page.Source+page.Credit+page.Date+page.Place+page.Stands+page.Beside+r.Head().Credit+r.Head().Title)
			of := r.p.Moment(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)])
			r.Fits(m.ID, of)
			for _, s := range of.Spots {
				if on := s.Act == paint.MomentsAbout || s.Act == paint.OpenMoment; on && s.Box.Dx() < layout.Finger {
					r.Errorf("%s: a mark's place is only %v", m.ID, s.Box)
				}
			}
		}
	})
}
