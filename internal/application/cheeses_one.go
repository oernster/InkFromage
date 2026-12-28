package application

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/cheeses"
)

// CheesePage is one cheese (FR-025). Kind says that it is no cheese of many makers under a name
// of its own, empty for one that is; Told names whose figures and names those are that are not
// the cheese's own (FR-031).
type CheesePage struct {
	ID            string
	Held          bool
	Name, Credit  string
	Lands, Region string
	Kind          string
	Wanted        bool
	Rows          []atlas.Row
	Told          string
	Words         []string
	// Also are the ways to other pages.
	Also []Way
}

// Way is a page a tap leads to, with a shorter name for where the whole has no room.
type Way struct{ Name, Short string }

// kindWords are what a page says of what a cheese is named for.
var kindWords = [cheeses.Kinds]string{
	cheeses.OneMade: "One maker's own cheese", cheeses.Style: "A style of cheese, made in many ways",
	cheeses.Related: "A related food: its source does not call it a cheese",
}

// TheCheese is that page.
func (d *Desk) TheCheese() CheesePage {
	c := d.cheese()
	page := CheesePage{
		ID: c.ID, Held: c.Picture != nil, Name: c.Name, Lands: cmp.Or(atlas.InARow(d.landsOf(c)), "Country "+NotKnown), Region: c.Region,
		Kind: kindWords[c.Kind], Wanted: d.Wanted(c.ID), Words: wordsOf(c),
	}
	if c.Picture != nil {
		page.Credit = "Photograph: " + c.Picture.Maker + ", " + c.Picture.Licence + "."
	}
	page.Rows, page.Told = figuresOf(c)
	for _, w := range d.ways(c) {
		page.Also = append(page.Also, w.Way)
	}
	return page
}

// wordsOf are the sentences of a cheese in the order they are read. Those that tell how its
// name is said or where it is from stand only where there are no others.
func wordsOf(c *cheeses.Cheese) (words []string) {
	var sounds []string
	for topic, of := range c.Words {
		for _, s := range of {
			if cheeses.Topic(topic) == cheeses.Naming || strings.Contains(s, "pronunciation") || strings.Contains(s, "pronounced") {
				sounds = append(sounds, s)
			} else {
				words = append(words, s)
			}
		}
	}
	if len(words) == 0 {
		return sounds
	}
	return words
}

// allThere is said in place of what is too long for a cheese's page.
const allThere = "see all its figures"

// said is a row of what Wikipedia's box says.
func said(label, note, words string) atlas.Row {
	const most = 44 // letters that have room under a name; more stand among all its figures
	row := atlas.Row{Label: label, Note: note, Value: cmp.Or(text.Capital(words), NotKnown)}
	if row.Short = row.Value; utf8.RuneCountInString(row.Value) > most {
		row.Value, row.Short = allThere, allThere
	}
	return row
}

// figuresOf are the rows of a cheese's page and what is told under them: whose figures and
// whose names those are that are not the cheese's own.
func figuresOf(c *cheeses.Cheese) (rows []atlas.Row, told string) {
	rows = []atlas.Row{
		atlas.Plain("Milk", cmp.Or(text.Capital(atlas.InARow(milksOf(c))), NotKnown)),
		said("Pasteurised", "", c.Said[cheeses.SaidPasteurised]),
		said("Texture", "", c.Said[cheeses.SaidTexture]),
	}
	of := kinds{}
	rows = append(rows, of.row(c, cheeses.Ageing, "Ageing", "", c.Said[cheeses.SaidAgeing]), of.fat(c), of.row(c, cheeses.Weight, "Weight", "", c.Said[cheeses.SaidWeight]))
	row, names := protectedRow(c)
	return append(rows, row), strings.TrimSpace(of.said() + " " + names)
}

// kinds are the fields told by a protected kind of a cheese, under the kind's name.
type kinds struct{ names, fields []string }

// ofAKind stands beside a figure that is that of one protected kind.
const ofAKind = "of one kind"

func (k *kinds) add(name, field string) {
	i := slices.Index(k.names, name)
	if i < 0 {
		k.names, k.fields, i = append(k.names, name), append(k.fields, ""), len(k.names)
	}
	k.fields[i] = commas(k.fields[i], field)
}

func (k *kinds) said() string {
	var out []string
	for i, name := range k.names {
		out = append(out, text.Capital(atlas.InARow(strings.Split(k.fields[i], ", ")))+": as its kind "+name+" has it.")
	}
	return strings.Join(out, " ")
}

// row is a figure on a cheese's page: the official one, else what Wikipedia says (FR-027).
func (k *kinds) row(c *cheeses.Cheese, f cheeses.Field, label, note, box string) atlas.Row {
	if s, kind := c.Told(f); s.Known() {
		if kind != nil {
			k.add(kind.Whole(), lower(label))
			note = commas(note, ofAKind)
		}
		return atlas.Row{Label: label, Note: note, Value: s.String(), Short: s.String()}
	}
	if box != "" {
		return said(label, commas("Wikipedia", note), box)
	}
	return atlas.Row{Label: label, Note: note, Value: NotKnown, Short: NotKnown}
}

// What a fat is a share of, beside its name (FR-029).
const (
	inDryMatter = "in dry matter"
	ofTheWhole  = "of the whole cheese"
	ofUntold    = "not said of what"
)

// fat is the row of the fat: that of the dry matter, else of the whole cheese, else as Wikipedia
// says it.
func (k *kinds) fat(c *cheeses.Cheese) atlas.Row {
	const label = "Fat"
	box := c.Said[cheeses.SaidFat]
	if c.Official(cheeses.FatInDryMatter).Known() || box == "" && !c.Official(cheeses.Fat).Known() {
		return k.row(c, cheeses.FatInDryMatter, label, inDryMatter, "")
	}
	if c.Official(cheeses.Fat).Known() {
		return k.row(c, cheeses.Fat, label, ofTheWhole, "")
	}
	return said(label, commas("Wikipedia", shareOf(box)), box)
}

// shareOf is what a fat in Wikipedia's words is a share of, as far as the words tell. Where
// they give shares of both they say so themselves.
func shareOf(box string) string {
	dry := false
	for _, w := range []string{"dry matter", "FDM", "Trockenmasse"} {
		dry = dry || strings.Contains(box, w)
	}
	switch {
	case dry && strings.Contains(box, "total"):
		return ""
	case dry:
		return inDryMatter
	}
	return ofUntold
}

// inRegisters stands beside a name that was looked for.
const inRegisters = "in the registers read"

// protectedRow is what a cheese's page says of its protected name; names tells the name in full
// where it is not the cheese's own. Where only kinds of it have one the row says that and never
// that the cheese has (FR-030, FR-031).
func protectedRow(c *cheeses.Cheese) (row atlas.Row, names string) {
	const label = "Protected name"
	registered := func(of []cheeses.Protected) (out []cheeses.Protected) {
		for _, p := range of {
			if p.State == cheeses.Registered {
				out = append(out, p)
			}
		}
		return out
	}
	plain := func(note, value string) atlas.Row {
		return atlas.Row{Label: label, Note: note, Value: value, Short: value}
	}
	own, others := registered(c.Names), registered(c.Forms)
	switch {
	case len(own) > 0:
		if !own[0].Is(c.Name) {
			names = "The protected name: " + own[0].Whole() + "."
		}
		return plain(own[0].Register.String(), protection(own[0], yearOnly)), names
	case len(others) > 0:
		return plain("", "of some kinds alone"), "Protected: " + strings.Join(apart(others), "; ") + "."
	case len(c.Names) > 0:
		return plain(c.Names[0].Register.String(), protection(c.Names[0], yearOnly)), ""
	}
	return plain(inRegisters, "not found"), ""
}

// apart are the names of some records in full, each once. Two registers write one name each
// their own way: where one is the start of the other the longer is told.
func apart(of []cheeses.Protected) (names []string) {
	for _, p := range of {
		name, held := p.Whole(), false
		for i, n := range names {
			a, b := letters.Fold(n), letters.Fold(name)
			if strings.HasPrefix(a, b) || strings.HasPrefix(b, a) {
				if held = true; len(b) > len(a) {
					names[i] = name
				}
				break
			}
		}
		if !held {
			names = append(names, name)
		}
	}
	return names
}

// cheeseCredit credits the sources of what the page shows (FR-003).
func (d *Desk) cheeseCredit() string {
	c := d.cheese()
	for _, f := range []cheeses.Field{cheeses.Ageing, cheeses.FatInDryMatter, cheeses.Fat, cheeses.Weight} {
		if c.Official(f).Known() {
			return "Words: " + wiki + ". Figures: " + official + "."
		}
	}
	if len(c.Names)+len(c.Forms) == 0 {
		return "Words and figures: " + wiki + "."
	}
	return "Words and figures: " + wiki + ". Protected name: " + registerCredits[registerShown(c)] + "."
}

// registerShown is that of the protected name on the page.
func registerShown(c *cheeses.Cheese) cheeses.Register {
	all := slices.Concat(c.Names, c.Forms)
	for _, p := range all {
		if p.State == cheeses.Registered {
			return p.Register
		}
	}
	return all[0].Register
}

// registerCredits are the registers with their licences.
var registerCredits = [cheeses.Registers]string{
	cheeses.EuropeanUnion: official, cheeses.UnitedKingdom: "United Kingdom, OGL 3.0", cheeses.Japan: "Japan, PDL 1.0",
}

// way is one with what opens it.
type way struct {
	Way
	see func()
}

// mostWays is how many a cheese's page has room for.
const mostWays = 4

// ways are the pages a cheese leads to: what is in it where a table of foods has it, a country, a step, a microbe and a moment, then more of
// each, as many as have room.
func (d *Desk) ways(c *cheeses.Cheese) (out []way) {
	var lands, steps, germs, moments []way
	for _, code := range c.Lands {
		if l := d.Places.Country(code); l != nil {
			lands = append(lands, way{Way{l.Name, l.Name}, func() { d.SeeCountry(code) }})
		}
	}
	for _, s := range d.Path.Steps() {
		if slices.Contains(s.Cheeses, c.ID) {
			steps = append(steps, way{Way{s.Short, s.Short}, func() { d.SeeStep(s.ID) }})
		}
	}
	for _, m := range d.Microbes.Each() {
		if slices.Contains(m.Cheeses, c.ID) {
			germs = append(germs, way{Way{m.Name, abbreviated(m.Name)}, func() { d.SeeMicrobe(m.ID) }})
		}
	}
	for _, m := range d.Past.Moments() {
		if m.Cheese == c.ID {
			moments = append(moments, way{Way{"History: " + m.Label, m.Label}, func() { d.SeeMoment(m.ID) }})
		}
	}
	if len(d.Foods.Of(c.ID)) > 0 {
		out = append(out, way{Way{insideName, insideName}, func() { d.SeeInside(c.ID) }})
	}
	for i := 0; len(out) < mostWays; i++ {
		before := len(out)
		for _, some := range [][]way{lands, steps, germs, moments} {
			if i < len(some) && len(out) < mostWays {
				out = append(out, some[i])
			}
		}
		if len(out) == before && i > 0 {
			break
		}
	}
	return out
}

// abbreviated is a microbe's name with its genus as one letter: P. roqueforti.
func abbreviated(name string) string {
	genus, rest, two := strings.Cut(name, " ")
	r, _ := utf8.DecodeRuneInString(genus)
	if !two {
		return name
	}
	return string(r) + ". " + rest
}

// SeeAlso opens the way in place i of the cheese showing.
func (d *Desk) SeeAlso(i int) { d.ways(d.cheese())[i].see() }
