package paint

import (
	"image"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// bar draws one of a chart in rows; the second of two is striped.
func (a art) bar(x, y, long, thick float64, which int) {
	const edge, stripe = 3, 14
	if long < edge+edge {
		long = edge + edge
	}
	a.box(x, y, long, thick, kindsOf(1)[min(which, 1)].col, edge)
	if which > 0 {
		for at := x + stripe; at < x+long-edge; at += stripe {
			a.lines(edge, theme.White, []point{{at, y + edge}, {at, y + thick - edge}})
		}
	}
}

// together are a row's values on one line, in the order of the key.
func together(g application.Graph, row int, said func(application.Measured) string) string {
	var all []string
	for _, l := range g.Lines {
		for _, p := range l.Points {
			if p.Row == row {
				all = append(all, said(p))
			}
		}
	}
	return strings.Join(all, " / ")
}

// inRows draws values beside their names, one under another: bars from nought; points with
// a line through them where each name follows the one over it.
func (a art) inRows(g application.Graph, r image.Rectangle) int {
	const (
		named, parts, between = 38, 100, 20 // the names' share of the width
		full, most, half      = .74, 40, 2
		few, more             = 5, 56 // more rows than a few have a taller place where they need it
		least                 = 32    // from a value to the next
		namePx                = atlas.AppNamePx
	)
	said := func(p application.Measured) string {
		if p.Give == "" {
			return p.Digits
		}
		return p.Digits + " ± " + p.Give
	}
	beside := r.Dy()-underMark < 2*least*len(g.Rows) // a mean's own values stand beside it where they have no room under it
	wide, ranges := 0, 0
	for _, l := range g.Lines {
		for _, p := range l.Points {
			ranges = max(ranges, a.WidthOf(p.Range, digitsPx, canvas.Sans))
			wide = max(wide, a.WidthOf(said(p), digitsPx, canvas.SansBold))
		}
	}
	if beside && ranges > 0 {
		wide += between + ranges
	}
	wide = max(wide, ranges)
	for i := range g.Rows {
		if all := together(g, i, said); len(g.Lines)*least*len(g.Rows) > r.Dy() {
			wide = max(wide, a.WidthOf(all, digitsPx, canvas.SansBold))
		}
	}
	widest := 0
	for _, row := range g.Rows {
		widest = max(widest, a.WidthOf(row, atlas.AxisPx, canvas.Sans)+between)
	}
	names := min(widest, r.Dx()*named/parts)
	if len(g.Rows) > few && (widest > names || len(g.Lines) > 1) {
		r.Max.Y += more
	}
	plot := image.Rect(r.Min.X+names+between, r.Min.Y, r.Max.X-wide-between-between, r.Max.Y-underMark)
	a.upright(plot, g.Across)
	tall := float64(plot.Dy()) / float64(len(g.Rows))
	for i, row := range g.Rows {
		a.InTwo(row, image.Pt(plot.Min.X-between, plot.Min.Y+int(tall*(float64(i)+1.0/half))), names, namePx, canvas.Sans, canvas.End)
	}
	inLine := tall < float64(least*len(g.Lines)) // no room for the values under one another
	if inLine {
		for i := range g.Rows {
			a.Say(together(g, i, said), image.Pt(r.Max.X, plot.Min.Y+int(tall*(float64(i)+1.0/half))+screens.LabelDrop(digitsPx)), digitsPx, canvas.SansBold, theme.Black, canvas.End)
		}
	}
	thick, kinds := min(most, tall*full/float64(len(g.Lines))), kindsOf(len(g.Lines))
	for i, l := range g.Lines {
		var line []point
		mid := func(p application.Measured) float64 {
			return float64(plot.Min.Y) + tall*(float64(p.Row)+1.0/half) + thick*(float64(i)-float64(len(g.Lines)-1)/half)
		}
		value := func(p application.Measured) float64 { // as far apart as the row allows
			return mid(p) + max(0, tall/float64(len(g.Lines))-thick-half)*(float64(i)-float64(len(g.Lines)-1)/half)
		}
		for _, p := range l.Points {
			line = append(line, point{placed(plot, p.Value, 0)[0], mid(p)})
		}
		if g.Joined {
			a.joined(line, kinds[i])
		}
		for n, p := range l.Points {
			at := line[n]
			if !g.Joined {
				a.bar(float64(plot.Min.X), at[1]-thick/half, at[0]-float64(plot.Min.X), thick, i)
			}
			a.give(point{placed(plot, p.Low, 0)[0], at[1]}, point{placed(plot, p.High, 0)[0], at[1]})
			if g.Joined {
				kinds[i].mark(a, at[0], at[1], kinds[i].col)
			}
			if inLine {
				continue
			}
			x, base := r.Max.X, int(value(p))+screens.LabelDrop(digitsPx)
			if p.Range != "" {
				down := 0
				if beside {
					x -= ranges + between
				} else {
					base, down = base-least/half, least
				}
				a.Say(p.Range, image.Pt(r.Max.X, base+down), digitsPx, canvas.Sans, theme.Black, canvas.End)
			}
			a.Say(said(p), image.Pt(x, base), digitsPx, canvas.SansBold, theme.Black, canvas.End)
		}
	}
	a.Outline(plot, thin, theme.Black)
	return r.Max.Y
}
