package application

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"inkfromage/internal/domain/cited"
)

// fromWiki is how the name of a source that is a Wikipedia article starts; openPaper how the
// number of a paper in PubMed Central does.
const (
	fromWiki  = "Wikipedia: "
	openPaper = "PMC"
)

// inBrief is what a line of credits calls a source: Wikipedia, a paper's number or its name.
func inBrief(s cited.Source) string {
	if strings.HasPrefix(s.Name, fromWiki) {
		return "Wikipedia"
	}
	if number := path.Base(s.Address); strings.HasPrefix(number, openPaper) {
		return number
	}
	return s.Name
}

// creditOf names the sources of some words in a line, each once, those of one licence
// together.
func creditOf(of []cited.Words) string {
	var licences []string
	names := map[string][]string{}
	for _, s := range cited.Sources(of) {
		if !slices.Contains(licences, s.Licence) {
			licences = append(licences, s.Licence)
		}
		if name := inBrief(s); !slices.Contains(names[s.Licence], name) {
			names[s.Licence] = append(names[s.Licence], name)
		}
	}
	var out []string
	for _, l := range licences {
		out = append(out, strings.Join(names[l], ", ")+", "+l)
	}
	return strings.Join(out, "; ")
}

// sourceTold is a source in full, as it stands under its words.
func sourceTold(s cited.Source) string {
	if title, ok := strings.CutPrefix(s.Name, fromWiki); ok {
		return "From the article " + title + ", Wikipedia."
	}
	return "From the paper " + strings.TrimSuffix(s.Name, ".") + "."
}

// pictureTold credits a picture under it; of is what it is.
func pictureTold(of string, p *cited.Picture) string {
	return of + ": " + p.Maker + ", " + p.Licence + "."
}

// sourcesTold are the sources of some words for About these figures (FR-004): the articles in
// one passage with the revision of each, then the others with where they are.
func sourcesTold(of []cited.Words) (out []string) {
	var articles, others []string
	for _, s := range cited.Sources(of) {
		if title, ok := strings.CutPrefix(s.Name, fromWiki); ok {
			articles = append(articles, fmt.Sprintf("%s (%d)", title, s.Revision))
		} else {
			others = append(others, strings.TrimSuffix(s.Name, ".")+", "+s.Licence+", "+s.Address)
		}
	}
	if len(articles) > 0 {
		out = append(out, "Words from "+wiki+", each article with the revision read: "+strings.Join(articles, "; ")+".")
	}
	return append(out, others...)
}
