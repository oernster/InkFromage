// Package foods is what the tables of foods of several countries say that 100 g of a cheese
// holds.
package foods

import (
	"slices"
	"strconv"
	"strings"
)

// Part is something a cheese holds. What is kept has their numbers, so a new one goes at the
// end.
type Part int

const (
	Water Part = iota
	Fat
	Saturated // of the fat
	Protein
	Carbohydrate
	Salt
	Sodium
	Calcium
	Kilojoules
	Kilocalories
	Parts
)

const (
	grams      = "g"
	milligrams = "mg"
)

var units = [Parts]string{grams, grams, grams, grams, grams, grams, milligrams, milligrams, "kJ", "kcal"}

// Unit is what a part is told in.
func (p Part) Unit() string { return units[p] }

// Table is that of the country Land. Called is how a heading names it, Short how a line of
// credits does and Name its whole name with its makers'.
type Table struct {
	ID, Land                string
	Called, Short, Name     string
	Address                 string
	Licence, LicenceAddress string
}

// Entry is a table's food that is a cheese of the atlas: Name is the table's own and Code what
// it is numbered there.
type Entry struct {
	Cheese, Table string
	Code, Name    string
	Holds         [Parts]Amount
}

// Amount is what a table gives for a part, in its own digits: Trace where it finds one, empty
// where it says nothing.
type Amount string

// Trace is less than a table gives a number for.
const Trace Amount = "trace"

// Given says that the table has something to say.
func (a Amount) Given() bool { return a != "" }

// Digits are the table's own, less an end of .0, which some tables write after every number. A
// table worked out by a machine gives more decimals than anything was measured to; those are
// rounded to one.
func (a Amount) Digits() string {
	const most, kept = 2, 1
	words := string(a)
	if _, decimals, _ := strings.Cut(words, "."); len(decimals) > most {
		if v, is := a.Number(); is {
			words = strconv.FormatFloat(v, 'f', kept, 64)
		}
	}
	return strings.TrimSuffix(words, ".0")
}

// Number is the amount as one; false for what is none, a trace and a bound among them.
func (a Amount) Number() (float64, bool) {
	v, err := strconv.ParseFloat(string(a), 64)
	return v, err == nil
}

// All is the tables with their entries.
type All struct {
	tables  []Table
	entries []Entry
	of      map[string][]Entry
}

// New is all of some tables. The entries of a cheese stay in their order.
func New(tables []Table, entries []Entry) *All {
	all := &All{tables: tables, entries: entries, of: map[string][]Entry{}}
	for _, e := range entries {
		all.of[e.Cheese] = append(all.of[e.Cheese], e)
	}
	return all
}

// Tables are those there are, in the order they are offered in. They are its own.
func (a *All) Tables() []Table { return a.tables }

// Table is that of an ID; nil for none.
func (a *All) Table(id string) *Table {
	if i := slices.IndexFunc(a.tables, func(t Table) bool { return t.ID == id }); i >= 0 {
		return &a.tables[i]
	}
	return nil
}

// Entries are all of them.
func (a *All) Entries() []Entry { return a.entries }

// Of are the entries of a cheese; none where no table has it.
func (a *All) Of(cheese string) []Entry { return a.of[cheese] }

// In is the first entry a table has of a cheese; nil for none.
func (a *All) In(table, cheese string) *Entry {
	if i := slices.IndexFunc(a.of[cheese], func(e Entry) bool { return e.Table == table }); i >= 0 {
		return &a.of[cheese][i]
	}
	return nil
}
