package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// Here fills the country a map is of; Marked a mark on it.
var (
	Here   = shared.Yellow
	Marked = shared.Red
)

// Tint is a step of how many cheeses are from a country, from Least up to the next step.
type Tint struct {
	Least int
	Col   color.RGBA
	Words string
}

// Tints are the steps, the least first; the last is of a country with none.
var Tints = []Tint{{1, Few, "1 or 2"}, {3, Some, "3 to 9"}, {10, Many, "10 or more"}, {0, White, "none here"}}

// Counted is the colour of a country with n cheeses.
func Counted(n int) color.RGBA {
	col := White
	for _, t := range Tints {
		if t.Least > 0 && n >= t.Least {
			col = t.Col
		}
	}
	return col
}
