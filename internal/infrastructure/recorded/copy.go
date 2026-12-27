package recorded

import (
	_ "embed"
	"image/color"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/webcopy"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

//go:embed copy.html
var page string

// Copies writes the tastings as one web page that needs nothing but itself (FR-091).
type Copies struct{ to webcopy.Copies }

// CopyTo writes them at path; inks are the colours a pen writes in.
func CopyTo(path string, inks func(ink.Hue) color.RGBA) Copies {
	return Copies{webcopy.To(path, page, tastingsFormat, inks)}
}

type copiedTasting struct {
	application.CopiedTasting
	Pages []webcopy.Drawing
}

// Copy writes a copy in place of the one before.
func (c Copies) Copy(of application.Copying) (string, error) {
	var things []copiedTasting
	var all []tastings.Tasting
	for _, t := range of.Tastings {
		things = append(things, copiedTasting{t, c.to.Pages("What was written of it", t.Written)})
		all = append(all, t.Tasting)
	}
	return c.to.Write(webcopy.Page{Title: of.Title, Says: of.Says, Things: things, State: all})
}

// Tastings reads the tastings back from the web page of a copy.
func Tastings(page []byte) ([]tastings.Tasting, error) {
	return webcopy.Read[[]tastings.Tasting](page, tastingsFormat)
}
