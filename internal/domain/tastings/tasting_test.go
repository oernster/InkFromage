package tastings

import (
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
)

// A tasting takes its number from the journal and keeps the rest.
func TestAsAnEntry(t *testing.T) {
	t.Parallel()
	day := dates.Date{Year: 2000, Month: time.May, Day: 4}
	got := Tasting{Cheese: "comte", Date: day}.Numbered(3)
	if got.Number() != 3 || got.On() != day || got.Cheese != "comte" {
		t.Errorf("%+v", got)
	}
}
