// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Grey
)

// Rated fills a rating's rounds.
var Rated = shared.Orange

// Ranked fills the bar of a cheese in a ranking.
var Ranked = shared.Orange

// A country tasted is filled with Tasted and a milk with Drunk; Stamps are the edges of the stamps in
// turn.
var (
	Tasted = shared.Orange
	Drunk  = shared.Yellow
	Stamps = [...]color.RGBA{shared.Red, shared.Blue, shared.Purple, shared.Orange, shared.Green}
)

// Layers fill the shares of 100 g of a cheese: water, fat, protein and what is left.
var Layers = [...]color.RGBA{shared.Cyan, shared.Yellow, shared.Red, White}

// How many cheeses are from a country: a few, some or many.
var (
	Few  = shared.Yellow
	Some = shared.Orange
	Many = shared.Red
)

// Dated is a moment on the line of time; one with no colour is a legend.
var Dated = shared.Red

// The shapes of the microbes: round bacteria, rods, the cells of a yeast and the spores of a
// mould.
var (
	Rounds  = shared.Green
	Rods    = shared.Orange
	Budding = shared.Yellow
	Spores  = shared.Blue
)
