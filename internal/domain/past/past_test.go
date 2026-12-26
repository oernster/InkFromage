package past

import "testing"

// Each is found by its ID; one that is not there is none.
func TestFinding(t *testing.T) {
	t.Parallel()
	all := New([]Moment{{ID: "a"}, {ID: "b"}})
	if got := all.Moment("b"); got == nil || got.ID != "b" || got != &all.Moments()[1] {
		t.Errorf("found %v", got)
	}
	if got := all.Moment("c"); got != nil {
		t.Errorf("found %v, which is not there", got)
	}
}
