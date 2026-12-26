package paint

import (
	"cmp"
	"image"
	"image/color"
	"slices"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/places"
	"inkfromage/internal/ui/theme"
)

// Widths of a map's lines: the borders of the whole world, those of a part of it and the
// frame round a map.
const (
	farBorder  = 2
	nearBorder = 3
	mapEdge    = 4
)

// drawnLand is a land in view.
type drawnLand struct {
	*places.Land
	shape plot.Shape
}

// mapped draws a map in r, each land filled as fill says; it answers those in view.
func (s *sheet) mapped(r image.Rectangle, of application.MapChart, border float32, fill func(code string) color.RGBA) []drawnLand {
	view := of.Box()
	var lands []drawnLand
	for i := range of.Lands {
		if l := &of.Lands[i]; view.Meets(l.Box) {
			lands = append(lands, drawnLand{Land: l})
		}
	}
	canvas.Together(len(lands), func(i int) { lands[i].shape = plot.Trace(of.Rings, lands[i].Rings, of.Frame, r.Min) })
	bands := plot.Bands(s.Img, r)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		for _, l := range lands {
			b.Fill(l.shape, fill(l.Code), image.Rectangle{})
			b.Outline(l.shape, border)
		}
		b.Paint(theme.Black)
	})
	s.Outline(r, mapEdge, theme.Black)
	return lands
}

// counted draws a map of the world with the countries filled by how many cheeses are from
// each (FR-040).
func (s *sheet) counted(r image.Rectangle, of application.MapChart, border float32) []drawnLand {
	return s.mapped(r, of, border, func(code string) color.RGBA { return theme.Counted(of.Counts[code]) })
}

// numbered writes each number on its country, the most first, where there is room for it
// clear of the others and of what is taken.
func (s *sheet) numbered(r image.Rectangle, of application.MapChart, lands []drawnLand, taken ...image.Rectangle) {
	const px, least, inside = atlas.KeyPx, 36, 6 // least is how wide a country with a number is
	lands = slices.DeleteFunc(lands, func(l drawnLand) bool { return of.Counts[l.Code] == 0 })
	slices.SortStableFunc(lands, func(a, b drawnLand) int { return cmp.Compare(of.Counts[b.Code], of.Counts[a.Code]) })
	n := plot.Names{Canvas: s.Canvas, Room: r.Inset(inside), Sizes: []int{px}, Taken: taken}
	at := make([]plot.Run, len(lands))
	canvas.Together(len(lands), func(i int) { at[i] = middle(lands[i].shape, r.Inset(inside)) })
	for i, l := range lands {
		if at[i].Width() >= least {
			n.Write(said(of.Counts[l.Code]), at[i])
		}
	}
}

// part draws the line round a part of a map with its label over it; it answers what they take
// of the map.
func (s *sheet) part(r image.Rectangle, of application.MapChart, p application.MapPart) []image.Rectangle {
	const wide, up, px, inside = 4, 14, atlas.KeyPx, 4
	west, north := of.Pixel(p.NorthWest)
	east, south := of.Pixel(p.SouthEast)
	box := image.Rect(int(west), int(north), int(east), int(south)).Add(r.Min).Intersect(r.Inset(inside))
	x0, y0, x1, y1 := float64(box.Min.X), float64(box.Min.Y), float64(box.Max.X), float64(box.Max.Y)
	s.Dashed([][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}, wide, screens.Dashes{On: 14, Off: 10}, theme.Black)
	if p.Label == "" {
		return []image.Rectangle{box}
	}
	at := image.Pt((box.Min.X+box.Max.X)/2, box.Min.Y-up)
	s.Haloed(p.Label, at, px, canvas.SansBold, canvas.Middle)
	half := s.WidthOf(p.Label, px, canvas.SansBold) / 2
	return []image.Rectangle{box, image.Rect(at.X-half, at.Y-px, at.X+half, at.Y)}
}

// worldTile draws the subject's tile: Europe with its countries filled.
func (p *Painter) worldTile(s *sheet, r image.Rectangle, of application.WorldTile) {
	s.counted(r, of.On(r.Size()), farBorder)
}
