package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
)

// What a tap on the cheeses side by side, the ranking or the cheese of the day asks for.
const (
	TapCompared   = CompareActs + iota // the one in this place
	AddCompared                        // one more
	ChangeOne                          // which one another takes the place of
	TakeOneOut                         // which one goes
	BackToCompare                      // out of a question
	PickCompared                       // the cheese's place in the atlas
	StartRanked
	RankBy     // the figure
	TurnRanked // the other end first
	SeeRanked  // the cheese's place in the atlas
	SeeDay     // the same
	// Those of the foods of a cheese and of the ranking of a table of them.
	MoreFoods
	RankInside
	RankByPart   // its place among the choices
	OtherRanking // beside the heading
)

// Compare draws the cheeses side by side (FR-032).
func (p *Painter) Compare(h worded.Head, of application.ComparePage) atlas.Drawn {
	const inside = 10
	s, at := p.head(h), p.g.Compare
	shown := make([]atlas.Shown, len(of.Of))
	for i, c := range of.Of {
		r := at.Heads[i]
		shown[i] = atlas.Shown{Key: c.ID, Held: c.Held, Box: image.Rect(r.Min.X+inside, r.Min.Y, r.Max.X-inside, r.Min.Y+at.Photo), Otherwise: s.withoutPhotograph}
	}
	s.Photographs(p.photographs, false, false, shown...)
	for i, c := range of.Of {
		r := at.Heads[i]
		s.InTwo(c.Name, image.Pt(r.Min.X+r.Dx()/2, at.NameY-screens.LabelDrop(namedPx)), r.Dx()-inside-inside, namedPx, canvas.SansBold, canvas.Middle)
		s.Spot(r, TapCompared, i)
	}
	if of.More && of.Asks == "" {
		const across, tall = 20, 130
		r := at.Heads[len(of.Of)]
		mid := r.Min.Y + at.Photo/2
		s.Choice(image.Rect(r.Min.X+across, mid-tall/2, r.Max.X-across, mid+tall/2), "Add a cheese", false, AddCompared, 0)
	}
	s.besideHeads(of)
	s.Compared(of.Rows, atlas.Table{Names: s.g.Compare.Side, Columns: s.g.Compare.Heads, Rows: s.g.Compare.Rows})
	rank := atlas.Button{Label: "Sort", Act: StartRanked}
	change, out := atlas.Button{Label: "Change a cheese", Act: ChangeOne}, atlas.Button{Label: "Take one out", Act: TakeOneOut}
	switch {
	case of.Asks != "":
		s.Pressed(s.g.Along(1), atlas.Button{Label: screens.BackLabel, Act: BackToCompare})
	case of.Fewer:
		s.Pressed(s.g.Along(3), change, out, rank)
	default:
		s.Pressed(s.g.Along(2), change, rank)
	}
	return s.Finish(h)
}

// namedPx is the size of the names over the cheeses side by side.
const namedPx = 48

// besideHeads is what stands left of the photographs: the question asked, else what the marks
// of the page mean.
func (s *sheet) besideHeads(of application.ComparePage) {
	const right, down = 24, 44
	r := s.g.Compare.Side
	at := atlas.Passage{Column: atlas.Column{X: r.Min.X, Room: r.Dx() - right, TitleY: r.Min.Y + down}, Foot: r.Max.Y, Px: atlas.AxisPx}
	if of.Asks == "" {
		s.Passages([]string{of.Key}, 1, at)
		return
	}
	for i, l := range s.Broken(of.Asks, at.Room, atlas.LongPx, canvas.SansBold) {
		s.Label(l, image.Pt(at.X, at.TitleY+i*atlas.LongStep), at.Room, atlas.LongPx, canvas.SansBold, canvas.Start)
	}
}

// withoutPhotograph is what stands in the place of one that none is held of (FR-021).
func (s *sheet) withoutPhotograph(r image.Rectangle) { s.Without(application.NoPhotograph, "none", r) }

// Pick draws the names of all cheeses, one of which is asked for.
func (p *Painter) Pick(h worded.Head, of application.PickPage) atlas.Drawn {
	s, at := p.head(h), p.g.Compare.Pick
	s.Shrunk(of.Asks, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, canvas.SansBold, canvas.Start, atlas.FigurePx, atlas.LeastPx)
	turn := atlas.PlaceIn(len(of.Of), len(at.Names), of.Page, 0)
	for i, l := range of.Letters {
		s.Choice(at.Letters[i], l.Letter, false, atlas.Turn, l.First/len(at.Names))
	}
	for i, c := range of.Of[turn.From:turn.To] {
		s.Choice(at.Names[i], c.Name, false, PickCompared, c.At)
	}
	s.Turning(turn, atlas.Button{Label: screens.BackLabel, Act: BackToCompare})
	return s.Finish(h)
}
