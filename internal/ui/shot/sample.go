package shot

import (
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/scrawl"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

// tasted are the tastings of the sample, the latest first: how many days before its day, of what
// and with what words by hand.
var tasted = []struct {
	before int
	cheese string // empty for one that is not in the atlas
	rating int
	words  []string // a line each, the third in red
}{
	{0, "roquefort", 5, []string{"Salty, sharp, creamy", "veins all the way to the rind", "best with pear and walnuts"}},
	{2, "comte", 4, []string{"nutty and sweet"}},
	{5, "epoisses", 3, []string{"smells of the farm"}},
	{7, "roquefort", 4, []string{"best with pear"}},
	{14, "manchego", 4, []string{"firm, a little oily"}},
	{21, "", tastings.Unrated, []string{"from the market"}},
}

// Sample is what a reader might have recorded: nobody's own, for the pictures of the screens.
func Sample() application.Own {
	day := dates.Date{Year: 2026, Month: time.December, Day: 26}
	of, written := kept[tastings.Tasting]{}, books{}
	for i, t := range tasted {
		n := len(tasted) - i
		of = append(of, tastings.Tasting{N: n, Cheese: t.cheese, Date: day.AddDays(-t.before), Rating: t.rating})
		written[n] = byHand(t.words)
	}
	return application.Own{
		Tastings: of, Books: written, ToTry: kept[string]{"cabrales", "sulguni", "oaxaca", "gruyere"},
		Copier: nowhere{}, Today: func() dates.Date { return day },
	}
}

// byHand is a notebook with words on the lines of its first page.
func byHand(words []string) (b ink.Book) {
	const left, first, line, third = 70, 180, 92, 2
	n := notebook.NewKit(nil, func(notebook.Tools) {}, nil).Open("", notebook.Place{
		Read:  func() (ink.Book, error) { return ink.Book{}, nil },
		Write: func(kept ink.Book) error { b = kept; return nil },
	})
	for i, w := range words {
		if i == third {
			n.Take(n.Tools().WithHue(ink.Red))
		}
		scrawl.Says(n, w, left, float64(first+i*line))
	}
	n.Saved(n.Saving()())
	return b
}

// kept answers what it holds and keeps nothing.
type kept[E any] []E

func (k kept[E]) Read() ([]E, error) { return k, nil }
func (kept[E]) Write([]E) error      { return nil }

// nowhere says where a copy would be on the tablet and writes none.
type nowhere struct{}

func (nowhere) Copy(application.Copying) (string, error) {
	return "/home/root/inkfromage-tastings.html", nil
}

// books are the notebooks of the sample, by the numbers of its tastings.
type books map[int]ink.Book

func (b books) Read(n int) (ink.Book, error) { return b[n], nil }
func (books) Write(int, ink.Book) error      { return nil }
func (books) Remove(int) error               { return nil }
func (b books) Highest() (most int) {
	for n := range b {
		most = max(most, n)
	}
	return most
}
