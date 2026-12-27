package paint

import (
	"image"
	"image/color"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/theme"
)

// lineOfChart is how one of several lines is told from the others: its colour, its dashes and
// the shape of its points.
type lineOfChart struct {
	col    color.RGBA
	dashes atlas.Dashes // none for a whole one
	mark   func(a art, x, y float64, col color.RGBA)
}

// The points' shapes, about as large as one another.
const (
	markR    = 12
	markEdge = 4
)

func disc(a art, x, y float64, col color.RGBA) { a.round(x, y, markR, col, markEdge) }

func square(a art, x, y float64, col color.RGBA) {
	const side = markR * 1.8
	a.box(x-side/2, y-side/2, side, side, col, markEdge)
}

func triangle(a art, x, y float64, col color.RGBA) {
	const up, down, half = 15, 10, 14
	a.shape([]point{{x, y - up}, {x + half, y + down}, {x - half, y + down}}, col, markEdge)
}

func diamond(a art, x, y float64, col color.RGBA) {
	const reach = 15
	a.shape([]point{{x, y - reach}, {x + reach, y}, {x, y + reach}, {x - reach, y}}, col, markEdge)
}

var (
	several = [...]lineOfChart{
		{theme.SeveralHue[0], atlas.Dashes{On: 24, Off: 12}, square}, {theme.SeveralHue[1], atlas.Dashes{On: 6, Off: 12}, triangle},
		{theme.SeveralHue[2], atlas.Dashes{}, disc}, {theme.SeveralHue[3], atlas.Dashes{On: 40, Off: 14}, diamond},
	}
	few = [...]lineOfChart{{theme.FewHue[0], atlas.Dashes{}, disc}, {theme.FewHue[1], atlas.Dashes{On: 24, Off: 12}, square}}
)

func kindsOf(n int) []lineOfChart {
	if n <= len(few) {
		return few[:]
	}
	return several[:]
}

const (
	chartLine = 7
	chartPx   = atlas.AxisPx
	digitsPx  = atlas.LeastPx
)

// chart draws a graph with its title over it and the names of its lines under it; it answers
// the lowest baseline it uses.
func (s *sheet) chart(g application.Graph, at layout.Graph, room int) int {
	const step, saysUp = 46, 4
	y := at.Title.TitleY
	lines := s.Broken(g.Title, room, atlas.SmallPx, canvas.SansBold)
	if len(lines) > at.Lines {
		lines = []string{g.Title}
	}
	for _, l := range lines {
		s.Shrunk(l, image.Pt(at.Title.X, y), room, canvas.SansBold, canvas.Start, atlas.SmallPx, atlas.LeastPx)
		y += step
	}
	s.Label(g.Says, image.Pt(at.Title.X, y-saysUp), room, atlas.AppNamePx, canvas.Sans, canvas.Start)
	foot := 0
	if s.drawing(0, 0, 1, func(a art) {
		if g.Rows != nil {
			foot = a.inRows(g, at.Rows)
			return
		}
		foot = a.byScale(g, at.Box)
	}); len(g.Lines) > 1 {
		foot = s.keys(g, at, foot)
	}
	return foot
}

// keys names the lines, each beside a piece of it, on as many lines as they need.
func (s *sheet) keys(g application.Graph, at layout.Graph, foot int) int {
	const down, step, sample, toName, apart, up, px = 54, 46, 56, 72, 26, 12, atlas.AppNamePx
	x, y := at.KeyX, foot+down
	kinds := kindsOf(len(g.Lines))
	for i, l := range g.Lines {
		wide := toName + s.WidthOf(l.Name, px, canvas.Sans)
		if x > at.KeyX && x+wide > at.Title.X+at.Title.Room {
			x, y = at.KeyX, y+step
		}
		s.drawing(float64(x), float64(y-up), 1, func(a art) {
			if g.Rows != nil && !g.Joined {
				a.bar(0, -chartLine*2, sample, chartLine*4, i)
				return
			}
			a.joined([]point{{0, 0}, {sample, 0}}, kinds[i])
			kinds[i].mark(a, sample/2, 0, kinds[i].col)
		})
		s.Label(l.Name, image.Pt(x+toName, y), at.Title.Room-toName, px, canvas.Sans, canvas.Start)
		x += wide + apart
	}
	return y
}

// joined draws a line of a chart through its points.
func (a art) joined(line []point, k lineOfChart) {
	const under = 11
	if k.dashes.On == 0 {
		a.lines(under, theme.Black, line)
		a.lines(chartLine, k.col, line)
		return
	}
	a.Dashed(line, chartLine, k.dashes, k.col)
}

func placed(r image.Rectangle, across, up float64) point {
	return point{float64(r.Min.X) + across*float64(r.Dx()), float64(r.Max.Y) - up*float64(r.Dy())}
}

// give draws what a value may be out by: a line with a stroke across each end.
func (a art) give(from, to point) {
	const wide, reach, least = 3, 8, 2
	if from[0] == to[0] {
		if from[1]-to[1] > least {
			a.lines(wide, theme.Black, []point{from, to}, []point{{from[0] - reach, from[1]}, {from[0] + reach, from[1]}}, []point{{to[0] - reach, to[1]}, {to[0] + reach, to[1]}})
		}
		return
	}
	if to[0]-from[0] > least {
		a.lines(wide, theme.Black, []point{from, to}, []point{{from[0], from[1] - reach}, {from[0], from[1] + reach}}, []point{{to[0], to[1] - reach}, {to[0], to[1] + reach}})
	}
}

const (
	gridWide  = 2
	underMark = 44 // from the foot of a box to its figures
)

// upright draws the scale along the foot of a box, with every other figure where all of them would
// touch.
func (a art) upright(r image.Rectangle, marks []application.Mark) {
	const air, other = 12, 2
	each := 1
	for i := 1; i < len(marks); i++ {
		room := placed(r, marks[i].At, 0)[0] - placed(r, marks[i-1].At, 0)[0]
		if (a.WidthOf(marks[i].Label, chartPx, canvas.Sans)+a.WidthOf(marks[i-1].Label, chartPx, canvas.Sans))/2+air > int(room) && strings.IndexByte(marks[i].Label, ' ') < 0 {
			each = other
		}
	}
	for i, m := range marks {
		x := int(placed(r, m.At, 0)[0])
		a.Fill(image.Rect(x-gridWide/2, r.Min.Y, x+gridWide/2, r.Max.Y), theme.ChartGrid)
		if i%each == 0 {
			a.Say(m.Label, image.Pt(x, r.Max.Y+underMark), chartPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
}

// byScale draws lines over a scale from left to right.
func (a art) byScale(g application.Graph, r image.Rectangle) int {
	const side = 14
	a.upright(r, g.Across)
	for _, m := range g.Up {
		y := int(placed(r, 0, m.At)[1])
		a.Fill(image.Rect(r.Min.X, y-gridWide/2, r.Max.X, y+gridWide/2), theme.ChartGrid)
		a.Say(m.Label, image.Pt(r.Min.X-side, y+screens.LabelDrop(chartPx)), chartPx, canvas.Sans, theme.Black, canvas.End)
	}
	a.Outline(r, thin, theme.Black)
	kinds := kindsOf(len(g.Lines))
	for i, l := range g.Lines {
		var line []point
		for _, p := range l.Points {
			line = append(line, placed(r, p.At, p.Value))
			a.give(placed(r, p.At, p.Low), placed(r, p.At, p.High))
		}
		a.joined(line, kinds[i])
	}
	for i, l := range g.Lines {
		for _, p := range l.Points {
			at := placed(r, p.At, p.Value)
			kinds[i].mark(a, at[0], at[1], kinds[i].col)
		}
	}
	a.digits(g, r)
	return r.Max.Y + underMark
}

// digits writes the values as their paper prints them over or under their points, where all of
// them have room; else none, since some alone would seem to be all.
func (a art) digits(g application.Graph, r image.Rectangle) {
	const over, under, tall, air = 24, 46, 24, 4
	type said struct {
		words string
		at    image.Point
	}
	var all []said
	var taken []image.Rectangle
	for _, l := range g.Lines {
		for _, p := range l.Points {
			at, low, high := placed(r, p.At, p.Value), placed(r, p.At, p.Low), placed(r, p.At, p.High)
			taken = append(taken, image.Rect(int(at[0])-markR, int(min(high[1], at[1]-markR)), int(at[0])+markR, int(max(low[1], at[1]+markR))))
		}
	}
	own := 0
	for _, l := range g.Lines {
		for _, p := range l.Points {
			of := taken[own]
			own++
			mid, half := of.Min.X+of.Dx()/2, a.WidthOf(p.Digits, digitsPx, canvas.SansBold)/2+air
			found := false
			for _, y := range []int{of.Min.Y - over + markR, of.Max.Y + under - markR} {
				box := image.Rect(mid-half, y-tall, mid+half, y+air)
				if !box.In(r.Inset(air)) || a.crosses(g, r, box) {
					continue
				}
				free := true
				for _, t := range taken {
					free = free && !t.Overlaps(box)
				}
				if free {
					found, all, taken = true, append(all, said{p.Digits, image.Pt(mid, y)}), append(taken, box)
					break
				}
			}
			if !found {
				return
			}
		}
	}
	for _, d := range all {
		a.Haloed(d.words, d.at, digitsPx, canvas.SansBold, canvas.Middle)
	}
}

// crosses reports whether a line of the chart runs through a box.
func (a art) crosses(g application.Graph, r image.Rectangle, box image.Rectangle) bool {
	const pieces = 60
	for _, l := range g.Lines {
		for i := 1; i < len(l.Points); i++ {
			from, to := placed(r, l.Points[i-1].At, l.Points[i-1].Value), placed(r, l.Points[i].At, l.Points[i].Value)
			for n := range pieces + 1 {
				t := float64(n) / pieces
				if image.Pt(int(from[0]+t*(to[0]-from[0])), int(from[1]+t*(to[1]-from[1]))).In(box) {
					return true
				}
			}
		}
	}
	return false
}
