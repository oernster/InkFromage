// Package places is the countries the atlas's cheeses are from.
package places

import (
	"remarkablepro-common/domain/keyed"
)

// Country is one of them by its two letters.
type Country struct{ Code, Name, Continent string }

// Atlas is the countries in the order of their names.
type Atlas struct{ of *keyed.List[Country] }

// New is an atlas of countries.
func New(all []Country) *Atlas {
	return &Atlas{keyed.New(all, func(of *Country) string { return of.Code })}
}

// Countries are all of them in the order of their names. They are the atlas's own.
func (a *Atlas) Countries() []Country { return a.of.All() }

// Country is that of a code; nil for none.
func (a *Atlas) Country(code string) *Country { return a.of.One(code) }
