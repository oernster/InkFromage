package app

import (
	"fmt"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkfromage/internal/application"
	"inkfromage/internal/domain/microbes"
	"inkfromage/internal/ui/paint"
	"inkfromage/testkit"
)

func (p drawn) Microbes(h worded.Head, of application.MicrobesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Microbes(h, of, page), "microbes: page %d", page)
}

func (p drawn) Microbe(h worded.Head, of application.MicrobePage, page int, says string) atlas.Drawn {
	return p.Said(p.Painter.Microbe(h, of, page, says), "microbe: %s, page %d", h.Title, page)
}

// FR-001, FR-008, FR-060: the subject opens from its tile, its pages turn, a tile opens its
// microbe and the foot leads back to the page of the list that has it.
func TestTheMicrobesOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Microbes)
	r.Sees("microbes: page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("microbes: page 1")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("microbes: page 1")
	const lactis = 10 // after ten moulds
	r.Does(paint.OpenMicrobe, lactis)
	r.Sees("microbe: Lactococcus lactis, page 0")
	r.Does(atlas.Move, -1)
	r.Sees("microbe: Fusarium domesticum")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("microbes: page -1")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-061: a microbe leads to its cheeses, of which the band turns to more, to a step it works
// in and to another of its group.
func TestWhereAMicrobeLeads(t *testing.T) {
	t.Parallel()
	open := func() *rig {
		r := opened(t, application.Microbes)
		r.Sees("microbes: page 0")
		r.Does(paint.OpenMicrobe, 0)
		r.Sees("microbe: Penicillium roqueforti")
		return r
	}
	r := open()
	r.Does(paint.MicrobeCheese, 0)
	r.Sees("cheese: Roquefort")
	r = open()
	r.Does(paint.MicrobeStep, 0)
	r.Sees("step: ")

	r = opened(t, application.Microbes)
	r.Sees("microbes: page 0")
	const commune, glaucum = 3, 4
	r.Does(paint.OpenMicrobe, commune)
	r.Sees("microbe: Penicillium commune")
	r.Does(paint.OpenMicrobe, glaucum) // among the others of its group
	r.Sees("microbe: Penicillium glaucum")

	r = opened(t, application.Microbes)
	r.Sees("microbes: page 0")
	linens := slices.IndexFunc(testkit.Sources().Microbes.Each(), func(m microbes.Microbe) bool { return m.ID == "brevibacterium-linens" })
	for page := 1; ; page++ {
		if _, here := r.Places.Page.Has(paint.OpenMicrobe, linens); here {
			break
		}
		r.Does(atlas.Turn, page)
		r.Sees(fmt.Sprintf("microbes: page %d", page))
	}
	r.Does(paint.OpenMicrobe, linens)
	r.Sees("microbe: Brevibacterium linens, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("microbe: Brevibacterium linens, page 1")
	r.Does(atlas.Move, 1)
	r.Sees("microbe: Brevibacterium aurantiacum")
	r.Does(atlas.Move, -1)
	r.Sees("microbe: Brevibacterium linens, page 0")
}
