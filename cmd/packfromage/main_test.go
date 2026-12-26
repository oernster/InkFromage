package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/infrastructure/sources"
)

const (
	aPaper    = "https://pmc.ncbi.nlm.nih.gov/articles/PMC1/"
	aDocument = "https://example.com/document"
	aPDF      = "https://example.com/file.pdf"
	aPicture  = "https://example.com/brie.jpg"
)

// site holds an article at revision 7 with what is at each address.
type site map[string]string

// Page answers sources.Pages.
func (site) Page(_ context.Context, revision int64) (sources.Page, error) {
	if revision != 7 {
		return sources.Page{}, errors.New("no such revision")
	}
	return sources.Page{Title: "Brie", Plain: "Brieissoft."}, nil
}

// Bytes answers sources.Bytes.
func (s site) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("nothing is at " + link)
}

// bench is a packer of a small list, written as the files of the data are. Each plant is a pair
// of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	var shot bytes.Buffer
	if err := jpeg.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	at, err := sources.Paper(aPaper)
	if err != nil {
		t.Fatal(err)
	}
	has := site{at: "<p>Salt is stirred in.</p>", aDocument: "<p>at least 45 %</p>", aPDF: "%PDF", aPicture: shot.String()}
	sum := func(link string) string { return pinned.Sum([]byte(has[link])) }
	list := strings.NewReplacer(append(plant, "SHOT", sum(aPicture), "DOCUMENT", sum(aDocument), "FILE", sum(aPDF))...).Replace(`[{"ID": "brie", "Name": "Brie",
"Article": "Brie", "Revision": 7, "Words": [["Brie is soft."], [], [], [], []],
"Names": [{"Document": {"Address": "` + aDocument + `", "Sum": "DOCUMENT"}, "Figures": [{"Phrase": "at least 45 %"}]},
{"Document": {"Address": "` + aPDF + `", "Sum": "FILE"}, "Figures": [{"Phrase": "unread"}]}],
"Picture": {"File": "Brie.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`)
	steps := strings.NewReplacer(append(plant, "", "")...).Replace(`[{"ID": "salt", "Words": [{"Sentences": ["Salt is stirred in."], "From": {"Name": "A paper", "Address": "` + aPaper + `"}}]}]`)
	in := t.TempDir()
	for name, body := range map[string]string{packed.CheesesFile: list, packed.MakingFile: steps, packed.PlacesFile: "[]", packed.MicrobesFile: "[]", packed.PastFile: "[]"} {
		if err := os.WriteFile(filepath.Join(in, name), []byte(body), readable); err != nil {
			t.Fatal(err)
		}
	}
	all, err := packed.Read(os.DirFS(in))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	return packer{all: all, wiki: has, from: has, folder: out, credits: filepath.Join(out, "SOURCES.md"), lands: in}
}

// FR-004, FR-011, FR-021, FR-026: a good list passes each part, makes its photographs alone and
// writes its credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	stale := filepath.Join(p.folder, packed.Photographs, "gone.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(stale), folders), os.WriteFile(stale, nil, readable)); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"articles", "papers", "documents", "photographs", "credits"} {
		if err := p.run(context.Background(), part); err != nil {
			t.Error(err)
		}
	}
	told, err := p.documents(context.Background())
	if err != nil || !strings.HasPrefix(told, "1 phrases stand in 1 official documents; 1 more are of 1 ") {
		t.Error(told, err)
	}
	there, err := os.ReadDir(filepath.Dir(stale))
	if err != nil || len(there) != 2 || there[0].Name() != "brie-small.jpg" || there[1].Name() != "brie.jpg" {
		t.Errorf("the photographs are %v, %v", there, err)
	}
	if text, err := os.ReadFile(p.credits); err != nil || !strings.Contains(string(text), "| Brie | [Brie](") {
		t.Errorf("the credits are not written: %v", err)
	}
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	other := pinned.Sum([]byte("another"))
	for name, c := range map[string]struct {
		part, of string
		plant    []string
	}{
		"a sentence":           {"articles", "brie", []string{"Brie is soft.", "Brie is hard."}},
		"a revision":           {"articles", "brie", []string{`"Revision": 7`, `"Revision": 8`}},
		"a paper's sentence":   {"papers", "salt", []string{"Salt is stirred in.", "Salt is left out."}},
		"a paper":              {"papers", "salt", []string{"PMC1", "PMC2"}},
		"no paper":             {"papers", "salt", []string{"PMC1", "1"}},
		"a phrase":             {"documents", aDocument, []string{"45 %", "54 %"}},
		"a document's version": {"documents", aDocument, []string{"DOCUMENT", other}},
		"a document":           {"documents", "nothing is at", []string{aDocument, aDocument + "2"}},
		"a picture's sum":      {"photographs", "brie", []string{"SHOT", other}},
		"a picture's licence":  {"photographs", "brie", []string{"Public domain", "CC BY-NC 4.0"}},
		"the map's source":     {"outlines", countries.Name, nil},
	} {
		if err := bench(t, c.plant...).run(context.Background(), c.part); err == nil || !strings.Contains(err.Error(), c.of) || !strings.HasPrefix(err.Error(), c.part) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := bench(t).run(context.Background(), "none"); err == nil || !strings.Contains(err.Error(), "photographs") {
		t.Errorf("a part that is none is answered with %v", err)
	}
	if _, err := (&http.Client{Transport: silence{}}).Get(aPaper); err == nil {
		t.Error("a request goes out where none may")
	}
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := atlas.Has(fonts)
	lacks := func(words string) bool { return strings.ContainsFunc(words, func(r rune) bool { return !has(r) }) }
	if !lacks("Rubing (乳饼)") {
		t.Error("a letter no font has goes unseen")
	}
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	held := func(who string, words ...string) {
		for _, w := range words {
			if lacks(w) {
				t.Errorf("%s: %q cannot be drawn", who, w)
			}
		}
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
