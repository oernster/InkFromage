package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/past"
	"inkfromage/testkit"
)

// FR-070: every moment is in the list, by its order, with its date and place; a part of the
// world has its own and each moment stands in one part.
func TestTheHistoryByPart(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "the marks on its tile", len(d.TheFront().History.Line.Marks), 83)
	d.Show(History)
	same(t, "nothing to read", d.Article(), "")
	page := d.TheHistory()
	same(t, "all of them", len(page.Rows), len(testkit.Sources().Past.Moments()))
	same(t, "the first", page.Rows[0], MomentRow{Date: "6600 to 6000 BCE", Label: "Dairying at Barcın Höyük", Place: "Barcın Höyük, Yenişehir Valley, Turkey"})
	parts, held := "", 0
	for i, p := range page.Parts {
		d.ChoosePart(i)
		of := d.TheHistory()
		same(t, p.Name+" is chosen", of.Parts[i].On, true)
		parts += p.Name + "; "
		if i > 0 {
			held += len(of.Rows)
			same(t, "its bookmark", d.Keep(), atlas.NoteKept)
			rows, _ := d.Bookmarks()
			same(t, "called", rows[0].Name, "History: "+p.Name)
		}
	}
	same(t, "the parts", parts, "The world; Africa; Americas; Asia; Europe; Oceania; ")
	same(t, "in one part each", held, len(page.Rows))
	d.ChoosePart(0)
	same(t, "the whole world again", len(d.TheHistory().Rows), held)
}

// FR-070: the list opens where a moment stands, in the part chosen where that has it.
func TestTheListAboutAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(History)
	const africa, first = 1, 0 // the first moment is not of Africa
	d.ChoosePart(africa)
	saqqara := d.TheHistory().Rows[2]
	d.SeeAround(saqqara.At)
	page := d.TheHistory()
	same(t, "of Africa still", page.Parts[africa].On, true)
	same(t, "its row", page.Rows[page.Chosen], saqqara)
	d.SeeAround(first)
	same(t, "of the whole world", d.TheHistory().Parts[0].On, true)
	same(t, "still the list", d.Head().Title, "History")
}

// FR-072: Roquefort's monopoly has its date, its place, what its source says and which that is;
// it leads to Roquefort, whose photograph it shows.
func TestOneMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMoment("roquefort-s-monopoly")
	page := d.TheMoment()
	same(t, "its title", d.Head().Title, "Roquefort's monopoly")
	same(t, "its credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "its date and place", page.Date+", "+page.Place, "4 June 1411, Roquefort-sur-Soulzon, France")
	same(t, "its words", strings.HasPrefix(page.Words[0], "On 4 June 1411, Charles VI granted a monopoly"), true)
	same(t, "its source", page.Source, "From the article Roquefort, Wikipedia.")
	same(t, "its photograph", page.Pictured && page.Key == "roquefort", true)
	same(t, "credited", page.Credit, "Photograph of Roquefort: Thesupermat, CC BY-SA 4.0.")
	same(t, "on the line", page.Dated && page.Year == 1411, true)
	same(t, "said over it", page.Stands, "Where it stands among the 83 dated moments held here")
	same(t, "the line", page.Line.From == -7000 && page.Line.To == 2030, true)
	same(t, "the others", page.Beside+": "+page.Others[0].Label, "Also of Roquefort: Roquefort's protected name")
	same(t, "those near it", page.Near[0].Label, "Bryndza")
	same(t, "an article", d.Article(), "Roquefort")
	d.CheeseOfMoment()
	same(t, "its cheese", d.Page().Cheeses.Cheese, "roquefort")

	d.SeeMoment("cheese-of-saqqara")
	page = d.TheMoment()
	same(t, "about no cheese", page.Cheese+page.Key+page.Credit, "")
	same(t, "the others then", page.Beside, NearInTime)
	d.SeeMoment("sieves-of-dalmatia")
	same(t, "from a paper", strings.HasPrefix(d.TheMoment().Source, "From the paper Fatty acid specific"), true)
	same(t, "without an article", d.TheMoment().Read, false)
}

// FR-071: a legend is marked as one and stands on no line where it has no date.
func TestALegend(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMoment("the-shepherd-of-roquefort")
	page := d.TheMoment()
	same(t, "marked", page.Legend, true)
	same(t, "its date", page.Date, "no date")
	same(t, "not on the line", page.Dated, false)
	same(t, "said over it", page.Stands, "The 83 dated moments held here; this one has no date")
	d.SeeMoment("the-arab-trader")
	same(t, "about no cheese", d.TheMoment().Beside, "Others with no date")
	for _, m := range testkit.Sources().Past.Moments() {
		d.SeeMoment(m.ID)
		same(t, m.ID, d.TheMoment().Legend, m.Legend)
	}
}

// FR-005, FR-006, FR-015: the arrows go round the part chosen, a moment is found by its name
// and is called by it.
func TestAroundTheHistory(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(History)
	d.Move(1)
	same(t, "the list has none after it", d.Head().Title, "History")
	d.ChoosePart(1)
	d.SeeMoment("cheese-of-saqqara")
	d.Move(1)
	same(t, "round Africa", d.Head().Title, "Funeral meal in an Egyptian tomb")
	d.SeeMoment("roquefort-s-monopoly")
	d.Move(1)
	same(t, "round the world from one not of Africa", d.Head().Title, "Cheese in the Tatra")
	same(t, "keeping", d.Keep(), atlas.NoteKept)
	rows, _ := d.Bookmarks()
	same(t, "its bookmark", rows[0].Name, "Cheese in the Tatra")
	same(t, "to write a note on", d.Head().Notes != "", true)
	same(t, "found", d.Find("Saqqara").Rows[0].Name, "Cheese of Saqqara")
	d.First()
	same(t, "back on the list", d.Head().Title, "History")
}

// FR-009: a page kept from another version that is not there opens the list of all.
func TestAMomentThatIsGone(t *testing.T) {
	t.Parallel()
	for _, at := range []HistoryAt{{View: OneMoment, Moment: "gone"}, {View: 99, Moment: "parmesan", Part: "Atlantis"}, {View: -1}} {
		d := opened(Page{Subject: History, History: at})
		d.Return(0)
		same(t, "the page", d.Head().Title, "History")
		same(t, "of the whole world", d.TheHistory().Parts[0].On, true)
	}
}

// FR-002, FR-072: what the data may hold one day has words too: no date anywhere and a source
// that is neither an article nor a paper with a number.
func TestAMomentOfAnotherSort(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	from.Past = past.New([]past.Moment{{ID: "one", Label: "One", Continent: "Asia", Words: cited.Words{
		Sentences: []string{"It was."}, From: cited.Source{Name: "A book.", Licence: "CC0", Address: "https://example.com/book"},
	}}})
	d := Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
	d.SeeMoment("one")
	page := d.TheMoment()
	same(t, "its credit", d.Head().Credit, "Words: A book., CC0.")
	same(t, "its place", page.Place, "place not given")
	same(t, "nothing on the line", len(page.Line.Marks), 0)
	same(t, "nothing beside it", len(page.Others), 0)
}
