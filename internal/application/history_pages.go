package application

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/credits"

	"inkfromage/internal/domain/past"
)

// What a moment says where its source gives nothing.
const (
	noDate     = "no date"
	noPlace    = "place not given"
	wholeWorld = "The world"
)

// PartButton is a part of the world to choose; On is the one chosen.
type PartButton struct {
	Name string
	On   bool
}

// MomentRow is a moment as a list has it. At is its place among all of them.
type MomentRow struct {
	At                 int
	Date, Label, Place string
	Legend             bool
}

// HistoryPage is the moments in their order (FR-070). Chosen is the row of the one last
// looked at.
type HistoryPage struct {
	Parts  []PartButton
	Rows   []MomentRow
	Chosen int
}

// TheHistory is that page.
func (d *Desk) TheHistory() HistoryPage {
	at := d.page.History
	page := HistoryPage{Parts: []PartButton{{wholeWorld, at.Part == ""}}}
	for _, p := range d.partsHeld() {
		page.Parts = append(page.Parts, PartButton{p.name, p.name == at.Part})
	}
	for i, m := range d.momentsIn(at.Part) {
		if m.ID == at.Moment {
			page.Chosen = i
		}
		page.Rows = append(page.Rows, d.rowOf(m))
	}
	return page
}

func (d *Desk) rowOf(m *past.Moment) MomentRow {
	return MomentRow{At: d.placeOfMoment(m), Date: dateOf(m), Label: m.Label, Place: cmp.Or(m.Place, noPlace), Legend: m.Legend}
}

// dateOf is a moment's date as its source writes it.
func dateOf(m *past.Moment) string { return cmp.Or(m.Date, noDate) }

func (d *Desk) placeOfMoment(m *past.Moment) int {
	return slices.IndexFunc(d.Past.Moments(), func(o past.Moment) bool { return o.ID == m.ID })
}

// TimeMark is a dated moment on the line; At is its place among all of them.
type TimeMark struct{ At, Year int }

// TimeLine is every dated moment by its year, the first first, between two round years.
type TimeLine struct {
	From, To int
	Marks    []TimeMark
}

func (d *Desk) timeLine() (l TimeLine) {
	const before, after = 1000, 10 // what its two ends are rounded to
	for i, m := range d.Past.Moments() {
		if m.Dated {
			l.Marks = append(l.Marks, TimeMark{i, m.Year})
		}
	}
	if len(l.Marks) == 0 {
		return l
	}
	slices.SortStableFunc(l.Marks, func(a, b TimeMark) int { return cmp.Compare(a.Year, b.Year) })
	down := func(year, to int) int { return year - ((year%to)+to)%to }
	l.From, l.To = down(l.Marks[0].Year, before), down(l.Marks[len(l.Marks)-1].Year, after)+after
	return l
}

// HistoryTile is what the subject's tile shows.
type HistoryTile struct{ Line TimeLine }

func (d *Desk) historyTile() HistoryTile { return HistoryTile{Line: d.timeLine()} }

// MomentPage is one moment (FR-072).
type MomentPage struct {
	Date, Place string
	Legend      bool
	Words       []string
	Source      string // where the words are from, in a line
	// Cheese is the name of the one it is about and Key the ID its photograph is kept
	// under; Pictured says that there is one, which Credit credits.
	Cheese, Key, Credit string
	Pictured            bool
	// Stands is said over the line. Dated says that the moment is on it, at Year.
	Stands string
	Line   TimeLine
	Dated  bool
	Year   int
	// Others are other moments, the nearest first, under the title Beside.
	Beside string
	Others []MomentRow
	// Near are those near it in time where the others are of its cheese, the nearest first.
	Near []MomentRow
	Read bool // there is an article to read
}

// TheMoment is that page.
func (d *Desk) TheMoment() MomentPage {
	m := d.moment()
	page := MomentPage{
		Date: dateOf(m), Place: cmp.Or(m.Place, noPlace), Legend: m.Legend, Words: m.Words.Sentences, Source: credits.Source(m.Words.From, "paper"),
		Line: d.timeLine(), Dated: m.Dated, Year: m.Year, Read: m.Article != "",
	}
	page.Stands = fmt.Sprintf("Where it stands among the %d dated moments held here", len(page.Line.Marks))
	if !m.Dated {
		page.Stands = fmt.Sprintf("The %d dated moments held here; this one has no date", len(page.Line.Marks))
	}
	if c := d.Cheeses.Cheese(m.Cheese); c != nil {
		page.Cheese, page.Key = c.Name, c.ID
		if page.Pictured = c.Picture != nil; page.Pictured {
			page.Credit = credits.Picture("Photograph of "+c.Name, c.Picture)
		}
	}
	d.itsOthers(&page, m)
	return page
}

// NearInTime is the title of the moments near one in time.
const NearInTime = "Near it in time"

// itsOthers are the moments of the same cheese and those near it in time; one with no date has
// the others with none.
func (d *Desk) itsOthers(page *MomentPage, m *past.Moment) {
	at, all := d.placeOfMoment(m), d.Past.Moments()
	those := func(fits func(o past.Moment) bool) (rows []MomentRow) {
		for i := range all {
			if i != at && fits(all[i]) {
				rows = append(rows, d.rowOf(&all[i]))
			}
		}
		far := func(r MomentRow) int { return max(r.At-at, at-r.At) }
		slices.SortStableFunc(rows, func(a, b MomentRow) int { return cmp.Compare(far(a), far(b)) })
		return rows
	}
	page.Beside, page.Others = "Also of "+page.Cheese, those(func(o past.Moment) bool { return m.Cheese != "" && o.Cheese == m.Cheese })
	near := those(func(o past.Moment) bool { return o.Dated == m.Dated })
	switch {
	case len(page.Others) == 0 && m.Dated:
		page.Beside, page.Others = NearInTime, near
	case len(page.Others) == 0:
		page.Beside, page.Others = "Others with no date", near
	case m.Dated:
		page.Near = near
	}
}
