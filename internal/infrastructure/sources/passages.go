// Package sources holds what is built into the atlas to the sources it names. Only
// cmd/packfromage uses it, never the app.
package sources

import (
	"errors"
	"fmt"
	"strings"

	"remarkablepro-common/domain/passage"

	"inkfromage/internal/domain/cited"
	"inkfromage/internal/infrastructure/packed"
)

// ErrSource is something built in that its source does not have.
var ErrSource = errors.New("not as its source has it")

// ofWikipedia begins the name of a source that is one of its articles.
const ofWikipedia = "Wikipedia: "

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles,
// then those of papers.
func Passages(all packed.All) (articles map[string]passage.Passage, papers map[string]cited.Words) {
	articles, papers = map[string]passage.Passage{}, map[string]cited.Words{}
	add := func(who string, some ...cited.Words) {
		for i, w := range some {
			key := fmt.Sprintf("%s, words %d", who, i+1)
			if title, ok := strings.CutPrefix(w.From.Name, ofWikipedia); ok {
				articles[key] = passage.Passage{Article: title, Revision: w.From.Revision, Sentences: w.Sentences}
			} else {
				papers[key] = w
			}
		}
	}
	for _, c := range all.Cheeses.All() {
		var said []string
		for _, topic := range c.Words {
			said = append(said, topic...)
		}
		articles[c.ID] = passage.Passage{Article: c.Article, Revision: c.Revision, Sentences: said}
	}
	for _, s := range all.Path.Steps() {
		add(s.ID, s.Words...)
	}
	for _, m := range all.Microbes.Each() {
		add(m.ID, m.Words...)
	}
	for _, m := range all.Past.Moments() {
		add(m.ID, m.Words)
	}
	return articles, papers
}

// Sentences is how many some passages hold.
func Sentences(of map[string]passage.Passage) (n int) {
	for _, p := range of {
		n += len(p.Sentences)
	}
	return n
}
