package application

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"inkfromage/internal/domain/cheeses"
)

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
