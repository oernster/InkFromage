// Package testkit holds what the atlas's tests share: what is built in, read once, with places
// for what the reader records. Only test files may import it; the structural guard refuses it
// anywhere else.
package testkit

import (
	"image"
	"sync"
	"time"

	"remarkablepro-common/domain/dates"
	commonkit "remarkablepro-common/testkit"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
	"inkfromage/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	all, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return application.Sources(all)
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Own is what the reader records, kept in memory.
type Own struct {
	Tastings *commonkit.Kept[[]tastings.Tasting]
	Books    *commonkit.Numbered
	ToTry    *commonkit.Kept[[]string]
	Day      dates.Date
}

// NewOwn is one with nothing recorded.
func NewOwn() *Own {
	return &Own{Tastings: &commonkit.Kept[[]tastings.Tasting]{}, Books: &commonkit.Numbered{}, ToTry: &commonkit.Kept[[]string]{}, Day: Today}
}

// Kept is it as the desk is given it.
func (o *Own) Kept() application.Own {
	return application.Own{Tastings: o.Tastings, Books: o.Books, ToTry: o.ToTry, Today: func() dates.Date { return o.Day }}
}

// Picture stands for a photograph: a plain grey one, so that a photograph changed or added
// changes no golden image.
func Picture(string, bool) (image.Image, error) {
	const wide, tall, grey = 400, 300, 0xc0
	img := image.NewGray(image.Rect(0, 0, wide, tall))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	return img, nil
}
