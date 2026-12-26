package places

import "testing"

// Each is found by its ID; one that is not there is none.
func TestFinding(t *testing.T) {
	t.Parallel()
	all := New([]Country{{Code: "a"}, {Code: "b"}})
	if got := all.Country("b"); got == nil || got.Code != "b" || got != &all.Countries()[1] {
		t.Errorf("found %v", got)
	}
	if got := all.Country("c"); got != nil {
		t.Errorf("found %v, which is not there", got)
	}
}
