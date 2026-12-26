package cheeses

import "remarkablepro-common/domain/figures"

// Field is what a figure is of. What is kept has its number, so a new one goes at the end.
type Field int

const (
	Ageing Field = iota
	FatInDryMatter
	Weight
	Salt
	Fat // of the whole cheese, never set beside FatInDryMatter (FR-029)
	Moisture
	DryMatter
	MoistureInNonFat
	Height
	Diameter
	Length
	Width
	Side
	SaltInDryMatter
	Fields
)

var fieldNames = [Fields]string{
	Ageing: "Ageing", FatInDryMatter: "Fat in dry matter", Weight: "Weight", Salt: "Salt", Fat: "Fat of the whole cheese",
	Moisture: "Water", DryMatter: "Dry matter", MoistureInNonFat: "Water in what is not fat", Height: "Height",
	Diameter: "Diameter", Length: "Length", Width: "Width", Side: "Side", SaltInDryMatter: "Salt in dry matter",
}

func (f Field) String() string { return fieldNames[f] }

// Unit is what a figure is counted in.
type Unit int

const (
	Percent Unit = iota
	Grams
	Kilograms
	Millimetres
	Centimetres
	Days
	Weeks
	Months
	Years
	GramsPerKilogram
	Units
)

// units are how each is written after its number (for one and for several) and what one is in
// the least unit of its kind, for comparing alone: no figure shown is turned into another unit.
var units = [Units]struct {
	one, several string
	least        float64
}{
	Percent: {"%", "%", 1}, Grams: {" g", " g", 1}, Kilograms: {" kg", " kg", 1000}, Millimetres: {" mm", " mm", 1}, Centimetres: {" cm", " cm", 10},
	Days: {" day", " days", 1}, Weeks: {" week", " weeks", 7}, Months: {" month", " months", 30.4},
	Years: {" year", " years", 365}, GramsPerKilogram: {" g/kg", " g/kg", 0.1},
}

// Amount is a number in a unit, as its source writes it.
type Amount struct {
	Number figures.Decimal
	Unit   Unit
}

// Size is the amount in the least unit of its kind, for comparing with others.
func (a Amount) Size() float64 { return a.Number.Float() * units[a.Unit].least }

func (a Amount) String() string {
	if a.Number.Float() == 1 {
		return a.Number.String() + units[a.Unit].one
	}
	return a.Number.String() + units[a.Unit].several
}

// Stated is a figure as a source gives it: a range, a least, a most or a value alone. One that
// has none of them is not known.
type Stated struct {
	Least, Most *Amount          `json:",omitempty"`
	Exact       *Amount          `json:",omitempty"`
	Within      *figures.Decimal `json:",omitempty"` // how far from Exact it may be
	About       bool             `json:",omitempty"`
	Over        bool             `json:",omitempty"` // it is more than Least, which it never is
	Under       bool             `json:",omitempty"` // it is less than Most, which it never is
}

// Known says that there is something of it.
func (s Stated) Known() bool { return s.Least != nil || s.Most != nil || s.Exact != nil }

// Start is the least it may be, by which cheeses are ranked (FR-033); false where the source
// gives a most alone.
func (s Stated) Start() (Amount, bool) {
	switch {
	case s.Least != nil:
		return *s.Least, true
	case s.Exact != nil && s.Within != nil:
		return Amount{s.Exact.Number.Less(*s.Within), s.Exact.Unit}, true
	case s.Exact != nil:
		return *s.Exact, true
	}
	return Amount{}, false
}

// String is the figure in words, a range as a range (FR-028).
func (s Stated) String() string {
	about, over, to := "", "", " to "
	if s.About {
		about = "about "
	}
	if s.Over {
		over = "more than "
	}
	if s.Under {
		to = " to less than "
	}
	switch {
	case s.Least != nil && s.Most != nil && *s.Least == *s.Most:
		return about + s.Least.String()
	case s.Least != nil && s.Most != nil && s.Least.Unit == s.Most.Unit:
		return about + over + s.Least.Number.String() + to + s.Most.String()
	case s.Least != nil && s.Most != nil:
		return about + over + s.Least.String() + to + s.Most.String()
	case s.Least != nil && s.Over:
		return over + s.Least.String()
	case s.Least != nil:
		return "at least " + s.Least.String()
	case s.Most != nil && s.Under:
		return "less than " + s.Most.String()
	case s.Most != nil:
		return "at most " + s.Most.String()
	case s.Exact != nil && s.Within != nil:
		return about + s.Exact.Number.String() + " ± " + Amount{*s.Within, s.Exact.Unit}.String()
	case s.Exact != nil:
		return about + s.Exact.String()
	}
	return NotKnown
}

// NotKnown stands for a figure no source gives (FR-005).
const NotKnown = "not known"

// Figure is one an official document gives. Of names the kind, the size or the grade it holds
// for, empty for the whole cheese; Part says that it holds for one grade alone, so that the
// cheese is never told or ranked by it (FR-036). Phrase is the document's own sentence.
type Figure struct {
	Field Field
	Stated
	Of     string `json:",omitempty"`
	Part   bool   `json:",omitempty"`
	Phrase string
}

// Official is what a document states of a field of the cheese, as Told tells it.
func (c *Cheese) Official(f Field) Stated {
	s, _ := c.Told(f)
	return s
}

// Told is what the cheese's own protected name states of a field, over every kind the
// document names: the least of them to the most (FR-027). It is a least alone where one of
// them has no most; the unit is the source's own. A cheese with no such record has the figure
// of the one protected kind of it that states any; of is that kind, to be named beside it, nil
// for the cheese's own (FR-031). Where several kinds state one, none of them tells the cheese.
func (c *Cheese) Told(f Field) (s Stated, of *Protected) {
	if s = c.own(f); s.Known() {
		return s, nil
	}
	for i := range c.Forms {
		if one := c.Forms[i].States(f); one.Known() {
			if of != nil {
				return Stated{}, nil
			}
			s, of = one, &c.Forms[i]
		}
	}
	return s, of
}

// own is what the cheese's own protected name states of a field.
func (c *Cheese) own(f Field) Stated {
	for _, p := range c.Names {
		if s := p.States(f); s.Known() {
			return s
		}
	}
	return Stated{}
}

// Ranks is the figure a cheese is ranked by: that of its own record alone, neither a kind's nor
// a part's (FR-033, FR-036). It is false where there is none or where a most alone is given,
// which has no least to rank by.
func (c Cheese) Ranks(f Field) (Stated, bool) {
	s := c.own(f)
	_, ok := s.Start()
	return s, ok
}

// States is what a protected name's document says of a field, as Official tells it.
func (p Protected) States(f Field) Stated {
	var of []Stated
	for _, g := range p.Figures {
		if g.Field == f && !g.Part {
			of = append(of, g.Stated)
		}
	}
	return over(of)
}

func over(of []Stated) (all Stated) {
	if len(of) == 0 {
		return Stated{}
	}
	if len(of) == 1 {
		return of[0]
	}
	most, about := 0, false
	for _, s := range of {
		if low, ok := s.Start(); ok {
			if all.Least == nil || low.Size() < all.Least.Size() {
				all.Least, all.Over = &low, s.Over
			} else if low.Size() == all.Least.Size() {
				all.Over = all.Over && s.Over
			}
		}
		if high, ok := s.end(); ok {
			most++
			if all.Most == nil || high.Size() > all.Most.Size() {
				all.Most, all.Under = &high, s.Under
			} else if high.Size() == all.Most.Size() {
				all.Under = all.Under && s.Under
			}
		}
		about = about || s.About
	}
	if most < len(of) {
		all.Most, all.Under = nil, false
	}
	all.About = about && all.Most != nil
	return all
}

// end is the most it may be; false where the source gives a least alone.
func (s Stated) end() (Amount, bool) {
	switch {
	case s.Most != nil:
		return *s.Most, true
	case s.Exact != nil && s.Within != nil:
		return Amount{s.Exact.Number.Plus(*s.Within), s.Exact.Unit}, true
	case s.Exact != nil:
		return *s.Exact, true
	}
	return Amount{}, false
}
