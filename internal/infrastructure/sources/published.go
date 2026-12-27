package sources

import (
	"fmt"
	"net/url"
	"regexp"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/infrastructure/packed"
)

// office is where the Publications Office of the European Union answers with a document
// itself.
const office = "http://publications.europa.eu/resource/"

// forms are the ways an address names a document, each with the name it has at the office.
// An act has a number of its own since 2023: its year, then five digits.
var forms = []struct {
	address *regexp.Regexp
	name    func(found []string) string
}{
	{regexp.MustCompile(`uriserv:(OJ\.[LC]_\.\d{4}\.\d+\.\d+\.\d+\.\d+\.)`), func(m []string) string { return "uriserv/" + m[1] + "ENG" }},
	{regexp.MustCompile(`OJ:(JO[LC]_\d{4}_\d+_R_\d+|[LC]_\d{9})`), func(m []string) string { return "oj/" + m[1] }},
	{regexp.MustCompile(`eli/(C)/(\d{4})/(\d+)/oj`), func(m []string) string { return fmt.Sprintf("oj/%s_%s%05s", m[1], m[2], m[3]) }},
	{regexp.MustCompile(`eli/[a-z_]+/(\d{4})/(\d+)/oj`), func(m []string) string { return fmt.Sprintf("oj/L_%s%05s", m[1], m[2]) }},
	{regexp.MustCompile(`CELEX:([0-9A-Z()]+)`), func(m []string) string { return "celex/" + url.QueryEscape(m[1]) }},
}

// Published is where the document is had whose page for readers is at address. One the
// office does not hold is had at its address.
func Published(address string) string {
	plain, err := url.QueryUnescape(address)
	if err != nil {
		return address
	}
	for _, f := range forms {
		if m := f.address.FindStringSubmatch(plain); m != nil {
			return office + f.name(m)
		}
	}
	return address
}

// Document is an official one with the phrases that are quoted of it.
type Document struct {
	cheeses.Document
	Phrases []string
}

// Documents are the official ones built in, each once, by their sums.
func Documents(all packed.All) map[string]*Document {
	out := map[string]*Document{}
	add := func(names []cheeses.Protected) {
		for _, p := range names {
			if p.Document == nil {
				continue
			}
			d := out[p.Document.Sum]
			if d == nil {
				d = &Document{Document: *p.Document}
				out[d.Sum] = d
			}
			for _, f := range p.Figures {
				d.Phrases = append(d.Phrases, f.Phrase)
			}
		}
	}
	for _, c := range all.Cheeses.All() {
		add(c.Names)
		add(c.Forms)
	}
	return out
}
