package shot

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// tastingsShots are the pages of the tastings.
func tastingsShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Tastings)
	of := d.TheTastings()
	add("tastings", p.Tastings(d.Head(), of, 0))
	if len(of.Lines) > 0 {
		d.SeeTasting(of.Lines[0].Number)
		add("tasting", atlas.Drawn{Frame: Pad(p, d).Frame})
		d.LeaveTasting()
	}
	d.SeePassport()
	add("passport", p.Passport(d.Head(), d.ThePassport(p.Geometry().Passport.Map.Size()), 0))
	d.CopyTastings()
	add("copied", p.Copied(d.Head(), d.TheCopied()))
}

// Pad draws the tasting showing with what is written of it.
func Pad(p *paint.Painter, d *application.Desk) writing.Drawn {
	return p.Tasting(func() application.TastingPage { t, _ := d.TheTasting(); return t }).Page(d.WriteTasting(), writing.Look{})
}
