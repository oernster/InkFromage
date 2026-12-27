// Package microbes is the bacteria, yeasts, moulds and mites of cheese.
package microbes

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Group is what microbes do in cheese; Role is what one of them is within it.
type Group int

const (
	Moulds Group = iota
	Starters
	Ripeners
	RindBacteria
	Yeasts
	Mites
	Spoilers
	Groups
)

var groupNames = [Groups]string{"Moulds", "Bacteria that set the milk", "Bacteria that ripen", "Bacteria of the rind", "Yeasts", "Mites", "Spoilers"}

func (g Group) String() string { return groupNames[g] }

// Microbe is one of them. Name is its accepted name (that is what From says), Older those it
// has had. Cheeses and Steps are the IDs of those its sources name.
type Microbe struct {
	ID, Name       string
	Group          Group
	Role           string
	Older          []string
	From           cited.Source
	Words          []cited.Words
	Article        string
	Cheeses, Steps []string
	Picture        *cited.Picture `json:",omitempty"`
}

// All is the microbes in their order: by group, then as they are shown.
type All struct{ of *keyed.List[Microbe] }

// New is all of them.
func New(all []Microbe) *All {
	return &All{keyed.New(all, func(of *Microbe) string { return of.ID })}
}

// Each are the microbes in their order. They are the set's own.
func (a *All) Each() []Microbe { return a.of.All() }

// Microbe is that of an ID; nil for none.
func (a *All) Microbe(id string) *Microbe { return a.of.One(id) }
