package application

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/domain/text"

	"inkfromage/internal/domain/making"
	"inkfromage/internal/domain/microbes"
)

// unitSaid are the units a paper's own letters do not tell.
var unitSaid = map[string]string{
	"CFU": "colony-forming units", "CFU/g": "colony-forming units per g", "aw": "water activity (aw)", "as printed": "the paper's own scale", "": "no unit",
	"% (as oleic acid)": "% as oleic acid",
}

// saidOf is what a graph's values are, over it.
func saidOf(c making.Chart, lines []making.Line) string {
	unit := strings.TrimPrefix(lines[0].Unit, inPowers)
	unit = cmp.Or(saying[c.ID+"|"+unit], unitSaid[unit], unit)
	if _, _, ranges := lines[0].Points[0].Between(); ranges {
		return unit + ": mean, least and most of " + c.Samples
	}
	return unit
}

// saying is what is over a graph whose title does not name what is measured, by its chart and unit.
var saying = map[string]string{
	"palmero|%": "water, g in 100 g", "cheddar-starter-steps|CFU/g": powersOfTen, "cheddar-starter-ripening|CFU/g": powersOfTen,
}

// powersOfTen is said over values that are not themselves the numbers on their scale.
const powersOfTen = "colonies per g, as powers of ten"

// titled are the graphs whose lines have no short name in common, by their chart and their unit.
var titled = map[string]string{
	"swiss-propionic|log10 CFU":               "the bacteria in a Swiss cheese",
	"swiss-propionic|% of total N":            "the casein left in a Swiss cheese",
	"toma-rind|log10 CFU/g":                   "the microbes of Toma Piemontese",
	"smear-community|CFU/g":                   "microbes of a smear-ripened cheese",
	"parmigiano-moisture|g/100 g":             "what is in Parmigiano Reggiano",
	"camembert-ph|pH":                         "pH as a Camembert is made",
	"smear-community|pH":                      "pH of a smear-ripened cheese",
	"cheddar-hardness|N":                      "hardness of a Cheddar-style cheese",
	"mozzarella-storage|g":                    "hardness of mozzarella at the first bite",
	"mozzarella-storage|as printed":           "springiness of mozzarella",
	"baking-moisture|g/s":                     "how fast cheese in the oven loses water",
	"curd-fusing|min":                         "when mozzarella curds melt and fuse",
	"melting|°C":                              "the melting point, found in two ways",
	"bufala-process|°C":                       "how warm it is",
	"parmesan-milk-clotting|mm":               "how firm milk for Parmesan sets",
	"palmero|%":                               "a goat's cheese dries",
	"cheddar-starter-steps|log10 CFU/g":       "the bacteria that sour a Cheddar",
	"cheddar-starter-ripening|log10 CFU/g":    "the starter bacteria in a ripening Cheddar",
	"parmesan-milk-clotting|min":              "how fast milk for Parmesan sets",
	"provolone-curd-acid|g/100 g":             "sugar and acid in Provolone Valpadana",
	"blue-against-white|g/kg":                 "sodium and calcium in seven cheeses",
	"valdeon-short-acids|mg/100 g dry matter": "butyric and caproic acid, Valdeón",
}

// inWords are the short forms of the papers' tables.
var inWords = strings.NewReplacer("INSOL Ca", "insoluble calcium", "total Ca", "total calcium", "Total Ca", "Total calcium", "FDM", "Fat in dry matter", "PC slice-", "Processed slice ",
	"Number of Eyes", "Number of eyes", "Eye%", "Eyes, as a share", " (%)", "", " (cm3)", "", "PV cheese", "Cheese at", " (a60)", "", "Bovine", "Cow", "butyric acid (C4:0)", "butyric", "caproic acid (C6:0)", "caproic", "pressing/salting (0 d)", "pressing and salting",
	"Milk heat treatment temperature (°C)", "Milk heated to", "Stretching fluid temperature (°C)", "Water it is stretched in", "Cheese temperature after molding (°C)", "Cheese once shaped",
	"Hardening water temperature (°C)", "Water it firms in", "Brine temperature (°C)", "Brine", "Cheese temperature after brining (°C)", "Cheese after the brine",
	"Cheese at the", "At the", "Cheese after", "After", " (D+10)", ", day 10", " (D+20)", ", day 20", "beta-casein", "β-casein", "alpha-s1-casein", "αs₁-casein")

// capitals are the words the papers' tables and what they are of start with that are no names.
var capitals = []string{"Average", "Ewe", "Eyes", "Fat", "Free", "Fresh", "Goat", "Milk", "Moisture", "Number", "Roundness", "Total"}

// uncapital writes the first of such words as it is inside a title.
func uncapital(s string) string {
	if start := []rune(s); unicode.IsUpper(start[0]) && slices.Contains(capitals, firstWord(s)) {
		return string(unicode.ToLower(start[0])) + string(start[1:])
	}
	return s
}

// rowOf is what a value in a row stands beside.
func rowOf(label string) string { return text.Capital(inWords.Replace(label)) }

// named is what a graph is of and what each of its lines is called there: what the names have
// in common is said once, over them.
func (d *Desk) named(c making.Chart, lines []making.Line) (title string, names []string) {
	const within = ", "
	for _, l := range lines {
		names = append(names, d.inShort(inWords.Replace(l.Name)))
	}
	whose, _, _ := strings.Cut(c.Cheese, " (")
	whose, _, _ = strings.Cut(whose, within)
	if title = titled[c.ID+"|"+lines[0].Unit]; title != "" {
		return title, names
	}
	title = names[0]
	if len(names) > 1 {
		title, names = shared(names)
	}
	title = uncapital(title)
	if c.Across != "cheese" { // else each row names one
		title += within + uncapital(whose)
	}
	return title, names
}

// shared is what names start with alike and the rest of each: up to a comma where they all
// have the same before one, else whole words, less a last one that leads on to the rest.
func shared(names []string) (common string, rest []string) {
	const within = ", "
	head, _, _ := strings.Cut(names[0], within)
	if !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, head+within) }) {
		for _, n := range names {
			rest = append(rest, strings.TrimPrefix(n, head+within))
		}
		return head, rest
	}
	words := strings.Fields(names[0])
	n := len(words)
	for _, name := range names[1:] {
		other := strings.Fields(name)
		n = min(n, len(other))
		for i := range n {
			if words[i] != other[i] {
				n = i
				break
			}
		}
	}
	if n > 0 && slices.Contains([]string{"at", "after"}, words[n-1]) {
		n--
	}
	if n == 0 {
		return strings.Join(names, within), names
	}
	for _, name := range names {
		rest = append(rest, strings.Join(strings.Fields(name)[n:], " "))
	}
	return strings.Join(words[:n], " "), rest
}

// inShort is a microbe's name with the first letter alone of its genus; any other name as it is.
func (d *Desk) inShort(name string) string {
	genus, species, two := strings.Cut(name, " ")
	if !two || !slices.ContainsFunc(d.Microbes.Each(), func(m microbes.Microbe) bool { return m.Name == name }) {
		return name
	}
	return genus[:1] + ". " + species
}

// noteOf tells the cheese and how it was measured.
func noteOf(c making.Chart) string {
	spread := NotKnown
	if c.Spread != "" {
		spread = c.Spread
	}
	said := c.Cheese + "."
	if c.Conditions != "" {
		said += " " + strings.TrimSuffix(c.Conditions, ".") + "."
	}
	return said + " Samples: " + c.Samples + ". Spread: " + spread + "."
}
