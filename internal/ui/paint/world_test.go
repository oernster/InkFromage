package paint

import (
	"image"
	"testing"

	"remarkablepro-common/ui/plot"
)

// FR-040: a country's number stands well inside it: not where a T is widest but where it is
// deepest; what is out of view counts for nothing.
func TestANumberStandsInTheMiddle(t *testing.T) {
	t.Parallel()
	everywhere := image.Rect(-1000, -1000, 1000, 1000)
	square := plot.Shape{{{X: 0, Y: 0}, {X: 96, Y: 0}, {X: 96, Y: 96}, {X: 0, Y: 96}}}
	flagged := plot.Shape{{{X: 0, Y: 0}, {X: 300, Y: 0}, {X: 300, Y: 10}, {X: 100, Y: 10}, {X: 100, Y: 100}, {X: 0, Y: 100}}}
	for _, c := range []struct {
		of          plot.Shape
		room        image.Rectangle
		x, y, width int
	}{
		{square, everywhere, 48, 48, 96},
		{flagged, everywhere, 50, 50, 100},
		{square, image.Rect(48, 0, 500, 96), 72, 48, 48},
	} {
		got := middle(c.of, c.room)
		const off = 8
		if x := (got.From + got.To) / 2; max(x-c.x, c.x-x, got.Y-c.y, c.y-got.Y) > off || got.Width() != c.width {
			t.Errorf("a number stands on %v, not about %d, %d", got, c.x, c.y)
		}
	}
	for _, none := range []plot.Run{middle(nil, everywhere), middle(square, image.Rect(200, 200, 300, 300))} {
		if none.Width() != 0 {
			t.Errorf("a number stands on nothing at %v", none)
		}
	}
}
