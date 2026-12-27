package making

import "testing"

// FR-052: a point keeps the digits its paper prints, however the rest of it is set.
func TestWhatIsPrinted(t *testing.T) {
	t.Parallel()
	for printed, want := range map[string][2]string{
		"6.44 ± 0.03":      {"6.44", "0.03"},
		"31.72 c ± 0.07":   {"31.72", "0.07"},
		"15.69aB ± 0.05":   {"15.69", "0.05"},
		"7.76 ± 0.01 (cA)": {"7.76", "0.01"},
		"116.20 ± 106.40a": {"116.20", "106.40"},
		"29.37a":           {"29.37", ""},
		"6.9 × 10^5":       {"6.9 × 10⁵", ""},
		"1.0":              {"1.0", ""},
	} {
		p := Point{Printed: printed}
		said, by, ok := p.Give()
		if p.Digits() != want[0] || said != want[1] || ok != (want[1] != "") || ok != (by > 0) {
			t.Errorf("%s reads as %q ± %q (%v, %v)", printed, p.Digits(), said, by, ok)
		}
	}
}

// FR-093: a mean's own values are told as numbers where both ends are printed.
func TestWhatAMeanIsOf(t *testing.T) {
	t.Parallel()
	if low, high, ok := (Point{Least: "60.0", Most: "73.0"}).Between(); low != 60 || high != 73 || !ok {
		t.Errorf("between %v and %v (%v)", low, high, ok)
	}
	for _, p := range []Point{{}, {Least: "60.0"}, {Most: "73.0"}} {
		if _, _, ok := p.Between(); ok {
			t.Errorf("%+v lies between something", p)
		}
	}
}
