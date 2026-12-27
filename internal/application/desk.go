// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left and the words and figures of each
// page, ready to be drawn. The bookmarks, the notes and the search are the shared
// atlas's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/ink"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/foods"
	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
	"inkfromage/internal/domain/past"
	"inkfromage/internal/domain/places"
	"inkfromage/internal/domain/tastings"
)

// Sources are what the pages show.
type Sources struct {
	Cheeses  *cheeses.Atlas
	Places   *places.Atlas
	Path     *making.Path
	Microbes *microbes.All
	Past     *past.Line
	Foods    *foods.All
	Outlines *countries.Outlines
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page Page

	own      Own
	log      logging.Logger
	tastings *journal.Journal[tastings.Tasting]
	toTry    []string             // the IDs of the cheeses to try, the latest first
	written  map[int][]ink.Stroke // what was read of the tastings' notebooks, by their numbers
	back     Page                 // where the tasting showing was opened from
	copied   copied
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own, log: log, written: map[int][]ink.Stroke{}}
	d.openOwn()
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk,
// which shows the page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}
