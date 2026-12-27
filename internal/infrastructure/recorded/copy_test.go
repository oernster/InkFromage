package recorded

import (
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/tastings"
)

// FR-091: a copy opens with no network and says each tasting with what was written of it; read
// back, gives the same tastings.
func TestACopyOfTheTastings(t *testing.T) {
	t.Parallel()
	day := dates.Date{Year: 2000, Month: time.May, Day: 4}
	of := []tastings.Tasting{{N: 2, Cheese: "comte", Date: day, Rating: 4}, {N: 1, Name: "<b>Farm</b>", Date: day}}
	written := ink.Book{Pages: []ink.Page{ink.Clean(ink.Lined).Written(ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 2, W: 3}, {X: 40, Y: 50, W: 3}}))}}
	path := filepath.Join(t.TempDir(), "copy.html")
	at, err := CopyTo(path, func(ink.Hue) color.RGBA { return color.RGBA{A: 0xff} }).Copy(application.Copying{Title: "Mine", Says: "By hand.", Tastings: []application.CopiedTasting{
		{Tasting: of[0], Called: "Comté", Rows: []atlas.Row{atlas.Plain("Rating", "4 of 5")}, Written: written}, {Tasting: of[1], Called: of[1].Name},
	}})
	if err != nil || at != path {
		t.Fatalf("written to %q, %v", at, err)
	}
	page, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Tastings(page); err != nil || !reflect.DeepEqual(got, of) {
		t.Errorf("read back %+v, %v", got, err)
	}
	seen, words := commonkit.StandsAlone(t, page)
	if seen["section"] != len(of) || seen["svg"] != 1 || seen["path"] != 1 || seen["b"] != 0 {
		t.Errorf("it has %v", seen)
	}
	for _, say := range []string{"Mine", "By hand.", "Comté", "4 of 5", of[1].Name} {
		if !strings.Contains(words, say) {
			t.Errorf("it does not say %q", say)
		}
	}
}
