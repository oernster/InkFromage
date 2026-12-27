package sources

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/foods"
	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
	"inkfromage/internal/domain/past"
	"inkfromage/internal/infrastructure/packed"
)

// built is a small atlas with one of each.
func built() packed.All {
	ofWiki := func(title string, revision int64) cited.Source {
		return cited.Source{Name: cited.FromWiki + title, Address: "https://en.wikipedia.org/w/index.php?oldid=1", Licence: "CC BY-SA 4.0", Revision: revision}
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
		Foods: foods.New([]foods.Table{{Name: "A table", Address: "https://example.com/t", Licence: "Its own", LicenceAddress: "https://example.com/l"}}, nil),
		Past:  past.New([]past.Moment{{ID: "first", Words: cited.Words{Sentences: []string{"Six."}, From: ofWiki("History", 11)}}}),
	}
}

// FR-011, FR-026: every sentence and every phrase built in is one that is checked.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	articles, quoted := Passages(built())
	if n := sources.Sentences(articles); n != 5 || len(quoted) != 1 || quoted["milk, words 1"].Sentences[0] != "Three." {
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
		"| [A table](https://example.com/t) | [Its own](https://example.com/l) |", "Open Government Licence v3.0", "Natural Earth", "Wikidata",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "- [Brie](") || strings.Contains(text, "| Mite") {
		t.Error("an article is named twice or a microbe with no photograph is listed")
	}
}
