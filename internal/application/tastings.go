package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/tastings"
)

// TastingsView is a page of this subject. What is kept has its number, so a new one goes at the end.
type TastingsView int

const (
	AllTastings TastingsView = iota
	OneTasting
	Passport
	CopiedTastings // where the copy of them is
	tastingsViews
)

// TastingsAt is where the reader is among their tastings. Tasting is the number of the one
// last looked at; Closer says that the passport's map shows Europe alone.
type TastingsAt struct {
	View    TastingsView
	Tasting int
	Closer  bool
}

// What the pages of the tastings say.
const (
	OfYourOwn = "yours"
	NoRating  = "no rating"

	dayForm    = "2 January 2006"
	unnamed    = "A cheese of yours"
	noTastings = "Nothing is recorded yet. Tap New tasting and choose the cheese, then write about it with the pen. I tasted this on a cheese's page does the same."
	noneToTry  = "Mark a cheese as one to try on its page and it stands here."
)

// TastingsTile is what the subject's tile shows: a rating of so many.
type TastingsTile struct{ Rating int }

func (d *Desk) tastingsTile() TastingsTile { return TastingsTile{Rating: tastings.Best - 1} }

// tastingsTopic is the desk as this subject uses it.
type tastingsTopic struct{ plainTopic }

func (t tastingsTopic) Basis() string { return yours }

func (t tastingsTopic) Heading() string {
	if t.page.Tastings.View == Passport {
		return passportName
	}
	return t.plainTopic.Heading()
}

func (t tastingsTopic) Called() string { return t.Heading() }

func (t tastingsTopic) Credits() string {
	switch t.page.Tastings.View {
	case Passport:
		return passportFrom
	case CopiedTastings:
		return "What you recorded and wrote. Nothing of it leaves the tablet."
	}
	return "Photographs are credited on each cheese's page. What you write stays on this tablet."
}

// Enter and Lead go to the list; one that is gone leads there too.
func (t tastingsTopic) Enter() { t.page.Tastings.View = AllTastings }
func (t tastingsTopic) Lead()  { t.Enter() }

func (t tastingsTopic) Mend(p *Page) {
	at := &p.Tastings
	if at.View < 0 || at.View >= tastingsViews || at.View == OneTasting && t.place(at.Tasting) < 0 || at.View == CopiedTastings && t.copied.path == "" {
		at.View = AllTastings
	}
}

func (t tastingsTopic) Behind() (heading string, words []string) {
	return t.of.String(), []string{
		"Everything here is your own: the dates, the ratings from 1 to 5 and what you wrote with the pen. No source gives any of it and none of it leaves this tablet.",
		"A cheese counts as tasted only when a tasting of it is recorded. Marking one as one to try records nothing else.",
	}
}

// TastingLine is one of them in the list. Cheese is the key of its photograph, Held says there
// is one; Own is a cheese that is not in the atlas.
type TastingLine struct {
	Number             int
	Name, Cheese, Date string
	Held, Own          bool
	Rating             int
	// Writing are the strokes of its first page with any.
	Writing func() []ink.Stroke
}

// ToTry is a cheese marked as one to try with where it is from.
type ToTry struct {
	ID, Name, From string
	Held           bool
}

// TastingsPage is the page the subject opens on: the tastings, the latest first (FR-082), beside
// the cheeses to try. None and NoneToTry are said in place of either; Note is what the reader has
// to know. Chosen is the line of the one last looked at.
type TastingsPage struct {
	Tasted          string
	Lines           []TastingLine
	Chosen          int
	ToTry           []ToTry
	None, NoneToTry string
	Note            string
	Warns           string // what came of a copy that was not written, in place of Tasted
}

// TheTastings is that page.
func (d *Desk) TheTastings() TastingsPage {
	p := TastingsPage{Tasted: "Tasted", Chosen: max(0, d.place(d.page.Tastings.Tasting))}
	for _, t := range d.tastings.Entries() {
		p.Lines = append(p.Lines, d.line(t))
	}
	for _, id := range d.toTry {
		c := d.Cheeses.Cheese(id)
		p.ToTry = append(p.ToTry, ToTry{ID: id, Name: c.Name, From: d.from(c.Lands), Held: c.Picture != nil})
	}
	if len(p.Lines) == 0 {
		p.None = noTastings
	} else {
		p.Tasted = d.counted()
	}
	if len(p.ToTry) == 0 {
		p.NoneToTry = noneToTry
	}
	if d.tastings.Lost() {
		p.Note = journal.NoteNotRead
	}
	return p
}

func (d *Desk) line(t tastings.Tasting) TastingLine {
	l := TastingLine{Number: t.N, Name: d.called(t), Cheese: t.Cheese, Date: t.Date.Format(dayForm), Rating: t.Rating}
	if c := d.Cheeses.Cheese(t.Cheese); c != nil {
		l.Held = c.Picture != nil
	} else {
		l.Own = true
	}
	l.Writing = func() []ink.Stroke { return d.writing(t.N) }
	return l
}

// called is the name of a tasting's cheese. One the atlas no longer has is called by its ID, which
// was made from its name.
func (d *Desk) called(t tastings.Tasting) string {
	if c := d.Cheeses.Cheese(t.Cheese); c != nil {
		return c.Name
	}
	if t.Cheese != "" {
		return text.Capital(strings.ReplaceAll(t.Cheese, "-", " "))
	}
	if t.Name != "" {
		return t.Name
	}
	return unnamed
}

// from names the countries of some codes: the first of them alone where there are several.
func (d *Desk) from(codes []string) string {
	if len(codes) == 0 {
		return NotKnown
	}
	name := d.Places.Country(codes[0]).Name
	if more := len(codes) - 1; more > 0 {
		return fmt.Sprintf("%s and %d more", name, more)
	}
	return name
}

// counted is how many tastings there are of how many cheeses; each cheese with no name of its own
// counts as another.
func (d *Desk) counted() string {
	theirs, own := map[string]bool{}, map[string]bool{}
	for _, t := range d.tastings.Entries() {
		switch {
		case t.Cheese != "":
			theirs[t.Cheese] = true
		case t.Name != "":
			own[t.Name] = true
		default:
			own[fmt.Sprint(t.N)] = true
		}
	}
	words := many(len(d.tastings.Entries()), "tasting") + " of "
	if len(theirs) == 0 {
		return words + many(len(own), "cheese") + " of your own"
	}
	words += many(len(theirs), "cheese")
	if len(own) > 0 {
		words += fmt.Sprintf(" and %d of your own", len(own))
	}
	return words
}

// many is a count of a thing.
func many(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return atlas.Count(n) + " " + what
}

// place is where a tasting stands in the list; -1 for none.
func (d *Desk) place(number int) int {
	return slices.IndexFunc(d.tastings.Entries(), func(t tastings.Tasting) bool { return t.N == number })
}

// writing are the strokes of a tasting's first page with any, read once until it is opened again.
func (d *Desk) writing(number int) []ink.Stroke {
	of, known := d.written[number]
	if !known {
		b, err := d.own.Books.Read(number)
		if err != nil {
			d.log.Printf("reading a tasting's notebook: %v", err)
		}
		of = atlas.FirstWritten(b)
		d.written[number] = of
	}
	return of
}
