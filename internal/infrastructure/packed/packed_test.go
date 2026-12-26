package packed

import (
	"errors"
	"testing"
	"testing/fstest"
)

// FR-020, FR-021, FR-051, FR-060, FR-062, FR-070: what is built in reads and holds together;
// whatever is said to be photographed is.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const cheeses, countries, steps, microbes = 480, 70, 18, 30
	if c, l, s, m := len(all.Cheeses.All()), len(all.Places.Countries()), len(all.Path.Steps()), len(all.Microbes.Each()); c < cheeses || l < countries || s < steps || m < microbes {
		t.Errorf("%d cheeses, %d countries, %d steps and %d microbes", c, l, s, m)
	}
	photographed := func(id string) {
		for _, small := range []bool{true, false} {
			if _, err := Picture(id, small); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
	}
	for _, c := range all.Cheeses.All() {
		if c.Picture != nil {
			photographed(c.ID)
		}
	}
	for _, m := range all.Microbes.Each() {
		if m.Picture != nil {
			photographed(m.ID)
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	folder := func(cheese string) fstest.MapFS {
		return fstest.MapFS{
			CheesesFile: {Data: []byte(cheese)}, PlacesFile: {Data: []byte("[]")}, MakingFile: {Data: []byte("[]")},
			MicrobesFile: {Data: []byte("[]")}, PastFile: {Data: []byte("[]")},
		}
	}
	if _, err := Read(folder(`[{"ID": "a"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for _, in := range []fstest.MapFS{{}, folder("{"), folder(`[{"ID": "a", "Lands": ["XX"]}]`), folder(`[{"ID": "a", "Kind": 9}]`)} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("answered %v", err)
		}
	}
}
