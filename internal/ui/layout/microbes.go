package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Microbes is where the parts of the pages of the microbes sit: the shelves of the list fill
// Shelves, so many to a page and Most tiles across one of them.
type Microbes struct {
	Shelves       image.Rectangle
	PerPage, Most int
	One           Microbe
}

// Microbe is one microbe's page: its picture, its words beside and under that, then a band of
// tiles to the foot of Band. Links are the steps it works in; there are none where they stand
// in the strip of buttons.
type Microbe struct {
	Photo   image.Rectangle
	What    atlas.Column // what it is, over its words
	Words   Flow
	Band    image.Rectangle
	Across  int // how many tiles the band has
	Named   int // how many of those its cheeses have at the least
	Links   image.Rectangle
	LinksY  int
	Stepped int // how many steps the strip has room for
}

// Flow is where a passage runs beside a picture, then under it where it is longer: Beside has
// lines down to Turn, Under from there to Foot.
type Flow struct {
	Beside, Under atlas.Column
	Turn, Foot    int
}

func (g *Geometry) microbes() {
	const (
		photoW, apart    = 820, 40
		whatDown, wordsY = 50, 178 // from the page's top
	)
	x, w := g.Across()
	m := Microbes{Shelves: image.Rect(x, atlas.PageTop, x+w, g.End()), PerPage: 2, Most: 6}
	photoH, bandTop, across, stepped, foot := 580, 990, 5, 3, g.End()
	if !g.Wide() {
		const linksUp, linkH, titleUp, over = 78, 78, 18, 66
		m.PerPage, m.Most = 4, 3
		photoH, bandTop, across, stepped = 640, 1290, 4, 1
		m.One.Links = rect(x, g.End()-linksUp, w, linkH)
		m.One.LinksY = m.One.Links.Min.Y - titleUp
		foot = m.One.Links.Min.Y - over
	}
	right := x + photoW + apart
	m.One.Photo = rect(x, atlas.PageTop, photoW, photoH)
	m.One.What = atlas.Column{X: right, Room: x + w - right, TitleY: atlas.PageTop + whatDown}
	m.One.Words = Flow{
		Beside: atlas.Column{X: right, Room: x + w - right, TitleY: atlas.PageTop + wordsY}, Under: atlas.Column{X: x, Room: w},
		Turn: atlas.PageTop + photoH, Foot: bandTop,
	}
	m.One.Band = image.Rect(x, bandTop, x+w, foot)
	m.One.Across, m.One.Named, m.One.Stepped = across, 2, stepped
	g.Microbes = m
}

// Shelved is a tile of the list: that in place Of of a group.
type Shelved struct {
	Group, Of int
	Box       image.Rectangle
}

// ShelfBar is the heading over a group.
type ShelfBar struct {
	Group int
	Box   image.Rectangle
}

// ShelfPage is a page of the list.
type ShelfPage struct {
	Bars  []ShelfBar
	Tiles []Shelved
}

// portion is some of a group on one shelf, from one place to before another.
type portion struct{ group, from, to int }

// Pages lays groups of so many each on shelves. The tiles of a group fill each of its shelves;
// two small groups share one. A group stays on one page where a page holds it.
func (m Microbes) Pages(sizes []int) (pages []ShelfPage) {
	const few = 2 // a group so small has no shelf of its own beside another
	var blocks [][][]portion
	small := false
	for g, n := range sizes {
		if last := len(blocks) - 1; n <= few && small {
			blocks[last][0] = append(blocks[last][0], portion{g, 0, n})
			small = false
			continue
		}
		small = n <= few
		blocks = append(blocks, m.shelvesOf(g, n))
	}
	var page [][]portion
	for _, b := range blocks {
		if len(page) > 0 && len(page)+len(b) > m.PerPage {
			pages, page = append(pages, m.placed(page)), nil
		}
		for len(b) > m.PerPage {
			pages, b = append(pages, m.placed(b[:m.PerPage])), b[m.PerPage:]
		}
		page = append(page, b...)
	}
	return append(pages, m.placed(page))
}

// shelvesOf are the shelves of a group of n, as even as they can be, the fuller first.
func (m Microbes) shelvesOf(group, n int) (out [][]portion) {
	from := 0
	for left := (n + m.Most - 1) / m.Most; left > 0; left-- {
		to := from + (n-from+left-1)/left
		out, from = append(out, []portion{{group, from, to}}), to
	}
	return out
}

// placed is a page of shelves that fill it, their tiles of one height.
func (m Microbes) placed(shelves [][]portion) (page ShelfPage) {
	const gap = 14
	headed := func(i int) bool { return i == 0 || shelves[i][0].from == 0 }
	bars := 0
	for i := range shelves {
		if headed(i) {
			bars++
		}
	}
	tall := (m.Shelves.Dy() - bars*atlas.HeadBar - max(0, len(shelves)-1)*gap) / max(1, len(shelves))
	y := m.Shelves.Min.Y
	for i, shelf := range shelves {
		n := 0
		for _, p := range shelf {
			n += p.to - p.from
		}
		top := y
		if headed(i) {
			top += atlas.HeadBar
		}
		boxes := atlas.Grid(image.Rect(m.Shelves.Min.X, top, m.Shelves.Max.X, top+tall), n, 1, gap)
		for _, p := range shelf {
			for k := p.from; k < p.to; k++ {
				page.Tiles = append(page.Tiles, Shelved{p.group, k, boxes[k-p.from]})
			}
			if headed(i) {
				page.Bars = append(page.Bars, ShelfBar{p.group, image.Rect(boxes[0].Min.X, y, boxes[p.to-p.from-1].Max.X, top)})
			}
			boxes = boxes[p.to-p.from:]
		}
		y = top + tall + gap
	}
	return page
}
