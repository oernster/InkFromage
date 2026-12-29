package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkfromage/internal/application"
	"inkfromage/testkit"
)

// FR-060: the microbes stand by group in one order; the one last looked at is known.
func TestTheMicrobesByGroup(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Microbes)
	same(t, "with none looked at", d.TheMicrobes().Chosen, 0)
	same(t, "nothing to write a note on", d.Head().Notes, "")
	same(t, "nothing to read", d.Article(), "")
	d.SeeMicrobe("hafnia-alvei")
	page := d.TheMicrobes()
	var said []string
	at := 0
	for _, g := range page.Groups {
		said = append(said, g.Title)
		for _, m := range g.Of {
			same(t, "its place", m.At, at)
			if at == page.Chosen {
				same(t, "the one last looked at", m.Name+", "+m.Role, "Hafnia alvei, rind bacterium")
			}
			at++
		}
	}
	same(t, "the groups", strings.Join(said, "; "), "Moulds; Bacteria that set the milk; Bacteria that ripen; Bacteria of the rind; Yeasts; Mites; Spoilers")
	same(t, "all of them", at, len(testkit.Sources().Microbes.Each()))
}

// FR-061: Penicillium roqueforti says that it is the blue mould in its sources' words. It
// leads to the cheeses and the steps they name.
func TestOneMicrobe(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMicrobeAt(0)
	page := d.TheMicrobe()
	same(t, "its title", d.Head().Title, "Penicillium roqueforti")
	same(t, "its credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0; PMC10774375, CC BY 4.0. Name: NCBI.")
	same(t, "what it is", page.Role+", "+page.Group, "Blue mould, Group: Moulds")
	same(t, "its first words", strings.HasPrefix(page.Words[0], "Penicillium roqueforti is a common saprotrophic fungus"), true)
	same(t, "the others", page.More+" "+page.Others[0].Name, "More moulds Penicillium camemberti")
	same(t, "one more than the others in its group", len(page.Others)+1, len(d.TheMicrobes().Groups[0].Of))
	same(t, "an article", d.Article(), "Penicillium roqueforti")
	same(t, "read", page.Read, true)
	var names, steps []string
	for _, c := range page.Cheeses {
		names = append(names, c.Name)
	}
	for _, s := range page.Steps {
		steps = append(steps, s.Short+" ("+s.Title+")")
	}
	same(t, "its cheeses", strings.Join(names, ", "), "Roquefort, Stilton, Cabrales, Danish Blue")
	same(t, "its steps", strings.Join(steps, ", "), "Blue veins (Blue veins), Protein breaks down (How protein breaks down), Fat breaks down (How fat breaks down)")

	d.CheeseOfMicrobe(1)
	same(t, "a cheese of it", d.Page().Cheeses.Cheese, page.Cheeses[1].Key)
	d.SeeMicrobeAt(0)
	d.StepOfMicrobe(0)
	same(t, "a step of it", d.Page().Subject, Making)
	d.SeeMicrobe("mucor-racemosus")
	same(t, "older names", d.TheMicrobe().Older, "Older names: Mucor varians.")
	d.SeeMicrobe("fusarium-domesticum")
	same(t, "without an article", d.TheMicrobe().Read, false)
}

// FR-062: a held picture is credited; without one the page says so. A shape of its sort is said
// to be a drawing and not of that microbe.
func TestAMicrobesPicture(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]struct {
		shape         MicrobeShape
		credit, short string
	}{
		"mucor-racemosus":           {Mould, "Picture: Medmyco, CC BY-SA 4.0.", "no picture: a drawing instead"},
		"penicillium-biforme":       {Mould, "No picture of it is held. This is a drawing of the brush some moulds bear, not of this one.", "no picture: a drawing instead"},
		"vibrio-casei":              {Bacteria, "No picture of it is held. This is a drawing of the shapes bacteria have, not of this one.", "no picture: a drawing instead"},
		"clostridium-tyrobutyricum": {NoShape, "", "no picture"},
	} {
		d.SeeMicrobe(id)
		page := d.TheMicrobe()
		same(t, id, page.Shape, want.shape)
		same(t, id, page.Credit, want.credit)
		same(t, id, page.NoPicture(), want.short)
	}
	for _, m := range testkit.Sources().Microbes.Each() {
		d.SeeMicrobe(m.ID)
		page := d.TheMicrobe()
		same(t, m.ID+" has a picture", page.Pictured, m.Picture != nil)
		same(t, m.ID+" is said to have none", strings.HasPrefix(page.Credit, "No picture") || page.Credit == "", m.Picture == nil)
	}
}

// FR-004 to FR-006, FR-014: the arrows go round, a microbe is found by an older name, is called
// by its own among the notes and bookmarks and its sources stand behind the figures.
func TestAroundTheMicrobes(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Microbes)
	d.Move(1)
	same(t, "the list has none after it", d.Head().Title, "Microbes")
	d.SeeMicrobeAt(0)
	d.Move(-1)
	same(t, "before the first", d.Head().Title, "Clostridium tyrobutyricum")
	d.Move(1)
	same(t, "after the last", d.Head().Title, "Penicillium roqueforti")
	same(t, "keeping", d.Keep(), atlas.NoteKept)
	rows, _ := d.Bookmarks()
	same(t, "its bookmark", rows[0].Name, "Penicillium roqueforti")
	same(t, "to write a note on", d.Head().Notes != "", true)
	found := false
	for _, r := range d.Find("Bisifusarium").Rows {
		found = found || r.Name == "Fusarium domesticum"
	}
	same(t, "found by an older name", found, true)
	body := d.Figures().Body
	last := body[len(body)-2].Text
	same(t, "the pictures credited", strings.Contains(last, "Mucor racemosus: Medmyco, CC BY-SA 4.0;"), true)
	d.First()
	same(t, "back on the list", d.Head().Title, "Microbes")
}

// FR-006: a page kept from another version that is not there opens the list.
func TestAMicrobeThatIsGone(t *testing.T) {
	t.Parallel()
	for _, at := range []MicrobesAt{{View: OneMicrobe, Microbe: "gone"}, {View: 99, Microbe: "hafnia-alvei"}, {View: -1}} {
		d := opened(Page{Subject: Microbes, Microbes: at})
		d.Return(0)
		same(t, "the page", d.Head().Title, "Microbes")
	}
}
