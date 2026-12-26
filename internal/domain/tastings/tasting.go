// Package tastings is what the reader records of the cheeses they have tasted.
package tastings

import "remarkablepro-common/domain/dates"

// Best is the highest rating; Unrated stands for none.
const (
	Best    = 5
	Unrated = 0
)

// Tasting is one of a cheese on a day, with a notebook of its own by its number. Cheese is the
// ID of one of the atlas, empty for another, which may have a Name the reader typed.
type Tasting struct {
	N      int
	Cheese string `json:",omitempty"`
	Name   string `json:",omitempty"`
	Date   dates.Date
	Rating int `json:",omitempty"`
}

// Number, Numbered and On are what the shared journal asks of its entries.
func (t Tasting) Number() int            { return t.N }
func (t Tasting) Numbered(n int) Tasting { t.N = n; return t }
func (t Tasting) On() dates.Date         { return t.Date }
