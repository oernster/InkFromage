package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkfromage/internal/application"
	"inkfromage/internal/ui/theme"
)

// What a tap on a page of the making asks for.
const (
	OpenStep   atlas.Act = MakingActs + iota // the step's place on the path
	NextChart                                // the step's next chart
	FollowStep                               // the link's place among the step's
)

// Making draws the path, the page the subject opens on (FR-050).
func (p *Painter) Making(h worded.Head, of application.MakingPage) atlas.Drawn {
	const edge, namePx, aside, long, wide = 3, atlas.KeyPx, 14, 26, 9
	s, at := p.head(h), p.g.Making
	for i, stage := range of.Stages {
		s.Barred(at.Stages[i].Bar, stage.Name)
		for n, step := range stage.Steps {
			cell := at.Stages[i].Steps[n]
			box := image.Rectangle{Min: cell.Box.Min, Max: image.Pt(min(cell.Box.Max.X+edge, at.Stages[i].Bar.Max.X), cell.Box.Max.Y+edge)} // one line between two
			s.Panel(box, 0, edge, theme.White, theme.Black)
			if draw := smallSteps[step.ID]; draw != nil {
				s.drawing(float64(cell.Art.X), float64(cell.Art.Y), 1, draw)
			}
			s.Shrunk(step.Name, image.Pt(cell.Art.X, cell.NameY), cell.Box.Dx()-aside, canvas.SansBold, canvas.Middle, namePx, atlas.LeastPx)
			s.Spot(cell.Box, OpenStep, step.At)
		}
	}
	for _, tip := range at.Downs {
		s.drawing(float64(tip.X), float64(tip.Y), 1, func(a art) { a.arrow(point{0, -long}, point{0, -wide}, wide) })
	}
	return s.Finish(h)
}

// makingTile draws the subject's tile: a cheese as its eyes form.
func (p *Painter) makingTile(s *sheet, r image.Rectangle, _ application.MakingTile) {
	const inside = 10
	r = r.Inset(inside)
	s.drawing(float64(r.Min.X), float64(r.Min.Y), 1, func(a art) { a.eyes(float64(r.Dx()), float64(r.Dy()), 0) })
}

// stepHead is the head of a step's page. One with a drawing and a chart says both kinds, on two
// lines so that the title keeps its room.
func (p *Painter) stepHead(h worded.Head, both bool) *sheet {
	if !both {
		return p.head(h)
	}
	const px, firstY, step, clear, two = atlas.SmallPx, 58, 46, 20, 2
	s := p.over(p.Headed(h.Title))
	x, anchor := atlas.KindLeft, canvas.Start
	if !s.g.Wide() {
		x, anchor = s.g.Width-atlas.KindRight, canvas.End
	}
	widest := 0
	for i, l := range application.KindsOfStep {
		widest = max(widest, s.WidthOf(l, px, canvas.Sans))
		s.Say(l, image.Pt(x, firstY+i*step), px, canvas.Sans, theme.Black, anchor)
	}
	aside := min(x, s.g.Width-x) + widest + clear
	if s.WidthOf(h.Title, atlas.TitlePx, canvas.SerifBold)/two > s.g.Width/two-aside {
		s.Cut = append(s.Cut, h.Title)
	}
	return s
}

// Step draws a step's page: its drawing, its chart where one is held, its words and what leads
// on from it (FR-051 to FR-053). says is what came of asking for its article.
func (p *Painter) Step(h worded.Head, of application.StepPage, says string) atlas.Drawn {
	const (
		wordsDown, noteUp, noteOver = 66, 62, 58 // from the chart; from the words over the links; from the note
		between                     = 20
		linkPx                      = atlas.KeyPx
	)
	at := p.g.Making.Alone
	if of.Charts > 0 {
		at = p.g.Making.Beside
	}
	s := p.stepHead(h, of.Charts > 0)
	s.Label(of.Drawing, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, atlas.SmallPx, canvas.SansBold, canvas.Start)
	s.largeDrawing(of.ID, at.Art, at.Scale)

	linksY, links := p.g.StepLinks(len(of.Links))
	for i, l := range of.Links {
		s.link(links[i], l.Name, i)
	}
	if len(of.Links) > 0 {
		s.Say("See it in", image.Pt(at.Words.X, linksY), linkPx, canvas.SansBold, theme.Black, canvas.Start)
		linksY -= noteUp
	}
	words := atlas.Passage{Column: at.Words, Foot: linksY, Px: at.WordPx}
	if of.Charts > 0 {
		room := at.Graph.Title.Room
		if of.Charts > 1 {
			s.nextChart(of, at.Graph.Next)
			room = at.Graph.Next.Min.X - between - at.Graph.Title.X
		}
		words.TitleY = s.chart(of.Graph, at.Graph, room) + wordsDown
		words.Foot = s.noted(of.Graph.Note, at.Words, linksY) - noteOver
	}
	s.Passages(of.Words, of.Least, words)
	s.Stepped([]atlas.Button{{Label: of.Before, Act: atlas.Move, At: -1}, {Label: of.After, Act: atlas.Move, At: 1}}, says)
	return s.Finish(h)
}

// nextChart is the button to the step's next chart, with the place of the one showing.
func (s *sheet) nextChart(of application.StepPage, r image.Rectangle) {
	const half, up, down, px = 2, 6, 32, atlas.LeastPx
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	x, mid, room := r.Min.X+r.Dx()/half, r.Min.Y+r.Dy()/half, r.Dx()-atlas.Margin/half
	s.Label("Next chart", image.Pt(x, mid-up), room, px, canvas.SansBold, canvas.Middle)
	s.Label(fmt.Sprintf("%d of %d", of.Chart, of.Charts), image.Pt(x, mid-up+down), room, px, canvas.Sans, canvas.Middle)
	s.Spot(r, NextChart, 0)
}

// noted writes how a chart was measured so that its last line is on foot; it answers the
// baseline of the first.
func (s *sheet) noted(note string, at atlas.Column, foot int) int {
	const px, step = atlas.AppNamePx, 40
	lines := s.Broken(note, at.Room, px, canvas.Sans)
	y := foot - (len(lines)-1)*step
	s.Para(note, image.Pt(at.X, y), at.Room, len(lines), px, step)
	return y
}

// link draws a place that leads to a cheese or a microbe: its name with an arrow head.
func (s *sheet) link(r image.Rectangle, name string, at int) {
	const inside, forHead, wide, back, tip, half, down = 20, 56, 5, 38, 22, 14, 14
	s.Panel(r, 0, thin, theme.White, theme.Black)
	mid := r.Min.Y + r.Dy()/2
	s.Shrunk(name, image.Pt(r.Min.X+inside, mid+down), r.Dx()-inside-forHead, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.LeastPx)
	x, y := float64(r.Max.X), float64(mid)
	screens.Strokes(s.Canvas, theme.Black, wide, []point{{x - back, y - half}, {x - tip, y}, {x - back, y + half}})
	s.Spot(r, FollowStep, at)
}
