package packed

import (
	"errors"
	"regexp"
	"slices"
	"testing"
	"testing/fstest"

	"inkfromage/internal/domain/cheeses"
)

// FR-020, FR-021, FR-051, FR-060, FR-062, FR-070: what is built in reads and holds together;
// whatever is said to be photographed is.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const kinds, countries, steps, microbes = 480, 70, 18, 30
	if c, l, s, m := len(all.Cheeses.All()), len(all.Places.Countries()), len(all.Path.Steps()), len(all.Microbes.Each()); c < kinds || l < countries || s < steps || m < microbes {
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
	with := func(cheese, food string) fstest.MapFS {
		return fstest.MapFS{
			CheesesFile: {Data: []byte(cheese)}, PlacesFile: {Data: []byte("[]")}, MakingFile: {Data: []byte("[]")},
			MicrobesFile: {Data: []byte("[]")}, PastFile: {Data: []byte("[]")}, FoodsFile: {Data: []byte(food)},
		}
	}
	folder := func(cheese string) fstest.MapFS { return with(cheese, "{}") }
	if _, err := Read(folder(`[{"ID": "a"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for _, in := range []fstest.MapFS{{}, folder("{"), folder(`[{"ID": "a", "Lands": ["XX"]}]`), folder(`[{"ID": "a", "Kind": 9}]`),
		with(`[{"ID": "a"}]`, `{"Entries": [{"Cheese": "a", "Table": "t"}]}`), with(`[]`, `{"Entries": [{"Cheese": "a"}]}`)} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("answered %v", err)
		}
	}
}

// FR-092, FR-097, FR-098: every table has foods and all it takes to credit it; no food is smoked,
// flavoured, melted down or made lean, bar those of the cheeses that are themselves so made; every amount
// is a number, a trace, a bound or nothing.
func TestTheFoodTables(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	melted := []string{"american-cheese", "cancoillotte"} // what each is by its own source
	other := regexp.MustCompile(`(?i)smoked|flavou?red|process(ed)?\b|reduced|low.?fat|fat.?free|non.?fat|light\b|spread|herbs?\b|garlic|schmelzkäse|rökt|røkt|røget|fumé`)
	amount := regexp.MustCompile(`^(trace|<?[0-9]+(\.[0-9]+)?)?$`)
	used, seen := map[string]bool{}, map[string]bool{}
	for _, e := range all.Foods.Entries() {
		if other.MatchString(e.Name) && !slices.Contains(melted, e.Cheese) {
			t.Errorf("%s has the food %q", e.Cheese, e.Name)
		}
		if key := e.Table + " " + e.Code + " " + e.Cheese; e.Name == "" || seen[key] {
			t.Errorf("%s stands twice or has no name", key)
		} else {
			used[e.Table], seen[key] = true, true
		}
		given := false
		for p, a := range e.Holds {
			if given = given || a.Given(); !amount.MatchString(string(a)) {
				t.Errorf("%s: part %d is %q", e.Name, p, a)
			}
		}
		if !given {
			t.Errorf("%s holds nothing", e.Name)
		}
	}
	for _, f := range all.Foods.Tables() {
		if !used[f.ID] || f.Land == "" || f.Called == "" || f.Short == "" || f.Name == "" || f.Address == "" || f.Licence == "" || f.LicenceAddress == "" {
			t.Errorf("the table %+v has no foods or no credit", f)
		}
	}
}

// FR-020: a cheese has the milks it is made with, not those its article names for cheeses like it or
// for how it once was; carabao is a water buffalo.
func TestTheMilksAreTheCheesesOwn(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string][]cheeses.Milk{
		"feta": {cheeses.Sheep, cheeses.Goat}, "kesong-puti": {cheeses.Cow, cheeses.Goat, cheeses.Buffalo}, "wensleydale": {cheeses.Cow},
	} {
		if got := all.Cheeses.Cheese(id).Milks.Each(); !slices.Equal(got, want) {
			t.Errorf("%s is of %v", id, got)
		}
	}
}
