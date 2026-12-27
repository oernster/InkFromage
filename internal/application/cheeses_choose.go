package application

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"

	"inkfromage/internal/domain/cheeses"
)

// ChoosePage is what the list is chosen by (FR-022). Lands are the countries by their names and
// Most those with the most cheeses first. Found is how many cheeses fit; Show says so on the
// button to them.
type ChoosePage struct {
	Milks, Textures, Protected, Yours []atlas.Option
	Most, Lands                       []atlas.Option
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
			page.Milks = append(page.Milks, atlas.Option{Name: m.String(), Count: n, On: at.Milks.Has(m), At: int(m)})
		}
	}
	for t := range cheeses.Textures {
		page.Textures = append(page.Textures, atlas.Option{Name: t.String(), Count: many(Choice{}.withTexture(t)), On: at.Textures.Has(t), At: int(t)})
	}
	page.Protected = []atlas.Option{
		{Name: "Protected", Count: many(Choice{Protected: everyRegister}), On: at.Protected != 0, At: IsProtected},
		{Name: "Not found", Count: many(Choice{Unfound: true}), On: at.Unfound, At: IsUnfound},
	}
	page.Yours = []atlas.Option{
		{Name: "To try", Count: many(Choice{ToTry: true}), On: at.ToTry, At: IsToTry},
		{Name: "Tasted", Count: many(Choice{Tasted: true}), On: at.Tasted, At: IsTasted},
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
			page.Lands = append(page.Lands, atlas.Option{Name: l.Name, Count: count[l.Code], On: slices.Contains(chosen, l.Code), At: i})
		}
	}
	page.Most = slices.Clone(page.Lands)
	slices.SortStableFunc(page.Most, func(a, b atlas.Option) int { return cmp.Compare(b.Count, a.Count) })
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
func (page ChoosePage) Few(n int) []atlas.Option {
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
