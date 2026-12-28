package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/infrastructure/sources"
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return p.Articles(ctx, of)
}

// papers holds every sentence of a paper to it (FR-011).
func (p packer) papers(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	return p.Pages(ctx, of, shared.Reading{At: sources.Paper})
}

// documents holds every phrase of an official document to the version named (FR-026).
func (p packer) documents(ctx context.Context) (string, error) {
	n, unread, closed := 0, 0, 0
	var faults error
	of := sources.Documents(p.all)
	for _, sum := range slices.Sorted(maps.Keys(of)) {
		d := of[sum]
		body, err := p.From.Bytes(ctx, sources.Published(d.Address))
		if err == nil {
			err = pinned.Check(d.Address, d.Sum, body)
		}
		if err != nil {
			faults = errors.Join(faults, err)
			continue
		}
		plain, err := shared.Plain(body)
		if errors.Is(err, shared.ErrNoWords) {
			closed++
			unread += len(d.Phrases)
			continue
		}
		for _, phrase := range d.Phrases {
			if n++; !shared.Stands(plain, phrase) {
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %q", d.Address, shared.ErrSource, phrase))
			}
		}
	}
	return fmt.Sprintf("%d phrases stand in %d official documents; %d more are of %d whose sum is right but whose words cannot be read here", n, len(of)-closed, unread, closed), faults
}

// photographs makes the two pictures of each cheese and microbe that has one and takes away
// those of nothing (FR-020, FR-021, FR-060).
func (p packer) photographs(ctx context.Context) (string, error) {
	return p.Photographs(ctx, canvas.Whole, packed.Photographs, sources.Pictures(sources.Shots(p.all)))
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	return p.WriteCredits(sources.Credits(p.all))
}
