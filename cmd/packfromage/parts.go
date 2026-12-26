package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/ui/canvas"

	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/infrastructure/sources"
)

const (
	readable = 0o644
	folders  = 0o755
	// megabyte is a million bytes.
	megabyte = 1e6
)

// articles holds every sentence of Wikipedia to its article's revision (FR-011).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	if err := sources.Check(ctx, p.wiki, of); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d sentences stand in their articles as they were read", sources.Sentences(of)), nil
}

// papers holds every sentence of a paper to it (FR-011).
func (p packer) papers(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	n := 0
	var faults error
	for _, key := range slices.Sorted(maps.Keys(of)) {
		plain, err := p.paper(ctx, of[key].From.Address)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			continue
		}
		for _, s := range of[key].Sentences {
			if n++; !sources.Stands(plain, s) {
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %q", key, sources.ErrSource, s))
			}
		}
	}
	return fmt.Sprintf("%d sentences stand in their papers", n), faults
}

func (p packer) paper(ctx context.Context, address string) (string, error) {
	link, err := sources.Paper(address)
	if err != nil {
		return "", err
	}
	body, err := p.from.Bytes(ctx, link)
	if err != nil {
		return "", err
	}
	return sources.Plain(body)
}

// documents holds every phrase of an official document to the version named (FR-026).
func (p packer) documents(ctx context.Context) (string, error) {
	n, unread, closed := 0, 0, 0
	var faults error
	of := sources.Documents(p.all)
	for _, sum := range slices.Sorted(maps.Keys(of)) {
		d := of[sum]
		body, err := p.from.Bytes(ctx, sources.Published(d.Address))
		if err == nil {
			err = pinned.Check(d.Address, d.Sum, body)
		}
		if err != nil {
			faults = errors.Join(faults, err)
			continue
		}
		plain, err := sources.Plain(body)
		if errors.Is(err, sources.ErrNoWords) {
			closed++
			unread += len(d.Phrases)
			continue
		}
		for _, phrase := range d.Phrases {
			if n++; !sources.Stands(plain, phrase) {
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %q", d.Address, sources.ErrSource, phrase))
			}
		}
	}
	return fmt.Sprintf("%d phrases stand in %d official documents; %d more are of %d whose sum is right but whose words cannot be read here", n, len(of)-closed, unread, closed), faults
}

// outlines makes the map of the countries (FR-040).
func (p packer) outlines(ctx context.Context) (string, error) {
	return "the outlines are made", Outlines(ctx, p.folder, p.lands)
}

// photographs makes the two pictures of each cheese and microbe that has one and takes away
// those of nothing (FR-020, FR-021, FR-060).
func (p packer) photographs(ctx context.Context) (string, error) {
	folder := filepath.Join(p.folder, packed.Photographs)
	if err := os.MkdirAll(folder, folders); err != nil {
		return "", err
	}
	shots := sources.Shots(p.all)
	made, size := map[string]bool{}, 0
	var faults error
	for _, s := range shots {
		whole, small, err := sources.Photograph(ctx, p.from, originals, canvas.Whole, s.Picture)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", s.ID, err))
			continue
		}
		for ends, body := range map[string][]byte{packed.WholeEnds: whole, packed.SmallEnds: small} {
			made[s.ID+ends] = true
			size += len(body)
			faults = errors.Join(faults, os.WriteFile(filepath.Join(folder, s.ID+ends), body, readable))
		}
	}
	if faults != nil {
		return "", faults
	}
	there, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}
	for _, f := range there {
		if !made[f.Name()] {
			faults = errors.Join(faults, os.Remove(filepath.Join(folder, f.Name())))
		}
	}
	return fmt.Sprintf("%d photographs made, %.1f MB", len(shots), float64(size)/megabyte), faults
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	text := sources.Credits(p.all)
	return fmt.Sprintf("%s written, %d bytes", p.credits, len(text)), os.WriteFile(p.credits, []byte(text), readable)
}
