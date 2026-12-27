package paint

import (
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/theme"
)

// What a tap on a page of the history asks for.
const (
	OpenMoment   atlas.Act = HistoryActs + iota // the one in place At of them all
	MomentsAbout                                // the list about that one
	ChoosePart                                  // the part of the world in place At of the buttons
	MomentCheese                                // the cheese of the moment showing
)

// aboutFigures is the button to About these figures.
const aboutFigures = worded.FiguresName

// legend marks a moment that is told and not known (FR-071).
const legend = "Legend"

// History draws a page of the moments of a part of the world, the one that has the moment last
// looked at where page is less than nought (FR-070).
func (p *Painter) History(h worded.Head, of application.HistoryPage, page int) atlas.Drawn {
	const gap = 16
	s, at := p.head(h), p.g.History
	for i, r := range atlas.Grid(at.Parts, len(of.Parts), 1, gap) {
		s.Choice(r, of.Parts[i].Name, of.Parts[i].On, ChoosePart, i)
	}
	turn := atlas.PlaceIn(len(of.Rows), len(at.Rows), page, of.Chosen)
	rows := of.Rows[turn.From:turn.To]
	for i := 0; i < len(rows); i += at.Down {
		s.strung(at.Rows[i:min(i+at.Down, len(rows))])
	}
	for i, row := range rows {
		s.moment(row, at.Rows[i])
	}
	if turn.Pages > 1 {
		s.Turning(turn)
	}
	return s.Finish(h)
}

// Where the line of time stands in a row and how far down the round of a moment is on it.
const (
	lineIn    = 16
	roundDown = 36
)

// strung draws the line that the moments of a column stand on.
func (s *sheet) strung(rows []image.Rectangle) {
	const thick, up = 6, 20
	first, last := rows[0], rows[len(rows)-1]
	x := first.Min.X + lineIn
	s.Fill(image.Rect(x-thick/2, first.Min.Y+roundDown, x+thick/2, last.Max.Y-up), theme.Black)
}

// moment draws a moment in a row of the list.
func (s *sheet) moment(of application.MomentRow, r image.Rectangle) {
	const (
		dateDown, labelDown, placeDown = 48, 96, 136
		datePx, labelPx, placePx       = atlas.AsidePx, atlas.LongPx, atlas.AxisPx
		inside, radius, edge, apart    = 54, 15, 5, 20
	)
	fill := theme.Dated
	if of.Legend {
		fill = theme.White
	}
	x, mid := r.Min.X+inside, float64(r.Min.X+lineIn)
	s.Disc(mid, float64(r.Min.Y+roundDown), radius, theme.White)
	s.Disc(mid, float64(r.Min.Y+roundDown), radius, fill)
	s.Ring(mid, float64(r.Min.Y+roundDown), radius+edge/2, edge, theme.Black)
	room := r.Max.X - x
	if of.Legend {
		room -= s.legendWide() + apart
	}
	end := s.Shrunk(of.Date, image.Pt(x, r.Min.Y+dateDown), room, canvas.Sans, canvas.Start, datePx, atlas.LeastPx)
	if of.Legend {
		s.legend(image.Pt(end+apart, r.Min.Y+dateDown))
	}
	s.Shrunk(of.Label, image.Pt(x, r.Min.Y+labelDown), r.Max.X-x, canvas.SansBold, canvas.Start, labelPx, atlas.AxisPx)
	s.Shrunk(of.Place, image.Pt(x, r.Min.Y+placeDown), r.Max.X-x, canvas.Sans, canvas.Start, placePx, atlas.LeastPx)
	s.Spot(r, OpenMoment, of.At)
}

// The mark of a legend: its size and what is round it.
const (
	legendPx     = atlas.AppNamePx
	legendInside = 14
)

func (s *sheet) legendWide() int {
	return s.WidthOf(legend, legendPx, canvas.SansBold) + legendInside + legendInside
}

// legend draws the mark of one, white on black, its word on the baseline at.Y.
func (s *sheet) legend(at image.Point) {
	const up, down = 33, 11
	s.Fill(image.Rect(at.X, at.Y-up, at.X+s.legendWide(), at.Y+down), theme.Black)
	s.Say(legend, image.Pt(at.X+legendInside, at.Y), legendPx, canvas.SansBold, theme.White, canvas.Start)
}

// Moment draws one moment (FR-072). says is what came of asking for its article, empty for
// nothing.
func (p *Painter) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	const lineUnder = 80 // what is said over the line, from the foot of the words
	s, at := p.head(h), p.g.History.One
	said := saidOf(of, p.has)
	photo, words := s.set(of, said, at)
	if of.Pictured {
		s.Credited(p.photographs, atlas.Shown{Key: of.Key, Held: true}, of.Credit, photo)
	}
	s.dated(of, words.Beside)
	end := s.Flowed(said, words, largestSaid(of, s.g.Wide()), atlas.AxisPx)
	y := end + lineUnder
	if of.Pictured {
		y = max(at.Line, end+overLine)
	}
	s.standing(of, y)
	const apart = 24
	y = s.others(of.Beside, of.Others, y+tableDown)
	s.others(application.NearInTime, of.Near, y+apart)

	var buttons []atlas.Button
	if of.Cheese != "" {
		buttons = append(buttons, atlas.Button{Label: of.Cheese, Act: MomentCheese})
	}
	s.ways(buttons, of.Read, says)
	return s.Finish(h)
}

// Where the parts of a moment's page stand from its date and from what is said over its line.
const (
	placeDown = 60
	saidDown  = 136
	axisDown  = 84
	tableDown = 190
	overLine  = 62 // left free over what is said there
)

// saidOf is what a moment's source says with the source after it.
func saidOf(of application.MomentPage, has func(rune) bool) []atlas.Said {
	return []atlas.Said{{Words: atlas.Legible(strings.Join(of.Words, " "), has)}, {Words: of.Source, Aside: true}}
}

// largestSaid is the largest size of the words, less where a photograph stands over them.
func largestSaid(of application.MomentPage, wide bool) int {
	if of.Pictured && !wide {
		return atlas.LongPx
	}
	return atlas.ReadPx
}

// set answers where a moment's photograph and its words go. In portrait the photograph has what
// the words under it leave.
func (s *sheet) set(of application.MomentPage, said []atlas.Said, at layout.Moment) (photo image.Rectangle, words atlas.Flow) {
	x, w := s.g.Across()
	photo = at.Photo
	words = atlas.Flow{Beside: at.Date, Turn: photo.Max.Y, Foot: at.Line - overLine}
	switch {
	case !of.Pictured:
		const dateDown, foot = 76, 500 // the foot leaves room for the line and some moments
		words.Beside = atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + dateDown}
		words.Foot = s.g.End() - foot
	case s.g.Wide():
		const lower = 104 // a long passage may push the line down, which leaves room for one moment
		words.Under = atlas.Column{X: x, Room: w}
		words.Foot += lower
	default:
		dateDown := at.Date.TitleY
		words.Beside.TitleY = 0
		tall := s.FlowEnd(said, words, largestSaid(of, false))
		photo.Max.Y = min(photo.Max.Y, words.Foot-tall-saidDown-dateDown)
		words.Beside.TitleY = photo.Max.Y + dateDown
	}
	words.Beside.TitleY += saidDown
	return photo, words
}

// dated draws a moment's date and its place over the words at c.
func (s *sheet) dated(of application.MomentPage, c atlas.Column) {
	const datePx, leastPx, apart = 72, atlas.FigurePx, 26
	y, room := c.TitleY-saidDown, c.Room
	if of.Legend {
		room -= s.legendWide() + apart
	}
	end := s.Shrunk(of.Date, image.Pt(c.X, y), room, canvas.SerifBold, canvas.Start, datePx, leastPx)
	if of.Legend {
		s.legend(image.Pt(end+apart, y))
	}
	s.Shrunk(of.Place, image.Pt(c.X, y+placeDown), c.Room, canvas.Sans, canvas.Start, atlas.LabelPx, atlas.AxisPx)
}

// standing draws the line of time under what is said of it at the baseline y with this moment
// pointed to. A tap on a mark opens its moment; where many stand it opens the list there.
func (s *sheet) standing(of application.MomentPage, y int) {
	const inside, hintPx, apart = 10, atlas.LeastPx, 40
	x, w := s.g.Across()
	end := s.Label(of.Stands, image.Pt(x, y), w, atlas.KeyPx, canvas.SansBold, canvas.Start)
	axis := s.timeLine(of.Line, image.Pt(x+inside, y+axisDown), w-inside-inside)
	const hint = "Tap a mark for its moment"
	if room := x + w - end - apart; s.WidthOf(hint, hintPx, canvas.Sans) <= room {
		s.Label(hint, image.Pt(x+w, y), room, hintPx, canvas.Sans, canvas.End)
	}
	if of.Dated {
		const over, tall, half = 40, 26, 16
		at, tip := float64(axis.At(of.Year)), float64(axis.Y-over)
		s.Polygon([][2]float64{{at, tip}, {at - half, tip - tall}, {at + half, tip - tall}}, theme.Black)
	}
	years := make([]int, len(of.Line.Marks))
	for i, m := range of.Line.Marks {
		years[i] = m.Year
	}
	for _, r := range axis.Reaches(years) {
		act := OpenMoment
		if r.Crowd {
			act = MomentsAbout
		}
		s.Spot(r.Box, act, of.Line.Marks[r.Of].At)
	}
}

// timeLine draws every dated moment on a line from at, room long.
func (s *sheet) timeLine(of application.TimeLine, at image.Point, room int) atlas.Axis {
	const thick, up, tick, wordDown, wordPx, apart = 5, 34, 16, 54, atlas.AppNamePx, 14
	axis := atlas.Axis{X: at.X, Room: room, Y: at.Y, From: of.From, To: of.To}
	upright := func(x, from, to int, bar bool) {
		col := theme.Black
		if bar {
			col = theme.Dated
		}
		s.Fill(image.Rect(x-thick/2, from, x-thick/2+thick, to), col)
	}
	for _, m := range of.Marks {
		upright(axis.At(m.Year), at.Y-up, at.Y, true)
	}
	s.Fill(image.Rect(at.X, at.Y-thick/2, at.X+room, at.Y-thick/2+thick), theme.Black)
	free := at.X - apart // where the next words may start
	for _, sign := range []struct {
		year  int
		words string
	}{{-6000, "6000 BC"}, {-3000, "3000 BC"}, {1, "AD 1"}, {2000, "2000"}} {
		if sign.year < of.From || sign.year > of.To {
			continue
		}
		x, wide := axis.At(sign.year), s.WidthOf(sign.words, wordPx, canvas.Sans)
		upright(x, at.Y, at.Y+tick, false)
		from := max(at.X, min(x-wide/2, at.X+room-wide))
		if from >= free {
			free = s.Label(sign.words, image.Pt(from, at.Y+wordDown), wide, wordPx, canvas.Sans, canvas.Start) + apart
		}
	}
	return axis
}

// others draws other moments under a title from y down: the nearest that have room over the foot
// of the page, in their order. It answers where they end.
func (s *sheet) others(title string, of []application.MomentRow, y int) int {
	const (
		tall, down, px, inside = 78, 54, atlas.SmallPx, 6
		apart, widest          = 40, 700
	)
	x, w := s.g.Across()
	rows := slices.Clone(of[:min(len(of), max(0, s.g.End()-y-atlas.HeadBar)/tall)])
	if len(rows) == 0 {
		return y
	}
	slices.SortFunc(rows, func(a, b application.MomentRow) int { return a.At - b.At })
	s.Barred(image.Rect(x, y, x+w, y+atlas.HeadBar), title)
	y += atlas.HeadBar
	dates := 0
	for _, r := range rows {
		dates = max(dates, min(widest, s.WidthOf(r.Date, px, canvas.Sans)))
	}
	for _, r := range rows {
		s.Shrunk(r.Date, image.Pt(x+inside, y+down), dates, canvas.Sans, canvas.Start, px, atlas.LeastPx)
		from, room := x+inside+dates+apart, w-inside-dates-apart
		if r.Legend {
			room -= apart + s.legendWide()
		}
		end := s.Shrunk(r.Label, image.Pt(from, y+down), room, canvas.SansBold, canvas.Start, px, atlas.LeastPx)
		if r.Legend {
			s.legend(image.Pt(end+apart/2, y+down))
		}
		s.Spot(image.Rect(x, y, x+w, y+tall), OpenMoment, r.At)
		y += tall
		s.Ruled(x, x+w, y-1)
	}
	return y
}

// historyTile draws the line of time on the subject's tile.
func (p *Painter) historyTile(s *sheet, r image.Rectangle, of application.HistoryTile) {
	const inside, down = 10, 55 // hundredths of the drawing over the line
	s.timeLine(of.Line, image.Pt(r.Min.X+inside, r.Min.Y+r.Dy()*down/100), r.Dx()-inside-inside)
}
