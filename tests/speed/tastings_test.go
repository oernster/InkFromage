package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
	"inkfromage/internal/ui/shot"
)

// tastingPages are those of the tastings.
func tastingPages(d *application.Desk) []page {
	list := func() { d.Show(application.Tastings) }
	passport := func(p *paint.Painter) atlas.Drawn {
		return p.Passport(d.Head(), d.ThePassport(p.Geometry().Passport.Map.Size()), 0)
	}
	return []page{
		{"tastings", list, func(p *paint.Painter) atlas.Drawn { return p.Tastings(d.Head(), d.TheTastings(), 0) }},
		{"tasting-choice", list, func(p *paint.Painter) atlas.Drawn { return p.ChooseTasted(d.FindCheese("b"), 0, "") }},
		{"tasting-name", list, func(p *paint.Painter) atlas.Drawn { return p.NameTasted("Farm cheese", "") }},
		{"tasting", func() { d.SeeTasting(d.TheTastings().Lines[0].Number) }, func(p *paint.Painter) atlas.Drawn {
			return atlas.Drawn{Frame: shot.Pad(p, d).Frame}
		}},
		{"passport", d.SeePassport, passport},
		{"passport-europe", func() { d.SeePassport(); d.ZoomPassport() }, passport},
		{"copied", func() { d.CopyTastings() }, func(p *paint.Painter) atlas.Drawn { return p.Copied(d.Head(), d.TheCopied()) }},
	}
}
