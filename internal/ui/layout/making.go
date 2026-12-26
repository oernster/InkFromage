package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Making is where the parts of the pages of the making sit.
type Making struct {
	Stages []Stage
	// Downs are the tips of the arrows from one stage to the next; what goes on inside a
	// cheese goes on all the while, so none leads there.
	Downs []image.Point
	// Beside is a step's page with a chart, Alone one with none.
	Beside, Alone Step
}

// Stage is a part of the path: its name over its steps.
type Stage struct {
	Bar   image.Rectangle
	Steps []StepCell
}

// StepCell is a step's place on the path: Art is the middle of its small drawing.
type StepCell struct {
	Box   image.Rectangle
	Art   image.Point
	NameY int
}

// Step is where the parts of a step's page sit. Scale is how large its drawing is in Art.
type Step struct {
	Title  atlas.Column
	Art    image.Rectangle
	Scale  float64
	Graph  Graph
	Words  atlas.Column // with a chart the words start under what the chart takes
	WordPx int
}

// Graph is a chart's place: its title beside the button to the next, the box that has a scale
// across and the wider place of one in rows, whose names stand inside it.
type Graph struct {
	Title     atlas.Column
	Lines     int // how many its title may take
	Next      image.Rectangle
	Box, Rows image.Rectangle
	KeyX      int
}

// StepLinks are the places of n links to cheeses and microbes over the strip of buttons, with
// the baseline of the words over them; for none that of the page's last words.
func (g Geometry) StepLinks(n int) (titleY int, at []image.Rectangle) {
	const tall, apart, up, clear, across = 78, 16, 18, 4, 4
	x, w := g.Across()
	if n == 0 {
		return g.End() - clear, nil
	}
	in := n
	if !g.Wide() && n > across {
		in = (n + 1) / 2
	}
	down := (n + in - 1) / in
	h := down*tall + (down-1)*apart
	return g.End() - h - up, atlas.Grid(rect(x, g.End()-h, w, h), in, down, apart)[:n]
}

func (g *Geometry) making() {
	g.Making = Making{
		Beside: Step{Title: atlas.Column{X: atlas.Margin, Room: 1000, TitleY: 192}, Art: rect(atlas.Margin, 220, 1000, 470), Scale: 1, WordPx: atlas.SmallPx,
			Graph: Graph{Title: atlas.Column{X: 1120, Room: 1000, TitleY: 192}, Lines: 2, Next: rect(1880, atlas.PageTop, 240, 78),
				Box: rect(1240, 316, 800, 392), Rows: rect(1120, 300, 1000, 440), KeyX: 1120},
			Words: atlas.Column{X: atlas.Margin, Room: g.Room()}},
		Alone: Step{Title: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 192}, Art: rect(atlas.Margin, 230, g.Room(), 611), Scale: 1.3, WordPx: atlas.LongPx,
			Words: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 912}},
	}
	if !g.Wide() {
		side := atlas.Column{X: atlas.Side, Room: atlas.SideRoom}
		g.Making = Making{
			Beside: Step{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 192}, Art: rect(atlas.Side, 220, atlas.SideRoom, 470), Scale: 1, WordPx: atlas.SmallPx,
				Graph: Graph{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 712}, Lines: 1, Next: rect(1320, 672, 240, 78),
					Box: rect(200, 790, 1260, 340), Rows: rect(atlas.Side, 786, atlas.SideRoom, 380), KeyX: atlas.Side},
				Words: side},
			Alone: Step{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 192}, Art: rect(atlas.Side, 240, atlas.SideRoom, 700), Scale: 1.48, WordPx: atlas.FigurePx,
				Words: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1030}},
		}
	}
	g.path()
}

// path places the four stages, each with its five steps: in a row, in portrait in two.
func (g *Geometry) path() {
	const stages, apart = 4, 26
	x, w := g.Across()
	across, foot := []int{5}, 1372
	wordsUp, nameUp := 62, 22
	if !g.Wide() {
		across, foot = []int{3, 2}, 1932
		wordsUp, nameUp = 52, 16
	}
	const lower = 4 // than the middle of what the name leaves
	tall := (foot - atlas.PageTop - (stages-1)*apart) / stages
	for i := range stages {
		top := atlas.PageTop + i*(tall+apart)
		s := Stage{Bar: rect(x, top, w, atlas.HeadBar)}
		y := s.Bar.Max.Y
		h := (tall - atlas.HeadBar) / len(across)
		for _, n := range across {
			for c := range n {
				box := image.Rect(x+w*c/n, y, x+w*(c+1)/n, y+h)
				s.Steps = append(s.Steps, StepCell{Box: box, Art: image.Pt(box.Min.X+box.Dx()/2, y+(h-wordsUp)/2+lower), NameY: box.Max.Y - nameUp})
			}
			y += h
		}
		g.Making.Stages = append(g.Making.Stages, s)
		if i > 0 && i < stages-1 {
			g.Making.Downs = append(g.Making.Downs, image.Pt(g.Width/2, top))
		}
	}
}
