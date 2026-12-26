package paint

import (
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"

	"inkfromage/internal/application"
)

// What stands for letters the app's font does not hold, which would otherwise be empty boxes:
// in a quoted sentence, in the name of a photograph's maker and for a whole name.
const (
	leftOut     = "[…]"
	otherName   = "[a name in other letters]"
	otherScript = "in letters that cannot be shown here"
)

// written is words with a mark in place of each run of letters the font does not hold.
func (p *Painter) written(words, mark string) string {
	var out strings.Builder
	gap, held := false, "" // held is what stands between two runs, if another follows
	for _, r := range words {
		switch {
		case !p.has(r):
			if !gap {
				out.WriteString(mark)
			}
			gap, held = true, ""
		case gap && r == ' ':
			held += " "
		default:
			out.WriteString(held)
			out.WriteRune(r)
			gap, held = false, ""
		}
	}
	return out.String()
}

// LegibleCheese is a cheese's page as it can be written.
func (p *Painter) LegibleCheese(of application.CheesePage) application.CheesePage {
	of.Words = slices.Clone(of.Words)
	for i, w := range of.Words {
		of.Words[i] = p.written(w, leftOut)
	}
	of.Credit = p.written(of.Credit, otherName)
	return of
}

// LegibleSheet is a cheese's figures as they can be written.
func (p *Painter) LegibleSheet(of application.CheeseSheet) application.CheeseSheet {
	groups := make([]worded.Group, len(of.Groups))
	for i, g := range of.Groups {
		groups[i].Title = g.Title
		for _, r := range g.Rows {
			if strings.IndexFunc(r.Value, func(l rune) bool { return !p.has(l) }) >= 0 {
				r.Value, r.Short = otherScript, otherScript
			}
			r.Label = p.written(r.Label, leftOut)
			groups[i].Rows = append(groups[i].Rows, r)
		}
	}
	of.Groups = groups
	return of
}
