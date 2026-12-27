package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// counted draws a map of the world with the countries filled by how many cheeses are from
// each (FR-040).
func (s *sheet) counted(r image.Rectangle, of worded.MapChart, border float32) []atlas.DrawnLand {
	return s.Mapped(r, of, border, func(code string) color.RGBA { return theme.Tints.Counted(of.Counts[code]) })
}

// worldTile draws the subject's tile: Europe with its countries filled.
func (p *Painter) worldTile(s *sheet, r image.Rectangle, of application.WorldTile) {
	s.counted(r, of.On(r.Size()), atlas.FarBorder)
}
