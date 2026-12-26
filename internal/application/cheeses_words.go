package application

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"inkfromage/internal/domain/cheeses"
)

// allOf are words in one: "a, b and c". anyOf has or for and.
func allOf(words []string) string { return strungWith(words, " and ") }
func anyOf(words []string) string { return strungWith(words, " or ") }

func strungWith(words []string, last string) string {
	n := len(words) - 1
	if n < 1 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:n], ", ") + last + words[n]
}

// capital is words with a capital first; lower with a small letter,
// of words that are not empty.
func capital(words string) string {
	r, n := utf8.DecodeRuneInString(words)
	if n == 0 {
		return ""
	}
	return string(unicode.ToTitle(r)) + words[n:]
}

func lower(words string) string {
	r, n := utf8.DecodeRuneInString(words)
	return string(unicode.ToLower(r)) + words[n:]
}

// commas are the words that are not empty with commas between them.
func commas(words ...string) string {
	var said []string
	for _, w := range words {
		if w != "" {
			said = append(said, w)
		}
	}
	return strings.Join(said, ", ")
}

// milksOf are a cheese's milks in small letters.
func milksOf(c *cheeses.Cheese) (names []string) {
	for _, m := range c.Milks.Each() {
		names = append(names, lower(m.String()))
	}
	return names
}

// landsOf are the names of a cheese's countries.
func (d *Desk) landsOf(c *cheeses.Cheese) (names []string) {
	for _, code := range c.Lands {
		if l := d.Places.Country(code); l != nil {
			names = append(names, l.Name)
		}
	}
	return names
}
