package making

import "testing"

// Each is found by its ID; one that is not there is none.
func TestFinding(t *testing.T) {
	t.Parallel()
	all := New([]Step{{ID: "a"}, {ID: "b"}})
	if got := all.Step("b"); got == nil || got.ID != "b" || got != &all.Steps()[1] {
		t.Errorf("found %v", got)
	}
	if got := all.Step("c"); got != nil {
		t.Errorf("found %v, which is not there", got)
	}
	if got := Inside.String(); got != "What goes on inside" {
		t.Errorf("its name is %s", got)
	}
}
