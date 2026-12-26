package sources

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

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

// ErrNoWords is a document whose words cannot be read here, as those of a PDF.
var ErrNoWords = errors.New("its words cannot be read")

// pdf begins a file of that kind.
const pdf = "%PDF"

// pointed is a paper's mark of one reference by its number; raised is what a paper raises
// that holds such marks alone.
var (
	pointed = regexp.MustCompile(`<xref[^>]*ref-type="bibr"[^>]*>\s*(?:<[a-z][^>]*>\s*)*\d{1,3}\s*(?:</[a-z]+>\s*)*</xref>`)
	raised  = regexp.MustCompile(`<sup>[\s,\x{2013}-]*(?:` + gone + `[\s,\x{2013}-]*)+</sup>`)
)

// gone stands for a mark until what raises it is taken out as well.
const gone = "<gone/>"

// Plain is the words of an XML or HTML document with no space between them, since where a
// line or a cell ends says nothing of its words. The numbers of references are left out.
func Plain(body []byte) (string, error) {
	if bytes.HasPrefix(body, []byte(pdf)) {
		return "", ErrNoWords
	}
	body = raised.ReplaceAll(pointed.ReplaceAll(body, []byte(gone)), nil)
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	var out strings.Builder
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			return tight(out.String()), nil
		}
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrNoWords, err)
		}
		if words, ok := t.(xml.CharData); ok {
			out.Write(words)
		}
	}
}

// reference is the mark of some in a paper: their numbers in brackets or what is left of one
// without its numbers.
var reference = regexp.MustCompile(`\[[\d,\x{2013}-]*\]|\([,\x{2013}-]*\)`)

// tight is words with no space nor a sign that is never seen; a raised or lowered digit is a
// plain one, as a file writes it that says so by its markup.
func tight(words string) string {
	return reference.ReplaceAllString(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, norm.NFKC.String(words)), "")
}

// column is the head of a cell's column, which stands last in a phrase made of a table's row.
var column = regexp.MustCompile(` \[(.+)\]$`)

// between parts the head of such a row from its cell.
const between = ": "

// Stands says that phrase stands in a document of these plain words, whole or as a row of a
// table whose parts all do.
func Stands(plain, phrase string) bool {
	if strings.Contains(plain, tight(phrase)) {
		return true
	}
	parts := strings.Split(column.ReplaceAllString(phrase, between+"$1"), between)
	return len(parts) > 1 && !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(plain, tight(p)) })
}
