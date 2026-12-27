package application

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"

	"inkfromage/internal/domain/making"
)

// drawnAs is what each step's drawing is of.
var drawnAs = map[string]string{
	"milk": "what floats in milk", "acid": "how acid makes curd", "rennet": "how rennet makes curd", "curd-whey": "curd parts from whey",
	"whey-cheese": "a cheese from what is left", "cooking": "as for Parmigiano Reggiano", "cheddaring": "what is done to the slabs",
	"stretching": "how a curd is stretched", "pressing": "from loose curds to one body", "salting": "three ways to salt", "ripening": "where a cheese ripens",
	"bloomy": "how a white rind grows", "washed": "how a washed rind grows", "blue": "how blue veins form", "eyes": "how an eye forms",
	"water-activity": "the vapour over a food", "proteolysis": "a protein taken apart", "lipolysis": "a fat taken apart", "crystals": "where crystals form",
	"melting": "what heat does to it",
}

// opensWith are the sentences each step's page has, by how each starts: those that stand
// alone and tell what is drawn. A page shows as many as it has room for.
var opensWith = map[string][]string{
	"milk": {"Milk is an emulsion", "Each fat globule is", "In cow's milk, 90", "There are several competing", "These kappa-casein molecules", "Each casein micelle is",
		"Both the fat globules"},
	"acid":      {"Some fresh cheeses are", "The acidification can be", "More commonly starter bacteria", "The increased acidity causes", "Since milk's pH is"},
	"rennet":    {"One of the main", "Cleavage removes the slightly", "Because negative charges repel", "With the GMP removed", "The solid truncated casein", "Curd made from rennet"},
	"curd-whey": {"Producing cheese curds is", "Once the cheese curd", "The smaller the curds", "As the curd is"},
	"whey-cheese": {"Whey cheese is a", "In cheese production, after", "Whey cheese is made",
		"While working at the"},
	"cooking":        {"The curd is cut", "When stirring is stopped", "Syneresis occurs and cheese", "Cheeses that are heated"},
	"cheddaring":     {"\"Cheddaring\" refers to an", "The curd is cut", "During this process the", "The curd is then"},
	"stretching":     {"Stretching (Mozzarella, Provolone)", "Fresh curds are stretched", "The curd mass is", "Stretched curd, for which"},
	"pressing":       {"Most cheeses are given", "The pressure drives out", "The cheesemakers placed the", "The more whey that", "Less moisture meant that"},
	"salting":        {"Some cheeses are salted", "Most cheeses have the", "During brining and ripening", "Brined or pickled cheese"},
	"ripening":       {"A newborn cheese is", "As a cheese ages", "This transformation is largely", "Where the ripening occurs", "Mould-ripened cheeses ripen faster"},
	"bloomy":         {"The surface of each", "This affinage produces the", "By taking the cheese"},
	"washed":         {"Washed-rind or smear-ripened cheeses", "This encourages the growth", "The growth of Brevibacterium", "Washed-rind cheeses can be"},
	"blue":           {"Blue cheese is any", "Blue Stilton's distinctive blue", "At the beginning of", "Some blue cheeses are", "Throughout the ripening process"},
	"eyes":           {"The eyes are formed", "In Swiss-type cheeses, the", "The CO₂ so produced", "In Dutch-type cheeses, the"},
	"water-activity": {"In food science, water", "Pure water has a", "Lower aw substances tend", "If a product is", "Water activity is not"},
	"proteolysis":    {"During proteolysis, chymosin and", "Free amino acids steadily"},
	"lipolysis":      {"Lipolysis refers to the", "Throughout the ripening process"},
	"crystals":       {"In studies of Parmigiano-Reggiano", "The texture is firm", "Furthermore, PXRD has tentatively", "Crystals also sometimes develop"},
	"melting": {"At refrigerator temperatures, the", "Above room temperatures, most", "Rennet-curdled cheeses have a", "When enough protein bonds", "Acid-set cheeses, including halloumi",
		"When cooked, these cheeses"},
}

// spoken are the sentences of a step's page with the sources they are from. A step none are
// chosen for has all of its own.
func spoken(s *making.Step) (words []string, from []cited.Source) {
	var used []cited.Words
	for _, start := range opensWith[s.ID] {
		for _, w := range s.Words {
			for _, sentence := range w.Sentences {
				if strings.HasPrefix(sentence, start) {
					words, used = append(words, sentence), append(used, w)
				}
			}
		}
	}
	if len(words) == 0 {
		used = s.Words
		for _, w := range s.Words {
			words = append(words, w.Sentences...)
		}
	}
	return words, cited.Sources(used)
}

// ofWikipedia starts the name of a source that is an article there.
const ofWikipedia = "Wikipedia: "

// wordsFrom credits the sources of a page's words: Wikipedia once, each paper by its number
// in PubMed Central.
func wordsFrom(of []cited.Source) string {
	var said []string
	papers, seen := map[string][]string{}, false
	var licences []string
	for _, s := range of {
		if strings.HasPrefix(s.Name, ofWikipedia) {
			seen = true
			continue
		}
		if papers[s.Licence] == nil {
			licences = append(licences, s.Licence)
		}
		at := strings.Split(strings.Trim(s.Address, "/"), "/")
		papers[s.Licence] = append(papers[s.Licence], at[len(at)-1])
	}
	if seen {
		said = append(said, wiki)
	}
	for _, l := range licences {
		said = append(said, strings.Join(papers[l], " and ")+", "+l)
	}
	return "Words: " + strings.Join(said, "; ") + "."
}

// longCredit is how many letters a line of credits holds in portrait.
const longCredit = 92

// chartFrom adds the credit of a chart to that of the words: who measured it, where that was
// published and when. Where the line has no room the journal is left to About these figures; where
// it still has none the chart's credit is the end of its note.
func chartFrom(words string, of cited.Source) (line, noted string) {
	parts := strings.Split(of.Name, ", ")
	who, year := parts[0], parts[len(parts)-1]
	first, others := strings.CutSuffix(who, " and others")
	var last []string
	for _, name := range strings.Split(first, " and ") {
		names := strings.Fields(name)
		last = append(last, names[len(names)-1])
	}
	who = strings.Join(last, " and ")
	if others {
		who += " and others"
	}
	said := "Chart: " + who
	if journal := parts[max(0, len(parts)-2)]; len(parts) > 2 {
		if whole := words + " " + said + ", " + journal + ", " + year + ", " + of.Licence + "."; len([]rune(whole)) <= longCredit {
			return whole, ""
		}
	}
	said += ", " + year + ", " + of.Licence + "."
	if short := words + " " + said; len([]rune(short)) <= longCredit {
		return short, ""
	}
	return words, " " + said
}

// reaching is how many of the words, from the first, it takes to have some of all that the
// credit names, in which Wikipedia is one; never fewer than two where there are two.
func reaching(s *making.Step, words []string) int {
	n := 2
	seen := map[string]bool{}
	for i, sentence := range words {
		for _, w := range s.Words {
			name := w.From.Name
			if strings.HasPrefix(name, ofWikipedia) {
				name = ofWikipedia
			}
			if slices.Contains(w.Sentences, sentence) && !seen[name] {
				seen[name], n = true, max(n, i+1)
			}
		}
	}
	return min(n, len(words))
}
