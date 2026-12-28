package main

import (
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkfromage"
	"inkfromage/internal/ui/shot"
	"inkfromage/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003, NFR-COLOUR-004).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkfromage.Manifest, inkfromage.Logo)
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(testkit.Sources(), shot.Sample(), about, atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	commonkit.Goldens(t, shots)
}
