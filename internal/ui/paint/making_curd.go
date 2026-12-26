package paint

import (
	"math"

	"inkfromage/internal/ui/theme"
)

// largeSteps are the drawings of the steps' pages, by their IDs; that of the eyes is apart.
var largeSteps = map[string]largeStep{}

func init() {
	for _, some := range []map[string]largeStep{setting, working, ripening, inside} {
		for id, l := range some {
			largeSteps[id] = l
		}
	}
}

// size of a cube of curd in the large drawings.
const curdSize = 44

// setting are those of the milk set.
var setting = map[string]largeStep{
	"milk": {parts: []part{
		{"Fat and casein in a water-based fluid", func(a art) {
			a.round(0, 0, 134, theme.White, 5)
			a.fat([3]float64{-60, -44, 32}, [3]float64{42, -66, 22}, [3]float64{58, 26, 36}, [3]float64{-22, 64, 27}, [3]float64{-84, 40, 15}, [3]float64{4, -10, 15})
			for _, m := range []point{{-18, -100}, {98, -30}, {-108, -8}, {22, 104}, {-50, 8}, {90, 78}, {0, -52}, {-76, 88}, {10, 34}, {84, -74}} {
				a.Disc(m[0], m[1], 9, theme.Casein)
			}
		}},
		{"A fat globule in its membrane", func(a art) {
			a.round(0, 0, 118, theme.Membrane, 5)
			a.round(0, 0, 94, theme.Fat, 5)
		}},
		{"Casein micelles: like charges keep them apart", func(a art) {
			a.micelle(0, -88, 48, true, true)
			a.micelle(0, 88, 48, true, true)
		}},
	}},
	"acid": {inTurn: true, parts: []part{
		{"In milk casein has a negative charge", func(a art) {
			for _, m := range []point{{-72, -84}, {74, -70}, {-64, 80}, {76, 88}} {
				a.micelle(m[0], m[1], 38, true, true)
			}
		}},
		{"Acid or starter bacteria are added", func(a art) {
			a.vat(-122, -60, 244, 200, theme.White, .22)
			a.drop(0, -118, 24, theme.Acid)
			a.rod(-64, 60, 22, 18, .4, theme.Enzyme)
			a.rod(10, 98, 22, 18, -.3, theme.Enzyme)
			a.rod(72, 46, 22, 18, -.8, theme.Enzyme)
		}},
		{"Casein tangles into curds", func(a art) {
			at := []point{{-76, -40}, {-28, -74}, {24, -52}, {70, -78}, {92, -20}, {42, 4}, {-14, -14}, {-62, 22}, {-90, 70}, {-34, 80}, {8, 44}, {58, 60}, {98, 40}, {76, 104}, {18, 108}}
			a.lines(9, theme.Black, at)
			for _, m := range at {
				a.micelle(m[0], m[1], 25, false, false)
			}
		}},
	}},
	"rennet": {inTurn: true, parts: []part{
		{"Chymosin cuts the κ-casein strands", func(a art) {
			a.micelle(-30, 24, 74, true, true)
			for _, p := range [][3]float64{{92, -92, 2.4}, {-96, -124, 1.1}} {
				a.bite(p[0], p[1], 34, p[2])
			}
			a.lines(5, theme.Black, []point{{30, -142}, {56, -134}}, []point{{106, 6}, {128, 20}})
		}},
		{"The bare micelles cluster", func(a art) {
			for _, m := range []point{{-60, -56}, {24, -78}, {-20, 14}, {66, -2}, {-82, 78}, {24, 92}, {98, 82}} {
				a.micelle(m[0], m[1], 43, false, false)
			}
		}},
		{"Their network traps fat", func(a art) {
			a.net(126, 63, 10)
			a.fat([3]float64{-64, -62, 24}, [3]float64{64, -64, 20}, [3]float64{0, 2, 25}, [3]float64{-62, 64, 19}, [3]float64{66, 62, 25})
		}},
	}},
	"curd-whey": {inTurn: true, parts: []part{
		{"A moist gel, cut into small cubes", func(a art) {
			a.vat(-125, -70, 250, 210, theme.Curd, .12)
			for x := -75.0; x <= 75; x += 50 {
				a.lines(outline, theme.Black, []point{{x, -44}, {x, 137}})
			}
			for y := 0.0; y <= 100; y += 46 {
				a.lines(outline, theme.Black, []point{{-122, y}, {122, y}})
			}
			a.lines(9, theme.Black, []point{{25, -44}, {25, -150}})
			a.lines(16, theme.Tool, []point{{25, -160}, {25, -120}})
		}},
		{"Whey leaves the cubes", func(a art) {
			a.vat(-125, -70, 250, 210, theme.Whey, .12)
			a.cubes(curdSize, theme.Curd, point{-102, -30}, point{-32, -20}, point{44, -34}, point{-70, 38}, point{6, 42}, point{74, 24}, point{-108, 90}, point{-34, 90}, point{44, 90})
		}},
		{"Curd stays and whey drains", func(a art) {
			a.lines(8, theme.Black, []point{{-124, -20}, {-124, 34}, {124, 34}, {124, -20}})
			a.cubes(curdSize, theme.Curd, point{-110, -14}, point{-62, -14}, point{-14, -14}, point{34, -14}, point{76, -14}, point{-84, -60}, point{-36, -60}, point{12, -60}, point{56, -60}, point{-50, -106}, point{4, -106})
			for _, d := range []point{{-90, 74}, {-30, 108}, {34, 76}, {92, 112}} {
				a.drop(d[0], d[1], 14, theme.Whey)
			}
		}},
	}},
	"whey-cheese": {inTurn: true, parts: []part{
		{"Whey still holds about half of the milk solids", func(a art) {
			a.vat(-125, -70, 250, 210, theme.Whey, .12)
			for _, c := range []point{{-86, 0}, {-30, 40}, {24, -12}, {80, 30}, {-76, 90}, {0, 100}, {66, 96}} {
				a.round(c[0], c[1], 11, theme.Curd, thin)
			}
		}},
		{"It is boiled down, as for brunost", func(a art) {
			a.vat(-125, -70, 250, 160, theme.Whey, .4)
			for _, c := range []point{{-86, 20}, {-44, 52}, {0, 18}, {44, 54}, {84, 22}, {-90, 64}, {4, 66}} {
				a.round(c[0], c[1], 11, theme.Curd, thin)
			}
			a.flames(128, 20, 72)
			for x := -60.0; x <= 60; x += 60 {
				a.arrow(point{x, -36}, point{x, -116}, 5)
			}
		}},
		{"The solids make a whey cheese", func(a art) { a.box(-110, -60, 220, 150, theme.Ripe, 5) }},
	}},
}

// bite draws an enzyme: a round with its mouth turned to what it cuts.
func (a art) bite(x, y, r, turn float64) {
	const open, pieces = .55, 24
	line := []point{{x, y}}
	for i := range pieces + 1 {
		sin, cos := math.Sincos(turn + open + (2*math.Pi-open-open)*float64(i)/pieces)
		line = append(line, point{x + r*cos, y + r*sin})
	}
	a.shape(line, theme.Enzyme, outline)
}

// working are those of the curd worked.
var working = map[string]largeStep{
	"cooking": {inTurn: true, parts: []part{
		{"Cut to the size of grains of rice", func(a art) {
			a.vat(-125, -80, 250, 220, theme.Whey, .12)
			a.grains(-100, -30, 6, 5, 40, 34)
		}},
		{"Heated to 53 to 54 °C while it is stirred", func(a art) {
			a.vat(-125, -80, 250, 170, theme.Whey, .15)
			a.grains(-100, -32, 6, 3, 40, 40)
			a.lines(10, theme.Black, []point{{70, -160}, {10, 50}})
			a.lines(22, theme.Black, []point{{18, 24}, {8, 58}})
			a.flames(128, 20, 72)
		}},
		{"At rest the grains settle", func(a art) {
			a.vat(-125, -80, 250, 220, theme.Whey, .12)
			a.grains(-104, 74, 9, 3, 25, 23)
		}},
	}},
	"cheddaring": {inTurn: true, parts: []part{
		{"Slabs are stacked and turned: whey comes out", func(a art) {
			for i, x := range []float64{-104, -86, -110, -92} {
				a.box(x, -90+48*float64(i), 194, 48, theme.Paste, outline)
			}
			for _, d := range []point{{-112, 138}, {-20, 144}, {84, 138}} {
				a.drop(d[0], d[1], 13, theme.Whey)
			}
		}},
		{"Milled into ribbons", func(a art) {
			a.ribbons(-82, -76, 1)
		}},
		{"Salt stops more acid forming", func(a art) {
			a.ribbons(-82, -20, .8)
			a.salt(20, point{-96, -140}, point{-50, -112}, point{-4, -144}, point{44, -112}, point{94, -138}, point{-78, -70}, point{8, -74}, point{84, -72})
		}},
	}},
	"stretching": {inTurn: true, parts: []part{
		{"Hot water goes on the curd", func(a art) {
			a.vat(-125, -80, 250, 220, theme.Water, .15)
			a.cubes(56, theme.Paste, point{-92, 0}, point{-22, 60}, point{40, 6})
			for x := -60.0; x <= 60; x += 60 {
				a.steam(x, -104)
			}
		}},
		{"It is stretched into fibres", func(a art) {
			a.box(-134, -64, 48, 128, theme.Paste, 5)
			a.box(86, -64, 48, 128, theme.Paste, 5)
			for i := range 8 {
				y := -52 + 14.8*float64(i)
				a.lines(5, theme.Black, []point{{-86, y}, {-43, y * .6}, {0, y * .45}, {43, y * .6}, {86, y}})
			}
		}},
		{"A ball of mozzarella", func(a art) {
			a.round(0, 10, 108, theme.White, 5)
			a.lines(outline, theme.Black, []point{{-62, -40}, {-28, -58}, {14, -62}}, []point{{-70, -8}, {-40, -24}, {-6, -30}})
		}},
	}},
	"pressing": {inTurn: true, parts: []part{
		{"Loose curds in a mould", func(a art) {
			a.cubes(curdSize, theme.Paste, point{-104, 78}, point{-50, 72}, point{6, 80}, point{58, 74}, point{-92, 22}, point{-36, 16}, point{20, 24}, point{60, 16}, point{-100, -36}, point{-46, -42}, point{10, -34}, point{56, -44})
			a.mould(-70)
		}},
		{"Pressure drives the whey out", func(a art) {
			a.cubes(51, theme.Paste, point{-110, 72}, point{-56, 72}, point{-2, 72}, point{54, 72}, point{-110, 20}, point{-56, 20}, point{-2, 20}, point{54, 20})
			a.mould(-20)
			a.box(-104, -8, 208, 24, theme.Tool, outline)
			a.arrow(point{0, -140}, point{0, -40}, 12)
			for _, x := range []float64{-118, 118} {
				a.drop(x, 154, 10, theme.Whey)
			}
			a.drop(0, 154, 10, theme.Whey)
		}},
		{"The curds are one solid body", func(a art) { a.box(-118, -30, 236, 150, theme.Paste, 6) }},
	}},
	"salting": {parts: []part{
		{"Mixed into the curds", func(a art) {
			a.cubes(curdSize+8, theme.Paste, point{-122, 70}, point{-60, 62}, point{2, 72}, point{66, 64}, point{-96, 0}, point{-30, -6}, point{36, 2}, point{-62, -70}, point{6, -66})
			a.salt(20, point{-108, -26}, point{82, -38}, point{-14, 56}, point{-60, 54}, point{100, 40}, point{56, 60}, point{-20, -90}, point{-84, -92}, point{-34, 128}, point{54, 130})
		}},
		{"Dry, from the outside", func(a art) {
			a.box(-104, -20, 208, 130, theme.Paste, 5)
			a.salt(20, point{-90, -120}, point{-44, -92}, point{2, -124}, point{48, -90}, point{94, -118}, point{-70, -52}, point{-18, -48}, point{30, -50}, point{76, -50}, point{-122, 20}, point{122, 34}, point{-122, 78}, point{122, 90})
		}},
		{"In brine: salt goes in and water comes out", func(a art) {
			a.vat(-130, -120, 260, 270, theme.Water, .1)
			a.box(-60, -40, 120, 120, theme.Paste, 5)
			a.salt(20, point{-106, -8})
			a.arrow(point{-92, -8}, point{-30, -8}, 6)
			a.salt(20, point{-106, 52})
			a.arrow(point{-92, 52}, point{-30, 52}, 6)
			a.arrow(point{24, 22}, point{100, 22}, 6)
			a.drop(0, 26, 14, theme.Water)
		}},
	}},
}

// grains draws rows of small pieces of curd.
func (a art) grains(x, y float64, across, down int, apart, below float64) {
	const long, thick, turn = 9, 9, .7
	for r := range down {
		for c := range across {
			lean := turn * float64((c+r)%3-1)
			a.rod(x+apart*float64(c), y+below*float64(r), long, thick, lean, theme.Curd)
		}
	}
}

// ribbons draws strips of milled curd that lie across one another.
func (a art) ribbons(x, y, part float64) {
	const long, thick, rows, apart, below = 38, 22, 5, 82, 46
	for r := range rows {
		for c := range 3 {
			lean := .32 * float64(1-(r+c)%2*2)
			a.rod(x+apart*float64(c), y+below*part*float64(r), long*part, thick, lean, theme.Paste)
		}
	}
}

// steam draws one curl of it.
func (a art) steam(x, y float64) {
	a.lines(5, theme.Black, []point{{x, y}, {x + 9, y - 12}, {x - 6, y - 26}, {x + 5, y - 42}})
}
