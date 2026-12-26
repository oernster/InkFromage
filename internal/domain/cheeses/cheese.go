// Package cheeses is the cheeses of the atlas: what each is called, where it is from, what
// is said of it and the figures its sources give.
package cheeses

import (
	"cmp"
	"math/bits"
	"slices"
	"strings"

	"remarkablepro-common/domain/letters"

	"inkfromage/internal/domain/cited"
)

// Kind is what a cheese is named for.
type Kind int

const (
	Named   Kind = iota // a cheese many make under one name
	OneMade             // one maker's own
	Style               // a way of making that many cheeses share
	Related             // a food that is made as cheese is but is none (FR-025)
	Kinds
)

// Milk is an animal's. What is kept has their numbers, so a new one goes at the end; so it
// is with a Texture.
type Milk int

const (
	Cow Milk = iota
	Sheep
	Goat
	Buffalo
	Yak
	Camel
	Milks
)

var milkNames = [Milks]string{"Cow", "Sheep", "Goat", "Buffalo", "Yak", "Camel"}

func (m Milk) String() string { return milkNames[m] }

// Texture is how firm a cheese is.
type Texture int

const (
	Fresh Texture = iota
	Soft
	SemiSoft
	SemiHard
	Hard
	Crumbly
	Textures
)

var textureNames = [Textures]string{"Fresh", "Soft", "Semi-soft", "Semi-hard", "Hard", "Crumbly"}

func (t Texture) String() string { return textureNames[t] }

// Set is some milks or some textures, each by its number.
type Set[T ~int] uint16

// Has says that t is among them; With is s with t in it or (where it was there) without.
func (s Set[T]) Has(t T) bool      { return s&(1<<t) != 0 }
func (s Set[T]) With(t T) Set[T]   { return s ^ 1<<t }
func (s Set[T]) Any(o Set[T]) bool { return s&o != 0 }
func (s Set[T]) Len() int          { return bits.OnesCount16(uint16(s)) }

// Each are those in it, the first first.
func (s Set[T]) Each() (out []T) {
	for t := T(0); s>>t != 0; t++ {
		if s.Has(t) {
			out = append(out, t)
		}
	}
	return out
}

// Said is what Wikipedia's box says of a cheese under one of its headings.
type Said int

const (
	SaidMilk Said = iota
	SaidPasteurised
	SaidTexture
	SaidAgeing
	SaidFat
	SaidWeight
	SaidProtein
	SaidDimensions
	SaidCertification
	SaidRegion
	SaidTown
	SaidNamedAfter
	Sayings
)

// Topic is what sentences of a cheese's article are about.
type Topic int

const (
	What Topic = iota
	Taste
	Made
	Past
	Naming // how it is said and what its name is from: shown on no page yet
	Topics
)

// Source of a cheese's milks: which one named them first.
type MilkFrom int

const (
	NoMilk MilkFrom = iota
	FromDocument
	FromArticle
	FromWikidata
)

// Spot is a place a source names for a cheese: the town or the region it is made in or is
// named for, never a maker's address (FR-044).
type Spot struct {
	Lat, Lon float64
	Of       string // the place's name; empty for the cheese's own record
	Source   string // the record that gives the place
}

// Cheese is one of the atlas.
type Cheese struct {
	ID, Name string
	Kind     Kind
	Native   string   `json:",omitempty"` // its name in its own country's language, where it differs
	Also     []string `json:",omitempty"`
	Lands    []string `json:",omitempty"` // the codes of its countries
	Region   string   `json:",omitempty"`
	Milks    Set[Milk]
	MilkFrom MilkFrom
	Textures Set[Texture]
	Said     [Sayings]string
	Words    [Topics][]string
	Article  string
	Revision int64
	// Names are the protected names of this very cheese; Forms those of protected kinds of
	// it, which are not the cheese's own (FR-031).
	Names, Forms []Protected    `json:",omitempty"`
	Spots        []Spot         `json:",omitempty"`
	Picture      *cited.Picture `json:",omitempty"`
}

// State is how far a name has come in a register.
type State int

const (
	Registered State = iota
	Applied
	Cancelled
	Exhausted // its protection has run out
)

// Register is a list of protected names that may be passed on.
type Register int

const (
	EuropeanUnion Register = iota
	UnitedKingdom
	Japan
	Registers
)

var registerNames = [Registers]string{"European Union", "United Kingdom", "Japan"}

func (r Register) String() string { return registerNames[r] }

// Protected is a name's entry in a register. Date is the day of its state and Number its
// file there; either is empty where the register gives none.
type Protected struct {
	Names        []string
	Register     Register
	Scheme       string // PDO, PGI or TSG
	State        State
	Date, Number string
	Record       string    // its address in the register
	Document     *Document `json:",omitempty"` // what is published of it; nil where none was read
	Figures      []Figure  `json:",omitempty"` // those the document gives
}

// Whole is the name as its register has it: every way it is written there.
func (p Protected) Whole() string { return strings.Join(p.Names, " / ") }

// Is says that the name is what a cheese is called, an accent or a mark counting for nothing.
func (p Protected) Is(name string) bool {
	return slices.ContainsFunc(p.Names, func(n string) bool { return letters.Fold(n) == letters.Fold(name) })
}

// Registers are those the cheese's own name is registered in: neither one a kind of it is in
// nor one it was only applied for in (FR-030, FR-031).
func (c *Cheese) Registers() (in Set[Register]) {
	for _, p := range c.Names {
		if p.State == Registered && !in.Has(p.Register) {
			in = in.With(p.Register)
		}
	}
	return in
}

// Document is an official one: Title names where it was published.
type Document struct{ Title, Address, Sum string }

// Atlas is the cheeses in the order of their names.
type Atlas struct {
	all []Cheese
	at  map[string]int
}

// New is an atlas of all.
func New(all []Cheese) *Atlas {
	a := &Atlas{all: slices.Clone(all), at: map[string]int{}}
	slices.SortFunc(a.all, func(p, q Cheese) int {
		return cmp.Or(cmp.Compare(letters.Fold(p.Name), letters.Fold(q.Name)), cmp.Compare(p.ID, q.ID))
	})
	for i, c := range a.all {
		a.at[c.ID] = i
	}
	return a
}

// All are the cheeses in the order of their names. They are the atlas's own.
func (a *Atlas) All() []Cheese { return a.all }

// Cheese is that of an ID; nil for none.
func (a *Atlas) Cheese(id string) *Cheese {
	if i, ok := a.at[id]; ok {
		return &a.all[i]
	}
	return nil
}

// Place is where a cheese stands in the order of the names; -1 for none.
func (a *Atlas) Place(id string) int {
	if i, ok := a.at[id]; ok {
		return i
	}
	return -1
}
