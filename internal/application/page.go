package application

// Subject is a part of the atlas with a tile of its own. What is kept has its
// number, so a new one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Cheeses
	World
	Making
	Microbes
	History
	Tastings
	subjects
)

// Subjects are those with a tile on the front page, in the order of the tiles
// (FR-001).
var Subjects = []Subject{Cheeses, World, Making, Microbes, History, Tastings}

// Page is what is showing with where each subject was left since the atlas
// opened. A bookmark is one with its own subject's place alone.
type Page struct {
	Subject  Subject
	Cheeses  CheesesAt
	World    WorldAt
	Making   MakingAt
	Microbes MicrobesAt
	History  HistoryAt
	Tastings TastingsAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it.
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Cheeses:
		p.Cheeses = p.Cheeses.with(from.Cheeses)
	case World:
		p.World = from.World
	case Making:
		p.Making = from.Making
	case Microbes:
		p.Microbes = from.Microbes
	case History:
		p.History = from.History
	case Tastings:
		p.Tastings = from.Tastings
	}
	return p
}
