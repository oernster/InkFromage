package theme

import (
	"image/color"
	"testing"

	shared "remarkablepro-common/ui/theme"
)

// FR-040, NFR-COLOUR-002: a country is filled by how many cheeses are from it, as the key says;
// a mark's black number reads on it.
func TestTheTintsOfTheCountries(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]color.RGBA{0: White, 1: Few, 2: Few, 3: Some, 9: Some, 10: Many, 78: Many} {
		if got := Tints.Counted(n); got != want {
			t.Errorf("%d cheeses are %v, not %v", n, got, want)
		}
	}
	if Here == Marked || Here == White || shared.On(Marked) != Black || shared.On(Here) != Black {
		t.Error("a mark does not read on its country")
	}
}
