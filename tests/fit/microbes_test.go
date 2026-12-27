package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// FR-060: every page of the list holds its words; each microbe stands on one of them, once.
func TestTheMicrobesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Microbes)
		seen := map[int]int{}
		r.EachPage("the microbes", func(page int) atlas.Drawn {
			of := r.p.Microbes(r.Head(), r.TheMicrobes(), page)
			for _, s := range of.Spots {
				if s.Act == paint.OpenMicrobe {
					seen[s.At]++
				}
			}
			return of
		})
		for i, m := range r.Microbes.Each() {
			if seen[i] != 1 {
				r.Errorf("%s stands on the pages %d times", m.Name, seen[i])
			}
		}
	})
}

// FR-061, FR-062: every microbe's page holds its words with every one of its cheeses in reach,
// whatever comes of asking for its article.
func TestEveryMicrobeFits(t *testing.T) {
	over(t, func(r rig) {
		for i, m := range r.Microbes.Each() {
			r.SeeMicrobe(m.ID)
			page := r.TheMicrobe()
			r.Letters(m.ID, atlas.Legible(strings.Join(page.Words, " "), atlas.Has(r.Fonts))+page.Older+page.Credit+page.Role+r.Head().Credit+r.Head().Title)
			cheeses, steps := map[int]bool{}, map[int]bool{}
			r.EachPage(m.ID, func(at int) atlas.Drawn {
				of := r.p.Microbe(r.Head(), page, at, atlaskit.Coming[i%len(atlaskit.Coming)])
				for _, s := range of.Spots {
					cheeses[s.At] = cheeses[s.At] || s.Act == paint.MicrobeCheese
					steps[s.At] = steps[s.At] || s.Act == paint.MicrobeStep
				}
				return of
			})
			for k := range m.Cheeses {
				if !cheeses[k] {
					r.Errorf("%s: its cheese %d is out of reach", m.ID, k)
				}
			}
			for k := range m.Steps {
				if !steps[k] {
					r.Errorf("%s: its step %d is out of reach", m.ID, k)
				}
			}
		}
	})
}
