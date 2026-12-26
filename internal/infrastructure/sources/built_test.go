package sources

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/cited"
	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
	"inkfromage/internal/domain/past"
	"inkfromage/internal/infrastructure/packed"
)

// shelf answers an address with what it holds.
type shelf map[string][]byte

// Bytes answers the interface of that name.
func (s shelf) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return body, nil
	}
	return nil, errors.New("nothing is at " + link)
}

// drawn is a picture of a size.
func drawn(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.White)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// shrunk is a stand-in for the scaling, which has tests of its own.
func shrunk(_ image.Image, room image.Point) image.Image {
	return image.NewRGBA(image.Rectangle{Max: room})
}

// FR-020, FR-021: a photograph is made in two sizes of the copy named by its sum, never made
// larger; one that has changed or may not be passed on is refused.
func TestAPhotographIsMadeOfItsCopy(t *testing.T) {
	t.Parallel()
	const link, small = "https://example.com/a.png", "https://example.com/small.png"
	from := shelf{link: drawn(t, 1200, 600), small: drawn(t, 300, 200), "https://example.com/words": []byte("words")}
	good := func(link string) cited.Picture {
		return cited.Picture{File: "A.png", Maker: "Somebody", Licence: "CC BY 4.0", LicenceAddress: "https://creativecommons.org/licenses/by/4.0/",
			Copy: link, Sum: pinned.Sum(from[link])}
	}
	limits := picture.Limits{Bytes: 1 << 20, Side: 2000}
	for at, want := range map[string][2]image.Point{link: {WholeRoom, SmallRoom}, small: {{X: 300, Y: 200}, {X: 300, Y: 200}}} {
		whole, list, err := Photograph(context.Background(), from, limits, shrunk, good(at))
		if err != nil {
			t.Fatal(err)
		}
		for i, raw := range [][]byte{whole, list} {
			if got, kind, err := image.DecodeConfig(bytes.NewReader(raw)); err != nil || kind != "jpeg" || got.Width != want[i].X || got.Height != want[i].Y {
				t.Errorf("%s is made %dx%d, %s, %v", at, got.Width, got.Height, kind, err)
			}
		}
	}
	for name, plant := range map[string]func(*cited.Picture){
		"another sum":            func(p *cited.Picture) { p.Sum = pinned.Sum([]byte("another")) },
		"no sum":                 func(p *cited.Picture) { p.Sum = "" },
		"no free licence":        func(p *cited.Picture) { p.Licence = "CC BY-NC 4.0" },
		"another's licence page": func(p *cited.Picture) { p.LicenceAddress = "https://creativecommons.org/licenses/by-sa/4.0/" },
		"no maker":               func(p *cited.Picture) { p.Maker = "" },
		"no copy":                func(p *cited.Picture) { p.Copy = "https://example.com/none" },
		"no picture":             func(p *cited.Picture) { p.Copy, p.Sum = "https://example.com/words", pinned.Sum([]byte("words")) },
	} {
		bad := good(link)
		plant(&bad)
		if _, _, err := Photograph(context.Background(), from, limits, shrunk, bad); err == nil {
			t.Errorf("a photograph with %s is made", name)
		}
	}
}

// built is a small atlas with one of each.
func built() packed.All {
	ofWiki := func(title string, revision int64) cited.Source {
		return cited.Source{Name: ofWikipedia + title, Address: "https://en.wikipedia.org/w/index.php?oldid=1", Licence: "CC BY-SA 4.0", Revision: revision}
	}
	paper := cited.Source{Name: "A paper", Address: "https://pmc.ncbi.nlm.nih.gov/articles/PMC1/", Licence: "CC BY 4.0"}
	longer := paper
	longer.Name = "Somebody and others, A paper"
	shot := cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
	figure := shot
	figure.Address = paper.Address
	document := &cheeses.Document{Title: "Official Journal C 1", Address: "https://example.com/c1", Sum: "5e"}
	protected := func(phrase string) []cheeses.Protected {
		return []cheeses.Protected{{Document: document, Figures: []cheeses.Figure{{Phrase: phrase}}}, {}}
	}
	return packed.All{
		Cheeses: cheeses.New([]cheeses.Cheese{
			{ID: "brie", Name: "Brie", Article: "Brie", Revision: 7, Words: [cheeses.Topics][]string{{"One."}, {"Two."}}, Picture: &shot, Names: protected("one"), Forms: protected("two")},
			{ID: "edam", Name: "Edam", Article: "Edam", Revision: 8},
		}),
		Path: making.New([]making.Step{{ID: "milk", Words: []cited.Words{{Sentences: []string{"Three."}, From: paper}, {Sentences: []string{"Four."}, From: ofWiki("Milk", 9)}}, Charts: []making.Chart{{From: longer}}}}),
		Microbes: microbes.New([]microbes.Microbe{
			{ID: "mould", Name: "Mould", Words: []cited.Words{{Sentences: []string{"Five."}, From: ofWiki("Mould", 10)}}, Picture: &shot},
			{ID: "yeast", Name: "Yeast", Picture: &figure}, {ID: "mite", Name: "Mite"},
		}),
		Past: past.New([]past.Moment{{ID: "first", Words: cited.Words{Sentences: []string{"Six."}, From: ofWiki("History", 11)}}}),
	}
}

// FR-011, FR-026: every sentence and every phrase built in is one that is checked.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	articles, quoted := Passages(built())
	if n := Sentences(articles); n != 5 || len(quoted) != 1 || quoted["milk, words 1"].Sentences[0] != "Three." {
		t.Errorf("%d sentences of articles and %v of papers", n, quoted)
	}
	if p := articles["brie"]; p.Article != "Brie" || p.Revision != 7 || len(p.Sentences) != 2 {
		t.Errorf("the cheese is held to %v", p)
	}
	of := Documents(built())
	if d := of["5e"]; len(of) != 1 || d == nil || strings.Join(d.Phrases, " ") != "one two" {
		t.Errorf("the documents are %v", of)
	}
}

// FR-004: the credits name every photograph with its maker and licence, every article, document
// and paper.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	text := Credits(built())
	for _, want := range []string{
		`| Brie | [Brie](https://en.wikipedia.org/w/index.php?oldid=7&title=Brie) | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| Mould | [Mould](", `| Yeast | | [A\|b.jpg](https://pmc.ncbi.nlm.nih.gov/articles/PMC1/) | Somebody |`,
		"- [Edam](https://en.wikipedia.org/w/index.php?oldid=8)\n", "- [Milk](", "- [History](",
		"| [Official Journal C 1](https://example.com/c1) | 5e |",
		"| [Somebody and others, A paper](https://pmc.ncbi.nlm.nih.gov/articles/PMC1/) | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |",
		"Open Government Licence v3.0", "Natural Earth", "Wikidata",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "- [Brie](") || strings.Contains(text, "| Mite") {
		t.Error("an article is named twice or a microbe with no photograph is listed")
	}
}
