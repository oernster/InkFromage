package application

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/making"
)

// Graph is one chart of a step (FR-052): lines of one unit over one scale. What an experiment
// measured in several units has a graph for each.
type Graph struct {
	Title string
	Says  string // what is set out by what
	Note  string // the cheese, the conditions, the samples and the spread
	// Rows are the names the values stand beside, one under another; none for a graph with a
	// scale across. Joined says that they follow one another, so that a line may join them.
	Rows   []string
	Joined bool
	// Across is the scale from left to right, Up the one from the foot to the top. In rows the
	// values lie along Across.
	Across, Up []Mark
	Lines      []GraphLine

	key  string
	from cited.Source
}

// Mark is a figure on a scale, at a part of its length.
type Mark struct {
	At    float64
	Label string
}

// GraphLine is one thing measured.
type GraphLine struct {
	Name   string
	Points []Measured
}

// Measured is a value: At and Value are parts of the scales, Low and High what it may be
// between, the same as Value where its paper does not say. Row is the place of its name. Digits
// and Give are as the paper prints them; Range is what a mean's own values lie between.
type Measured struct {
	At, Value, Low, High float64
	Row                  int
	Digits, Give         string
	Range                string
}

// mostTogether is how many lines one graph has.
const mostTogether = 4

// opensAt is the line whose graph a step's page opens on, where that is not the first held.
var opensAt = map[string]string{
	"eyes": "Streptococcus thermophilus", "salting": "NaCl, internal", "water-activity": "water activity, internal",
}

// graphs are those of a step, the one its page opens on first.
func (d *Desk) graphs(s *making.Step) (out []Graph) {
	first := 0
	for _, c := range s.Charts {
		for _, lines := range sharing(c.Lines) {
			if slices.ContainsFunc(lines, func(l making.Line) bool { return l.Name == opensAt[s.ID] }) {
				first = len(out)
			}
			out = append(out, d.graph(c, lines))
		}
	}
	return append(out[first:len(out):len(out)], out[:first]...)
}

// charted is the graph the step's page shows with its place among them all, from 1; both
// numbers are 0 for a step with none.
func (d *Desk) charted(s *making.Step) (of Graph, at, all int) {
	graphs := d.graphs(s)
	if len(graphs) == 0 {
		return Graph{}, 0, 0
	}
	at = max(0, slices.IndexFunc(graphs, func(g Graph) bool { return g.key == d.page.Making.Chart }))
	return graphs[at], at + 1, len(graphs)
}

// countsMicrobes reports whether a unit counts microbes, whose numbers go up by tens.
func countsMicrobes(unit string) bool { return strings.Contains(unit, "CFU") }

// alike reports whether two lines may share a scale: they have one unit and neither would lie
// flat beside the other. Shares have to be of the same thing, since a share of one whole is
// never set beside a share of another (FR-029).
func alike(a, b making.Line) bool {
	const flat, share = 10, "%"
	if a.Unit != b.Unit || a.Unit == share && firstWord(a.Name) != firstWord(b.Name) {
		return false
	}
	most, other := highest(a), highest(b)
	return countsMicrobes(a.Unit) || max(most, other) < flat*min(most, other)
}

func firstWord(name string) string {
	word, _, _ := strings.Cut(name, " ")
	return strings.TrimSuffix(word, ",")
}

func highest(l making.Line) (most float64) {
	for _, p := range l.Points {
		most = max(most, p.Value)
	}
	return most
}

// sharing are lines in the graphs they share, in the order of the first of each. Those of a
// graph with too many are shared out evenly.
func sharing(lines []making.Line) (out [][]making.Line) {
	var groups [][]making.Line
	for _, l := range lines {
		if len(l.Points) == 0 {
			continue
		}
		at := slices.IndexFunc(groups, func(g []making.Line) bool { return alike(g[0], l) })
		if at < 0 {
			groups = append(groups, []making.Line{l})
			continue
		}
		groups[at] = append(groups[at], l)
	}
	for _, g := range groups {
		parts := (len(g) + mostTogether - 1) / mostTogether
		each := (len(g) + parts - 1) / parts
		out = slices.AppendSeq(out, slices.Chunk(g, each))
	}
	return out
}

// graph sets lines of a chart out.
func (d *Desk) graph(c making.Chart, lines []making.Line) Graph {
	const stage = "stage"
	title, names := d.named(c, lines)
	g := Graph{key: c.ID + "/" + lines[0].Name, from: c.From, Title: measured + ": " + title, Note: noteOf(c)}
	g.Says = saidOf(c, lines)
	if inRows := lines[0].Points[0].Label != ""; inRows {
		g.Joined = strings.HasPrefix(c.Across, stage)
		g.set(lines, names, scaleOf(lines, !g.Joined))
		return g
	}
	g.Says += ", by " + c.Across
	g.set(lines, names, scaleOf(lines, false))
	g.Across[len(g.Across)-1].Label += " " + c.AcrossUnit
	return g
}

// set places the points of lines on their scales.
func (g *Graph) set(lines []making.Line, names []string, up scale) {
	var ats []float64
	for _, l := range lines {
		for _, p := range l.Points {
			ats = append(ats, p.At)
			if row := rowOf(p.Label); row != "" && !slices.Contains(g.Rows, row) {
				g.Rows = append(g.Rows, row)
			}
		}
	}
	across := along(slices.Min(ats), slices.Max(ats), false)
	for i, l := range lines {
		line := GraphLine{Name: names[i]}
		for _, p := range l.Points {
			low, high := up.reach(p)
			m := Measured{
				At: across.part(p.At), Value: up.part(up.count(p.Value)), Low: up.part(low), High: up.part(high),
				Row: slices.Index(g.Rows, rowOf(p.Label)), Digits: p.Digits(),
			}
			m.Give, _, _ = p.Give()
			if _, _, ranges := p.Between(); ranges {
				m.Range = p.Least + " to " + p.Most
			}
			line.Points = append(line.Points, m)
		}
		g.Lines = append(g.Lines, line)
	}
	if g.Up = up.marks(); g.Rows != nil {
		g.Across, g.Up = g.Up, nil
		return
	}
	g.Across = across.marks()
}
