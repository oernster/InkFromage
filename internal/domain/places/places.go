// Package places is the countries the atlas's cheeses are from.
package places

// Country is one of them by its two letters.
type Country struct{ Code, Name, Continent string }

// Atlas is the countries in the order of their names.
type Atlas struct {
	all []Country
	at  map[string]int
}

// New is an atlas of countries.
func New(all []Country) *Atlas {
	a := &Atlas{all: all, at: map[string]int{}}
	for i, c := range all {
		a.at[c.Code] = i
	}
	return a
}

// Countries are all of them in the order of their names. They are the atlas's own.
func (a *Atlas) Countries() []Country { return a.all }

// Country is that of a code; nil for none.
func (a *Atlas) Country(code string) *Country {
	if i, ok := a.at[code]; ok {
		return &a.all[i]
	}
	return nil
}
