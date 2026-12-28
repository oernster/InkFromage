package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Day is the cheese of the day: its photograph, with what is told of it beside that or under
// it. Told is where its sentences go.
type Day struct {
	Box, Photo image.Rectangle
	// Heading, Name and Under are the lines over the sentences: X is where each starts;
	// where they stand in the Middle it is its middle.
	Heading, Name, Under atlas.Column
	Middle               bool
	Told                 atlas.Passage
}

// day places the cheese of the day: over its words where the page is wide, beside them where
// it is tall.
func (g *Geometry) day() {
	const top, tall = atlas.FrontDay, atlas.FrontTall
	const edge, foot = 20, 16 // what is round the photograph; what is under the last line
	column := func(x, room, y int) atlas.Column { return atlas.Column{X: x, Room: room, TitleY: top + y} }
	if g.Wide() {
		const w, photoDown, photoTall, inside = 640, 80, 420, 30
		box := rect(atlas.Margin, top, w, tall)
		mid, room := box.Min.X+w/2, w-edge-edge
		g.Day = Day{
			Box: box, Photo: rect(box.Min.X+edge, top+photoDown, room, photoTall), Middle: true,
			Heading: column(mid, room, 56), Name: column(mid, room, 572), Under: column(mid, room, 624),
			Told: atlas.Passage{Column: column(box.Min.X+inside, w-inside-inside, 700), Foot: box.Max.Y - foot, Px: atlas.SmallPx},
		}
		return
	}
	const boxTall, photoWide, wordsIn, inside = 560, 740, 790, 30
	box := rect(atlas.Side, top, atlas.SideRoom, boxTall)
	x, room := box.Min.X+wordsIn, box.Dx()-wordsIn-inside
	g.Day = Day{
		Box: box, Photo: rect(box.Min.X+edge, top+edge, photoWide, boxTall-edge-edge),
		Heading: column(x, room, 60), Name: column(x, room, 136), Under: column(x, room, 188),
		Told: atlas.Passage{Column: column(x, room, 250), Foot: box.Max.Y - foot, Px: atlas.KeyPx},
	}
}
