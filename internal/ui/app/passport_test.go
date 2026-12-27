package app

import (
	"errors"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) Passport(h worded.Head, of application.PassportPage, page int) atlas.Drawn {
	var lands []string
	for _, s := range of.Stamps {
		lands = append(lands, s.Land)
	}
	return p.Said(p.Painter.Passport(h, of, page), "passport page %d, %s: %s", page, of.Zoom, strings.Join(lands, ", "))
}

func (p drawn) Copied(h worded.Head, of worded.Copied) atlas.Drawn {
	return p.Said(p.Painter.Copied(h, of), "copied to %s", of.Path)
}

// FR-090, FR-095: the passport opens from the list, draws Europe closer, opens the country of a
// stamp and goes back to the list; an empty one leads to a tasting, which leads back to it.
func TestThePassportOpens(t *testing.T) {
	t.Parallel()
	r := tasted(t)
	r.Does(paint.SeePassport, 0)
	r.Sees("passport page 0, Europe closer: France")
	r.Does(paint.ZoomPassport, 0)
	r.Sees("passport page 0, The whole world: France")
	r.Does(paint.SeeTastings, 0)
	r.Sees("tastings page 0", "Comté")
	r.Does(paint.SeePassport, 0)
	r.Sees("passport", "Europe closer")
	r.Does(paint.OpenStamp, france())
	r.Sees("country France")
}

// france is its place in the atlas.
func france() int {
	for i, c := range testkit.Sources().Places.Countries() {
		if c.Code == "FR" {
			return i
		}
	}
	return -1
}

func TestAnEmptyPassportLeadsToATasting(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Tastings)
	r.Sees("tastings")
	r.Does(paint.SeePassport, 0)
	r.Sees("passport page 0, Europe closer: ")
	r.Does(paint.NewTasting, 0)
	r.Sees(`choose ""`)
	r.Does(atlas.Back, 0)
	r.Sees("passport page 0")
}

// The stamps turn by the arrows over them, round the ends.
func TestTheStampsTurn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for i, c := range testkit.Sources().Cheeses.All() {
		r.own.Tastings.State = append(r.own.Tastings.State, tastings.Tasting{N: i + 1, Cheese: c.ID, Date: testkit.Today})
	}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, len(application.Subjects)-1)
	r.Sees("tastings")
	r.Does(paint.SeePassport, 0)
	r.Sees("passport page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("passport page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("passport page 0")
}

// FR-091, FR-096: the copy says where it is and leads back; one that cannot be written leaves the
// list, which says so.
func TestCopyingFromTheList(t *testing.T) {
	t.Parallel()
	r := tasted(t)
	r.Does(paint.CopyTastings, 0)
	r.Sees("copied to " + testkit.CopyPath)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("tastings page", "Comté")
	r.own.Copies.Err = errors.New("the disk is full")
	r.Does(paint.CopyTastings, 0)
	r.Sees("tastings page 0", "Copy not written")
}
