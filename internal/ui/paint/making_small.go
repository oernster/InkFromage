package paint

import (
	"math"

	"remarkablepro-common/ui/screens"

	"inkfromage/internal/ui/theme"
)

// thin is the edge of the smaller things in a small drawing.
const thin = 3

// smallSteps are the steps' drawings on the path, by their IDs, each in a box of 240 by 120
// about its middle: the places of the approved drawing.
var smallSteps = map[string]func(a art){
	"milk": func(a art) {
		a.round(0, 0, 60, theme.White, outline)
		for _, g := range [][3]float64{{-28, -20, 15}, {18, -30, 10}, {26, 12, 17}, {-10, 28, 12}, {-36, 18, 7}, {2, -4, 7}} {
			a.round(g[0], g[1], g[2], theme.Fat, thin)
		}
		for _, m := range []point{{-8, -44}, {44, -14}, {-48, -4}, {10, 46}, {-22, 4}, {40, 34}} {
			a.Disc(m[0], m[1], 5.5, theme.Casein)
		}
	},
	"acid": func(a art) {
		a.vat(-80, -26, 160, 86, theme.White, .25)
		a.drop(0, -38, 14, theme.Acid)
	},
	"rennet": func(a art) {
		a.vat(-80, -26, 160, 86, theme.Gel, .25)
		a.drop(0, -38, 14, theme.Enzyme)
		for x := -40.0; x <= 40; x += 40 {
			a.lines(thin, theme.Black, []point{{x, -2}, {x, 58}})
		}
	},
	"curd-whey": func(a art) {
		a.vat(-90, -60, 180, 116, theme.Whey, .2)
		a.cubes(24, theme.Curd, point{-70, -36}, point{-32, -22}, point{6, -38}, point{44, -24}, point{-52, -8}, point{24, -8}, point{-76, 24}, point{-14, 22}, point{48, 20})
	},
	"cooking": func(a art) {
		a.vat(-90, -60, 180, 84, theme.Whey, .2)
		a.cubes(24, theme.Curd, point{-70, -36}, point{-32, -22}, point{6, -38}, point{44, -24}, point{-52, -8}, point{24, -8})
		a.flames(48, 11, 50)
	},
	"whey-cheese": func(a art) {
		a.vat(-90, -48, 180, 78, theme.Whey, .25)
		for _, c := range []point{{-60, -30}, {-20, -36}, {24, -28}, {60, -34}, {0, -20}} {
			a.round(c[0], c[1], 11, theme.Curd, thin)
		}
		a.flames(50, 10, 50)
	},
	"cheddaring": func(a art) {
		for i, x := range []float64{-86, -70, -92, -76} {
			a.box(x, -56+28*float64(i), 160, 28, theme.Paste, outline)
		}
	},
	"stretching": func(a art) {
		a.box(-112, -34, 36, 68, theme.Paste, outline)
		a.box(76, -34, 36, 68, theme.Paste, outline)
		a.strands(76, 5)
	},
	"pressing": func(a art) {
		a.box(-70, -14, 140, 66, theme.Paste, outline)
		a.box(-84, -28, 168, 16, theme.Tool, outline)
		a.arrow(point{0, -64}, point{0, -38}, 7)
		a.drop(-92, 44, 9, theme.Water)
		a.drop(92, 44, 9, theme.Water)
	},
	"salting": func(a art) {
		a.box(-74, -8, 148, 62, theme.Paste, outline)
		a.salt(12, point{-60, -54}, point{-30, -36}, point{0, -56}, point{32, -38}, point{60, -52}, point{-44, -22}, point{14, -22}, point{48, -20})
	},
	"ripening": func(a art) {
		for x := -74.0; x <= 74; x += 74 {
			a.box(x-30, -52, 60, 36, theme.Paste, outline)
			a.box(x-30, 6, 60, 36, theme.Ripe, outline)
		}
		a.lines(7, theme.Black, []point{{-118, -12}, {118, -12}}, []point{{-118, 46}, {118, 46}})
	},
	"bloomy": func(a art) {
		a.fuzz(-100, -34, 18, 10, thin, 21)
		a.wedge(-104, -34, 208, 84, theme.White, theme.Paste, 16)
	},
	"washed": func(a art) {
		a.wedge(-104, -26, 208, 78, theme.Ripe, theme.Paste, 16)
		for x := -100.0; x <= 40; x += 70 {
			a.ripple(x, -48, 64, 8, 6)
		}
	},
	"blue": func(a art) {
		a.wedge(-104, -56, 208, 110, theme.GreyRind, theme.White, 16)
		for _, x := range []float64{-60, -10, 40, 84} {
			a.lines(thin, theme.Black, []point{{x, -56}, {x, 32}})
		}
		for _, v := range [][3]float64{{-60, -24, 5}, {-60, 18, 3}, {-10, 0, 6}, {40, -20, 4}, {40, 24, 5}, {84, 2, 3}} {
			a.veins(v[0], v[1], 9, 9, int(v[2]))
		}
	},
	"eyes": func(a art) {
		a.wedge(-104, -56, 208, 110, theme.Ripe, theme.Paste, 16)
		for _, e := range [][3]float64{{-52, -10, 19}, {4, -26, 13}, {48, 12, 22}, {-8, 24, 11}, {74, -26, 9}} {
			a.round(e[0], e[1], e[2], theme.White, outline)
		}
	},
	"water-activity": func(a art) {
		a.drop(-70, 4, 26, theme.Water)
		a.drop(0, -12, 26, theme.Water)
		a.drop(70, 10, 26, theme.Water)
		a.salt(18, point{-94, 34}, point{-44, -34}, point{-26, 24}, point{28, 30}, point{30, -44}, point{98, -26}, point{100, 40})
	},
	"proteolysis": func(a art) {
		a.beads(9, theme.Protein, coil(-112, -34, 17, 10, 14)...)
		for n, p := range []point{{-100, 28}, {-26, 38}, {30, 24}, {84, 38}} {
			var chain []point
			for i := range 2 + n%2 {
				chain = append(chain, point{p[0] + 17*float64(i), p[1]})
			}
			a.beads(9, theme.Protein, chain...)
		}
	},
	"lipolysis": func(a art) {
		a.lines(12, theme.Black, []point{{-90, -50}, {-90, 50}})
		a.lines(7, theme.Black, zigzag(-90, -46, 18, 8, 10), zigzag(-90, 46, 18, 8, 10))
		a.lines(7, theme.Freed, zigzag(-56, 0, 18, 8, 10))
	},
	"crystals": func(a art) {
		a.wedge(-104, -56, 208, 110, theme.Ripe, theme.Paste, 16)
		for _, c := range [][3]float64{{-50, -18, 20}, {20, 10, 24}, {70, -26, 16}, {-20, 28, 12}} {
			a.star(c[0], c[1], c[2], outline)
		}
	},
	"melting": func(a art) { a.melted(1) },
}

// coil is the points of a long chain that winds.
func coil(x, y, step, high float64, n int) (line []point) {
	for i := range n {
		line = append(line, point{x + step*float64(i), y + high*math.Sin(float64(i))})
	}
	return line
}

// strands draws the fibres between two ends of a curd pulled apart, half as far as reach
// from the middle on each side.
func (a art) strands(reach, wide float64) {
	const fibres, first, apart, near, middle = 6, -28, 11.2, .55, .4
	for i := range fibres {
		y := first + apart*float64(i)
		a.lines(wide, theme.Black, []point{{-reach, y}, {-reach / 2, y * near}, {0, y * middle}, {reach / 2, y * near}, {reach, y}})
	}
}

// melted draws a cheese that runs down, as many times as large.
func (a art) melted(large float64) {
	const wide = 5
	var at point
	line := []point{}
	to := func(bend [6]float64) { // each from the end of the last, as the drawing has them
		for i := range bend {
			bend[i] += at[i%2]
		}
		line = append(line, screens.Curve(at, bend)[1:]...)
		at = point{bend[4], bend[5]}
	}
	curl := func(cx, cy, x, y float64) { // a bend with one handle
		const part = 2.0 / 3
		to([6]float64{cx * part, cy * part, x + (cx-x)*part, y + (cy-y)*part, x, y})
	}
	straight := func(x, y float64) { curl(x/2, y/2, x, y) }
	at = point{-100, -46}
	line = append(line, at)
	straight(200, 0)
	straight(0, 36)
	curl(-6, 50, -22, 50)
	curl(-16, 0, -20, -36)
	curl(-10, -8, -20, 0)
	curl(-6, 58, -26, 58)
	curl(-20, 0, -24, -58)
	curl(-14, -8, -26, 0)
	curl(-4, 40, -22, 40)
	curl(-20, 0, -40, -54)
	for i := range line {
		line[i][0] *= large
		line[i][1] *= large
	}
	a.shape(line, theme.Paste, wide)
}
