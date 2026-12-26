package cheeses

import "testing"

// FR-027, FR-031, FR-033, FR-036: a cheese's own record tells its figure, else that of its one
// kind that states any, which is named; two such kinds tell nothing of it. It is ranked by its
// own record alone, neither by a kind's figure nor by a part's nor by a most.
func TestWhoseFigureItIs(t *testing.T) {
	t.Parallel()
	weighs := func(name, least string, part bool) Protected {
		return Protected{Names: []string{name}, Figures: []Figure{{Field: Weight, Part: part, Stated: Stated{Least: of(t, least, Kilograms)}}}}
	}
	none := Protected{Names: []string{"none"}}
	for what, c := range map[string]struct {
		of          Cheese
		told, named string
		ranks       bool
	}{
		"its own":            {Cheese{Names: []Protected{none, weighs("own", "2", false)}, Forms: []Protected{weighs("kind", "3", false)}}, "at least 2 kg", "", true},
		"one kind's":         {Cheese{Names: []Protected{none}, Forms: []Protected{none, weighs("kind", "3", false)}}, "at least 3 kg", "kind", false},
		"two kinds'":         {Cheese{Forms: []Protected{weighs("a", "3", false), weighs("b", "4", false)}}, NotKnown, "", false},
		"a part's":           {Cheese{Names: []Protected{weighs("own", "2", true)}}, NotKnown, "", false},
		"one kind of a part": {Cheese{Forms: []Protected{weighs("a", "3", true), weighs("b", "4", false)}}, "at least 4 kg", "b", false},
		"no record":          {Cheese{}, NotKnown, "", false},
	} {
		s, kind := c.of.Told(Weight)
		same(t, what, s.String(), c.told)
		same(t, what+", the official one", c.of.Official(Weight).String(), c.told)
		name := ""
		if kind != nil {
			name = kind.Whole()
		}
		same(t, what+", its name", name, c.named)
		by, ok := c.of.Ranks(Weight)
		same(t, what+", ranked", ok, c.ranks)
		same(t, what+", by a figure", by.Known(), c.ranks)
	}
	most := Cheese{Names: []Protected{{Figures: []Figure{{Field: Weight, Stated: Stated{Most: of(t, "2", Kilograms)}}}}}}
	_, ok := most.Ranks(Weight)
	same(t, "a most alone is ranked", ok, false)
}

// FR-026, FR-027: what a document sets as more or as less than a number is never told as that
// number; over several kinds it is so only where none of them reaches it.
func TestMoreThanAndLessThan(t *testing.T) {
	t.Parallel()
	five, nine := of(t, "5", Kilograms), of(t, "9", Kilograms)
	for want, kinds := range map[string][]Stated{
		"5 to less than 9 kg":           {{Least: five, Most: nine, Under: true}},
		"more than 5 to less than 9 kg": {{Least: five, Most: nine, Over: true, Under: true}},
		"more than 5 kg":                {{Least: five, Over: true}},
		"less than 9 kg":                {{Most: nine, Under: true}},
		"5 to 9 kg":                     {{Least: five, Most: nine, Over: true, Under: true}, {Least: five, Most: nine}},
		"more than 5 to 9 kg":           {{Least: nine, Most: nine, Under: true}, {Least: five, Most: nine, Over: true}},
		"at least 5 kg":                 {{Least: five}, {Least: nine, Over: true}},
	} {
		var c Cheese
		c.Names = []Protected{{}}
		for _, s := range kinds {
			c.Names[0].Figures = append(c.Names[0].Figures, Figure{Field: Weight, Stated: s})
		}
		same(t, want, c.Official(Weight).String(), want)
	}
}

// FR-030, FR-031: only a cheese's own name counts as registered, only where it is.
func TestTheRegisters(t *testing.T) {
	t.Parallel()
	c := Cheese{
		Names: []Protected{{Register: EuropeanUnion}, {Register: EuropeanUnion}, {Register: UnitedKingdom, State: Cancelled}},
		Forms: []Protected{{Register: Japan}},
	}
	same(t, "its registers", c.Registers(), Set[Register](0).With(EuropeanUnion))
	p := Protected{Names: []string{"Ἐπουάς", "Époisses"}}
	same(t, "the whole name", p.Whole(), "Ἐπουάς / Époisses")
	same(t, "the same name", p.Is("epoisses"), true)
	same(t, "another", p.Is("Feta"), false)
}
