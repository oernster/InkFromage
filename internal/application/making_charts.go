package application

import (
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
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
// and Give are as the paper prints them.
type Measured struct {
	At, Value, Low, High float64
	Row                  int
	Digits, Give         string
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
	const cheese, stage = "cheese", "stage"
	unit := strings.TrimPrefix(lines[0].Unit, inPowers)
	title, names := d.named(c, lines)
	g := Graph{key: c.ID + "/" + lines[0].Name, from: c.From, Title: measured + ": " + title, Note: noteOf(c)}
	if g.Says = unit; unitSaid[unit] != "" {
		g.Says = unitSaid[unit]
	}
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
			if row := inWords.Replace(p.Label); row != "" && !slices.Contains(g.Rows, row) {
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
				Row: slices.Index(g.Rows, inWords.Replace(p.Label)), Digits: p.Digits(),
			}
			m.Give, _, _ = p.Give()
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

// unitSaid are the units a paper's own letters do not tell.
var unitSaid = map[string]string{
	"CFU": "colony-forming units", "CFU/g": "colony-forming units per g", "aw": "water activity (aw)", "as printed": "the paper's own scale", "": "no unit",
	"% (as oleic acid)": "% as oleic acid",
}

// titled are the graphs whose lines have no short name in common, by their chart and their unit.
var titled = map[string]string{
	"swiss-propionic|log10 CFU":     "the bacteria in a Swiss cheese",
	"swiss-propionic|% of total N":  "the casein left in a Swiss cheese",
	"toma-rind|log10 CFU/g":         "the microbes of Toma Piemontese",
	"smear-community|CFU/g":         "microbes of a smear-ripened cheese",
	"parmigiano-moisture|g/100 g":   "what is in Parmigiano Reggiano",
	"camembert-ph|pH":               "pH as a Camembert is made",
	"smear-community|pH":            "pH of a smear-ripened cheese",
	"cheddar-hardness|N":            "hardness of a Cheddar-style cheese",
	"mozzarella-storage|g":          "hardness of mozzarella at the first bite",
	"mozzarella-storage|as printed": "springiness of mozzarella",
	"baking-moisture|g/s":           "how fast cheese in the oven loses water",
	"curd-fusing|min":               "when mozzarella curds melt and fuse",
	"melting|°C":                    "the melting point, found in two ways",
}

// inWords are the short forms of the papers' tables.
var inWords = strings.NewReplacer("INSOL Ca", "insoluble calcium", "total Ca", "total calcium", "Total Ca", "Total calcium", "FDM", "Fat in dry matter", "PC slice-", "Processed slice ",
	"Number of Eyes", "Number of eyes", "Eye%", "Eyes, as a share", " (%)", "", " (cm3)", "", "Cheese at the", "At the", "Cheese after", "After", " (D+10)", ", day 10", " (D+20)", ", day 20", "beta-casein", "β-casein", "alpha-s1-casein", "αs₁-casein")

// capitals are the words the papers' tables start with that are no names.
var capitals = []string{"Average", "Eyes", "Fat", "Free", "Moisture", "Number", "Roundness", "Total"}

// named is what a graph is of and what each of its lines is called there: what the names have
// in common is said once, over them.
func (d *Desk) named(c making.Chart, lines []making.Line) (title string, names []string) {
	const within = ", "
	for _, l := range lines {
		names = append(names, d.inShort(inWords.Replace(l.Name)))
	}
	whose, _, _ := strings.Cut(c.Cheese, " (")
	whose, _, _ = strings.Cut(whose, within)
	if title = titled[c.ID+"|"+lines[0].Unit]; title != "" {
		return title, names
	}
	title = names[0]
	if len(names) > 1 {
		title, names = shared(names)
	}
	if start := []rune(title); unicode.IsUpper(start[0]) && slices.Contains(capitals, firstWord(title)) {
		title = string(unicode.ToLower(start[0])) + string(start[1:])
	}
	if c.Across != "cheese" { // else each row names one
		title += within + whose
	}
	return title, names
}

// shared is what names start with alike and the rest of each: up to a comma where they all
// have the same before one, else whole words, less a last one that leads on to the rest.
func shared(names []string) (common string, rest []string) {
	const within = ", "
	head, _, _ := strings.Cut(names[0], within)
	if !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, head+within) }) {
		for _, n := range names {
			rest = append(rest, strings.TrimPrefix(n, head+within))
		}
		return head, rest
	}
	words := strings.Fields(names[0])
	n := len(words)
	for _, name := range names[1:] {
		other := strings.Fields(name)
		n = min(n, len(other))
		for i := range n {
			if words[i] != other[i] {
				n = i
				break
			}
		}
	}
	if n > 0 && slices.Contains([]string{"at", "after"}, words[n-1]) {
		n--
	}
	if n == 0 {
		return strings.Join(names, within), names
	}
	for _, name := range names {
		rest = append(rest, strings.Join(strings.Fields(name)[n:], " "))
	}
	return strings.Join(words[:n], " "), rest
}

// inShort is a microbe's name with the first letter alone of its genus; any other name as it is.
func (d *Desk) inShort(name string) string {
	genus, species, two := strings.Cut(name, " ")
	if !two || !slices.ContainsFunc(d.Microbes.Each(), func(m microbes.Microbe) bool { return m.Name == name }) {
		return name
	}
	return genus[:1] + ". " + species
}

// noteOf tells the cheese and how it was measured.
func noteOf(c making.Chart) string {
	spread := NotKnown
	if c.Spread != "" {
		spread = c.Spread
	}
	said := c.Cheese + "."
	if c.Conditions != "" {
		said += " " + strings.TrimSuffix(c.Conditions, ".") + "."
	}
	return said + " Samples: " + c.Samples + ". Spread: " + spread + "."
}
