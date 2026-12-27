package theme

import (
	shared "remarkablepro-common/ui/theme"
)

// Here fills the country a map is of; Marked a mark on it.
var (
	Here   = shared.Yellow
	Marked = shared.Red
)

// Tints are the steps, the least first; the last is of a country with none.
var Tints = shared.Tints{{Least: 1, Col: Few, Words: "1 or 2"}, {Least: 3, Col: Some, Words: "3 to 9"}, {Least: 10, Col: Many, Words: "10 or more"}, {Col: White, Words: "none here"}}
