package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"

	"inkfromage/internal/domain/tastings"
)

// Copier writes a copy of the tastings as one web page and answers where it is.
type Copier interface {
	Copy(of Copying) (path string, err error)
}

// Copying is what a copy holds. Says is what stands under its title.
type Copying struct {
	Title, Says string
	Tastings    []CopiedTasting
}

// CopiedTasting is one with the name of its cheese, what is told of it and what was written.
type CopiedTasting struct {
	Tasting tastings.Tasting
	Called  string
	Rows    []atlas.Row
	Written ink.Book
}

// copied is what came of a copy: how many tastings are in it, how many of those without their
// handwriting and where it is.
type copied struct {
	tastings, short int
	path            string
}

const notCopied = "Copy not written. Your tastings are unchanged."

// CopyTastings writes a copy (FR-091) and goes to the page that says where it is. Where it cannot be
// written it goes to the list; note says so (FR-096).
func (d *Desk) CopyTastings() (note string) {
	of := Copying{Title: "My tastings", Says: "The dates, the ratings and the handwriting are the taster's own."}
	short := 0
	for _, t := range d.tastings.Entries() {
		one := CopiedTasting{Tasting: t, Called: d.called(t), Rows: []atlas.Row{atlas.Plain("Tasted", t.Date.Format(dayForm)), atlas.Plain("Rating", NoRating)}}
		if t.Rating > tastings.Unrated {
			one.Rows[1] = atlas.Plain("Rating", fmt.Sprintf("%d of %d", t.Rating, tastings.Best))
		}
		var err error
		if one.Written, err = d.own.Books.Read(t.N); err != nil {
			d.log.Printf("reading a tasting's notebook: %v", err)
			short++
		}
		of.Tastings = append(of.Tastings, one)
	}
	d.page.Subject, d.page.Tastings.View = Tastings, AllTastings
	path, err := d.own.Copier.Copy(of)
	if err != nil {
		d.log.Printf("copying the tastings: %v", err)
		return notCopied
	}
	d.copied = copied{len(of.Tastings), short, path}
	d.page.Tastings.View = CopiedTastings
	return ""
}

// TheCopied is the page that says where the copy is.
func (d *Desk) TheCopied() atlas.Copied {
	page := atlas.Copied{Title: "Your tastings are copied", Where: "All " + many(d.copied.tastings, "tasting") + " are in one file on this tablet:", Path: d.copied.path,
		Says: atlas.CopySays("InkFromage", "every date and rating and your handwriting as you wrote it", "Your tastings themselves stay as they are.")}
	if d.copied.tastings == 1 {
		page.Where = "Your tasting is in a file on this tablet:"
	}
	if n := d.copied.short; n > 0 {
		page.Short = "The handwriting of " + many(n, "tasting") + " could not be read. It is not in the file."
	}
	return page
}
