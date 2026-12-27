// Package past is the moments of cheese's history, each dated as its source writes it.
package past

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Moment is one of them. Date is as its source has it and Year where it stands among the
// others, before our era below 0; a moment with no date has Dated false.
type Moment struct {
	ID, Label, Date, Place string
	Year                   int
	Dated                  bool
	Continent              string
	Legend                 bool // told as one or known to be untrue (FR-071)
	Words                  cited.Words
	Article                string // what Read about it opens; empty where its source is none
	Cheese                 string // the ID of the one it is about; empty for none
}

// Line is the moments in their order, those with no date last.
type Line struct{ of *keyed.List[Moment] }

// New is a line of moments.
func New(all []Moment) *Line {
	return &Line{keyed.New(all, func(of *Moment) string { return of.ID })}
}

// Moments are all of them in their order. They are the line's own.
func (l *Line) Moments() []Moment { return l.of.All() }

// Moment is that of an ID; nil for none.
func (l *Line) Moment(id string) *Moment { return l.of.One(id) }
