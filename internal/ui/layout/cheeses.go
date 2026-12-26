package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Cheeses is where the parts of the pages of the cheeses sit. List is the cards of a page of
// them, Noted those of a page that says over its buttons what they are chosen by, in Said.
type Cheeses struct {
	List, Noted []CheeseCard
	Said        atlas.Column
	Choose      Choose
	One         OneCheese
	Figures     []atlas.Column
	None        atlas.Column // where it is said that no cheese fits
}

// CheeseCard is one: its photograph over the middle of its name and the baseline under that.
type CheeseCard struct {
	Box, Photo   image.Rectangle
	NameY, LineY int
}

// Choose is where what the list is chosen by sits. Countries is a page of all of them.
type Choose struct {
	Milk, Texture, Protected, Yours, Country Options
	Words                                    atlas.Column
	Countries                                Options
}

// Options are the places of some choices under their heading.
type Options struct {
	Bar image.Rectangle
	Of  []image.Rectangle
}

// OneCheese is where the parts of a cheese's page sit. Mark is the button to try it, under the
// words over it where it has no place; Note a line under the figures and Words what is under
// that, down to the ways to other pages.
type OneCheese struct {
	Photo  image.Rectangle
	Title  atlas.Column
	Mark   image.Rectangle
	Facts  atlas.Passage // Foot is the lowest a figure reaches
	Step   int
	NoteY  int // nought where it is under the last figure
	Words  atlas.Passage
	AlsoY  int
	Also   []image.Rectangle
	Beside atlas.Column // beside "See also", for what could not be done
}

func (g *Geometry) cheeses() {
	c := &g.Cheeses
	const noneDown = 300
	c.None = atlas.Column{X: atlas.Side, Room: g.Width - atlas.Side - atlas.Side, TitleY: noneDown}
	c.list(g)
	c.Choose.place(g)
	c.One.place(g)
	x, w := g.Across()
	const barDown = 12 // how far under a column's top the heading stands
	columns := 1
	if g.Wide() {
		columns = 2
	}
	c.Figures = atlas.Columned(image.Rect(x, atlas.PageTop-barDown, x+w, g.End()), columns)
}

func (c *Cheeses) list(g *Geometry) {
	const (
		apart               = 16
		inside, words       = 10, 116  // of a card: round its photograph and under that
		nameUp, lineUp      = 82, 22   // from the foot of a card
		wideNoted, tallNote = 100, 144 // what the words take
		sayDown             = 46
	)
	across, down, noted := 4, 3, wideNoted
	if !g.Wide() {
		across, down, noted = 3, 4, tallNote
	}
	x, w := g.Across()
	cards := func(foot int) (out []CheeseCard) {
		for _, box := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, foot), across, down, apart) {
			photo := box.Inset(inside)
			photo.Max.Y = box.Max.Y - words
			out = append(out, CheeseCard{Box: box, Photo: photo, NameY: box.Max.Y - nameUp, LineY: box.Max.Y - lineUp})
		}
		return out
	}
	c.List, c.Noted = cards(g.End()), cards(g.End()-noted)
	c.Said = atlas.Column{X: x, Room: w, TitleY: g.End() - noted + sayDown}
}

// The sizes of the choices.
const (
	optionH, optionGap = 84, 14
	optionSets         = 8 // from the foot of some choices to the next heading
)

// options are so many rows of them from the top of a box.
func options(x, y, w, across, rows int) Options {
	return Options{
		Bar: rect(x, y, w, atlas.HeadBar),
		Of:  atlas.Grid(rect(x, y+atlas.HeadBar+optionGap, w, rows*(optionH+optionGap)-optionGap), across, rows, optionGap),
	}
}

// foot is where what stands under some choices starts.
func (o Options) foot() int { return o.Of[len(o.Of)-1].Max.Y + optionGap + optionSets }

func (c *Choose) place(g *Geometry) {
	const (
		three, two     = 3, 2
		leftW, rightX  = 1010, 1070 // in landscape
		rightW         = 1050
		wideRows       = 10 // of countries
		tallRows       = 8
		halfW, secondX = 743, 817 // in portrait
		wordsDown      = 40
	)
	x, w := g.Across()
	if g.Wide() {
		w = leftW
	}
	c.Milk = options(x, atlas.PageTop, w, three, two)
	c.Texture = options(x, c.Milk.foot(), w, three, two)
	y := c.Texture.foot()
	if g.Wide() {
		c.Protected = options(x, y, w, two, 1)
		c.Yours = options(x, c.Protected.foot(), w, two, 1)
		c.Country = options(rightX, atlas.PageTop, rightW, two, wideRows)
		c.Words = atlas.Column{X: x, Room: w, TitleY: c.Yours.foot() + wordsDown}
	} else {
		c.Protected = options(x, y, halfW, two, 1)
		c.Yours = options(secondX, y, halfW, two, 1)
		c.Country = options(x, c.Yours.foot(), w, three, tallRows)
		c.Words = atlas.Column{X: x, Room: w, TitleY: c.Country.foot() + wordsDown}
	}
	x, w = g.Across()
	across := three
	if g.Wide() {
		across++
	}
	room := g.End() - atlas.PageTop - atlas.HeadBar
	c.Countries = options(x, atlas.PageTop, w, across, room/(optionH+optionGap))
}

func (o *OneCheese) place(g *Geometry) {
	const (
		linkH, linkUp, headUp = 84, 90, 106 // from the end of the page
		alsoRoom, foot        = 230, 172    // foot is from the end to the last of the words
		step                  = 72
		ways                  = 3
	)
	x, w := g.Across()
	o.Step, o.AlsoY = step, g.End()-headUp
	o.Also = atlas.Grid(rect(x, g.End()-linkUp, w, linkH), ways, 1, optionGap)
	o.Beside = atlas.Column{X: x + alsoRoom, Room: w - alsoRoom, TitleY: o.AlsoY}
	o.Words = atlas.Passage{Column: atlas.Column{X: x, Room: w}, Foot: g.End() - foot, Px: atlas.LabelPx}
	if g.Wide() {
		o.Photo = rect(x, atlas.PageTop, 900, 610)
		o.Title = atlas.Column{X: 980, Room: 800, TitleY: 206}
		o.Mark = rect(1800, 154, 320, optionH)
		o.Facts = atlas.Passage{Column: atlas.Column{X: 980, Room: 1140, TitleY: 290}, Foot: 756, Px: atlas.LabelPx}
		o.NoteY = 804
		return
	}
	o.Photo = rect(x, atlas.PageTop, 860, 580)
	o.Title = atlas.Column{X: 950, Room: 610, TitleY: 206}
	o.Mark = rect(950, 0, 610, 90)
	o.Facts = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: 800}, Foot: 1300, Px: atlas.LabelPx}
}
