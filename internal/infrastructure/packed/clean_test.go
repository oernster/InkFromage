package packed

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/geography"

	"inkfromage/internal/domain/cheeses"
	"inkfromage/internal/domain/making"
)

// remark is what a site puts round the name of a maker and is no part of it; a place a person
// is from is no part of it either.
var remark = regexp.MustCompile(`(?i)\btalk\b|\(utc\)|&[a-z]+;|user:|creator:|upload|wikipedia|wikivoyage|commonswiki|^--|,$|^myself$| from |[a-z.]+/[a-z]+`)

// marks are what a paper points at its references with: their numbers in brackets, in round
// ones or raised after a word.
var marks = regexp.MustCompile(`\[\d[\d,\s\x{2013}-]*\]|\(\d{1,3}(?:, ?\d{1,3})+\)|\(\d{1,3}\)\.|\p{Ll}{3}\d+(?:,\d+)*[.;]`)

// stray are two marks where one belongs, a space before one or an entity.
var stray = regexp.MustCompile(`[,;]\s*;|;\s*,| [,;](?: |$)|&[a-z]+;`)

// email is the address of a person.
var email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.\w+`)

// ashore is how many degrees off the outline of its country a place may lie: the outlines are
// drawn for a small scale, so that a bay cuts off a village.
const ashore = 0.1

// faultyPicture is what is wrong with how a photograph is credited and pinned.
func faultyPicture(p *cited.Picture) (wrong []string) {
	if p == nil {
		return nil
	}
	if p.Maker == "" || p.Maker != strings.TrimSpace(p.Maker) || remark.MatchString(p.Maker) {
		wrong = append(wrong, fmt.Sprintf("the maker is %q", p.Maker))
	}
	if sum, err := hex.DecodeString(p.Sum); err != nil || len(sum) != sha256.Size {
		wrong = append(wrong, fmt.Sprintf("the sum is %q", p.Sum))
	}
	if !strings.HasPrefix(p.Copy, "https://") || strings.Contains(p.Copy, "?") {
		wrong = append(wrong, fmt.Sprintf("the copy is at %q", p.Copy))
	}
	if (p.LicenceAddress == "") != (p.Licence == "Public domain") {
		wrong = append(wrong, fmt.Sprintf("%q is at %q", p.Licence, p.LicenceAddress))
	}
	return wrong
}

// faultyFigures is what is wrong with a protected name: no day it is protected from, a figure
// said twice or a bound told as reached that its phrase says is not.
func faultyFigures(p cheeses.Protected) (wrong []string) {
	if p.State == cheeses.Registered && p.Date == "" {
		wrong = append(wrong, fmt.Sprintf("%q has no date", p.Names))
	}
	seen := map[string]bool{}
	for _, f := range p.Figures {
		told := fmt.Sprintf("%s of %q: %s", f.Field, f.Of, f.Stated)
		if seen[told] {
			wrong = append(wrong, told+" is said twice")
		}
		seen[told] = true
		if !f.Known() || stray.MatchString(f.Phrase) {
			wrong = append(wrong, fmt.Sprintf("%s rests on %q", told, f.Phrase))
		}
		if f.Most != nil && !f.Under && strings.Contains(f.Phrase, "to less than "+strings.ReplaceAll(f.Most.Number.String(), ".", ",")+" ") {
			wrong = append(wrong, fmt.Sprintf("%s is less in %q", told, f.Phrase))
		}
	}
	return wrong
}

// backwards says that some words hold a letter of a script that runs from right to left, which
// the pages cannot set.
func backwards(words string) bool {
	return strings.ContainsFunc(words, func(r rune) bool { return unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Syriac) })
}

// faulty is what is wrong with how a cheese is told.
func (a All) faulty(c cheeses.Cheese) (wrong []string) {
	say := func(form string, of ...any) { wrong = append(wrong, fmt.Sprintf(form, of...)) }
	wrong = faultyPicture(c.Picture)
	if c.Native == c.Name || slices.Contains(c.Also, c.Name) || slices.Contains(c.Also, "List of cheeses") {
		say("its other names are %q and %q", c.Native, c.Also)
	}
	if !slices.ContainsFunc(c.Words[:], func(of []string) bool { return len(of) > 0 }) {
		say("nothing is told of it")
	}
	for _, s := range slices.Concat(c.Said[:], []string{c.Region}, c.Also) {
		if stray.MatchString(s) {
			say("a box says %q", s)
		}
	}
	for _, topic := range c.Words {
		for _, s := range topic {
			if backwards(s) || marks.MatchString(s) || stray.MatchString(s) || strings.Contains(s, "://") || !strings.ContainsAny(s[len(s)-1:], ".!?\"')") {
				say("a sentence is %q", s)
			}
		}
	}
	for _, p := range slices.Concat(c.Names, c.Forms) {
		for _, n := range p.Names {
			if strings.Count(n, "(") != strings.Count(n, ")") || strings.Contains(n, "  ") || (strings.Contains(n, "/") && !strings.Contains(n, "(")) {
				say("a protected name is %q", n)
			}
		}
	}
	for _, p := range slices.Concat(c.Names, c.Forms) {
		wrong = append(wrong, faultyFigures(p)...)
	}
	for _, s := range c.Spots {
		at := geography.Place{Lon: s.Lon, Lat: s.Lat}
		if !slices.ContainsFunc(c.Lands, func(code string) bool { return a.Outlines.Near(a.Outlines.Land(code), at, ashore) }) {
			say("%s is in none of %q", s.Of, c.Lands)
		}
	}
	return wrong
}

// FR-004, FR-011, FR-021, FR-040: every cheese and microbe is told, credited and placed as it
// should be; whatever a site put round a name is gone.
func TestTheListsAreClean(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all.Cheeses.All() {
		for _, w := range all.faulty(c) {
			t.Errorf("%s: %s", c.ID, w)
		}
	}
	for _, m := range all.Microbes.Each() {
		for _, w := range faultyPicture(m.Picture) {
			t.Errorf("%s: %s", m.ID, w)
		}
		for _, w := range m.Words {
			marked(t, m.ID, w)
		}
		if slices.Contains(m.Older, m.Name) || len(m.Words) == 0 {
			t.Errorf("%s: its older names are %q with %d sources", m.ID, m.Older, len(m.Words))
		}
	}
}

// marked fails for a sentence with a paper's mark in it.
func marked(t *testing.T, who string, w cited.Words) {
	t.Helper()
	for _, s := range w.Sentences {
		if marks.MatchString(s) {
			t.Errorf("%s: %q points at a paper's references", who, s)
		}
	}
}

// FR-011, FR-052: no step or moment has a paper's marks in it; a chart has something to draw
// and says itself how it was measured.
func TestTheStepsStandAlone(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all.Past.Moments() {
		marked(t, m.ID, m.Words)
	}
	for _, s := range all.Path.Steps() {
		for _, w := range s.Words {
			marked(t, s.ID, w)
		}
		for _, c := range s.Charts {
			if leaning(c) {
				t.Errorf("%s: %s has %d lines, %q, %q", s.ID, c.ID, len(c.Lines), c.Conditions, c.Samples)
			}
		}
	}
	good := all.Path.Steps()[slices.IndexFunc(all.Path.Steps(), func(s making.Step) bool { return len(s.Charts) > 0 })].Charts[0]
	for name, plant := range map[string]func(*making.Chart){
		"no lines":       func(c *making.Chart) { c.Lines = nil },
		"as above":       func(c *making.Chart) { c.Conditions = "As above." },
		"see the paper":  func(c *making.Chart) { c.Samples = "see paper" },
		"read the paper": func(c *making.Chart) { c.Samples = "a trial; read the paper" },
	} {
		bad := good
		plant(&bad)
		if leaning(bad) && !leaning(good) {
			continue
		}
		t.Errorf("%s goes unseen", name)
	}
	for _, s := range []string{"It is stretched (49).", "It is hot (2, 22).", "It grows [9].", "It is so [4,66,68], too.", "It sporulates1,2."} {
		if !marks.MatchString(s) {
			t.Errorf("the marks of %q go unseen", s)
		}
	}
	for _, s := range []string{"It is made in two steps: (1) the first and (2) the second.", "Banjara et al. (2015) saw it.", "It weighs 1,5 kg."} {
		if marks.MatchString(s) {
			t.Errorf("%q is taken for marks", s)
		}
	}
}

// leaning says that a chart has nothing to draw or sends its reader elsewhere.
func leaning(c making.Chart) bool {
	said := strings.ToLower(c.Conditions + " " + c.Samples)
	return len(c.Lines) == 0 || strings.Contains(said, "as above") || strings.Contains(said, "see paper") || strings.Contains(said, "read the paper")
}

// FR-040: a country has its common English name; the list is in the order of the names.
func TestTheCountriesHaveTheirCommonNames(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	formal := regexp.MustCompile(`Federation|Republic of|Kingdom of|State of|, `)
	last := ""
	for _, c := range all.Places.Countries() {
		if formal.MatchString(c.Name) || c.Name < last {
			t.Errorf("%s is %q, after %q", c.Code, c.Name, last)
		}
		last = c.Name
	}
	if !formal.MatchString("Russian Federation") {
		t.Error("a formal name goes unseen")
	}
}

// Each fault is found where it is planted.
func TestAFaultInTheListsIsFound(t *testing.T) {
	t.Parallel()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	good := *all.Cheeses.Cheese("camembert")
	if wrong := all.faulty(good); len(wrong) != 0 || len(good.Spots) == 0 || good.Picture == nil {
		t.Fatalf("camembert has a fault to begin with: %q", wrong)
	}
	picture := func(change func(*cited.Picture)) func(*cheeses.Cheese) {
		return func(c *cheeses.Cheese) {
			p := *c.Picture
			change(&p)
			c.Picture = &p
		}
	}
	maker := func(name string) func(*cheeses.Cheese) {
		return picture(func(p *cited.Picture) { p.Maker = name })
	}
	named := func(name string) func(*cheeses.Cheese) {
		return func(c *cheeses.Cheese) { c.Names = []cheeses.Protected{{Names: []string{name}, Date: "2000-01-01"}} }
	}
	said := func(words string) func(*cheeses.Cheese) {
		return func(c *cheeses.Cheese) { c.Words[0] = []string{words} }
	}
	for name, plant := range map[string]func(*cheeses.Cheese){
		"no maker": maker(""), "a signature": maker("Somebody (talk) 10:00, 1 May 2007 (UTC)"), "an entity": maker("A &amp; B"),
		"a place of a person": maker("Somebody from Somewhere"), "a comma": maker("Somebody ,"), "a wiki": maker("Somebody at English Wikipedia"),
		"no sum":          picture(func(p *cited.Picture) { p.Sum = "" }),
		"no copy":         picture(func(p *cited.Picture) { p.Copy = "" }),
		"no licence":      picture(func(p *cited.Picture) { p.LicenceAddress = "" }),
		"its own name":    func(c *cheeses.Cheese) { c.Native = c.Name },
		"a page of lists": func(c *cheeses.Cheese) { c.Also = []string{"List of cheeses"} },
		"a region":        func(c *cheeses.Cheese) { c.Region = "Here,; there" },
		"no words":        func(c *cheeses.Cheese) { c.Words = [cheeses.Topics][]string{} },
		"Arabic words":    said("It is called جبنة."), "a link": said("See https://example.com."), "half a sentence": said("It is made of"),
		"a stray mark": func(c *cheeses.Cheese) { c.Said[0] = "Cows;; ewes" }, "a paper's mark": said("It grows [9]."),
		"no date": func(c *cheeses.Cheese) { c.Names = []cheeses.Protected{{}} }, "half a name": named("Queijos (Queijo de"), "two names": named("One / Other"),
		"a figure twice": func(c *cheeses.Cheese) { c.Names = twice() },
		"a bound reached": func(c *cheeses.Cheese) {
			c.Names = []cheeses.Protected{{Date: "2000-01-01", Figures: []cheeses.Figure{{Field: cheeses.Weight, Stated: cheeses.Stated{Most: nine()}, Phrase: "from 5,5 to less than 9 kg"}}}}
		},
		"a place at sea":     func(c *cheeses.Cheese) { c.Spots = []cheeses.Spot{{Lat: 45, Lon: -30, Of: "the sea"}} },
		"a place of another": func(c *cheeses.Cheese) { c.Lands = []string{"NO"} },
	} {
		bad := good
		plant(&bad)
		if len(all.faulty(bad)) == 0 {
			t.Errorf("%s goes unseen", name)
		}
	}
}

// twice is a protected name with a figure said twice.
func twice() []cheeses.Protected {
	f := cheeses.Figure{Field: cheeses.Weight, Stated: cheeses.Stated{Most: nine()}, Phrase: "at most 9 kg"}
	return []cheeses.Protected{{Date: "2000-01-01", Figures: []cheeses.Figure{f, f}}}
}

// nine is nine kilograms.
func nine() *cheeses.Amount {
	n, _ := figures.Parse("9")
	return &cheeses.Amount{Number: n, Unit: cheeses.Kilograms}
}

// The words built in have no email address of anybody.
func TestNoEmailIsBuiltIn(t *testing.T) {
	t.Parallel()
	if !email.MatchString("write to somebody@example.com") {
		t.Error("an address goes unseen")
	}
	names, err := fs.Glob(files, under+"/*.json")
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	for _, name := range names {
		raw, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if found := email.FindString(string(raw)); found != "" {
			t.Errorf("%s has %q", name, found)
		}
	}
}
