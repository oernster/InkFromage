package cheeses

import "testing"

// FR-033, FR-036: a cheese ranks by its own document's least; a part's figure, a figure of a
// protected kind and a most alone never rank it.
func TestWhatRanks(t *testing.T) {
	t.Parallel()
	c := Cheese{
		Names: []Protected{{Figures: []Figure{
			{Field: Weight, Stated: Stated{Least: of(t, "9", Kilograms), Most: of(t, "13", Kilograms)}},
			{Field: Ageing, Part: true, Of: "Riserva", Stated: Stated{Least: of(t, "20", Months)}},
			{Field: Salt, Stated: Stated{Most: of(t, "2", Percent)}},
		}}},
		Forms: []Protected{{Figures: []Figure{{Field: FatInDryMatter, Stated: Stated{Least: of(t, "45", Percent)}}}}},
	}
	for f, want := range map[Field]string{Weight: "9 to 13 kg", Ageing: NotKnown, Salt: "at most 2%", FatInDryMatter: NotKnown} {
		s, ranks := c.Ranks(f)
		same(t, f.String(), s.String(), want)
		same(t, f.String()+" ranks", ranks, f == Weight)
	}
}
