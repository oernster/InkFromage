package packed

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/rings"

	"inkfromage/internal/domain/places"
)

// drawn is a source of the outlines in the form of Natural Earth's.
func drawn(lands ...string) rings.File {
	body := []byte(`{"type":"FeatureCollection","features":[` + strings.Join(lands, ",") + `]}`)
	sum := sha256.Sum256(body)
	return rings.File{Name: "drawn.geojson", Sum: hex.EncodeToString(sum[:]), Body: body}
}

// land is one of them: a square of a degree.
func land(code, name, long string, west int) string {
	return fmt.Sprintf(`{"type":"Feature","properties":{"ISO_A2_EH":%q,"NAME":%q,"NAME_LONG":%q,"NAME_EN":%q},"geometry":{"type":"Polygon","coordinates":[[[%[5]d,0],[%[6]d,0],[%[6]d,1],[%[5]d,1],[%[5]d,0]]]}}`,
		code, name, long, long, west, west+1)
}

// FR-040: a map made from its source reads back with each land's code, names and shape; one
// with no code is told apart and Antarctica is left out.
func TestTheOutlinesReadBack(t *testing.T) {
	t.Parallel()
	raw, told, err := MakeOutlines(drawn(land("AA", "Aland", "The Land of A", 10), land("-99", "Bland", "Bland", 11), land("AQ", "Antarctica", "", 20)))
	if err != nil || !strings.HasPrefix(told, "2 lands of 2 rings") {
		t.Fatal(told, err)
	}
	all, err := readOutlines(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, b := all.Lands[0], all.Lands[1]
	if a.Code != "AA" || !slices.Equal(a.Names, []string{"Aland", "The Land of A"}) || b.Code != "" || !slices.Equal(b.Names, []string{"Bland"}) {
		t.Errorf("the lands are %v and %v", a, b)
	}
	const unit = geography.UnitsPerDegree
	if want := (geography.Box{West: 10 * unit, South: 0, East: 11 * unit, North: unit}); a.Box != want {
		t.Errorf("a land lies in %v, not %v", a.Box, want)
	}
}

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
	some.Lands = slices.DeleteFunc(slices.Clone(some.Lands), func(l places.Land) bool { return l.Code == "FR" })
	all.Outlines = places.NewOutlines(some.Rings, some.Lands)
	if err := all.placed(); !errors.Is(err, ErrData) || !strings.Contains(err.Error(), "France has no outline") || strings.Contains(err.Error(), "Italy") {
		t.Errorf("a map with no France is answered with %v", err)
	}
}

// A source that has changed, one with no shape and a damaged file are refused.
func TestBadOutlinesAreRefused(t *testing.T) {
	t.Parallel()
	good := drawn(land("AA", "Aland", "", 10))
	changed, line := good, `{"type":"Feature","properties":{"NAME":"Line"},"geometry":{"type":"Point","coordinates":[1,2]}}`
	changed.Body = append([]byte(" "), changed.Body...)
	for name, f := range map[string]rings.File{"changed": changed, "no shape": drawn(line)} {
		if _, _, err := MakeOutlines(f); err == nil {
			t.Errorf("a source that is %s is read", name)
		}
	}
	raw, _, err := MakeOutlines(good)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"empty": nil, "cut short": raw[:len(raw)-8], "of another format": append([]byte("X"), raw...)} {
		if _, err := readOutlines(body); !errors.Is(err, ErrData) {
			t.Errorf("a file that is %s is answered with %v", name, err)
		}
	}
	if _, err := withOutlines(All{}, ErrData); !errors.Is(err, ErrData) {
		t.Error("an error before the map is lost")
	}
}
