package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/making"
)

// MakingView is a page of this subject. What is kept has its number, so a new one goes at the end.
type MakingView int

const (
	AllSteps MakingView = iota
	OneStep
	makingViews
)

// MakingAt is where the reader is on the path. Step is the ID of the one last looked at;
// Chart the key of the chart its page shows, empty for the first.
type MakingAt struct {
	View  MakingView
	Step  string
	Chart string
}

// MakingTile is what the subject's tile shows: a drawing that is always the same.
type MakingTile struct{}

func (d *Desk) makingTile() MakingTile { return MakingTile{} }

const (
	drawnHere  = "Drawn for InkFromage. Each step's page names the sources of its words and figures."
	aStep      = "Step"
	keyOfSteps = "step-"
)

// KindsOfStep are the kinds of a step's page with a drawing and a chart, as they are said on two
// lines.
var KindsOfStep = [...]string{schematic, "and " + measured}

// makingTopic is the desk as this subject uses it.
type makingTopic struct{ plainTopic }

// step is the one whose page shows; nil on the path.
func (t makingTopic) step() *making.Step {
	if t.page.Making.View == AllSteps {
		return nil
	}
	return t.Path.Step(t.page.Making.Step)
}

func (t makingTopic) Heading() string {
	if s := t.step(); s != nil {
		return s.Short
	}
	return t.of.String()
}

func (t makingTopic) Called() string { return t.Heading() }

func (t makingTopic) Basis() string {
	if s := t.step(); s != nil && len(t.graphs(s)) > 0 {
		return strings.Join(KindsOfStep[:], " ")
	}
	return schematic
}

func (t makingTopic) Credits() string {
	s := t.step()
	if s == nil {
		return drawnHere
	}
	line, _ := t.creditsOf(s)
	return line
}

// creditsOf is the line that credits a step's page with what its chart's note has to add to it.
func (d *Desk) creditsOf(s *making.Step) (line, noted string) {
	_, from := spoken(s)
	line = wordsFrom(from)
	if g, _, n := d.charted(s); n > 0 {
		return chartFrom(line, g.from)
	}
	return line, ""
}

func (t makingTopic) Reading() string {
	if s := t.step(); s != nil {
		return s.Article
	}
	return ""
}

func (t makingTopic) Mend(p *Page) {
	at := &p.Making
	if t.Path.Step(at.Step) == nil {
		*at = MakingAt{Step: t.Path.Steps()[0].ID}
	}
	if at.View < 0 || at.View >= makingViews {
		at.View = AllSteps
	}
}

func (t makingTopic) Enter() { t.page.Making.View = AllSteps }
func (t makingTopic) Lead()  { t.Enter() }

// Step goes along the path; after its last step comes its first.
func (t makingTopic) Step(n int) {
	if s := t.step(); s != nil {
		t.SeeStep(t.beside(s, n).ID)
	}
}

// beside is the step so many after s on the path.
func (d *Desk) beside(s *making.Step, n int) *making.Step {
	all := d.Path.Steps()
	at := slices.IndexFunc(all, func(o making.Step) bool { return o.ID == s.ID })
	return &all[(at+n+len(all))%len(all)]
}

func (t makingTopic) Matter() (atlas.Thing, bool) {
	s := t.step()
	if s == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: keyOfSteps + s.ID, Name: s.Short, Sort: aStep}, true
}

func (t makingTopic) Entries() (out []atlas.Findable[Page]) {
	for _, s := range t.Path.Steps() {
		out = append(out, atlas.Findable[Page]{
			Name: s.Title, Under: t.of.String(), Also: []string{s.Short},
			Page: Page{Subject: Making, Making: MakingAt{View: OneStep, Step: s.ID}},
		})
	}
	return out
}

func (t makingTopic) Behind() (heading string, words []string) {
	var articles, papers []string
	seen := map[cited.Source]bool{}
	add := func(s cited.Source) {
		if seen[s] {
			return
		}
		seen[s] = true
		if name, is := strings.CutPrefix(s.Name, ofWikipedia); is {
			articles = append(articles, name+" "+strconv.FormatInt(s.Revision, 10))
		} else {
			papers = append(papers, s.Name+". "+s.Licence+". "+s.Address)
		}
	}
	for _, s := range t.Path.Steps() {
		for _, w := range s.Words {
			add(w.From)
		}
		for _, c := range s.Charts {
			add(c.From)
		}
	}
	slices.Sort(articles)
	return t.of.String(), append([]string{
		"These pages explain how cheese is made. The drawings are InkFromage's own; they are not to scale. Each shows what the words of its step's sources say.",
		"The words are whole sentences of their sources, unchanged. Those of Wikipedia (CC BY-SA 4.0) are from these articles, each with the number of its revision: " + strings.Join(articles, "; ") + ".",
		"The charts show values that published experiments print. Lines join the points and add none; a line across a point or a bar's end is what the paper gives after ±, else the least and the most it gives. The letters a paper sets beside its values are left out. A k is a thousand, an M a million, a B a billion.",
		"The papers:",
	}, papers...)
}

// MakingPage is the path: its stages in their order.
type MakingPage struct{ Stages []StageOfPath }

// StageOfPath is one of them with its steps.
type StageOfPath struct {
	Name  string
	Steps []StepOnPath
}

// StepOnPath is a step's place there: At is its number on the whole path.
type StepOnPath struct {
	ID, Name string
	At       int
}

// TheMaking is that page.
func (d *Desk) TheMaking() MakingPage {
	of := MakingPage{Stages: make([]StageOfPath, making.Stages)}
	for i := range of.Stages {
		of.Stages[i].Name = making.Stage(i).String()
	}
	for i, s := range d.Path.Steps() {
		at := &of.Stages[s.Stage]
		at.Steps = append(at.Steps, StepOnPath{ID: s.ID, Name: s.Short, At: i})
	}
	return of
}

// OpenStep shows the step at a place on the path.
func (d *Desk) OpenStep(at int) { d.SeeStep(d.Path.Steps()[at].ID) }

// StepPage is a step's page. Graph is the chart showing, the one numbered Chart of Charts,
// which is 0 where none is held (FR-053).
type StepPage struct {
	ID            string
	Drawing       string // what the drawing is of
	Words         []string
	Least         int // how many of them must stand there: enough to have one of each source
	Graph         Graph
	Chart, Charts int
	Links         []StepLink
	Before, After string
}

// StepLink leads to a cheese that shows the step or to a microbe at work in it.
type StepLink struct {
	Name    string
	id      string
	microbe bool
}

// TheStep is that page.
func (d *Desk) TheStep() StepPage {
	s := d.Path.Step(d.page.Making.Step)
	of := StepPage{ID: s.ID, Drawing: schematic, Before: d.beside(s, -1).Short, After: d.beside(s, 1).Short, Links: d.stepLinks(s)}
	if is := drawnAs[s.ID]; is != "" {
		of.Drawing += ": " + is
	}
	of.Words, _ = spoken(s)
	of.Least = reaching(s, of.Words)
	of.Graph, of.Chart, of.Charts = d.charted(s)
	_, noted := d.creditsOf(s)
	of.Graph.Note += noted
	return of
}

func (d *Desk) stepLinks(s *making.Step) (out []StepLink) {
	for _, id := range s.Cheeses {
		out = append(out, StepLink{Name: d.Cheeses.Cheese(id).Name, id: id})
	}
	for _, id := range s.Microbes {
		out = append(out, StepLink{Name: d.inShort(d.Microbes.Microbe(id).Name), id: id, microbe: true})
	}
	return out
}

// FollowStep opens what a link of the step showing leads to.
func (d *Desk) FollowStep(i int) {
	to := d.stepLinks(d.Path.Step(d.page.Making.Step))[i]
	if to.microbe {
		d.SeeMicrobe(to.id)
		return
	}
	d.SeeCheese(to.id)
}

// NextChart shows the step's next chart; after the last comes the first.
func (d *Desk) NextChart() {
	s := d.Path.Step(d.page.Making.Step)
	if _, at, n := d.charted(s); n > 0 {
		d.page.Making.Chart = d.graphs(s)[at%n].key
	}
}
