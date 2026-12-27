package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/paint"
)

// tastingsPainter draws the pages of the tastings.
type tastingsPainter interface {
	Tastings(h worded.Head, of application.TastingsPage, page int) atlas.Drawn
	ChooseTasted(of worded.Search, page int, note string) atlas.Drawn
	NameTasted(typed, note string) atlas.Drawn
	Tasting(of func() application.TastingPage) writing.Drawer
	Passport(h worded.Head, of application.PassportPage, page int) atlas.Drawn
	Copied(h worded.Head, of worded.Copied) atlas.Drawn
}

// typing is what the keys are entering in place of the list, if anything.
type typing int

const (
	noTyping typing = iota
	choosing        // the cheese of a new tasting
	naming          // a cheese that is not in the atlas
)

// tastingsView is what shows of the tastings beside the page of the list: what is being entered
// and what came of the last tap.
type tastingsView struct {
	typing      typing
	typed, note string
}

func (a *pages) tastings(p Painter, _ string) atlas.Drawn {
	switch v := a.view.tastings; v.typing {
	case choosing:
		return p.ChooseTasted(a.desk.FindCheese(v.typed), a.view.page, v.note)
	case naming:
		return p.NameTasted(v.typed, v.note)
	}
	switch h := a.desk.Head(); a.desk.Page().Tastings.View {
	case application.Passport:
		return p.Passport(h, a.desk.ThePassport(p.Geometry().Passport.Map.Size()), a.view.page)
	case application.CopiedTastings:
		return p.Copied(h, a.desk.TheCopied())
	default:
		of := a.desk.TheTastings()
		of.Warns = a.view.tastings.note
		return p.Tastings(h, of, a.view.page)
	}
}

// tastingsTap answers a tap on one of them.
func (a *pages) tastingsTap(p Painter, s atlas.Spot, at image.Point) {
	v := &a.view.tastings
	v.note = ""
	switch s.Act {
	case paint.OpenTasting:
		a.desk.SeeTasting(s.At)
	case paint.OpenToTry:
		a.desk.SeeCheese(a.desk.TheTastings().ToTry[s.At].ID)
		a.view = view{}
	case paint.NewTasting:
		a.view = view{tastings: tastingsView{typing: choosing}}
	case paint.OtherCheese:
		a.view = view{tastings: tastingsView{typing: naming}}
	case paint.TypeTasting:
		v.typed, a.view.page = p.Shell().Lists.Entered(v.typed, s.At), 0
	case paint.TasteFound:
		v.note = a.desk.TasteFound(s.At)
	case paint.TasteOther:
		v.note = a.desk.TasteOther(v.typed)
	default:
		a.passportTap(p, s, at)
	}
}

// passportTap answers a tap on the passport or on a way to it or to the copy.
func (a *pages) passportTap(p Painter, s atlas.Spot, at image.Point) {
	switch s.Act {
	case paint.ZoomPassport:
		a.desk.ZoomPassport()
		return
	case paint.OnPassport:
		if a.desk.OpenTasted(at.Sub(s.Box.Min), s.Box.Size()); a.desk.Page().Subject == application.Tastings {
			return // no country was there
		}
	}
	a.view = view{}
	switch s.Act {
	case paint.SeePassport:
		a.desk.SeePassport()
	case paint.SeeTastings:
		a.desk.First()
	case paint.OpenStamp:
		a.desk.OpenCountry(s.At)
	case paint.CopyTastings:
		a.view.tastings.note = a.desk.CopyTastings()
	}
}

// Pad is the notebook of the tasting showing (FR-080), which the reader leaves for the page it was
// opened from as that was left; nil on any other page.
func (a *pages) Pad() *loop.Pad {
	if _, showing := a.desk.TheTasting(); !showing {
		return nil
	}
	asks := &asked{desk: a.desk}
	drawers := loop.Painters[writing.Drawer]{
		Landscape: a.painters.Landscape.Tasting(asks.page), Portrait: a.painters.Portrait.Tasting(asks.page),
	}
	return &loop.Pad{
		Notebook: a.desk.WriteTasting(),
		Drawer:   func(l surface.Layout) writing.Drawer { return drawers.For(l) },
		Own:      asks.tap,
		Left: func() {
			if a.desk.LeaveTasting(); a.desk.Page().Subject == application.Tastings {
				a.view = view{page: loop.LastLookedAt}
			}
		},
	}
}

// asked is the tasting being written about with whether it is to be deleted being asked.
type asked struct {
	desk *application.Desk
	asks bool
	told string // what was last said of a change that could not be kept
}

// page is the tasting as its strip shows it.
func (a *asked) page() application.TastingPage {
	t, _ := a.desk.TheTasting()
	if a.asks {
		t.Asks = a.desk.AskDelete()
	}
	return t
}

// tap answers a tap on the strip (FR-083).
func (a *asked) tap(s writing.Spot, n *notebook.Notebook) writing.Then {
	note := ""
	a.asks = s.Act == paint.AskDelete
	switch s.Act {
	case paint.Rate:
		note = a.desk.RateTasting(s.At)
	case paint.MoveDate:
		note = a.desk.MoveTasting(s.At)
	case paint.DeleteTasting:
		dropped := false
		if note, dropped = a.desk.DropTasting(); dropped {
			return writing.Taken
		}
	}
	if note != "" || n.Note() == a.told {
		n.Tell(note)
	}
	a.told = note
	return writing.Stays
}
