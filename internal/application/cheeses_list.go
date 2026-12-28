package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkfromage/internal/domain/cheeses"
)

// Choice is what the list of the cheeses is chosen by. Within one part a cheese has to fit any of
// what is chosen; between them it has to fit all (FR-022).
type Choice struct {
	Milks    cheeses.Set[cheeses.Milk]
	Textures cheeses.Set[cheeses.Texture]
	// Lands are the codes of countries, each once, in the order of the letters with a space
	// between them.
	Lands string
	// Protected are the registers a cheese's own name is registered in; Unfound that it is
	// in none of them.
	Protected cheeses.Set[cheeses.Register]
	Unfound   bool
	ToTry     bool
	Tasted    bool
}

// everyRegister is a name registered in any of them.
const everyRegister = cheeses.Set[cheeses.Register](1<<cheeses.Registers - 1)

func (c Choice) lands() []string { return strings.Fields(c.Lands) }

// withLand is c with a country in it, without it where it was there.
func (c Choice) withLand(code string) Choice {
	at := c.lands()
	if i := slices.Index(at, code); i >= 0 {
		at = slices.Delete(at, i, i+1)
	} else {
		at = append(at, code)
	}
	slices.Sort(at)
	c.Lands = strings.Join(at, " ")
	return c
}

// mendedChoice is c without what the atlas does not hold.
func (d *Desk) mendedChoice(c Choice) Choice {
	c.Milks &= 1<<cheeses.Milks - 1
	c.Textures &= 1<<cheeses.Textures - 1
	c.Protected &= everyRegister
	var kept []string
	for _, code := range c.lands() {
		if d.Places.Country(code) != nil {
			kept = append(kept, code)
		}
	}
	slices.Sort(kept)
	c.Lands = strings.Join(slices.Compact(kept), " ")
	return c
}

// untold is how many cheeses a choice leaves out for no other reason than that no source tells
// their milk or their texture (FR-024).
type untold struct{ milk, texture int }

// chosen are the places of the cheeses that fit c.
func (d *Desk) chosen(c Choice) (in []int, left untold) {
	lands := c.lands()
	for i := range d.Cheeses.All() {
		of := &d.Cheeses.All()[i]
		if !d.fitsTheRest(of, c, lands) || c.Milks != 0 && of.Milks != 0 && !of.Milks.Any(c.Milks) || c.Textures != 0 && of.Textures != 0 && !of.Textures.Any(c.Textures) {
			continue
		}
		switch {
		case c.Milks != 0 && of.Milks == 0:
			left.milk++
		case c.Textures != 0 && of.Textures == 0:
			left.texture++
		default:
			in = append(in, i)
		}
	}
	return in, left
}

// fitsTheRest says that a cheese fits every part of c but the milk and the texture.
func (d *Desk) fitsTheRest(of *cheeses.Cheese, c Choice, lands []string) bool {
	if len(lands) > 0 && !slices.ContainsFunc(of.Lands, func(l string) bool { return slices.Contains(lands, l) }) {
		return false
	}
	if in := of.Registers(); (c.Protected != 0 || c.Unfound) && !in.Any(c.Protected) && (!c.Unfound || in != 0) {
		return false
	}
	return !c.ToTry && !c.Tasted || c.ToTry && d.Wanted(of.ID) || c.Tasted && d.Tasted(of.ID)
}

// inWords is c as the pages say it.
func (d *Desk) inWords(c Choice) string {
	const mostNamed = 4 // countries; more are counted
	var milks, textures, lands, names, own []string
	for _, m := range c.Milks.Each() {
		milks = append(milks, lower(m.String()))
	}
	for _, t := range c.Textures.Each() {
		textures = append(textures, lower(t.String()))
	}
	for _, code := range c.lands() {
		lands = append(lands, d.Places.Country(code).Name)
	}
	slices.Sort(lands)
	if len(lands) > mostNamed {
		lands = []string{fmt.Sprintf("any of %d countries", len(lands))}
	}
	if c.Protected != 0 {
		names = append(names, "protected")
	}
	if c.Unfound {
		names = append(names, "not found in the registers")
	}
	if c.ToTry {
		own = append(own, "to try")
	}
	if c.Tasted {
		own = append(own, "tasted")
	}
	var parts []string
	for _, p := range [][]string{milks, textures, lands, names, own} {
		if len(p) > 0 {
			parts = append(parts, atlas.OneOf(p))
		}
	}
	return strings.Join(parts, "; ")
}

// CheeseCard is a cheese as a list has it: At is its place among the atlas's, Held whether there
// is a photograph of it under its ID. Under is the line under its name, then others with less
// said for where that has no room.
type CheeseCard struct {
	At    int
	ID    string
	Held  bool
	Name  string
	Under [3]string
}

func (d *Desk) card(at int) CheeseCard {
	c := &d.Cheeses.All()[at]
	lands, milks := d.landsOf(c), atlas.InARow(milksOf(c))
	return CheeseCard{At: at, ID: c.ID, Held: c.Picture != nil, Name: c.Name, Under: [3]string{commas(atlas.InARow(lands), milks), commas(shortly(lands), milks), shortly(lands)}}
}

// shortly is the first of some countries with how many more there are.
func shortly(lands []string) string {
	if len(lands) < 2 {
		return atlas.InARow(lands)
	}
	return fmt.Sprintf("%s and %d more", lands[0], len(lands)-1)
}

// CheesesPage is the cheeses by name, those that fit what is chosen (FR-020). First is the place
// among them of the one last looked at. Said tells what they are chosen by and how many were
// left out, empty where nothing is chosen; None is said where none fits (FR-023).
type CheesesPage struct {
	Of         []CheeseCard
	First      int
	Said, None string
}

// TheCheeses is that page.
func (d *Desk) TheCheeses() (page CheesesPage) {
	at := d.page.Cheeses
	in, left := d.chosen(at.Choice)
	here := d.Cheeses.Place(at.Cheese)
	for i, place := range in {
		if place == here {
			page.First = i
		}
		page.Of = append(page.Of, d.card(place))
	}
	if at.Choice == (Choice{}) {
		return page
	}
	page.Said = counted(len(in)) + ": " + d.inWords(at.Choice) + "." + left.said()
	if len(in) == 0 {
		page.None = "No cheese fits: " + d.inWords(at.Choice) + "." + left.said() + " The choices are kept: change them or clear them all."
	}
	return page
}

// counted is so many cheeses in words.
func counted(n int) string {
	if n == 1 {
		return "1 cheese"
	}
	return fmt.Sprintf("%d cheeses", n)
}

// said tells of those left out; empty for none.
func (u untold) said() string {
	var parts []string
	if u.milk > 0 {
		parts = append(parts, fmt.Sprintf("%d with no milk given", u.milk))
	}
	if u.texture > 0 {
		parts = append(parts, fmt.Sprintf("%d with no texture given", u.texture))
	}
	if len(parts) == 0 {
		return ""
	}
	return " Left out: " + atlas.InARow(parts) + "."
}
