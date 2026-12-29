package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	commonkit "remarkablepro-common/testkit"

	. "inkfromage/internal/application"
	"inkfromage/internal/domain/making"
	"inkfromage/testkit"
)

// along is a desk over a path of its own.
func along(steps ...making.Step) *Desk {
	from := testkit.Sources()
	from.Path = making.New(steps)
	return Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// at is the desk on a step's page.
func at(id string) desk {
	d := opened()
	d.SeeStep(id)
	return d
}

// FR-050: the path has all its steps in four stages; each is opened by its place.
func TestThePath(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "its tile", d.TheFront().Making, MakingTile{})
	d.Show(Making)
	same(t, "its head", d.Head(), atlas.Head{Subject: int(Making), Title: "How it is made", Kind: "Schematic", Credit: "Drawn for InkFromage. Each step's page names the sources of its words and figures."})
	same(t, "an article", d.Article(), "")
	d.Move(1)
	same(t, "nothing stands after it", d.Page().Making.View, AllSteps)
	var said []string
	n := 0
	for _, stage := range d.TheMaking().Stages {
		said = append(said, stage.Name)
		for _, s := range stage.Steps {
			same(t, "its place", s.At, n)
			d.OpenStep(s.At)
			same(t, "the step", d.TheStep().ID+", "+d.Head().Title, s.ID+", "+s.Name)
			n++
		}
	}
	same(t, "the stages", strings.Join(said, "; "), "Setting the milk; Working the curd; Ripening; What goes on inside")
	same(t, "the steps", n, len(testkit.Sources().Path.Steps()))
	d.First()
	same(t, "back on the path", d.Page().Making.View, AllSteps)
}

// FR-051: every step has words that are its sources' own, its article, the steps beside it
// and links that open what they name.
func TestEveryStep(t *testing.T) {
	t.Parallel()
	all := testkit.Sources().Path.Steps()
	same(t, "at least 18 steps", len(all) >= 18, true)
	for i, s := range all {
		d := at(s.ID)
		of := d.TheStep()
		same(t, s.ID+", what its drawing is of", strings.HasPrefix(of.Drawing, "Schematic: "), true)
		same(t, s.ID+", its article", d.Article(), s.Article)
		same(t, "before it", of.Before, all[(i+len(all)-1)%len(all)].Short)
		same(t, "after it", of.After, all[(i+1)%len(all)].Short)
		same(t, "words that must stand there", of.Least > 0 && of.Least <= len(of.Words), true)
		for _, words := range of.Words {
			same(t, s.ID+" has "+words, slices.ContainsFunc(s.Words, func(w cited.Words) bool { return slices.Contains(w.Sentences, words) }), true)
		}
		same(t, "its links", len(of.Links), len(s.Cheeses)+len(s.Microbes))
		for n := range of.Links {
			d.SeeStep(s.ID)
			d.FollowStep(n)
			if n < len(s.Cheeses) {
				same(t, "the cheese", d.Page().Cheeses.Cheese, s.Cheeses[n])
			} else {
				same(t, "the microbe", d.Page().Microbes.Microbe, s.Microbes[n-len(s.Cheeses)])
			}
		}
		d.SeeStep(s.ID)
		d.Move(1)
		same(t, "the arrow", d.TheStep().ID, all[(i+1)%len(all)].ID)
	}
	eyes := at("eyes")
	eyes.FollowStep(0)
	same(t, "eyes lead to Emmental", eyes.Page().Cheeses.Cheese, "emmental")
}

// FR-052, FR-003: where the line of credits has no room for the chart's too, its note ends with it.
func TestAChartCreditedInItsNote(t *testing.T) {
	t.Parallel()
	d := at("bloomy")
	same(t, "the words", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0; PMC10814198 and PMC13511756, CC BY 4.0.")
	same(t, "the chart", strings.HasSuffix(d.TheStep().Graph.Note, " Chart: Montet and others, 2009, CC BY 3.0."), true)
}

// FR-052: the chart of the eyes has the four ages its paper prints with the cheese, the
// conditions, the samples and the paper beside it.
func TestTheChartOfTheEyes(t *testing.T) {
	t.Parallel()
	d := at("eyes")
	same(t, "both kinds", d.Head().Kind, "Schematic and Measured")
	same(t, "the paper", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Chart: Gagnaire and others, 2022, CC BY 4.0.")
	g := d.TheStep().Graph
	same(t, "its title", g.Title+"; "+g.Says, "Measured: the bacteria in a Swiss cheese; colony-forming units, by age")
	same(t, "its note", g.Note, "Swiss-type cheese (experimental), usual salt, starter L. helveticus CIRM-BIA103. 0.45 g salt/100 g cheese; the paper prints the counts per mL. Samples: means of three replicate cheeses. Spread: not known.")
	var names, up []string
	for _, l := range g.Lines {
		names = append(names, l.Name)
		same(t, "four ages", len(l.Points), 4)
		const most = 50 // days, where the scale ends
		for i, age := range []float64{1, 20, 34, 48} {
			if by := l.Points[i].At - age/most; by > .001 || by < -.001 {
				t.Errorf("%s at %v days stands at %v", l.Name, age, l.Points[i].At)
			}
		}
	}
	for _, m := range g.Up {
		up = append(up, m.Label)
	}
	same(t, "its lines", strings.Join(names, ", "), "S. thermophilus, L. helveticus, P. freudenreichii")
	same(t, "its scale", strings.Join(up, " "), "10k 1M 100M 10B")
	same(t, "the end of the other", g.Across[len(g.Across)-1].Label, "50 days")
}

// FR-093: a mean stands with the least and the most its paper prints beside it.
func TestAMeanWithItsRange(t *testing.T) {
	t.Parallel()
	milk := at("stretching").TheStep().Graph.Lines[0].Points[0]
	same(t, "the milk", milk.Digits+", "+milk.Range, "69.3, 60.0 to 73.0")
	same(t, "it lies between them", milk.Low < milk.Value && milk.Value < milk.High, true)
}

// FR-053: every value drawn is one a paper prints for the step, on its scale; what is held is
// all drawn. A step with no chart shows none and says one kind.
func TestEveryPointHasItsSource(t *testing.T) {
	t.Parallel()
	for _, s := range testkit.Sources().Path.Steps() {
		held := map[string]int{}
		for _, c := range s.Charts {
			for _, l := range c.Lines {
				for _, p := range l.Points {
					held[p.Digits()]++
				}
			}
		}
		d := at(s.ID)
		for range d.TheStep().Charts {
			g := d.TheStep().Graph
			for _, l := range g.Lines {
				for _, p := range l.Points {
					held[p.Digits]--
					if min(p.At, p.Value, p.Low) < 0 || max(p.At, p.Value, p.High) > 1 || p.Low > p.Value || p.High < p.Value || p.Digits == "" {
						t.Errorf("%s, %s, %s: %+v leaves its scale", s.ID, g.Title, l.Name, p)
					}
				}
			}
			d.NextChart()
		}
		for digits, n := range held {
			same(t, s.ID+", values "+digits+" held and not drawn", n, 0)
		}
		if d.TheStep().Charts == 0 {
			d.NextChart()
			same(t, s.ID+", its kind", d.Head().Kind, "Schematic")
			same(t, s.ID+", its chart", d.TheStep().Graph.Title, "")
		}
	}
}

// FR-029, FR-052: lines share a graph only where one scale serves them: a share of the dry
// matter is never beside one of the whole cheese.
func TestWhatSharesAGraph(t *testing.T) {
	t.Parallel()
	for _, s := range testkit.Sources().Path.Steps() {
		d := at(s.ID)
		seen := map[string]bool{}
		for range d.TheStep().Charts {
			g := d.TheStep().Graph
			said := g.Title + strings.Join(g.Rows, "")
			for _, l := range g.Lines {
				said += "; " + l.Name
			}
			same(t, s.ID+", "+said+", seen before", seen[said], false)
			seen[said] = true
			same(t, "four lines at most in "+said, len(g.Lines) <= 4, true)
			same(t, "fat of two wholes in "+said, len(g.Lines) > 1 && strings.Contains(strings.ToLower(said), "fat in dry matter"), false)
			d.NextChart()
		}
	}
}

// FR-006: the chart showing is kept; one not held, a step not held and a view there is not are
// mended.
func TestWhereTheReaderIs(t *testing.T) {
	t.Parallel()
	d := at("eyes")
	d.NextChart()
	same(t, "the second chart", d.TheStep().Chart, 2)
	kept := opened(d.Page())
	kept.Return(0)
	same(t, "the same", kept.TheStep().Chart, 2)
	lost := d.Page()
	lost.Making.Chart = "none"
	kept = opened(lost)
	kept.Return(0)
	same(t, "the first", kept.TheStep().Chart, 1)
	lost.Making.Step = "none"
	kept = opened(lost)
	kept.Return(0)
	same(t, "the path", kept.Page().Making, MakingAt{Step: "milk"})
	lost.Making = MakingAt{View: 9, Step: "eyes"}
	kept = opened(lost)
	kept.Return(0)
	same(t, "the path again", kept.Page().Making, MakingAt{Step: "eyes"})
}

// FR-003, FR-004, FR-054: About these figures names every source of the steps and says that
// this is no recipe.
func TestWhatStandsBehindTheSteps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Making)
	said := ""
	for _, b := range d.Figures().Body {
		said += b.Text + "\n"
	}
	for _, s := range testkit.Sources().Path.Steps() {
		for _, w := range s.Words {
			same(t, w.From.Name, strings.Contains(said, strings.TrimPrefix(w.From.Name, "Wikipedia: ")), true)
		}
		for _, c := range s.Charts {
			same(t, c.From.Name, strings.Contains(said, c.From.Name+". "+c.From.Licence+". "+c.From.Address), true)
		}
	}
	same(t, "no recipe", strings.Contains(said, "It does not teach how to make cheese"), true)
}

// FR-014, FR-016: a step is found by either of its names; notes are of a step alone.
func TestFindingAStep(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, typed := range []string{"eyes and gas", "Eyes"} {
		found := d.Find(typed)
		same(t, "found by "+typed, slices.ContainsFunc(found.Rows, func(r atlas.Listed) bool { return r.Name == "Eyes and gas" }), true)
	}
	d.Show(Making)
	same(t, "notes of the path", d.Head().Notes, "")
	d.SeeStep("eyes")
	same(t, "notes of a step", d.Head().Notes, "Notes")
	same(t, "called", d.Keep(), atlas.NoteKept)
	kept, _ := d.Bookmarks()
	same(t, "its bookmark", kept[0].Name, "Eyes")
}

// FR-005, FR-052: a list of another shape is set out as well: a step with no words chosen, a
// chart whose conditions nobody tells, lines with no name in common and values on no scale.
func TestAStepOfAnotherShape(t *testing.T) {
	t.Parallel()
	paper := cited.Source{Name: "A Maker, 2001", Address: "https://example.org/a/PMC1/", Licence: "CC BY 4.0"}
	other := cited.Source{Name: "B Maker and others, A Journal, 2002", Address: "https://example.org/PMC2", Licence: "CC0"}
	line := func(name, unit string, values ...float64) making.Line {
		l := making.Line{Name: name, Unit: unit}
		for i, v := range values {
			l.Points = append(l.Points, making.Point{At: float64(i), Value: v, Printed: "1"})
		}
		return l
	}
	d := along(making.Step{ID: "new", Title: "A new step", Short: "New", Words: []cited.Words{{Sentences: []string{"One.", "Two."}, From: paper}, {Sentences: []string{"Three."}, From: other}, {Sentences: []string{"Four."}, From: paper}},
		Charts: []making.Chart{
			{ID: "a", Cheese: "A cheese", Across: "age", AcrossUnit: "days", Samples: "one", From: paper, Lines: []making.Line{
				line("warm", "g", 5, 5), line("cold", "g", 5, 5), line("none", "g"), line("level", "N", 7),
				line("under", "°C", -30, -2), line("count", "CFU/g", 0, 1e6), line("fine", "s", .0004, .0009),
			}},
		}})
	d.OpenStep(0)
	of := d.TheStep()
	same(t, "its drawing", of.Drawing, "Schematic")
	same(t, "its words", strings.Join(of.Words, " "), "One. Two. Three. Four.")
	same(t, "one of each source", of.Least, 3)
	same(t, "its credit", d.Head().Credit, "Words: PMC1, CC BY 4.0; PMC2, CC0. Chart: Maker, 2001, CC BY 4.0.")
	same(t, "a title of two names", of.Graph.Title, "Measured: warm, cold, A cheese")
	same(t, "its note", of.Graph.Note, "A cheese. Samples: one. Spread: not known.")
	same(t, "the charts", of.Charts, 5)
	var scales []string
	for range of.Charts {
		up := d.TheStep().Graph.Up
		scales = append(scales, up[0].Label+" to "+up[len(up)-1].Label)
		d.NextChart()
	}
	same(t, "the scales", strings.Join(scales, "; "), "5.0 to 6.0; 7.0 to 8.0; -30 to 0; 1 to 1M; 0.0004 to 0.0009")
}

// A step with no chart shows its words alone and credits them alone.
func TestAStepWithNoChart(t *testing.T) {
	t.Parallel()
	bare := testkit.Sources().Path.Steps()[0]
	bare.Charts = nil
	d := along(bare)
	d.Show(Making)
	d.OpenStep(0)
	same(t, "its charts", d.TheStep().Charts, 0)
	same(t, "its credit", strings.Contains(d.Head().Credit, "Chart"), false)
}
