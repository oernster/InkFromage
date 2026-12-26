package paint

import (
	"image"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkfromage/internal/ui/layout"
)

// passage is a paragraph of a flow; an aside is a smaller one of a size of its own.
type passage struct {
	words string
	aside bool
}

// asidePx is the size of an aside.
const asidePx = atlas.AxisPx + 2

// Legible is words with a sign that something is left out in place of the letters of a script
// the fonts have not.
func Legible(words string, has func(rune) bool) string {
	const gone = '…'
	var out []rune
	for _, l := range words {
		if !has(l) {
			l = gone
		}
		if l != gone || len(out) == 0 || out[len(out)-1] != gone {
			out = append(out, l)
		}
	}
	return string(out)
}

// flowLine is a line of a flow in its place.
type flowLine struct {
	words string
	at    image.Point
	px    int
}

// flowed draws paragraphs beside a picture, then under it, as large as they may be from one
// size to another; it answers where they end.
func (s *sheet) flowed(of []passage, f layout.Flow, from, to int) int {
	lines, end := s.flowing(of, f, from)
	for px := from - 1; px >= to && end > f.Foot; px-- {
		lines, end = s.flowing(of, f, px)
	}
	if end > f.Foot {
		s.Cut = append(s.Cut, of[0].words)
	}
	for _, l := range lines {
		s.Say(l.words, l.at, l.px, canvas.Sans, theme.Black, canvas.Start)
	}
	return end
}

// flowing are the lines of paragraphs in a size and where the last one's letters end. With no
// column Under all of them stand in the one Beside.
func (s *sheet) flowing(of []passage, f layout.Flow, px int) (lines []flowLine, end int) {
	const under, apart = 12, 14 // what letters reach below their line; over a paragraph after another
	col, y := f.Beside, f.Beside.TitleY
	for i, p := range of {
		size := px
		if p.aside {
			size = asidePx
		}
		step := size * 4 / 3
		if i > 0 {
			y += apart
		}
		for words := strings.Fields(p.words); len(words) > 0; y += step {
			if col.X == f.Beside.X && f.Under.Room > 0 && y > f.Turn {
				col, y = f.Under, max(y, f.Turn+size+apart)
			}
			n := 1
			for n < len(words) && s.WidthOf(strings.Join(words[:n+1], " "), size, canvas.Sans) <= col.Room {
				n++
			}
			row := strings.Join(words[:n], " ")
			if s.WidthOf(row, size, canvas.Sans) > col.Room {
				s.Cut = append(s.Cut, row)
			}
			lines, words, end = append(lines, flowLine{row, image.Pt(col.X, y), size}), words[n:], y+under
		}
	}
	return lines, end
}

// ways draws buttons between the arrows to the things before and after, as every atlas's
// Stepped does, for a thing that may have no article: then the sources stand in its place.
func (s *sheet) ways(of []atlas.Button, read bool, says string) {
	if read {
		s.Stepped(of, says)
		return
	}
	of = append(of, atlas.Button{Label: aboutFigures, Act: atlas.Behind})
	earlier, later, strip := s.g.Stepped(len(of))
	s.Arrow(earlier, -1, true, atlas.Move, -1)
	s.Arrow(later, 1, true, atlas.Move, 1)
	s.Pressed(strip, of...)
}

// linked draws a place a tap leads to: outlined, with a sign that it leads on.
func (s *sheet) linked(r image.Rectangle, label string, act atlas.Act, at int) {
	const inside, sign, reach, thick = 20, 38, 14, 5
	s.Card(r)
	mid := r.Min.Y + r.Dy()/2
	room := r.Dx() - inside - sign - inside
	px := s.Fitting(label, room, canvas.Sans, atlas.KeyPx, atlas.LeastPx)
	s.Label(label, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(px)), room, px, canvas.Sans, canvas.Start)
	tip := [2]float64{float64(r.Max.X - sign + reach + reach/2), float64(mid)}
	for _, side := range []float64{-reach, reach} {
		s.Line(tip[0]-reach, tip[1]+side, tip[0], tip[1], thick, theme.Black)
	}
	s.Spot(r, act, at)
}
