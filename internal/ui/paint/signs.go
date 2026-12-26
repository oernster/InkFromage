package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
)

// firsts are the foot's second control: from an inner page of a subject the way back to
// the one it opens on, from that one the way on to another subject.
var firsts = atlas.Firsts{
	Control: map[int]atlas.Control{
		int(application.Cheeses): atlas.ToList, int(application.World): back("Atlas"), int(application.Making): back("Steps"),
		int(application.Microbes): back("Microbes"), int(application.History): back("History"), int(application.Tastings): back("Tastings"),
	},
	Onward: map[int]atlas.Control{
		int(application.Cheeses): on(application.Tastings, "Tastings"), int(application.World): on(application.Cheeses, "Cheeses"), int(application.Making): on(application.Cheeses, "Cheeses"),
		int(application.Microbes): on(application.Making, "Steps"), int(application.History): on(application.Cheeses, "Cheeses"), int(application.Tastings): on(application.Cheeses, "Cheeses"),
	},
}

// back goes to the page the subject opens on.
func back(label string) atlas.Control { return atlas.Control{Label: label, Nav: atlas.NavFirst} }

// on opens another subject as its tile does.
func on(s application.Subject, label string) atlas.Control {
	return atlas.Control{Label: label, Act: atlas.Open, At: slices.Index(application.Subjects, s)}
}
