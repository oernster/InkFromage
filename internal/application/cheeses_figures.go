package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/cheeses"
)

// CheeseSheet is every figure held of a cheese, each beside the source that gives it (FR-026).
type CheeseSheet struct {
	Name   string
	Groups []atlas.Group
}

// TheCheeseFigures is that page.
func (d *Desk) TheCheeseFigures() CheeseSheet {
	c := d.cheese()
	page := CheeseSheet{Name: c.Name}
	for _, p := range c.Names {
		page.add("Its official document gives", officialRows(p))
	}
	for _, p := range c.Forms {
		if rows := officialRows(p); len(rows) > 0 {
			page.add("Of a protected kind of it", append([]atlas.Row{atlas.Plain("The kind", p.Whole())}, rows...))
		}
	}
	page.add("Wikipedia gives", d.boxRows(c))
	if c.MilkFrom == cheeses.FromWikidata {
		page.add("Wikidata gives", []atlas.Row{atlas.Plain("Milk", text.Capital(atlas.InARow(milksOf(c))))})
	}
	page.add("Protected names", protectedRows(c))
	return page
}

func (s *CheeseSheet) add(title string, rows []atlas.Row) {
	if len(rows) > 0 {
		s.Groups = append(s.Groups, atlas.Group{Title: title, Rows: rows})
	}
}

// everyKind heads what a document says of all the kinds it names.
const everyKind = "Every kind"

// officialRows are the figures of a document under the kinds, sizes and grades they hold for.
// Where it gives one thing several times and no kind is held, its own words stand over each
// (FR-026, FR-036).
func officialRows(p cheeses.Protected) (rows []atlas.Row) {
	times := map[cheeses.Field]int{}
	for _, f := range p.Figures {
		if f.Of == "" {
			times[f.Field]++
		}
	}
	var heads []atlas.Row
	under := map[atlas.Row][]atlas.Row{}
	every := atlas.Row{Label: everyKind, Head: true}
	for _, f := range p.Figures {
		head := every
		if f.Of != "" {
			head = atlas.Row{Label: text.Capital(f.Of), Head: true}
		} else if f.Part || times[f.Field] > 1 {
			head = atlas.Row{Note: "“" + strings.TrimRight(f.Phrase, " ,;") + "”", Head: true}
		}
		if under[head] == nil && head != every {
			heads = append(heads, head)
		}
		under[head] = append(under[head], atlas.Plain(f.Field.String(), f.Stated.String()))
	}
	if len(heads) == 0 {
		return under[every]
	}
	if under[every] != nil {
		heads = append(heads, every)
	}
	for _, h := range heads {
		rows = append(append(rows, h), under[h]...)
	}
	return rows
}

// boxed are the names of what Wikipedia's box says, in the order the page has them.
var boxed = []struct {
	of    cheeses.Said
	label string
}{
	{cheeses.SaidRegion, "Region"}, {cheeses.SaidTown, "Town"}, {cheeses.SaidMilk, "Milk"}, {cheeses.SaidPasteurised, "Pasteurised"},
	{cheeses.SaidTexture, "Texture"}, {cheeses.SaidFat, "Fat"}, {cheeses.SaidProtein, "Protein"}, {cheeses.SaidAgeing, "Ageing"},
	{cheeses.SaidWeight, "Weight"}, {cheeses.SaidDimensions, "Size"}, {cheeses.SaidCertification, "Certified"}, {cheeses.SaidNamedAfter, "Named after"},
}

// boxRows are what Wikipedia gives, in its own words, with the article and the photograph.
func (d *Desk) boxRows(c *cheeses.Cheese) (rows []atlas.Row) {
	add := func(label, note, value string) {
		if value != "" {
			rows = append(rows, atlas.Row{Label: label, Note: note, Value: value, Short: value})
		}
	}
	add("Country", "", atlas.InARow(d.landsOf(c)))
	for _, b := range boxed {
		note := ""
		if b.of == cheeses.SaidFat {
			note = shareOf(c.Said[b.of])
		}
		add(b.label, note, text.Capital(c.Said[b.of]))
	}
	add("Its own name", "", c.Native)
	add("Article", "", fmt.Sprintf("%s, revision %d", c.Article, c.Revision))
	if c.Picture != nil {
		add("Photograph", "", c.Picture.File)
	}
	return rows
}

// protectedRows are the entries of the registers with what is to be known of them (FR-030).
func protectedRows(c *cheeses.Cheese) (rows []atlas.Row) {
	all := slices.Concat(c.Names, c.Forms)
	var from, names []string
	for _, p := range all {
		if credit := registerCredits[p.Register]; !slices.Contains(from, credit) {
			from = append(from, credit)
		}
		if name := p.Whole(); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.SortStableFunc(all, func(a, b cheeses.Protected) int {
		return cmp.Compare(slices.Index(names, a.Whole()), slices.Index(names, b.Whole()))
	})
	note := "Registers as read on " + registersRead + ": " + strings.Join(from, "; ") + "."
	if len(all) == 0 {
		note = "No protected name of it was found in the registers of the European Union, the United Kingdom and Japan, read on " + registersRead + ". " + noProof
	}
	if c.Said[cheeses.SaidFat] != "" || c.Official(cheeses.FatInDryMatter).Known() || c.Official(cheeses.Fat).Known() {
		note = "A share of the dry matter and a share of the whole cheese are two things. " + note
	}
	rows = []atlas.Row{{Note: note, Head: true}}
	last := ""
	for _, p := range all {
		if name := p.Whole(); !p.Is(c.Name) && name != last {
			rows, last = append(rows, atlas.Row{Label: name, Head: true}), name
		} else if p.Is(c.Name) && last != "" {
			rows, last = append(rows, atlas.Row{Label: c.Name, Head: true}), ""
		}
		rows = append(rows, atlas.Plain(p.Register.String(), protection(p, wholeDay)))
		if p.Number != "" {
			rows = append(rows, atlas.Plain("Its number there", p.Number))
		}
		if p.Document != nil && len(p.Figures) > 0 {
			rows = append(rows, atlas.Plain("Its document", p.Document.Title))
		}
	}
	return rows
}

// How a day of a register is written: whole or as its year alone.
const (
	wholeDay = "2 January 2006"
	yearOnly = "2006"
)

// states tell how far a name has come, before the day and after it: one applied for never
// reads as one that is registered (FR-030).
var states = map[cheeses.State]struct{ words, on string }{
	cheeses.Registered: {"", "since"}, cheeses.Applied: {"applied for", "on"},
	cheeses.Cancelled: {"cancelled", "on"}, cheeses.Exhausted: {"run out", "on"},
}

// protection is a protected name's scheme with its state and the day of it.
func protection(p cheeses.Protected, layout string) string {
	is := states[p.State]
	words := strings.TrimSpace(p.Scheme + " " + is.words)
	day, err := time.Parse(time.DateOnly, p.Date)
	if err != nil { // the register gives none
		return words
	}
	on := is.on
	if on == "on" && layout == yearOnly {
		on = "in"
	}
	return words + " " + on + " " + day.Format(layout)
}

// sheetCredit credits the sources of all of a cheese's figures: the number of its document
// where it has one alone.
func (d *Desk) sheetCredit() string {
	c := d.cheese()
	var numbers []string
	for _, p := range slices.Concat(c.Names, c.Forms) {
		if len(p.Figures) > 0 {
			numbers = append(numbers, p.Number)
		}
	}
	switch len(numbers) {
	case 0:
		return "Figures: " + wiki + "."
	case 1:
		return "Figures: official documents, " + commas(official, numbers[0]) + "; " + wiki + "."
	}
	return "Figures: official documents, " + official + "; " + wiki + "."
}
