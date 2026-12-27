package packed

import (
	"errors"
	"fmt"

	"remarkablepro-common/infrastructure/countries"
)

// withOutlines is what was read with the map of the countries. Each country has its place on it.
func withOutlines(all All, err error) (All, error) {
	if err != nil {
		return all, err
	}
	if all.Outlines, err = countries.Load(); err != nil {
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
