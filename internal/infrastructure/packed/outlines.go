package packed

import (
	"errors"
	"fmt"
	"path"
	"slices"

	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/rings"

	"inkfromage/internal/domain/places"
)

// OutlinesFile is the map of the countries in the data's folder.
const OutlinesFile = "outlines.bin"

// outlined starts the file and names its format.
const outlined = "InkFromage outlines 1\n"

const (
	// uncoded is what Natural Earth writes for a land with no two letters.
	uncoded = "-99"
	// left is the one land that is left out: no cheese is from there and it would take a
	// third of the map.
	left = "Antarctica"
)

// withOutlines is what was read with the map built in. Each country has its place on it.
func withOutlines(all All, err error) (All, error) {
	if err != nil {
		return all, err
	}
	raw, err := files.ReadFile(path.Join(under, OutlinesFile))
	if err != nil {
		return all, fmt.Errorf("%w: %v", ErrData, err)
	}
	if all.Outlines, err = readOutlines(raw); err != nil {
		return all, err
	}
	return all, all.placed()
}

// placed finds the countries that are not on the map.
func (a All) placed() error {
	var wrong []error
	for _, c := range a.Places.Countries() {
		if a.Outlines.Land(c.Code) == nil {
			wrong = append(wrong, fmt.Errorf("%w: %s has no outline", ErrData, c.Name))
		}
	}
	return errors.Join(wrong...)
}

// readOutlines reads a file MakeOutlines made.
func readOutlines(raw []byte) (*places.Outlines, error) {
	r, err := packing.Open(raw, outlined)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrData, OutlinesFile, err)
	}
	all := rings.Unpack(r)
	lands := make([]places.Land, r.Count(r.Left()))
	for i := range lands {
		l := &lands[i]
		l.Code, l.Names = r.Text(), make([]string, r.Count(r.Left()))
		for j := range l.Names {
			l.Names[j] = r.Text()
		}
		l.Land = all.Land(r.List(len(all)))
	}
	if err := r.Done(); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrData, OutlinesFile, err)
	}
	return places.NewOutlines(all, lands), nil
}

// MakeOutlines is the file of the map made from Natural Earth's countries, with what is in it
// in words.
func MakeOutlines(from rings.File) (raw []byte, told string, err error) {
	type said struct {
		Code  string `json:"ISO_A2_EH"`
		Name  string `json:"NAME"`
		Long  string `json:"NAME_LONG"`
		Known string `json:"NAME_EN"`
	}
	countries, err := rings.Features[said](from)
	if err != nil {
		return nil, "", err
	}
	type land struct {
		code   string
		names  []string
		pieces []int
	}
	var table rings.Table
	var lands []land
	for _, c := range countries {
		of := c.Properties
		if of.Name == left {
			continue
		}
		l := land{code: of.Code}
		if l.pieces, err = table.Add(c.Geometry); err != nil {
			return nil, "", fmt.Errorf("%s: %w", of.Name, err)
		}
		if of.Code == uncoded {
			l.code = ""
		}
		for _, name := range []string{of.Name, of.Long, of.Known} {
			if name != "" && !slices.Contains(l.names, name) {
				l.names = append(l.names, name)
			}
		}
		lands = append(lands, l)
	}
	var w packing.Writer
	rings.Pack(&w, table.Rings())
	w.Count(len(lands))
	for _, l := range lands {
		w.Text(l.code)
		w.Count(len(l.names))
		for _, name := range l.names {
			w.Text(name)
		}
		w.List(l.pieces)
	}
	raw, err = w.Packed(outlined)
	return raw, fmt.Sprintf("%d lands of %d rings in %d bytes", len(lands), len(table.Rings()), len(raw)), err
}
