package fit

import (
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

// everything is a tasting of each cheese of the atlas with each rating in turn, one of a cheese it
// no longer has and two of the reader's own; every other cheese is one to try.
func everything() *testkit.Own {
	own, day := testkit.NewOwn(), testkit.Today
	add := func(t tastings.Tasting) {
		t.N, t.Date = len(own.Tastings.State)+1, day.AddDays(-len(own.Tastings.State))
		t.Rating = t.N % (tastings.Best + 1)
		own.Tastings.State = append(own.Tastings.State, t)
	}
	add(tastings.Tasting{})
	add(tastings.Tasting{Name: "Bauernhofschimmelweichka"}) // the most letters the keys take
	add(tastings.Tasting{Cheese: "a-cheese-of-an-older-atlas"})
	for i, c := range testkit.Sources().Cheeses.All() {
		add(tastings.Tasting{Cheese: c.ID})
		if i%2 == 0 {
			own.ToTry.State = append(own.ToTry.State, c.ID)
		}
	}
	return own
}

// tasting runs a test over what a reader recorded, in each layout.
func tasting(t *testing.T, own func() *testkit.Own, test func(rig)) {
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		log := &commonkit.Log{}
		d := application.Open(testkit.Sources(), own().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log)
		d.Show(application.Tastings)
		test(rig{f, d, paint.New(layout.For(l), f.Fonts, screens.About{Title: "InkFromage"}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: log})})
	})
}

// FR-082, FR-085, FR-008: every page of the list holds its words, with nothing recorded too.
func TestTastingsFit(t *testing.T) {
	list := func(r rig) {
		r.EachPage("tastings", func(page int) atlas.Drawn { return r.p.Tastings(r.Head(), r.TheTastings(), page) })
	}
	tasting(t, everything, list)
}

func TestNoTastingsFit(t *testing.T) {
	tasting(t, testkit.NewOwn, func(r rig) {
		of := r.TheTastings()
		of.Note = journal.NoteNotRead
		r.Letters("the words", of.None+of.NoneToTry+of.Note)
		r.Fits("no tastings", r.p.Tastings(r.Head(), of, 0))
	})
}

// FR-080, FR-081: every page of the choice of a cheese holds its words and so does the way to one
// of the reader's own.
func TestTheWayToATastingFits(t *testing.T) {
	tasting(t, everything, func(r rig) {
		r.EachPage("the choice", func(page int) atlas.Drawn { return r.p.ChooseTasted(r.FindCheese(""), page, "") })
		r.Fits("nothing found", r.p.ChooseTasted(r.FindCheese(strings.Repeat("w", 24)), 0, ""))
		r.Fits("not kept", r.p.ChooseTasted(r.FindCheese(""), 0, journal.NoteNotKept))
		r.Fits("a name", r.p.NameTasted(strings.Repeat("w", 24), journal.NoteNotKept))
	})
}

// FR-080, FR-083: the strip over every tasting's paper holds its words, asking whether to delete it
// too, with no place to tap over another.
func TestEveryTastingFits(t *testing.T) {
	tasting(t, everything, func(r rig) {
		var of application.TastingPage
		pad, frame := r.p.Tasting(func() application.TastingPage { return of }), image.NewRGBA(image.Rect(0, 0, r.p.Geometry().Width, r.p.Geometry().Height))
		strip := pad.Geometry().Strip
		var n *notebook.Notebook
		for _, l := range r.TheTastings().Lines {
			r.SeeTasting(l.Number)
			if n == nil {
				n = r.WriteTasting()
			}
			for _, asks := range []string{"", r.AskDelete()} {
				of, _ = r.TheTasting()
				of.Asks = asks
				r.Letters(l.Name, of.Name+of.Date+asks)
				r.pad(l.Name, pad.Part(frame, n, writing.Look{}, strip), strip)
			}
			r.LeaveTasting()
		}
	})
}

// The choices of every tool have room under the strip.
func TestTheToolsFitUnderATasting(t *testing.T) {
	tasting(t, everything, func(r rig) {
		r.SeeTasting(1)
		pad, n := r.p.Tasting(func() application.TastingPage { of, _ := r.TheTasting(); return of }), r.WriteTasting()
		for open := writing.Shut; open <= writing.Papers; open++ {
			for _, lower := range []bool{false, true} {
				d := pad.Page(n, writing.Look{Open: open, Lower: lower})
				r.pad("the tools", d, pad.Geometry().Strip)
				if open != writing.Shut && !d.Panel.In(pad.Geometry().Area) {
					r.Errorf("the choices %d are at %v, outside %v", open, d.Panel, pad.Geometry().Area)
				}
			}
		}
	})
}

// pad holds a frame of a tasting to its words and the places of its strip to it.
func (r rig) pad(what string, d writing.Drawn, strip image.Rectangle) {
	r.Helper()
	if len(d.Cut) > 0 {
		r.Errorf("%s cuts %q", what, d.Cut)
	}
	own := slices.DeleteFunc(slices.Clone(d.Spots), func(s writing.Spot) bool { return s.Act < writing.Own })
	if len(own) == 0 {
		r.Errorf("%s: nothing on the strip answers", what)
	}
	for i, s := range own {
		if s.Box.Empty() || !s.Box.In(strip) {
			r.Errorf("%s: %v leaves the strip", what, s.Box)
		}
		for _, o := range own[:i] {
			if s.Box.Overlaps(o.Box) {
				r.Errorf("%s: %v and %v overlap", what, s.Box, o.Box)
			}
		}
	}
}

// FR-090, FR-095: every page of the stamps holds its words with the whole world and with Europe
// closer; so does a passport with none.
func TestThePassportFits(t *testing.T)     { tasting(t, everything, passports) }
func TestAnEmptyPassportFits(t *testing.T) { tasting(t, testkit.NewOwn, passports) }

func passports(r rig) {
	r.SeePassport()
	at := r.p.Geometry().Passport
	for range 2 {
		of := r.ThePassport(at.Map.Size())
		r.Letters("the passport", of.None+of.Note+of.Zoom)
		for page := range max(1, (len(of.Stamps)+len(at.Stamps)-1)/len(at.Stamps)) {
			r.Fits("the passport", r.p.Passport(r.Head(), of, page))
		}
		r.ZoomPassport()
	}
}

// FR-091, FR-096: the page of a copy holds its words, some of it missing too; so does the list that
// says one was not written.
func TestTheCopyFits(t *testing.T) {
	tasting(t, everything, func(r rig) {
		r.CopyTastings()
		of := r.TheCopied()
		of.Short = "The handwriting of 888 tastings could not be read. It is not in the file."
		r.Fits("the copy", r.p.Copied(r.Head(), of))
		r.First()
		list := r.TheTastings()
		list.Warns = "Copy not written. Your tastings are unchanged."
		r.Fits("not written", r.p.Tastings(r.Head(), list, 0))
	})
}
