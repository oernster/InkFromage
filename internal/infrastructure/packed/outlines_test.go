package packed

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/countries"
)

// NFR-ACCURATE-001: the map of every country of the atlas is built in: a country with none is
// refused by its name.
func TestEveryCountryHasAnOutline(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(all.Places.Countries()); n == 0 {
		t.Fatal("there are no countries")
	}
	some := *all.Outlines
	some.Lands = slices.DeleteFunc(slices.Clone(some.Lands), func(l countries.Land) bool { return l.Code == "FR" })
	all.Outlines = countries.NewOutlines(some.Rings, some.Lands)
	if err := all.placed(); !errors.Is(err, ErrData) || !strings.Contains(err.Error(), "France has no outline") || strings.Contains(err.Error(), "Italy") {
		t.Errorf("a map with no France is answered with %v", err)
	}
	if _, err := withOutlines(All{}, ErrData); !errors.Is(err, ErrData) {
		t.Error("an error before the map is lost")
	}
}
