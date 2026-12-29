package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkfromage/internal/domain/cheeses"
)

// CheesesView is a page of the cheeses. What is kept has its number, so a new one goes at the end.
type CheesesView int

const (
	AllCheeses CheesesView = iota
	Choosing               // what the list is chosen by
	OneCheese
	CheeseFigures
	SideBySide
	PickCheese // asks which cheese stands beside the others
	RankedCheeses
	InsideCheese // what 100 g of it holds
	RankedInside // the cheeses of one table of foods by that
	cheesesViews
)

// MostBeside is how many cheeses stand side by side.
const MostBeside = 3

// CheesesAt is where the reader is among the cheeses. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type CheesesAt struct {
	View CheesesView
	// Cheese is the ID of the one last looked at.
	Cheese string
	Choice Choice
	// Beside are the IDs of those side by side; an empty one is none. Place is the one that
	// another is being picked for.
	Beside [MostBeside]string
	Place  int
	// Asks is what a tap on one of them answers.
	Asks Asking
	// By is the figure they are ranked by, Most that the most comes first.
	By   cheeses.Field
	Most bool
	// Foods is the first of a cheese's foods that shows. Part is the place of what the cheeses of
	// a table of foods are ranked by, Table that one's ID.
	Foods, Part int
	Table       string
}

// with is at gone to the page from is on: what that page does not show stays as the reader
// left it, so that a cheese found or kept changes no choice (FR-009).
func (at CheesesAt) with(from CheesesAt) CheesesAt {
	at.View = from.View
	switch from.View {
	case OneCheese, CheeseFigures:
		at.Cheese = from.Cheese
	case InsideCheese:
		at.Cheese, at.Foods = from.Cheese, from.Foods
	case SideBySide, PickCheese:
		at.Beside, at.Place = from.Beside, from.Place
	case RankedCheeses:
		at.By, at.Most = from.By, from.Most
	case RankedInside:
		at.Part, at.Table, at.Most = from.Part, from.Table, from.Most
	default:
		at.Choice = from.Choice
	}
	return at
}

// CheesesTile is what the subject's tile shows.
type CheesesTile struct{ Of [3]CheeseCard }

func (d *Desk) cheesesTile() (t CheesesTile) {
	for i, id := range [len(t.Of)]string{"stilton", "emmental", "camembert"} {
		if at := d.Cheeses.Place(id); at >= 0 {
			t.Of[i] = d.card(at)
		}
	}
	return t
}

// cheesesTopic is the desk as this subject uses it.
type cheesesTopic struct{ plainTopic }

func (t cheesesTopic) Heading() string {
	if a, ok := t.aroundCompared(); ok {
		return a.Heading
	}
	switch t.page.Cheeses.View {
	case Choosing:
		return "Choose"
	case OneCheese, CheeseFigures:
		return t.cheese().Name
	}
	return Cheeses.String()
}

func (t cheesesTopic) Basis() string { return sourced }

func (t cheesesTopic) Credits() string {
	if a, ok := t.aroundCompared(); ok {
		return a.Credits
	}
	switch t.page.Cheeses.View {
	case Choosing:
		return "Milk, texture, country: " + wiki + ". Protected names: EU, UK and Japan."
	case OneCheese:
		return t.cheeseCredit()
	case CheeseFigures:
		return t.sheetCredit()
	}
	return "Names: " + wiki + ". Each photograph is credited on its cheese's page."
}

func (t cheesesTopic) Reading() string {
	if v := t.page.Cheeses.View; v == OneCheese || v == CheeseFigures {
		return t.cheese().Article
	}
	return ""
}

func (t cheesesTopic) Mend(p *Page) {
	at := &p.Cheeses
	if at.View < 0 || at.View >= cheesesViews {
		at.View = AllCheeses
	}
	if t.Cheeses.Cheese(at.Cheese) == nil {
		if at.Cheese = ""; at.View == OneCheese || at.View == CheeseFigures || at.View == InsideCheese {
			at.View = AllCheeses
		}
	}
	at.Choice = t.mendedChoice(at.Choice)
	t.mendCompared(at)
	t.mendInside(at)
}

func (t cheesesTopic) Enter() { t.page.Cheeses.View = AllCheeses }
func (t cheesesTopic) Lead()  { t.page.Cheeses.View = AllCheeses }

// Step goes round the cheeses of the list as it is chosen, round all of them from one that is
// not in it (FR-025).
func (t cheesesTopic) Step(n int) {
	at := &t.page.Cheeses
	if at.View != OneCheese {
		return
	}
	here := t.Cheeses.Place(at.Cheese)
	among, _ := t.chosen(at.Choice)
	i := slices.Index(among, here)
	if i < 0 {
		among, _ = t.chosen(Choice{})
		i = here
	}
	at.Cheese = t.Cheeses.All()[among[(i+n+len(among))%len(among)]].ID
}

func (t cheesesTopic) Called() string {
	if a, ok := t.aroundCompared(); ok {
		return a.Called
	}
	switch at := t.page.Cheeses; at.View {
	case Choosing:
		return "Choosing cheeses"
	case CheeseFigures:
		return "All figures: " + t.cheese().Name
	case AllCheeses:
		if at.Choice != (Choice{}) {
			return "Cheeses: " + t.inWords(at.Choice)
		}
	}
	return t.Heading()
}

// Matter is the cheese; the lists, those side by side and the ranking are about no one of them
// (FR-016).
func (t cheesesTopic) Matter() (atlas.Thing, bool) {
	if v := t.page.Cheeses.View; v != OneCheese && v != CheeseFigures && v != InsideCheese {
		return atlas.Thing{}, false
	}
	c := t.cheese()
	return atlas.Thing{Key: "cheese/" + c.ID, Name: c.Name, Sort: "Cheese"}, true
}

// Entries are the cheeses by every name they go by: their own country's, those of their
// articles and the protected ones (FR-014).
func (t cheesesTopic) Entries() (all []atlas.Findable[Page]) {
	for i, c := range t.Cheeses.All() {
		also := slices.Concat([]string{c.Native}, c.Also)
		for _, p := range slices.Concat(c.Names, c.Forms) {
			also = append(also, p.Names...)
		}
		all = append(all, atlas.Findable[Page]{
			Name: c.Name, Under: "Cheeses: " + t.card(i).Under[0], Also: slices.DeleteFunc(also, func(n string) bool { return n == "" }),
			Page: Page{Subject: Cheeses, Cheeses: CheesesAt{View: OneCheese, Cheese: c.ID}},
		})
	}
	return all
}

// registersRead is the day the registers were read (FR-004).
const registersRead = "26 December 2026"

func (t cheesesTopic) Behind() (heading string, words []string) {
	of := len(t.Cheeses.All())
	pictured := 0
	for _, c := range t.Cheeses.All() {
		if c.Picture != nil {
			pictured++
		}
	}
	return Cheeses.String(), append([]string{
		fmt.Sprintf("The words, names, countries, regions and textures of the %d cheeses are from the articles of Wikipedia, under CC BY-SA 4.0. The words are whole sentences, unchanged but for letters that this app cannot write: […] stands for those. The page of all a cheese's figures names its article with the revision that was read.", of),
		"The figures come first from the official documents of protected names, European Union, under CC BY 4.0. Where one names several kinds or sizes, the first page runs from the least of them to the most; the page of all the figures has each by itself. A figure that holds for one grade alone is told there and nowhere else.",
		"Where no document of its own gives a figure, that of its one protected kind is shown with that kind's name, else what Wikipedia says, marked as Wikipedia's. Wikipedia often does not say what its fat is a share of; the page then says so. Fat in dry matter is a share of what is left without the water.",
		"Milk is told by the official document where it names one, else by Wikipedia, else by Wikidata, which is under CC0. Not known is not a no: a list chosen by milk or by texture leaves out the cheeses that no source tells it of and says how many.",
		"Protected names were read on " + registersRead + " in the register of the European Union, under CC BY 4.0, that of the United Kingdom, under the Open Government Licence 3.0 and that of Japan, under its Public Data License 1.0. " + noProof,
		fmt.Sprintf("Photographs are held of %d of the cheeses, most from Wikimedia Commons. Each is credited on its cheese's page; the page of all its figures names its file. %s No picture of another cheese stands in for one that is missing.", pictured, t.sharedPictures()),
	}, t.insideBehind()...)
}

// sharedPictures says which cheeses are shown by one and the same photograph (FR-004).
func (t cheesesTopic) sharedPictures() string {
	names, files := map[string][]string{}, []string{}
	for _, c := range t.Cheeses.All() {
		if c.Picture == nil {
			continue
		}
		if names[c.Picture.File] = append(names[c.Picture.File], c.Name); len(names[c.Picture.File]) == 2 {
			files = append(files, c.Picture.File)
		}
	}
	for i, f := range files {
		files[i] = strings.Join(names[f], " and ")
	}
	return "One photograph is shown for each of these pairs: " + strings.Join(files, "; ") + "."
}

// noProof is said wherever a name may be looked for in vain (FR-030).
const noProof = "A name that is not found is no proof that it is free."

// cheese is the one showing.
func (d *Desk) cheese() *cheeses.Cheese { return d.Cheeses.Cheese(d.page.Cheeses.Cheese) }

// SeeCheeseAt shows the one in place i of the atlas's cheeses, as the pages number them.
func (d *Desk) SeeCheeseAt(i int) { d.SeeCheese(d.Cheeses.All()[i].ID) }

// SeeCheeses goes to one of the pages of the cheeses.
func (d *Desk) SeeCheeses(v CheesesView) { d.page.Subject, d.page.Cheeses.View = Cheeses, v }
