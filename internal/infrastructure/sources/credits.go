package sources

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/sources"

	"inkfromage/internal/infrastructure/packed"
)

// Shot is a photograph built in: what it is of by its ID and its name, with the article its
// words are from; Revision is 0 where that is none of Wikipedia's.
type Shot struct {
	ID, Name, Article string
	Revision          int64
	Picture           cited.Picture
}

// Shots are the photographs of the cheeses, then those of the microbes.
func Shots(all packed.All) (out []Shot) {
	for _, c := range all.Cheeses.All() {
		if c.Picture != nil {
			out = append(out, Shot{c.ID, c.Name, c.Article, c.Revision, *c.Picture})
		}
	}
	for _, m := range all.Microbes.Each() {
		if m.Picture == nil {
			continue
		}
		s := Shot{ID: m.ID, Name: m.Name, Picture: *m.Picture}
		for _, w := range m.Words {
			if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
				s.Article, s.Revision = title, w.From.Revision
				break
			}
		}
		out = append(out, s)
	}
	return out
}

// Pictures are the photographs of some as they are made.
func Pictures(of []Shot) (out []sources.Shot) {
	for _, s := range of {
		out = append(out, sources.Shot{Key: s.ID, Picture: s.Picture})
	}
	return out
}

const (
	creditsHead = `# Sources of what is built in

` + "`cmd/packfromage`" + ` writes this file from the lists built into InkFromage, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

From Wikimedia Commons, bar those whose page is a paper's; each is made smaller and is
otherwise unchanged. Each is linked to its own page there and to its licence. A picture in the
public domain has no licence to link: its file says why it is free. A cheese that is not
listed has no photograph.

`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision
linked. Those of the photographs above are not named again.

`
	documentsHead = `
## Official documents

Published by the European Union under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The figures of the protected
cheeses are theirs, each with the phrase that states it.

| Document | SHA-256 of what was read |
|---|---|
`
	registersHead = `
## Registers, places and the map

- The protected names and their dates are those of eAmbrosia, the register of the European
  Union, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and of the register
  of the United Kingdom, which contains public sector information licensed under the
  [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).
- The places on the map are Wikidata's, under
  [CC0](https://creativecommons.org/publicdomain/zero/1.0/).
- The older names of the microbes are those of the Taxonomy of the National Center for
  Biotechnology Information, in the public domain.
- The outlines of the countries are from [Natural Earth](https://www.naturalearthdata.com/)
  5.1.2 at 1:50 million, in the public domain, with Crimea drawn as part of Ukraine.
`
	papersHead = `
## Papers

Measured values and whole sentences, each read where the paper is linked.

| Paper | Licence |
|---|---|
`
	tablesHead = `
## Tables of foods

What 100 g of a cheese holds is as each country's own table gives it.

| Table | Licence |
|---|---|
`
	// pageForm is the address of an article at a revision.
	pageForm = "https://en.wikipedia.org/w/index.php?oldid=%d"
)

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it.
func Credits(all packed.All) string {
	var out strings.Builder
	out.WriteString(creditsHead)
	fmt.Fprintf(&out, freepicture.Head, "What")
	shown := map[int64]bool{}
	for _, s := range Shots(all) {
		shown[s.Revision] = true
		if s.Revision == 0 {
			p := s.Picture
			fmt.Fprintf(&out, "| %s | | [%s](%s) | %s | [%s](%s) |\n", freepicture.Cell(s.Name), freepicture.Cell(p.File), p.Address, freepicture.Cell(p.Maker), p.Licence, p.LicenceAddress)
			continue
		}
		out.WriteString(freepicture.CreditAt(s.Picture.Address, freepicture.Cell(s.Name), s.Article, s.Revision, s.Picture.File, s.Picture.Maker, s.Picture.Licence))
	}
	out.WriteString(articlesHead)
	articles, quoted := Passages(all)
	titles := map[string]int64{}
	for _, p := range articles {
		if !shown[p.Revision] {
			titles[p.Article] = p.Revision
		}
	}
	for _, t := range slices.Sorted(maps.Keys(titles)) {
		fmt.Fprintf(&out, "- [%s]("+pageForm+")\n", freepicture.Cell(t), titles[t])
	}
	out.WriteString(documentsHead)
	documents := slices.Collect(maps.Values(Documents(all)))
	slices.SortFunc(documents, func(a, b *Document) int { return cmp.Compare(a.Address, b.Address) })
	for _, d := range documents {
		fmt.Fprintf(&out, "| [%s](%s) | %s |\n", freepicture.Cell(d.Title), d.Address, d.Sum)
	}
	out.WriteString(tablesHead)
	for _, t := range all.Foods.Tables() {
		fmt.Fprintf(&out, "| [%s](%s) | [%s](%s) |\n", freepicture.Cell(t.Name), t.Address, freepicture.Cell(t.Licence), t.LicenceAddress)
	}
	out.WriteString(registersHead)
	out.WriteString(papersHead)
	from := map[cited.Source]bool{}
	for _, w := range quoted {
		from[w.From] = true
	}
	for _, s := range all.Path.Steps() {
		for _, c := range s.Charts {
			from[c.From] = true
		}
	}
	byAddress := map[string]cited.Source{}
	for s := range from {
		// The longer name of a paper tells its authors as well.
		if len(s.Name) > len(byAddress[s.Address].Name) {
			byAddress[s.Address] = s
		}
	}
	for _, at := range slices.Sorted(maps.Keys(byAddress)) {
		s := byAddress[at]
		licence, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&out, "| [%s](%s) | [%s](%s) |\n", freepicture.Cell(s.Name), s.Address, s.Licence, licence)
	}
	return out.String()
}
