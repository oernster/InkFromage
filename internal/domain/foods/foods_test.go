package foods

import "testing"

// FR-092, FR-097: an amount keeps its table's digits; one that is no number is not worked with.
func TestAnAmount(t *testing.T) {
	t.Parallel()
	for a, want := range map[Amount]struct {
		digits string
		number float64
		is     bool
		given  bool
	}{
		"41.9": {"41.9", 41.9, true, true}, "50.0": {"50", 50, true, true}, "20.70": {"20.70", 20.7, true, true}, "0": {"0", 0, true, true},
		"19.263": {"19.3", 19.263, true, true}, "1163.000000000": {"1163", 1163, true, true}, "<0.001": {"<0.001", 0, false, true},
		Trace: {"trace", 0, false, true}, "<0.1": {"<0.1", 0, false, true}, "": {"", 0, false, false},
	} {
		n, is := a.Number()
		if a.Digits() != want.digits || n != want.number || is != want.is || a.Given() != want.given {
			t.Errorf("%q reads as %q, %v (%v, %v)", a, a.Digits(), n, is, a.Given())
		}
	}
	if Water.Unit() != "g" || Calcium.Unit() != "mg" || Kilocalories.Unit() != "kcal" {
		t.Error("a part has another's unit")
	}
}

// FR-092, FR-094: a cheese has its entries in their order; a table has its first of a cheese.
func TestFindingEntries(t *testing.T) {
	t.Parallel()
	all := New([]Table{{ID: "a"}, {ID: "b"}}, []Entry{{Cheese: "x", Table: "b", Code: "1"}, {Cheese: "y", Table: "a"}, {Cheese: "x", Table: "a", Code: "2"}, {Cheese: "x", Table: "a", Code: "3"}})
	if of := all.Of("x"); len(of) != 3 || of[0].Code != "1" || of[1].Code != "2" || len(all.Of("z")) != 0 || len(all.Entries()) != 4 {
		t.Errorf("x has %v", of)
	}
	if e := all.In("a", "x"); e == nil || e.Code != "2" || all.In("b", "y") != nil {
		t.Errorf("a has %v of x", e)
	}
	if all.Table("b") != &all.Tables()[1] || all.Table("c") != nil {
		t.Error("a table is not found or found where there is none")
	}
}
