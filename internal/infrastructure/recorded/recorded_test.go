package recorded

import (
	"reflect"
	"testing"

	commonkit "remarkablepro-common/testkit"

	"inkfromage/internal/domain/tastings"
)

// FR-034, FR-082: what is recorded is there after a restart; a folder with nothing in it has none.
func TestWhatIsRecordedIsKept(t *testing.T) {
	t.Parallel()
	in := t.TempDir()
	own := In(in, &commonkit.Log{})
	if got, err := own.Tastings.Read(); len(got) != 0 || err != nil {
		t.Errorf("tastings of nothing: %v, %v", got, err)
	}
	if got, err := own.ToTry.Read(); len(got) != 0 || err != nil {
		t.Errorf("marks of nothing: %v, %v", got, err)
	}
	of, marks := []tastings.Tasting{{N: 1, Cheese: "comte", Date: own.Today()}}, []string{"comte"}
	if err := own.Tastings.Write(of); err != nil {
		t.Fatal(err)
	}
	if err := own.ToTry.Write(marks); err != nil {
		t.Fatal(err)
	}
	again := In(in, &commonkit.Log{})
	if got, err := again.Tastings.Read(); !reflect.DeepEqual(got, of) || err != nil {
		t.Errorf("tastings: %v, %v", got, err)
	}
	if got, err := again.ToTry.Read(); !reflect.DeepEqual(got, marks) || err != nil {
		t.Errorf("marks: %v, %v", got, err)
	}
}
