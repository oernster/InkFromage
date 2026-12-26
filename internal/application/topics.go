package application

import "remarkablepro-common/application/atlas"

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := plainTopic{d, s}
	switch s {
	case Cheeses:
		return cheesesTopic{rest}
	case World:
		return worldTopic{rest}
	case Making:
		return makingTopic{rest}
	case Microbes:
		return microbesTopic{rest}
	case History:
		return historyTopic{rest}
	case Tastings:
		return tastingsTopic{rest}
	}
	return nil
}

// plainTopic answers for a subject what its own topic does not: a page about nothing alone,
// with no article.
type plainTopic struct {
	*Desk
	of Subject
}

func (t plainTopic) Heading() string { return t.of.String() }
func (t plainTopic) Reading() string { return "" }
func (t plainTopic) Called() string  { return t.of.String() }

func (t plainTopic) Matter() (atlas.Thing, bool)     { return atlas.Thing{}, false }
func (t plainTopic) Entries() []atlas.Findable[Page] { return nil }

// Step has nowhere to go from a page that has none beside it.
func (t plainTopic) Step(int) {}
