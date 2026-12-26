package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkfromage/internal/infrastructure/packed"
)

// countries are the outlines of Natural Earth 5.1.2 at 1:50 million, in the public domain.
var countries = pinned.Source{Name: "countries50.geojson", Address: "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_50m_admin_0_countries.geojson",
	Sum: "3e458fc036ad0a66411f2c1e6cac49c5d7bfb81cb1123bc513b22511a2b7fdeb"}

// Outlines makes the map of the countries in the folder data from the source in the folder
// from; it is downloaded when none is named.
func Outlines(ctx context.Context, data, from string) error {
	body, err := countries.Read(ctx, from)
	if err != nil {
		return err
	}
	raw, told, err := packed.MakeOutlines(rings.File{Name: countries.Name, Sum: countries.Sum, Body: body})
	if err != nil {
		return err
	}
	fmt.Println("the outlines:", told)
	const readable = 0o644
	return os.WriteFile(filepath.Join(data, packed.OutlinesFile), raw, readable)
}
