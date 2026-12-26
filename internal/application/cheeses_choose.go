package application

import (
	"cmp"
	"fmt"
	"slices"

	"inkfromage/internal/domain/cheeses"
)

// Option is something the list may be chosen by: Count is how many cheeses it alone lists and At
// what choosing it needs.
type Option struct {
	Name  string
	Count int
	On    bool
	At    int
}

// ChoosePage is what the list is chosen by (FR-022). Lands are the countries by their names and
// Most those with the most cheeses first. Found is how many cheeses fit; Show says so on the
// button to them.
type ChoosePage struct {
	Milks, Textures, Protected, Yours []Option
	Most, Lands                       []Option
	All                               string
	Found                             int
	Show                              string
}

// The options of a protected name and of the reader's own marks, by their At.
const (
	IsProtected = iota
	IsUnfound
)

const (
	IsToTry = iota
	IsTasted
)

// TheChoices is that page.
func (d *Desk) TheChoices() (page ChoosePage) {
	at := d.page.Cheeses.Choice
	many := func(c Choice) int {
		in, _ := d.chosen(c)
		return len(in)
	}
	for m := range cheeses.Milks {
		if n := many(Choice{}.withMilk(m)); n > 0 || at.Milks.Has(m) {
			page.Milks = append(page.Milks, Option{m.String(), n, at.Milks.Has(m), int(m)})
		}
	}
	for t := range cheeses.Textures {
		page.Textures = append(page.Textures, Option{t.String(), many(Choice{}.withTexture(t)), at.Textures.Has(t), int(t)})
	}
	page.Protected = []Option{
		{"Protected", many(Choice{Protected: everyRegister}), at.Protected != 0, IsProtected},
		{"Not found", many(Choice{Unfound: true}), at.Unfound, IsUnfound},
	}
	page.Yours = []Option{
		{"To try", many(Choice{ToTry: true}), at.ToTry, IsToTry},
		{"Tasted", many(Choice{Tasted: true}), at.Tasted, IsTasted},
	}
	count := map[string]int{}
	for _, c := range d.Cheeses.All() {
		for _, code := range c.Lands {
			count[code]++
		}
	}
	chosen := at.lands()
	for i, l := range d.Places.Countries() {
		if count[l.Code] > 0 {
			page.Lands = append(page.Lands, Option{l.Name, count[l.Code], slices.Contains(chosen, l.Code), i})
		}
	}
	page.Most = slices.Clone(page.Lands)
	slices.SortStableFunc(page.Most, func(a, b Option) int { return cmp.Compare(b.Count, a.Count) })
	page.All = fmt.Sprintf("All %d", len(page.Lands))
	page.Found = many(at)
	page.Show = "No cheese fits"
	if page.Found > 0 {
		page.Show = "Show the " + counted(page.Found)
	}
	return page
}

func (c Choice) withMilk(m cheeses.Milk) Choice       { c.Milks = c.Milks.With(m); return c }
func (c Choice) withTexture(t cheeses.Texture) Choice { c.Textures = c.Textures.With(t); return c }

// Few are the n countries with the most cheeses. One that is chosen has its place among them
// however few it has: the last that is not chosen gives way.
func (page ChoosePage) Few(n int) []Option {
	n = min(n, len(page.Most))
	few := slices.Clone(page.Most[:n])
	for _, o := range page.Most[n:] {
		if !o.On {
			continue
		}
		for i := n - 1; i >= 0; i-- {
			if !few[i].On {
				few = append(slices.Delete(few, i, i+1), o)
				break
			}
		}
	}
	return few
}

// ChooseMilk takes a milk into the choices or out of them, as the others do what they name.
func (d *Desk) ChooseMilk(m cheeses.Milk) {
	d.page.Cheeses.Choice = d.page.Cheeses.Choice.withMilk(m)
}

func (d *Desk) ChooseTexture(t cheeses.Texture) {
	d.page.Cheeses.Choice = d.page.Cheeses.Choice.withTexture(t)
}

// ChooseLand is of the country in place i of the atlas's.
func (d *Desk) ChooseLand(i int) {
	d.page.Cheeses.Choice = d.page.Cheeses.Choice.withLand(d.Places.Countries()[i].Code)
}

// ChooseProtected is of IsProtected or IsUnfound.
func (d *Desk) ChooseProtected(which int) {
	at := &d.page.Cheeses.Choice
	switch {
	case which == IsUnfound:
		at.Unfound = !at.Unfound
	case at.Protected != 0:
		at.Protected = 0
	default:
		at.Protected = everyRegister
	}
}

// ChooseYours is of IsToTry or IsTasted.
func (d *Desk) ChooseYours(which int) {
	at := &d.page.Cheeses.Choice
	if which == IsTasted {
		at.Tasted = !at.Tasted
	} else {
		at.ToTry = !at.ToTry
	}
}

// ClearChoices lists every cheese again (FR-023).
func (d *Desk) ClearChoices() { d.page.Cheeses.Choice = Choice{} }
