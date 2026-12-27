// Package packed holds the data built into the atlas. The files in data are the lists kept by
// hand; cmd/packfromage holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/infrastructure/photographs"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/foods"
	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
	"inkfromage/internal/domain/past"
	"inkfromage/internal/domain/places"
)

// The files, with the folder of the photographs, which are kept by the IDs of what they are of.
const (
	CheesesFile  = "cheeses.json"
	PlacesFile   = "places.json"
	MakingFile   = "making.json"
	MicrobesFile = "microbes.json"
	PastFile     = "past.json"
	FoodsFile    = "foods.json"
	Photographs  = "photographs"

	under = "data"
)

//go:embed data
var files embed.FS

// ErrData is data that is not InkFromage's.
var ErrData = errors.New("not the data of InkFromage")

// All is everything built in but the photographs.
type All struct {
	Cheeses  *cheeses.Atlas
	Places   *places.Atlas
	Path     *making.Path
	Microbes *microbes.All
	Past     *past.Line
	Foods    *foods.All
	Outlines *countries.Outlines
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return withOutlines(Read(in))
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	var cs []cheeses.Cheese
	var ls []places.Country
	var ss []making.Step
	var bs []microbes.Microbe
	var ms []past.Moment
	var fs struct {
		Tables  []foods.Table
		Entries []foods.Entry
	}
	if err := errors.Join(read(in, CheesesFile, &cs), read(in, PlacesFile, &ls), read(in, MakingFile, &ss), read(in, MicrobesFile, &bs), read(in, PastFile, &ms), read(in, FoodsFile, &fs)); err != nil {
		return All{}, err
	}
	all := All{Cheeses: cheeses.New(cs), Places: places.New(ls), Path: making.New(ss), Microbes: microbes.New(bs), Past: past.New(ms), Foods: foods.New(fs.Tables, fs.Entries)}
	return all, all.check()
}

func read(in fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(in, name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// check finds what names a thing that is not there.
func (a All) check() error {
	var wrong []error
	held := func(who, what string, there bool) {
		if !there {
			wrong = append(wrong, fmt.Errorf("%w: %s names %q", ErrData, who, what))
		}
	}
	for _, c := range a.Cheeses.All() {
		held(c.ID, "its kind", c.Kind >= 0 && c.Kind < cheeses.Kinds)
		for _, l := range c.Lands {
			held(c.ID, l, a.Places.Country(l) != nil)
		}
	}
	for _, s := range a.Path.Steps() {
		held(s.ID, "its stage", s.Stage >= 0 && s.Stage < making.Stages)
		for _, c := range s.Cheeses {
			held(s.ID, c, a.Cheeses.Cheese(c) != nil)
		}
		for _, m := range s.Microbes {
			held(s.ID, m, a.Microbes.Microbe(m) != nil)
		}
	}
	for _, m := range a.Microbes.Each() {
		held(m.ID, "its group", m.Group >= 0 && m.Group < microbes.Groups)
		for _, c := range m.Cheeses {
			held(m.ID, c, a.Cheeses.Cheese(c) != nil)
		}
		for _, s := range m.Steps {
			held(m.ID, s, a.Path.Step(s) != nil)
		}
	}
	for _, m := range a.Past.Moments() {
		held(m.ID, m.Cheese, m.Cheese == "" || a.Cheeses.Cheese(m.Cheese) != nil)
	}
	for _, e := range a.Foods.Entries() {
		held(e.Table+" "+e.Code, e.Cheese, a.Cheeses.Cheese(e.Cheese) != nil)
		held(e.Table+" "+e.Code, e.Table, a.Foods.Table(e.Table) != nil)
	}
	return errors.Join(wrong...)
}

// Picture is the photograph of a cheese or a microbe, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, id, small)
}
