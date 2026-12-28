// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkfromage"
	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	atlaskit.Fit
	*application.Desk
	p *paint.Painter
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) { parted(t, 1, func(r rig, _ int) { test(r) }) }

// parted is over with the work of each layout cut into parts done at once.
func parted(t *testing.T, parts int, test func(r rig, part int)) {
	atlaskit.Over(t, parts, func(f atlaskit.Fit, l surface.Layout, part int) {
		d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
		test(rig{f, d, paint.New(layout.For(l), f.Fonts, screens.About{Title: "InkFromage"}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}})}, part)
	})
}

// FR-001: the front page holds its words, whose letters the font has.
func TestTheFrontPageFits(t *testing.T) {
	over(t, func(r rig) {
		for _, s := range application.Subjects {
			r.Letters("a tile", s.String()+s.Under())
		}
		r.Fits("the front page", r.p.Front(r.TheFront()))
	})
}

// FR-010: what About says of the atlas and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkfromage.Manifest, Logo: inkfromage.Logo, Subtitle: application.Subtitle, Version: inkfromage.Version,
		Licence: inkfromage.Licence, Address: inkfromage.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(paint.New(layout.For(l), f.Fonts, info.About).Painter, info.About)
	})
}
