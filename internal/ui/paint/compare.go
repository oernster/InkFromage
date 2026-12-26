package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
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
	s.compared(of.Rows)
	rank := atlas.Button{Label: "Rank", Act: StartRanked}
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

// tabled is a size of the words of the table: from line to line and from the last line of a row
// to the first of the next.
type tabled struct{ px, step, air int }

// tables are the sizes there are; the first is the drawing's.
var tables = []tabled{{38, 48, 26}, {36, 45, 22}, {34, 42, 20}, {32, 39, 16}, {30, 36, 12}}

// compared draws the table as large as the page holds it.
func (s *sheet) compared(rows []application.ComparedRow) {
	r := s.g.Compare.Rows
	var lines []tableRow
	var as tabled
	tall := 0
	for _, as = range tables {
		lines, tall = s.tableRows(rows, as)
		if tall <= r.Dy() {
			break
		}
	}
	if tall > r.Dy() {
		s.Cut = append(s.Cut, "the table of the cheeses side by side")
	}
	y := r.Min.Y
	for i, row := range lines {
		s.Ruled(r.Min.X, r.Max.X, y)
		s.tableRow(rows[i], row, as, y)
		y += row.deep*as.step + as.air
	}
}

// tableRow is a row broken into lines: its name's and those of each cell; deep is the most
// that one of them takes.
type tableRow struct {
	name  []string
	cells [][]string
	deep  int
}

// From a column's edge to its words and from them to the next column; Unlike stands in the
// width of its sign at the end of a row's name.
const cellIn, cellOut, signWide = 12, 12, 44

func (s *sheet) tableRows(rows []application.ComparedRow, as tabled) (out []tableRow, tall int) {
	at := s.g.Compare
	for _, row := range rows {
		t := tableRow{name: s.Broken(row.Name, at.Side.Dx()-signWide, as.px, canvas.SansBold)}
		t.deep = len(t.name)
		for i, cell := range row.Cells {
			t.cells = append(t.cells, s.Parted(cell, at.Heads[i].Dx()-cellIn-cellOut, as.px, canvas.Sans))
			t.deep = max(t.deep, len(t.cells[i]))
		}
		out, tall = append(out, t), tall+t.deep*as.step+as.air
	}
	return out, tall
}

func (s *sheet) tableRow(row application.ComparedRow, t tableRow, as tabled, y int) {
	at := s.g.Compare
	y += as.step // the first baseline
	column := func(lines []string, x, room, least int, st canvas.Style) {
		for i, l := range lines {
			s.Shrunk(l, image.Pt(x, y+i*as.step), room, st, canvas.Start, as.px, least)
		}
	}
	column(t.name, at.Side.Min.X, at.Side.Dx()-signWide, atlas.LeastPx, canvas.SansBold)
	if row.Differs {
		s.Say(application.Unlike, image.Pt(at.Side.Max.X, y), as.px, canvas.SansBold, theme.Black, canvas.End)
	}
	for i, cell := range t.cells {
		r := at.Heads[i]
		column(cell, r.Min.X+cellIn, r.Dx()-cellIn-cellOut, as.px, canvas.Sans)
	}
}

// withoutPhotograph is what stands in the place of one that none is held of (FR-021); a place
// with no room for the words says none.
func (s *sheet) withoutPhotograph(r image.Rectangle) {
	const edge, wordy = 3, 230
	s.Panel(r, 0, edge, theme.White, theme.Grey)
	if r.Dx() >= wordy {
		s.Word(application.NoPhotograph, r)
		return
	}
	s.Label("none", image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(atlas.LeastPx)), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
}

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
