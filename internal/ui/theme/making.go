package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// What the drawings of the making are filled with. Each is told by its shape or a label too.
var (
	Curd       = shared.White
	Paste      = shared.Yellow // of a cheese
	Fat        = shared.Yellow
	Whey       = shared.Yellow
	Ripe       = shared.Orange // an older cheese and a washed rind
	Air        = shared.Cyan
	Water      = shared.Cyan
	Gel        = shared.Cyan
	Acid       = shared.Red
	Flame      = shared.Red
	Freed      = shared.Red // a fatty acid set free
	Enzyme     = shared.Green
	Casein     = shared.Blue
	Mould      = shared.Blue
	Brine      = shared.Blue
	Protein    = shared.Purple
	Membrane   = shared.Purple
	Salt       = shared.White
	Tool       = shared.Grey
	GreyRind   = shared.Grey
	ChartGrid  = shared.Line
	SeveralHue = [4]color.RGBA{shared.Blue, shared.Green, shared.Red, shared.Orange} // the lines of a chart, by their places
	FewHue     = [2]color.RGBA{shared.Red, shared.Blue}                              // those of a chart of one or two
)
