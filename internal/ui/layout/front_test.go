package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"inkfromage/internal/application"
)

// FR-001, FR-019: the first tile, the last and the cheese of the day stand where the approved
// drawing has them in each layout; no part leaves its box and no box lies over another.
func TestTheFrontPageIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ day, photo, first, art, last image.Rectangle }{
		surface.Landscape: {rect(40, 152, 640, 1290), rect(60, 232, 600, 420), rect(704, 152, 696, 414), rect(724, 170, 656, 262), rect(1424, 1028, 696, 414)},
		surface.Portrait:  {rect(60, 152, 1500, 560), rect(80, 172, 740, 520), rect(60, 736, 738, 398), rect(80, 754, 698, 246), rect(822, 1580, 738, 398)},
	} {
		g := For(l)
		if len(g.Front) != len(application.Subjects) {
			t.Fatalf("%s: %d tiles", l, len(g.Front))
		}
		first, last := g.Front[0], g.Front[len(g.Front)-1]
		for what, of := range map[string][2]image.Rectangle{
			"the day": {g.Day.Box, want.day}, "its photograph": {g.Day.Photo, want.photo},
			"the first tile": {first.Box, want.first}, "its drawing": {first.Art, want.art}, "the last tile": {last.Box, want.last},
		} {
			if of[0] != of[1] {
				t.Errorf("%s: %s is at %v, not %v", l, what, of[0], of[1])
			}
		}
		if d := g.Day; !d.Photo.In(d.Box) || d.Told.X < d.Box.Min.X || d.Told.X+d.Told.Room > d.Box.Max.X || d.Told.Foot > d.Box.Max.Y {
			t.Errorf("%s: a part of the cheese of the day leaves it", l)
		}
		boxes := []image.Rectangle{g.Day.Box}
		for i, f := range g.Front {
			if !f.Art.In(f.Box) || f.NameY < f.Art.Max.Y || f.UnderY < f.NameY || f.UnderY > f.Box.Max.Y || f.Box.Max.Y > g.NavRule {
				t.Errorf("%s: the parts of tile %d leave it", l, i)
			}
			for _, o := range boxes {
				if f.Box.Overlaps(o) {
					t.Errorf("%s: %v and %v overlap", l, f.Box, o)
				}
			}
			boxes = append(boxes, f.Box)
		}
	}
}
