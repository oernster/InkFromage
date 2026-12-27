package shot

import (
	"inkfromage/internal/application"
	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/ui/paint"
)

// cheesesShots are the pages of the cheeses as their drawings have them.
func cheesesShots(add adds, p *paint.Painter, d *application.Desk) {
	const (
		drawn     = 21 // the page of the list the drawing shows, from nought
		saltPlace = 3  // of salt among what the cheeses of a table are ranked by
	)
	d.Show(application.Cheeses)
	add("cheeses", p.Cheeses(d.Head(), d.TheCheeses(), drawn))
	d.SeeCheeses(application.Choosing)
	d.ChooseMilk(cheeses.Sheep)
	d.ChooseMilk(cheeses.Goat)
	for _, l := range d.TheChoices().Lands {
		if l.Name == "France" || l.Name == "Spain" {
			d.ChooseLand(l.At)
		}
	}
	add("choose", p.Choose(d.Head(), d.TheChoices(), 0))
	add("choose-countries", p.Choose(d.Head(), d.TheChoices(), 1))
	d.SeeCheeses(application.AllCheeses)
	add("cheeses-chosen", p.Cheeses(d.Head(), d.TheCheeses(), 0))
	d.ChooseMilk(cheeses.Sheep)
	d.ChooseMilk(cheeses.Goat)
	d.ChooseMilk(cheeses.Yak)
	add("cheeses-none", p.Cheeses(d.Head(), d.TheCheeses(), 0))
	d.ClearChoices()
	d.SeeCheese("roquefort")
	add("cheese", p.Cheese(d.Head(), d.TheCheese(), "", ""))
	d.SeeInside("roquefort")
	add("inside", p.Inside(d.Head(), d.TheInside()))
	d.RankInside()
	d.RankByPart(saltPlace)
	add("ranked-inside", p.Ranked(d.Head(), d.TheRankedInside()))
	d.SeeInside("comte")
	add("inside-one", p.Inside(d.Head(), d.TheInside()))
	d.SeeCheese("gorgonzola")
	d.SeeCheeses(application.CheeseFigures)
	add("cheese-figures", p.CheeseFigures(d.Head(), d.TheCheeseFigures(), 0, ""))
}
