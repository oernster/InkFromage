package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/microbes"
)

// MicrobesView is a page of this subject. What is kept has its number, so a new one goes at the end.
type MicrobesView int

const (
	AllMicrobes MicrobesView = iota
	OneMicrobe
	microbesViews
)

// MicrobesAt is where the reader is among the microbes. Microbe is the ID of the one last
// looked at.
type MicrobesAt struct {
	View    MicrobesView
	Microbe string
}

// MicrobesTile is what the subject's tile shows: the shapes of the sorts, which are the same
// for any data.
type MicrobesTile struct{}

func (d *Desk) microbesTile() MicrobesTile { return MicrobesTile{} }

// microbesTopic is the desk as this subject uses it.
type microbesTopic struct{ plainTopic }

func (t microbesTopic) Basis() string { return sourced }

func (t microbesTopic) Heading() string {
	if t.page.Microbes.View == AllMicrobes {
		return Microbes.String()
	}
	return t.microbe().Name
}

func (t microbesTopic) Credits() string {
	if t.page.Microbes.View == AllMicrobes {
		return "Names: NCBI Taxonomy, public domain. Each picture is credited on its microbe's page."
	}
	return "Words: " + credits.Line(t.microbe().Words) + ". Name: NCBI."
}

func (t microbesTopic) Reading() string {
	if t.page.Microbes.View == OneMicrobe {
		return t.microbe().Article
	}
	return ""
}

func (t microbesTopic) Mend(p *Page) {
	at := &p.Microbes
	if t.Microbes.Microbe(at.Microbe) == nil {
		at.Microbe, at.View = "", AllMicrobes
	}
	if at.View < 0 || at.View >= microbesViews {
		at.View = AllMicrobes
	}
}

func (t microbesTopic) Enter() { t.page.Microbes.View = AllMicrobes }
func (t microbesTopic) Lead()  { t.page.Microbes.View = AllMicrobes }

// Step goes round the microbes in the order of their list.
func (t microbesTopic) Step(n int) {
	if at := &t.page.Microbes; at.View == OneMicrobe {
		all := t.Microbes.Each()
		at.Microbe = all[(t.placeOfMicrobe(at.Microbe)+n+len(all))%len(all)].ID
	}
}

func (t microbesTopic) Called() string { return t.Heading() }

func (t microbesTopic) Matter() (atlas.Thing, bool) {
	if t.page.Microbes.View == AllMicrobes {
		return atlas.Thing{}, false
	}
	m := t.microbe()
	return atlas.Thing{Key: "microbe/" + m.ID, Name: m.Name, Sort: "Microbe"}, true
}

func (t microbesTopic) Entries() (all []atlas.Findable[Page]) {
	for _, m := range t.Microbes.Each() {
		all = append(all, atlas.Findable[Page]{
			Name: m.Name, Under: Microbes.String() + ": " + m.Role, Also: m.Older,
			Page: Page{Subject: Microbes, Microbes: MicrobesAt{View: OneMicrobe, Microbe: m.ID}},
		})
	}
	return all
}

func (t microbesTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	var pictures []string
	for _, m := range t.Microbes.Each() {
		of = append(of, m.Words...)
		if m.Picture != nil {
			pictures = append(pictures, strings.TrimSuffix(credits.Picture(m.Name, m.Picture), "."))
		}
	}
	words = append([]string{
		"Names with their older ones: NCBI Taxonomy, public domain. A cheese or a step stands on a microbe's page only where its sources name it.",
		"Where no picture of a microbe is held its page says so. A drawing may stand there of the shapes its sort has; it is no picture of that microbe and is not to scale.",
	}, credits.Sources(of)...)
	return Microbes.String(), append(words, "Pictures from Wikimedia Commons and open papers. "+strings.Join(pictures, "; ")+".")
}

// microbe is the one showing.
func (d *Desk) microbe() *microbes.Microbe { return d.Microbes.Microbe(d.page.Microbes.Microbe) }

func (d *Desk) placeOfMicrobe(id string) int {
	return slices.IndexFunc(d.Microbes.Each(), func(m microbes.Microbe) bool { return m.ID == id })
}

// SeeMicrobeAt shows the microbe in place i of them all, as the pages number them.
func (d *Desk) SeeMicrobeAt(i int) { d.SeeMicrobe(d.Microbes.Each()[i].ID) }

// CheeseOfMicrobe goes to a cheese that the sources of the microbe showing name; StepOfMicrobe
// to a step of the making it works in. Each is by its place among the microbe's.
func (d *Desk) CheeseOfMicrobe(i int) { d.SeeCheese(d.microbe().Cheeses[i]) }
func (d *Desk) StepOfMicrobe(i int)   { d.SeeStep(d.microbe().Steps[i]) }
