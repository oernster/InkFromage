package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/past"
)

// HistoryView is a page of this subject. What is kept has its number, so a new one goes at the end.
type HistoryView int

const (
	AllMoments HistoryView = iota
	OneMoment
	historyViews
)

// HistoryAt is where the reader is in the past. Moment is the ID of the one last looked at;
// Part the part of the world chosen, empty for all of it.
type HistoryAt struct {
	View   HistoryView
	Moment string
	Part   string
}

// worldPart is one of the world a reader may choose, with the continents it is made of. What is
// kept has its name.
type worldPart struct {
	name string
	of   []string
}

var worldParts = []worldPart{
	{"Africa", []string{"Africa"}}, {"Americas", []string{"North America", "South America"}}, {"Asia", []string{"Asia"}},
	{"Europe", []string{"Europe"}}, {"Oceania", []string{"Oceania"}},
}

// historyTopic is the desk as this subject uses it.
type historyTopic struct{ plainTopic }

func (t historyTopic) Basis() string { return sourced }

func (t historyTopic) Heading() string {
	if t.page.History.View == AllMoments {
		return History.String()
	}
	return t.moment().Label
}

func (t historyTopic) Credits() string {
	if t.page.History.View == AllMoments {
		return "Dates and words: Wikipedia and open papers. A legend is marked as one."
	}
	return "Words: " + credits.Line([]cited.Words{t.moment().Words}) + "."
}

func (t historyTopic) Reading() string {
	if t.page.History.View == OneMoment {
		return t.moment().Article
	}
	return ""
}

func (t historyTopic) Mend(p *Page) {
	at := &p.History
	if t.Past.Moment(at.Moment) == nil {
		at.Moment, at.View = "", AllMoments
	}
	if at.View < 0 || at.View >= historyViews {
		at.View = AllMoments
	}
	if !slices.ContainsFunc(t.partsHeld(), func(o worldPart) bool { return o.name == at.Part }) {
		at.Part = ""
	}
}

func (t historyTopic) Enter() { t.page.History.View = AllMoments }
func (t historyTopic) Lead()  { t.page.History.View = AllMoments }

// Step goes round the moments of the part chosen; round all of them from one that is not of it.
func (t historyTopic) Step(n int) {
	at := &t.page.History
	if at.View != OneMoment {
		return
	}
	all := t.momentsIn(at.Part)
	if !slices.Contains(all, t.moment()) {
		all = t.momentsIn("")
	}
	at.Moment = all[(slices.Index(all, t.moment())+n+len(all))%len(all)].ID
}

func (t historyTopic) Called() string {
	switch at := t.page.History; {
	case at.View == OneMoment:
		return t.moment().Label
	case at.Part != "":
		return History.String() + ": " + at.Part
	}
	return History.String()
}

func (t historyTopic) Matter() (atlas.Thing, bool) {
	if t.page.History.View == AllMoments {
		return atlas.Thing{}, false
	}
	m := t.moment()
	return atlas.Thing{Key: "moment/" + m.ID, Name: m.Label, Sort: "Moment"}, true
}

func (t historyTopic) Entries() (all []atlas.Findable[Page]) {
	for _, m := range t.Past.Moments() {
		all = append(all, atlas.Findable[Page]{
			Name: m.Label, Under: History.String() + ": " + dateOf(&m),
			Page: Page{Subject: History, History: HistoryAt{View: OneMoment, Moment: m.ID}},
		})
	}
	return all
}

func (t historyTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, m := range t.Past.Moments() {
		of = append(of, m.Words)
	}
	return History.String(), append([]string{
		"Each date stands as its source writes it. On the line a moment stands at the first year its date allows; one told as an age or a period stands about where that is. A moment with no date has no place on the line.",
		"A legend is a story told of a cheese or something its own source calls untrue. It is marked with the word Legend.",
		"The photographs show the cheeses as they are today. Each is credited under it.",
	}, credits.Sources(of)...)
}

// moment is the one showing.
func (d *Desk) moment() *past.Moment { return d.Past.Moment(d.page.History.Moment) }

// partsHeld are the parts of the world with a moment in them.
func (d *Desk) partsHeld() (out []worldPart) {
	for _, p := range worldParts {
		if len(d.momentsIn(p.name)) > 0 {
			out = append(out, p)
		}
	}
	return out
}

// momentsIn are the moments of a part of the world in their order; all of them for no part.
func (d *Desk) momentsIn(name string) (out []*past.Moment) {
	var of []string
	for _, p := range worldParts {
		if p.name == name {
			of = p.of
		}
	}
	all := d.Past.Moments()
	for i := range all {
		if name == "" || slices.Contains(of, all[i].Continent) {
			out = append(out, &all[i])
		}
	}
	return out
}

// SeeMomentAt shows the moment in place i of the line; SeeAround the list about it, of the
// whole world where the part chosen has not got it.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Past.Moments()[i].ID) }

func (d *Desk) SeeAround(i int) {
	d.SeeMomentAt(i)
	at := &d.page.History
	if at.View = AllMoments; !slices.Contains(d.momentsIn(at.Part), d.moment()) {
		at.Part = ""
	}
}

// ChoosePart lists the moments of a part of the world by its place among the buttons.
func (d *Desk) ChoosePart(i int) {
	if at := &d.page.History; i == 0 {
		at.Part = ""
	} else {
		at.Part = d.partsHeld()[i-1].name
	}
}

// CheeseOfMoment goes to the cheese the moment showing is about; it is a button only where
// there is one.
func (d *Desk) CheeseOfMoment() { d.SeeCheese(d.moment().Cheese) }
