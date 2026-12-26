package microbes

import "testing"

// Each is found by its ID; one that is not there is none.
func TestFinding(t *testing.T) {
	t.Parallel()
	all := New([]Microbe{{ID: "a"}, {ID: "b"}})
	if got := all.Microbe("b"); got == nil || got.ID != "b" || got != &all.Each()[1] {
		t.Errorf("found %v", got)
	}
	if got := all.Microbe("c"); got != nil {
		t.Errorf("found %v, which is not there", got)
	}
	if got := Yeasts.String(); got != "Yeasts" {
		t.Errorf("its name is %s", got)
	}
}
