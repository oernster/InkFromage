package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// World is where the parts of the pages of the world sit. Above is the whole world over the
// map in portrait; it is empty in landscape.
type World struct {
	Map, Above image.Rectangle
	KeyX, KeyY int // where the key starts; KeyY is its baseline
	Words      atlas.Column
	Most       []image.Rectangle // the countries with the most cheeses, along the rows

	// Near is a country's own map, Key what its numbers are, under it; Cheeses is what stands
	// over its list and Rows the list.
	Near    image.Rectangle
	Key     atlas.Column
	Cheeses atlas.Column
	Rows    []image.Rectangle

	Countries []image.Rectangle // the list of all of them
	Note      atlas.Column      // in the place of its buttons where it is one page
}

func (g *Geometry) world() {
	const (
		apart            = 24 // between the columns of a list
		titleDown, under = 44, 74
		noteDown         = 40
		keyDown          = 50 // from the map to the first line of the key
	)
	end := g.End()
	w := World{Note: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: g.Pager.Earlier.Min.Y + noteDown}}
	var list image.Rectangle
	across, rows := 2, 18
	keyTall := 150 // the room of the key
	countriesAcross, countriesDown := 4, 19
	if g.Wide() {
		const mostX, mostTop, mostAcross, mostDown, mostStep, mostTall = 1080, 1018, 3, 4, 356, 54
		w.Map = rect(atlas.Margin, atlas.PageTop, g.Room(), 850)
		w.KeyX, w.KeyY = atlas.Margin, 1056
		w.Words = atlas.Column{X: atlas.Margin, Room: 980, TitleY: 1130}
		for i := range mostAcross * mostDown {
			w.Most = append(w.Most, rect(mostX+i%mostAcross*mostStep, mostTop+i/mostAcross*mostTall, 328, mostTall))
		}
		w.Near = rect(atlas.Margin, atlas.PageTop, 1080, end-atlas.PageTop)
		list = rect(1150, atlas.PageTop, 970, end-atlas.PageTop)
	} else {
		across, rows, keyTall = 3, 12, 110
		countriesAcross, countriesDown = 3, 25
		w.Above = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 620)
		w.Map = rect(atlas.Side, 790, atlas.SideRoom, 780)
		w.KeyX, w.KeyY = atlas.Side, 1632
		w.Words = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1700}
		w.Near = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 900)
		list = rect(atlas.Side, 1070, atlas.SideRoom, end-1070)
		w.Note.X, w.Note.Room = atlas.Side, atlas.SideRoom
	}
	w.Near.Max.Y -= keyTall
	w.Key = atlas.Column{X: w.Near.Min.X, Room: w.Near.Dx(), TitleY: w.Near.Max.Y + keyDown}
	w.Cheeses = atlas.Column{X: list.Min.X, Room: list.Dx(), TitleY: list.Min.Y + titleDown}
	list.Min.Y += under
	w.Rows = listed(list, across, rows, apart)
	all := image.Rect(w.Near.Min.X, atlas.PageTop, w.Near.Min.X+w.Note.Room, end)
	w.Countries = listed(all, countriesAcross, countriesDown, apart+apart)
	g.World = w
}

// listed are the rows of a list down one column after another that fill r.
func listed(r image.Rectangle, across, down, apart int) (out []image.Rectangle) {
	w := (r.Dx() - (across-1)*apart) / across
	for i := range across * down {
		x, row := r.Min.X+i/down*(w+apart), i%down
		out = append(out, image.Rect(x, r.Min.Y+row*r.Dy()/down, x+w, r.Min.Y+(row+1)*r.Dy()/down))
	}
	return out
}
