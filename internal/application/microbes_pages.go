package application

import (
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/microbes"
)

// MicrobeShape is a drawing of what a sort of microbe looks like, which stands where no picture of one
// is held.
type MicrobeShape int

const (
	NoShape MicrobeShape = iota
	Bacteria
	Yeast
	Mould
)

// microbeShapes are those of the groups. Spoilers may be of any sort and no mite is drawn, so those
// have none.
var microbeShapes = [microbes.Groups]MicrobeShape{
	microbes.Moulds: Mould, microbes.Starters: Bacteria, microbes.Ripeners: Bacteria, microbes.RindBacteria: Bacteria, microbes.Yeasts: Yeast,
}

// drawnOf says under a drawing what it is of.
var drawnOf = map[MicrobeShape]string{
	Bacteria: "the shapes bacteria have", Yeast: "yeast that buds", Mould: "the brush some moulds bear",
}

// MicrobeLook is what shows a thing: its picture where one is held under Key, else the shape of its
// sort.
type MicrobeLook struct {
	Key      string
	Pictured bool
	Shape    MicrobeShape
}

func lookOf(m *microbes.Microbe) MicrobeLook {
	return MicrobeLook{Key: m.ID, Pictured: m.Picture != nil, Shape: microbeShapes[m.Group]}
}

// MicrobeTile is a microbe on a page of several. At is its place among them all.
type MicrobeTile struct {
	MicrobeLook
	At         int
	Name, Role string
}

// MicrobeGroup is those that do the same (FR-060).
type MicrobeGroup struct {
	Title string
	Of    []MicrobeTile
}

// MicrobesPage is all of them by group. Chosen is the place of the one last looked at.
type MicrobesPage struct {
	Groups []MicrobeGroup
	Chosen int
}

// TheMicrobes is that page.
func (d *Desk) TheMicrobes() MicrobesPage {
	page := MicrobesPage{Chosen: max(0, d.placeOfMicrobe(d.page.Microbes.Microbe))}
	last := microbes.Groups
	for i := range d.Microbes.Each() {
		m := &d.Microbes.Each()[i]
		if m.Group != last {
			page.Groups, last = append(page.Groups, MicrobeGroup{Title: m.Group.String()}), m.Group
		}
		g := &page.Groups[len(page.Groups)-1]
		g.Of = append(g.Of, microbeTile(m, i))
	}
	return page
}

func microbeTile(m *microbes.Microbe, at int) MicrobeTile {
	return MicrobeTile{MicrobeLook: lookOf(m), At: at, Name: m.Name, Role: m.Role}
}

// NamedCheese is a cheese the sources of a microbe name; At is its place among those.
type NamedCheese struct {
	At       int
	Key      string
	Name     string
	Pictured bool
}

// WorksIn is a step of the making a microbe works in, by its name on the path and its whole
// one.
type WorksIn struct{ Short, Title string }

// MicrobePage is one microbe (FR-061).
type MicrobePage struct {
	MicrobeLook
	Role, Group string
	Credit      string // of the picture or what is said of a drawing in its place; empty for neither
	Words       []string
	Older       string // the names it has had; empty for none
	Cheeses     []NamedCheese
	Steps       []WorksIn
	// Others are the rest of its group, the one after it first, under the title More.
	More   string
	Others []MicrobeTile
	Read   bool // there is an article to read
}

// TheMicrobe is that page.
func (d *Desk) TheMicrobe() MicrobePage {
	m := d.microbe()
	page := MicrobePage{
		MicrobeLook: lookOf(m), Role: text.Capital(m.Role), Group: "Group: " + m.Group.String(),
		More: "More " + strings.ToLower(m.Group.String()), Read: m.Article != "",
	}
	if m.Picture != nil {
		page.Credit = credits.Picture("Picture", m.Picture)
	} else if page.Shape != NoShape {
		page.Credit = "No picture of it is held. This is a drawing of " + drawnOf[page.Shape] + ", not of this one."
	}
	for _, w := range m.Words {
		page.Words = append(page.Words, w.Sentences...)
	}
	if len(m.Older) > 0 {
		page.Older = "Older names: " + strings.Join(m.Older, ", ") + "."
	}
	for i, id := range m.Cheeses {
		c := d.Cheeses.Cheese(id)
		page.Cheeses = append(page.Cheeses, NamedCheese{At: i, Key: id, Name: c.Name, Pictured: c.Picture != nil})
	}
	for _, id := range m.Steps {
		s := d.Path.Step(id)
		page.Steps = append(page.Steps, WorksIn{s.Short, s.Title})
	}
	all, at := d.Microbes.Each(), d.placeOfMicrobe(m.ID)
	for n := 1; n < len(all); n++ {
		if i := (at + n) % len(all); all[i].Group == m.Group {
			page.Others = append(page.Others, microbeTile(&all[i], i))
		}
	}
	return page
}

// noPicture is said in the place of a microbe's (FR-062).
const noPicture = "no picture"

// NoPicture is that with what stands there in its place, for a place with little room.
func (l MicrobeLook) NoPicture() string {
	if l.Shape == NoShape {
		return noPicture
	}
	return noPicture + ": a drawing instead"
}
