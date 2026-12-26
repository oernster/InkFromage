package fit

import (
	"strings"
	"testing"

	"inkfromage/internal/application"
)

// FR-050 to FR-053: the path holds its words; so does every step's page with each of its charts.
func TestMakingFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Making)
		r.Fits("the path", r.p.Making(r.Head(), r.TheMaking()))
		for _, stage := range r.TheMaking().Stages {
			for _, s := range stage.Steps {
				r.OpenStep(s.At)
				for range max(1, r.TheStep().Charts) {
					of := r.TheStep()
					r.Letters(s.Name, strings.Join(append(of.Words, of.Graph.Title, of.Graph.Note, r.Head().Credit), " "))
					r.Fits(s.Name+": "+of.Graph.Title, r.p.Step(r.Head(), of, ""))
					r.NextChart()
				}
			}
		}
	})
}
