package cheeses

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/figures"
)

func of(t *testing.T, number string, u Unit) *Amount {
	t.Helper()
	d, err := figures.Parse(number)
	if err != nil {
		t.Fatal(err)
	}
	return &Amount{d, u}
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-005, FR-028, NFR-DIGITS-001: a range stays a range, a least a least; no digit is added.
func TestHowAFigureIsTold(t *testing.T) {
	t.Parallel()
	half := of(t, "0.5", Percent).Number
	for want, s := range map[string]Stated{
		"9 to 13.5 kg":    {Least: of(t, "9", Kilograms), Most: of(t, "13.5", Kilograms)},
		"250 g to 3 kg":   {Least: of(t, "250", Grams), Most: of(t, "3", Kilograms)},
		"at least 1 day":  {Least: of(t, "1", Days)},
		"at most 46%":     {Most: of(t, "46", Percent)},
		"3.5 ± 0.5%":      {Exact: of(t, "3.5", Percent), Within: &half},
		"about 1 to 2 kg": {Least: of(t, "1", Kilograms), Most: of(t, "2", Kilograms), About: true},
		"60 days":         {Exact: of(t, "60", Days)},
		"about 10 cm":     {Least: of(t, "10", Centimetres), Most: nil, Exact: nil}, // replaced below
		NotKnown:          {},
	} {
		if want == "about 10 cm" {
			same := of(t, "10", Centimetres)
			s = Stated{Least: same, Most: same, About: true}
		}
		same(t, "a figure", s.String(), want)
		same(t, "whether it is known", s.Known(), want != NotKnown)
	}
}

// FR-026, FR-027, FR-036: over several kinds a figure runs from the least of them to the
// most; one kind with no most leaves a least alone. A part's figure never tells the whole.
func TestAnOfficialFigure(t *testing.T) {
	t.Parallel()
	within := of(t, "1", Percent).Number
	c := Cheese{Names: []Protected{{}, {Figures: []Figure{
		{Field: Weight, Of: "large", Stated: Stated{Least: of(t, "9", Kilograms), Most: of(t, "13.5", Kilograms)}},
		{Field: Weight, Of: "small", Stated: Stated{Least: of(t, "900", Grams), Most: of(t, "9", Kilograms), About: true}},
		{Field: Ageing, Stated: Stated{Least: of(t, "2", Months)}},
		{Field: Ageing, Stated: Stated{Least: of(t, "50", Days), Most: of(t, "150", Days)}},
		{Field: Ageing, Part: true, Stated: Stated{Least: of(t, "1", Days)}},
		{Field: Salt, Stated: Stated{Exact: of(t, "3", Percent), Within: &within}},
		{Field: Salt, Stated: Stated{Exact: of(t, "5", Percent)}},
		{Field: Moisture, Stated: Stated{Most: of(t, "46", Percent)}},
		{Field: Moisture, Stated: Stated{Most: of(t, "48", Percent)}},
	}}}}
	for f, want := range map[Field]string{
		Weight: "about 900 g to 13.5 kg", Ageing: "at least 50 days", Salt: "2 to 5%", Moisture: "at most 48%", Fat: NotKnown,
	} {
		same(t, f.String(), c.Official(f).String(), want)
	}
	for f, want := range map[Field]float64{Weight: 900, Ageing: 50, Salt: 2} {
		at, ok := c.Official(f).Start()
		same(t, "it has a start", ok, true)
		same(t, "where it starts", at.Size(), want)
	}
	_, ok := c.Official(Moisture).Start()
	same(t, "a most alone has a start", ok, false)
	alone, _ := Stated{Exact: of(t, "3", Percent), Within: &within}.Start()
	same(t, "a value and how near", alone.String(), "2%")
}

// FR-020: the cheeses stand by their names, an accent counting for nothing.
func TestTheOrder(t *testing.T) {
	t.Parallel()
	a := New([]Cheese{{ID: "z", Name: "Zamorano"}, {ID: "e2", Name: "Époisses"}, {ID: "e1", Name: "Époisses"}, {ID: "f", Name: "Feta"}, {ID: "ed", Name: "Edam"}})
	var ids []string
	for _, c := range a.All() {
		ids = append(ids, c.ID)
	}
	if want := []string{"ed", "e1", "e2", "f", "z"}; !slices.Equal(ids, want) {
		t.Errorf("%v, not %v", ids, want)
	}
	same(t, "a cheese", a.Cheese("f").Name, "Feta")
	same(t, "none", a.Cheese("no"), nil)
	same(t, "its place", a.Place("f"), 3)
	same(t, "the place of none", a.Place("no"), -1)
}

// FR-022: choices are taken in and out of a set.
func TestSets(t *testing.T) {
	t.Parallel()
	s := Set[Milk](0).With(Goat).With(Cow).With(Camel).With(Camel)
	if got := s.Each(); !slices.Equal(got, []Milk{Cow, Goat}) {
		t.Errorf("%v", got)
	}
	same(t, "how many", s.Len(), 2)
	same(t, "any", s.Any(Set[Milk](0).With(Goat)), true)
	same(t, "none", s.Any(Set[Milk](0).With(Yak)), false)
	same(t, "names", Goat.String()+SemiSoft.String()+Japan.String(), "GoatSemi-softJapan")
}
