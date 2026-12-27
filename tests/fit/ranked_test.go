package fit

import (
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/testkit"
)

// FR-033: every page of each ranking holds its words from either end.
func TestTheRankingsFit(t *testing.T) {
	over(t, func(r rig) {
		r.StartRanked()
		for _, c := range r.TheRanked().Choices {
			r.RankBy(cheeses.Field(c.At))
			for range 2 {
				r.TurnRanked()
				of := r.TheRanked()
				r.Letters(c.Label, of.Heading+of.Left+of.Turn+r.Head().Credit)
				r.EachPage("ranked by "+c.Label, func(page int) atlas.Drawn {
					of.Page = page
					return r.p.Ranked(r.Head(), of)
				})
			}
		}
	})
}

// FR-094: every page of each ranking of every table holds its words from either end.
func TestTheRankingsOfTheTablesFit(t *testing.T) {
	over(t, func(r rig) {
		r.StartRanked()
		r.OtherRanking()
		for i := range len(r.TheRankedInside().Choices) - 1 {
			r.RankByPart(i)
			for first := r.Page().Cheeses.Table; ; {
				for range 2 {
					r.TurnRanked()
					of := r.TheRankedInside()
					r.Letters("a table", of.Heading+of.Left+of.Turn+r.Head().Credit)
					r.EachPage(of.Heading, func(page int) atlas.Drawn {
						of.Page = page
						return r.p.Ranked(r.Head(), of)
					})
				}
				if r.OtherRanking(); r.Page().Cheeses.Table == first {
					break
				}
			}
		}
	})
}

// FR-092: what is in every cheese holds its words, each of its foods in its turn.
func TestWhatIsInACheeseFits(t *testing.T) {
	over(t, func(r rig) {
		for _, c := range r.Cheeses.All() {
			foods := len(r.Foods.Of(c.ID))
			if foods == 0 {
				continue
			}
			r.SeeInside(c.ID)
			for range (foods + application.MostInside - 1) / application.MostInside {
				of := r.TheInside()
				said := of.Name + of.Where + of.Note + r.Head().Credit
				for _, column := range of.Columns {
					said += column.Land + column.Food
				}
				r.Letters(c.ID, said)
				r.Fits("what is in "+c.ID, r.p.Inside(r.Head(), of))
				r.MoreFoods()
			}
		}
	})
}

// FR-019: the front page holds the cheese of each day until every one has come.
func TestEveryCheeseOfTheDayFits(t *testing.T) {
	over(t, func(r rig) {
		own := testkit.NewOwn()
		d := application.Open(testkit.Sources(), own.Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
		seen := map[string]bool{}
		for {
			of := d.TheFront()
			if seen[of.Day.ID] {
				break
			}
			seen[of.Day.ID] = true
			for _, words := range of.Day.Look {
				r.Letters(of.Day.ID, words)
			}
			r.Letters(of.Day.ID, of.Day.Name+of.Day.Under)
			r.Fits("the day of "+of.Day.ID, r.p.Front(of))
			own.Day = own.Day.AddDays(1)
		}
	})
}
