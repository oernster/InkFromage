package application

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/letters"

	"inkfromage/internal/domain/cheeses"
)

// Asking is what a tap on one of the cheeses side by side answers. What is kept has its
// number, so a new one goes at the end.
type Asking int

const (
	NothingAsked Asking = iota
	WhichChanges        // another takes its place
	WhichGoes
)

// ComparedCheese is one of those side by side; At is its place in the atlas.
type ComparedCheese struct {
	ID, Name string
	Held     bool // that there is a photograph of it
	At       int
}

// ComparedRow is one thing told of each. Differs says that what is known of them is not
// the same.
type ComparedRow struct {
	Name    string
	Cells   []string
	Differs bool
}

// ComparePage is one to three cheeses side by side (FR-032).
type ComparePage struct {
	Of   []ComparedCheese
	Rows []ComparedRow
	// Key says what the marks of the page mean. Asks is the question a tap on one of them
	// answers; empty where it opens the cheese.
	Key, Asks string
	// More and Fewer say that one can be added and one taken out.
	More, Fewer bool
}

const (
	comparedKey  = Unlike + " marks what differs. " + byWikipedia + " is a figure from Wikipedia. Each photograph is credited on its cheese's page."
	comparedFrom = "Figures: " + official + "; " + byWikipedia + " and words: " + wiki + "."
	// Unlike marks a row whose cheeses differ.
	Unlike      = "≠"
	byWikipedia = "(W)"
	notFound    = "not in the registers read"
)

// TheCompare is that page.
func (d *Desk) TheCompare() ComparePage {
	at := &d.page.Cheeses
	of := d.compared(at)
	page := ComparePage{More: len(of) < MostBeside, Fewer: len(of) > 1, Key: comparedKey}
	switch at.Asks {
	case WhichChanges:
		page.Asks = "Which one gives way? Tap it."
	case WhichGoes:
		page.Asks = "Which one goes? Tap it."
	}
	for _, c := range of {
		page.Of = append(page.Of, ComparedCheese{ID: c.ID, Name: c.Name, Held: c.Picture != nil, At: d.Cheeses.Place(c.ID)})
	}
	for _, r := range comparedRows {
		row, seen := ComparedRow{Name: r.name}, ""
		for _, c := range of {
			text, by := r.told(d, c)
			if text == "" {
				text = NotKnown
			}
			if by = letters.Fold(by); by != "" && seen != "" && by != seen {
				row.Differs = true
			}
			if seen == "" {
				seen = by
			}
			row.Cells = append(row.Cells, text)
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// comparedRows are the rows in the one order they stand in. told answers what a cheese's cell
// says and what it is compared by, empty where nothing is known: that is no difference.
var comparedRows = []struct {
	name string
	told func(*Desk, *cheeses.Cheese) (text, by string)
}{
	{"Country", func(d *Desk, c *cheeses.Cheese) (string, string) { return twice(allOf(d.landsOf(c))) }},
	{"Milk", func(_ *Desk, c *cheeses.Cheese) (string, string) {
		return twice(capital(allOf(milksOf(c))))
	}},
	{"Pasteurised", fromBox(cheeses.SaidPasteurised)},
	{"Texture", fromBox(cheeses.SaidTexture)},
	{"Ageing", figure(cheeses.Ageing, cheeses.SaidAgeing)},
	// What Wikipedia says of the fat does not say what it is a share of, so it is not told here
	// (FR-029).
	{"Fat in dry matter", func(_ *Desk, c *cheeses.Cheese) (string, string) { return stated(c, cheeses.FatInDryMatter) }},
	{"Weight", figure(cheeses.Weight, cheeses.SaidWeight)},
	{"Protected", func(_ *Desk, c *cheeses.Cheese) (string, string) { return protectedAs(c) }},
}

// fromBox is what Wikipedia's box says.
func fromBox(s cheeses.Said) func(*Desk, *cheeses.Cheese) (string, string) {
	return func(_ *Desk, c *cheeses.Cheese) (string, string) { return twice(capital(c.Said[s])) }
}

// figure is the official figure, else Wikipedia's marked as such (FR-027).
func figure(f cheeses.Field, s cheeses.Said) func(*Desk, *cheeses.Cheese) (string, string) {
	return func(_ *Desk, c *cheeses.Cheese) (string, string) {
		if text, by := stated(c, f); text != "" {
			return text, by
		}
		if words := c.Said[s]; words != "" {
			return words + " " + byWikipedia, words
		}
		return "", ""
	}
}

func stated(c *cheeses.Cheese, f cheeses.Field) (text, by string) {
	if s := c.Official(f); s.Known() {
		return twice(s.String())
	}
	return "", ""
}

func twice(s string) (text, by string) { return s, s }

// protectedAs is how a cheese's name is protected, with the protected name in full where it is
// another (FR-030, FR-031). One that is not found is no proof that the name is free, so it
// is compared with nothing; nor is one of a kind of the cheese, which is not its own.
func protectedAs(c *cheeses.Cheese) (text, by string) {
	is := func(p cheeses.Protected) bool { return p.State == cheeses.Registered }
	if i := slices.IndexFunc(c.Names, is); i >= 0 {
		p, own := c.Names[i], func(n string) bool { return bareName(n) == bareName(c.Name) }
		if slices.ContainsFunc(p.Names, own) {
			return p.Scheme, p.Scheme
		}
		return p.Scheme + ", " + strings.Join(latin(p.Names), " / "), p.Scheme
	}
	if i := slices.IndexFunc(c.Forms, is); i >= 0 {
		p := c.Forms[i]
		return p.Scheme + " for " + strings.Join(latin(p.Names), " / ") + " alone", ""
	}
	return notFound, ""
}

// bareName is a name as it is compared with others: a register may write Swaledale cheese.
func bareName(s string) string { return strings.TrimSuffix(letters.Fold(s), " cheese") }

// latin are the names in letters that the reader's language has; all where none is.
func latin(names []string) []string {
	const last = 'ɏ' // the end of Latin letters with marks
	of := slices.DeleteFunc(slices.Clone(names), func(n string) bool {
		return strings.ContainsFunc(n, func(r rune) bool { return r > last && r < '\u1e00' })
	})
	if len(of) == 0 {
		return names
	}
	return of
}

// compared are the cheeses side by side, each once.
func (d *Desk) compared(at *CheesesAt) (of []*cheeses.Cheese) {
	for _, id := range at.Beside {
		if c := d.Cheeses.Cheese(id); c != nil && !slices.Contains(of, c) {
			of = append(of, c)
		}
	}
	return of
}

func (at *CheesesAt) setCompared(of []*cheeses.Cheese) {
	at.Beside = [MostBeside]string{}
	for i, c := range of {
		at.Beside[i] = c.ID
	}
}

// StartCompare shows a cheese beside the others or as the first of them. Where there is no
// place left the one that has stood there longest gives way.
func (d *Desk) StartCompare(id string) {
	c, at := d.Cheeses.Cheese(id), &d.page.Cheeses
	if c == nil {
		return
	}
	of := d.compared(at)
	if !slices.Contains(of, c) {
		if len(of) == MostBeside {
			of = of[1:]
		}
		of = append(of, c)
	}
	at.setCompared(of)
	d.BackToCompare()
}

// BackToCompare leaves a question for the cheeses side by side.
func (d *Desk) BackToCompare() {
	d.page.Subject = Cheeses
	d.page.Cheeses.View, d.page.Cheeses.Asks = SideBySide, NothingAsked
}

// AskCompared asks which of them is meant.
func (d *Desk) AskCompared(a Asking) { d.page.Cheeses.Asks = a }

// TapCompared answers a tap on the one in place i: it gives way to one to be picked, goes
// or opens its own page.
func (d *Desk) TapCompared(i int) {
	at := &d.page.Cheeses
	of := d.compared(at)
	switch at.Asks {
	case WhichChanges:
		at.Place, at.View, at.Asks = i, PickCheese, NothingAsked
	case WhichGoes:
		at.setCompared(slices.Delete(of, i, i+1))
		at.Asks = NothingAsked
	default:
		d.SeeCheese(of[i].ID)
	}
}

// AddCompared asks for one more.
func (d *Desk) AddCompared() {
	at := &d.page.Cheeses
	at.Place, at.View = min(len(d.compared(at)), MostBeside-1), PickCheese
}

// PickCompared puts the cheese in place i of the atlas where one was asked for; one that stands
// there already stays where it is.
func (d *Desk) PickCompared(i int) {
	at := &d.page.Cheeses
	of, c := d.compared(at), &d.Cheeses.All()[i]
	switch {
	case slices.Contains(of, c):
	case at.Place < len(of):
		of[at.Place] = c
	default:
		of = append(of, c)
	}
	at.setCompared(of)
	d.BackToCompare()
}

// mendCompared puts back what a page kept from before has of these pages and no longer holds.
func (d *Desk) mendCompared(at *CheesesAt) {
	of := d.compared(at)
	at.setCompared(of)
	at.Asks = NothingAsked
	at.Place = min(max(0, at.Place), len(of), MostBeside-1)
	if len(of) == 0 && (at.View == SideBySide || at.View == PickCheese) {
		at.View = AllCheeses
	}
	if rankingOf(at.By) == nil {
		at.By = cheeses.Ageing
	}
}

// Around is what stands round one of these pages: its title, its sources and the name of a
// bookmark of it.
type Around struct{ Heading, Credits, Called string }

// aroundCompared is that of the page showing; false for the other pages of the cheeses.
func (d *Desk) aroundCompared() (Around, bool) {
	switch at := &d.page.Cheeses; at.View {
	case SideBySide:
		var names []string
		for _, c := range d.compared(at) {
			names = append(names, c.Name)
		}
		return Around{"Side by side", comparedFrom, "Side by side: " + allOf(names)}, true
	case PickCheese:
		return Around{"Choose a cheese", "Names: " + wiki + ".", "Choose a cheese to compare"}, true
	case RankedCheeses:
		return Around{"Ranked", rankedFrom, "Ranked by " + strings.ToLower(at.By.String())}, true
	}
	return Around{}, false
}
