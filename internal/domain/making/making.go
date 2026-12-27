// Package making is how cheese is made: the steps from milk to a ripe cheese and what has
// been measured of them.
package making

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Stage is a part of the way, in the order they are passed.
type Stage int

const (
	SettingTheMilk Stage = iota
	WorkingTheCurd
	Ripening
	Inside // what goes on in the cheese all the while
	Stages
)

var stageNames = [Stages]string{"Setting the milk", "Working the curd", "Ripening", "What goes on inside"}

func (s Stage) String() string { return stageNames[s] }

// Step is one of them. Short is its name on the path. Cheeses and Microbes are the IDs of those
// that show it.
type Step struct {
	ID, Title, Short  string
	Stage             Stage
	Words             []cited.Words
	Article           string // what Read about it opens
	Charts            []Chart
	Cheeses, Microbes []string
}

// Chart is what a published experiment measured (FR-052). Across is what its points are set out
// by, in AcrossUnit; both the cheese and the conditions are told beside it.
type Chart struct {
	ID, Cheese, Across, AcrossUnit string
	Lines                          []Line
	Conditions, Samples, Spread    string
	From                           cited.Source
}

// Line is one thing measured.
type Line struct {
	Name, Unit string
	Points     []Point
}

// Point is one value: At is where it stands across, 0 for one that is a name; Printed is the
// value as its paper prints it. Least and Most are what a mean's own values lie between, as they are
// printed; empty where the paper gives none.
type Point struct {
	Label       string
	At          float64
	Value       float64
	Printed     string
	Least, Most string `json:",omitempty"`
}

// Path is the steps in their order.
type Path struct{ of *keyed.List[Step] }

// New is a path of steps.
func New(steps []Step) *Path {
	return &Path{keyed.New(steps, func(of *Step) string { return of.ID })}
}

// Steps are all of them in their order. They are the path's own.
func (p *Path) Steps() []Step { return p.of.All() }

// Step is that of an ID; nil for none.
func (p *Path) Step(id string) *Step { return p.of.One(id) }
