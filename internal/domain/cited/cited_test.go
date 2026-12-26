package cited

import (
	"slices"
	"testing"
)

// FR-003: a source used twice is named once.
func TestSources(t *testing.T) {
	t.Parallel()
	a, b := Source{Name: "a"}, Source{Name: "b", Revision: 2}
	if got := Sources([]Words{{From: b}, {From: a}, {From: b}}); !slices.Equal(got, []Source{b, a}) {
		t.Errorf("%v", got)
	}
}
