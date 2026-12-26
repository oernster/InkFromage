package layout

import (
	"image"
	"testing"
)

var both = []Geometry{Landscape, Portrait}

// FR-060: groups of any sizes stand on pages with each tile once, none over another and none
// outside the shelves; no page is empty.
func TestPagesOfShelves(t *testing.T) {
	t.Parallel()
	for _, sizes := range [][]int{{10, 6, 4, 7, 4, 2, 1}, {1}, {2, 2, 2}, {1, 30, 1}, {3, 1, 1, 5}} {
		for _, g := range both {
			seen := map[[2]int]int{}
			bars := map[int]bool{}
			for _, page := range g.Microbes.Pages(sizes) {
				if len(page.Tiles) == 0 {
					t.Errorf("%v, %v: an empty page", g.Layout, sizes)
				}
				var boxes []image.Rectangle
				for _, tile := range page.Tiles {
					seen[[2]int{tile.Group, tile.Of}]++
					boxes = append(boxes, tile.Box)
				}
				for _, b := range page.Bars {
					bars[b.Group] = true
					boxes = append(boxes, b.Box)
				}
				apart(t, boxes, g.Microbes.Shelves)
			}
			for group, n := range sizes {
				for i := range n {
					if seen[[2]int{group, i}] != 1 || !bars[group] {
						t.Errorf("%v, %v: tile %d of group %d stands %d times", g.Layout, sizes, i, group, seen[[2]int{group, i}])
					}
				}
			}
		}
	}
}

// apart checks that boxes lie in r, none over another.
func apart(t *testing.T, boxes []image.Rectangle, r image.Rectangle) {
	t.Helper()
	for i, b := range boxes {
		if !b.In(r) {
			t.Errorf("%v lies outside %v", b, r)
		}
		for _, o := range boxes[:i] {
			if b.Overlaps(o) {
				t.Errorf("%v lies over %v", b, o)
			}
		}
	}
}

// FR-072: each mark on the line stands in one place that answers. That is as wide as a finger
// and none lies over another; a mark alone has its own, a crowd leads to one of those in it.
func TestReachesOnTheLine(t *testing.T) {
	t.Parallel()
	const room = 2000
	a := Axis{X: 40, Room: room, Y: 500, From: 0, To: room} // a year is a pixel
	years := []int{0, 300, 340, 341, 420, 1000, 1000 + Finger, 1500, 1500 + Finger - 1, 2000}
	reaches := a.Reaches(years)
	var boxes []image.Rectangle
	for _, r := range reaches {
		boxes = append(boxes, r.Box)
		if r.Box.Dx() < Finger {
			t.Errorf("%v is less than a finger", r.Box)
		}
	}
	apart(t, boxes, image.Rect(0, 0, room+80, 1000))
	alone := map[int]bool{0: true, 4: true, 5: true, 6: true, 9: true}
	for i, year := range years {
		held := 0
		for _, r := range reaches {
			if x := a.At(year); r.Box.Min.X <= x && x < r.Box.Max.X {
				held++
				if r.Crowd == alone[i] || alone[i] && r.Of != i {
					t.Errorf("%d answers as %+v", year, r)
				}
			}
		}
		if held != 1 {
			t.Errorf("%d stands in %d places", year, held)
		}
	}
}
