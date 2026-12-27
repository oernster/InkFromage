package application

import (
	"remarkablepro-common/application/credits"

	"inkfromage/internal/domain/cheeses"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the world of cheese."

// Kinds of page (FR-002).
const (
	sourced  = "Sources"
	measured = "Measured"
	// schematic is of a drawing of the atlas's own.
	schematic = "Schematic"
	// yours is what the reader recorded.
	yours = "Yours"
)

const (
	// notFor ends every subject's part of About these figures (FR-054, 3.9).
	notFor = "This is a companion to explore with. It does not hold every cheese; one bought today may not match the figures here. It does not teach how to make cheese and cannot say whether one is safe to eat."
)

// Credits of the sources several subjects use, as a page's foot has them.
const (
	wiki     = credits.Wikipedia
	official = "European Union, CC BY 4.0"
)

// NotKnown stands for what no source gives (FR-005); NoPhotograph for a picture none is held of
// (FR-021).
const (
	NotKnown     = cheeses.NotKnown
	NoPhotograph = "no photograph"
)

// tile is what a subject's tile says: its name and a line under it.
type tile struct{ name, under string }

var tiles = [subjects]tile{
	Cheeses:  {"Cheeses", "493 of them, by name or choice"},
	World:    {"Atlas", "74 countries on the map"},
	Making:   {"How it is made", "from milk to a ripe wheel"},
	Microbes: {"Microbes", "what turns milk to flavour"},
	History:  {"History", "8,000 years of it"},
	Tastings: {"Tastings", "yours, written by hand"},
}

func (s Subject) String() string { return tiles[s].name }

// Under is the line under the subject's name on its tile.
func (s Subject) Under() string { return tiles[s].under }

// FrontPage is what the drawings on the front page's tiles show.
type FrontPage struct {
	Day      DayTile
	Cheeses  CheesesTile
	World    WorldTile
	Making   MakingTile
	Microbes MicrobesTile
	History  HistoryTile
	Tastings TastingsTile
}

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	return FrontPage{
		Day:     d.cheeseOfTheDay(),
		Cheeses: d.cheesesTile(), World: d.worldTile(), Making: d.makingTile(),
		Microbes: d.microbesTile(), History: d.historyTile(), Tastings: d.tastingsTile(),
	}
}
