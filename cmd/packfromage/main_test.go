package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/infrastructure/sources"
)

const (
	aPaper    = "https://pmc.ncbi.nlm.nih.gov/articles/PMC1/"
	aDocument = "https://example.com/document"
	aPDF      = "https://example.com/file.pdf"
	aPicture  = "https://example.com/brie.jpg"
)

// bench is a packer of a small list, written as the files of the data are. Each plant is a pair
// of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	at, err := sources.Paper(aPaper)
	if err != nil {
		t.Fatal(err)
	}
	has := sourcekit.Site{Article: shared.Page{Title: "Brie", Plain: "Brieissoft."}, At: map[string]string{at: "<p>Salt is stirred in.</p>", aDocument: "<p>at least 45 %</p>", aPDF: "%PDF", aPicture: shot}}
	sum := func(link string) string { return pinned.Sum([]byte(has.At[link])) }
	list := strings.NewReplacer(append(plant, "SHOT", sum(aPicture), "DOCUMENT", sum(aDocument), "FILE", sum(aPDF))...).Replace(`[{"ID": "brie", "Name": "Brie",
"Article": "Brie", "Revision": 7, "Words": [["Brie is soft."], [], [], [], []],
"Names": [{"Document": {"Address": "` + aDocument + `", "Sum": "DOCUMENT"}, "Figures": [{"Phrase": "at least 45 %"}]},
{"Document": {"Address": "` + aPDF + `", "Sum": "FILE"}, "Figures": [{"Phrase": "unread"}]}],
"Picture": {"File": "Brie.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`)
	steps := strings.NewReplacer(append(plant, "", "")...).Replace(`[{"ID": "salt", "Words": [{"Sentences": ["Salt is stirred in."], "From": {"Name": "A paper", "Address": "` + aPaper + `"}}]}]`)
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, map[string]string{packed.CheesesFile: list, packed.MakingFile: steps, packed.PlacesFile: "[]", packed.MicrobesFile: "[]", packed.PastFile: "[]", packed.FoodsFile: "{}"})))

	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-004, FR-011, FR-021, FR-026: a good list passes each part, makes its photographs alone and
// writes its credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "brie", Credit: "| Brie | [Brie]("}.Passes(t, p.Holding, p.parts())
	told, err := p.documents(context.Background())
	if err != nil || !strings.HasPrefix(told, "1 phrases stand in 1 official documents; 1 more are of 1 ") {
		t.Error(told, err)
	}
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	other := pinned.Sum([]byte("another"))
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":           {Part: "articles", Of: "brie", Plant: []string{"Brie is soft.", "Brie is hard."}},
		"a revision":           {Part: "articles", Of: "brie", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a paper's sentence":   {Part: "papers", Of: "salt", Plant: []string{"Salt is stirred in.", "Salt is left out."}},
		"a paper":              {Part: "papers", Of: "salt", Plant: []string{"PMC1", "PMC2"}},
		"no paper":             {Part: "papers", Of: "salt", Plant: []string{"PMC1", "1"}},
		"a phrase":             {Part: "documents", Of: aDocument, Plant: []string{"45 %", "54 %"}},
		"a document's version": {Part: "documents", Of: aDocument, Plant: []string{"DOCUMENT", other}},
		"a document":           {Part: "documents", Of: "nothing is at", Plant: []string{aDocument, aDocument + "2"}},
		"a picture's sum":      {Part: "photographs", Of: "brie", Plant: []string{"SHOT", other}},
		"a picture's licence":  {Part: "photographs", Of: "brie", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "Rubing (乳饼)")
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	articles, papers := sources.Passages(all)
	for who, p := range articles {
		held(who, p.Sentences...)
	}
	for who, w := range papers {
		held(who, w.Sentences...)
	}
	for _, c := range all.Cheeses.All() {
		held(c.ID, c.Name, c.Native, c.Region)
		held(c.ID, c.Also...)
		held(c.ID, c.Said[:]...)
		for _, p := range append(c.Names, c.Forms...) {
			held(c.ID, p.Names...)
		}
	}
	for _, s := range sources.Shots(all) {
		held(s.ID, s.Picture.Maker)
	}
}
