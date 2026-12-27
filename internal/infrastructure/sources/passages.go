// Package sources is what the atlas has built in, by the sources it names. Only
// cmd/packfromage uses it, never the app.
package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"

	"inkfromage/internal/infrastructure/packed"
)

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles,
// then those of papers.
func Passages(all packed.All) (articles map[string]passage.Passage, papers map[string]cited.Words) {
	articles, papers = map[string]passage.Passage{}, map[string]cited.Words{}
	add := func(who string, some ...cited.Words) {
		for i, w := range some {
			key := fmt.Sprintf("%s, words %d", who, i+1)
			if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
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
