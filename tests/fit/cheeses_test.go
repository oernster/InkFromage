package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
)

// FR-020, FR-021, FR-023, FR-024: every page of the list holds the names of its cheeses, over
// all of them and over what is chosen with what was left out.
func TestTheListsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Cheeses)
		list := func(what string) {
			r.SeeCheeses(application.AllCheeses)
			of := r.TheCheeses()
			for _, c := range of.Of {
				r.Letters("a card", c.Name+c.Under[0])
			}
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Cheeses(r.Head(), of, page) })
			r.SeeCheeses(application.Choosing)
			r.EachPage("choosing "+what, func(page int) atlas.Drawn { return r.p.Choose(r.Head(), r.TheChoices(), page) })
		}
		list("all of them")
		for m := range cheeses.Milks {
			r.ChooseMilk(m)
			list("the first milks")
		}
		for x := range cheeses.Textures {
			r.ChooseTexture(x)
		}
		r.ChooseProtected(application.IsProtected)
		r.ChooseProtected(application.IsUnfound)
		lands := r.TheChoices().Lands
		for i, l := range lands {
			if r.ChooseLand(l.At); i < 5 || i == len(lands)-1 {
				list("some countries")
			}
		}
		r.ChooseYours(application.IsToTry)
		r.ChooseYours(application.IsTasted)
		list("none of them")
	})
}

// FR-005, FR-025 to FR-031: the page of every cheese and that of all its figures hold their
// words, whatever is known of it and whatever comes of asking for its article.
func TestEveryCheeseFits(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		r.Show(application.Cheeses)
		for i, c := range r.Cheeses.All() {
			if i%parts != part {
				continue
			}
			r.SeeCheese(c.ID)
			page, note := r.p.LegibleCheese(r.TheCheese()), ""
			if i%2 == 0 {
				note = application.NoteNotMarked
			}
			said := page.Name + page.Lands + page.Region + page.Kind + page.Told + page.Credit
			for _, w := range page.Words {
				said += w
			}
			for _, row := range page.Rows {
				said += row.Label + row.Note + row.Value + row.Short
			}
			r.Letters(c.ID, said)
			for _, says := range []string{"", atlaskit.Coming[1+i%(len(atlaskit.Coming)-1)]} {
				r.Fits(c.ID, r.p.Cheese(r.Head(), page, note, says))
			}
			r.SeeCheeses(application.CheeseFigures)
			sheet := r.p.LegibleSheet(r.TheCheeseFigures())
			for _, g := range sheet.Groups {
				for _, row := range g.Rows {
					r.Letters(c.ID, g.Title+row.Label+row.Note+row.Value)
				}
			}
			r.EachPage("the figures of "+c.ID, func(p int) atlas.Drawn {
				return r.p.CheeseFigures(r.Head(), sheet, p, atlaskit.Coming[(i+p)%len(atlaskit.Coming)])
			})
		}
	})
}
