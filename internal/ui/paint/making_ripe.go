package paint

import (
	"image/color"
	"math"

	"inkfromage/internal/ui/theme"
)

// ripening are the drawings of a cheese that ripens.
var ripening = map[string]largeStep{
	"ripening": {parts: []part{
		{"It takes from a few days to several years", func(a art) {
			for r, col := range []color.Color{theme.White, theme.Paste, theme.Ripe} {
				y := -140 + 98*float64(r)
				for x := -84.0; x <= 84; x += 84 {
					a.box(x-34, y, 68, 58, col, outline)
				}
				a.lines(9, theme.Black, []point{{-130, y + 64}, {130, y + 64}})
			}
		}},
		{"From the surface, as Camembert and Brie do", func(a art) {
			a.fuzz(-112, -62, 26, 14, outline, 17)
			a.wedge(-120, -62, 240, 170, theme.White, theme.Paste, 20)
			for x := -60.0; x <= 80; x += 70 {
				a.arrow(point{x, -34}, point{x, 6}, 7)
				a.arrow(point{x, 82}, point{x, 42}, 7)
			}
		}},
		{"From inside, as Stilton does", func(a art) {
			a.wedge(-120, -90, 240, 200, theme.GreyRind, theme.White, 20)
			for _, v := range []point{{-50, 10}, {10, -10}, {70, 14}} {
				a.veins(v[0], v[1], 12, 11, 4)
			}
			for x := -50.0; x <= 70; x += 60 {
				a.arrow(point{x, -26}, point{x, -54}, 6)
				a.arrow(point{x, 46}, point{x, 74}, 6)
			}
		}},
	}},
	"bloomy": {inTurn: true, parts: []part{
		{"Mould is sprayed on the surface", func(a art) {
			a.box(-110, 20, 220, 104, theme.Paste, 5)
			a.box(-134, -150, 60, 34, theme.Tool, outline)
			for i := range 5 {
				for n := range i + 2 {
					a.Disc(-56+34*float64(i), -134+14*float64(i)+26*float64(n)-7*float64(i), 5.5, theme.Black)
				}
			}
		}},
		{"It grows over the surface", func(a art) {
			a.fuzz(-104, 20, 34, 13, outline, 17)
			a.box(-110, 20, 220, 104, theme.White, 5)
			for _, m := range []point{{-86, 52}, {-52, 92}, {-20, 48}, {18, 96}, {44, 56}, {84, 88}} {
				a.star(m[0], m[1], 14, 3)
			}
		}},
		{"A bloomy rind, creamy inside", func(a art) {
			a.fuzz(-112, -52, 22, 14, outline, 17)
			a.wedge(-120, -52, 240, 176, theme.White, theme.Paste, 22)
		}},
	}},
	"washed": {inTurn: true, parts: []part{
		{"Washed with brine from time to time", func(a art) {
			a.box(-110, 10, 220, 114, theme.Paste, 5)
			for i, y := range []float64{-120, -82, -44} {
				a.ripple(-104+12*float64(i), y, 208, 10, 8)
			}
		}},
		{"Bacteria grow on its surface", func(a art) {
			a.box(-110, 10, 220, 114, theme.Paste, 5)
			for i := range 6 {
				a.rod(-92+37*float64(i), -14, 12, 14, .5*float64(1-i%2*2), theme.Ripe)
				a.rod(-74+37*float64(min(i, 4)), -46, 12, 14, -.4*float64(1-i%2*2), theme.Ripe)
			}
		}},
		{"They give it an orange coat", func(a art) { a.wedge(-120, -40, 240, 170, theme.Ripe, theme.Paste, 22) }},
	}},
	"blue": {inTurn: true, parts: []part{
		{"Pierced with steel needles", func(a art) {
			a.wedge(-120, -30, 240, 170, theme.GreyRind, theme.White, 20)
			for x := -70.0; x <= 80; x += 50 {
				a.lines(7, theme.Black, []point{{x, -140}, {x, 90}})
				a.lines(18, theme.Tool, []point{{x, -146}, {x, -118}})
			}
		}},
		{"Air gets in by the openings", func(a art) {
			a.wedge(-120, -30, 240, 170, theme.GreyRind, theme.White, 20)
			for x := -70.0; x <= 80; x += 50 {
				a.lines(14, theme.Black, []point{{x, -28}, {x, 96}})
				a.lines(7, theme.Air, []point{{x, -28}, {x, 96}})
				a.arrow(point{x, -120}, point{x, -50}, 6)
			}
		}},
		{"Blue mould grows along them", func(a art) {
			a.wedge(-120, -30, 240, 170, theme.GreyRind, theme.White, 20)
			for i, x := range []float64{-70, -20, 30, 80} {
				a.lines(outline, theme.Black, []point{{x, -30}, {x, 96}})
				a.veins(x, 20+12*float64(i%2), 11, 11, 4)
				a.veins(x, 74-10*float64(i%2), 9, 10, 3)
			}
		}},
	}},
}

// inside are those of what goes on in the cheese all the while.
var inside = map[string]largeStep{
	"water-activity": {parts: []part{
		{"Over pure water: a water activity of one", func(a art) {
			a.jar(point{-70, -84}, point{-20, -92}, point{34, -82}, point{78, -94}, point{-84, -34}, point{-34, -42}, point{12, -30}, point{62, -40})
			a.box(-108, 20, 216, 138, theme.Water, outline)
		}},
		{"Over a cheese: a share of that", func(a art) {
			a.jar(point{-64, -88}, point{20, -82}, point{76, -60}, point{-34, -34}, point{44, -28})
			a.box(-80, 40, 160, 118, theme.Paste, outline)
		}},
		{"The lower it is, the fewer microbes grow", func(a art) {
			for i, n := range []int{9, 4, 1} {
				y := -108 + 104*float64(i)
				a.box(-120, y-44, 240, 88, theme.Paste, outline)
				for m := range n {
					a.rod(-90+44*float64(m%5)+20*float64(m/5), y-18+36*float64(m/5), 11, 12, .6*float64(1-m%2*2), theme.Enzyme)
				}
			}
		}},
	}},
	"proteolysis": {inTurn: true, parts: []part{
		{"Casein, a protein", func(a art) {
			var chain []point
			for i := range 30 {
				t := float64(i) / 29
				chain = append(chain, point{-112 + 224*t, 84 * math.Sin(t*4*math.Pi)})
			}
			a.beads(13, theme.Protein, chain...)
		}},
		{"Enzymes of rennet and milk cut it into peptides", func(a art) {
			a.beads(14, theme.Protein, coil(-110, -96, 26, 8, 5)...)
			a.beads(14, theme.Protein, coil(26, -70, 26, 8, 4)...)
			a.beads(14, theme.Protein, coil(-100, 100, 26, 8, 4)...)
			a.beads(14, theme.Protein, coil(12, 92, 26, 8, 5)...)
			a.bite(-46, 6, 34, 1.2)
			a.bite(62, 12, 34, -1.6)
		}},
		{"Enzymes of bacteria free the amino acids", func(a art) {
			for _, p := range []point{{-96, -96}, {-30, -112}, {40, -90}, {100, -110}, {-70, -30}, {4, -34}, {84, -26}, {-104, 40}, {-34, 38}, {40, 44}, {108, 50}, {-74, 106}, {4, 104}, {74, 112}} {
				a.round(p[0], p[1], 16, theme.Protein, thin)
			}
		}},
	}},
	"lipolysis": {inTurn: true, parts: []part{
		{"A triglyceride of the fat", func(a art) {
			a.lines(18, theme.Black, []point{{-104, -90}, {-104, 90}})
			a.lines(10, theme.Black, zigzag(-104, -80, 25, 12, 9), zigzag(-104, 0, 25, 12, 9), zigzag(-104, 80, 25, 12, 9))
		}},
		{"A fatty acid is set free", func(a art) {
			a.lines(18, theme.Black, []point{{-104, -90}, {-104, 90}})
			a.lines(10, theme.Black, zigzag(-104, -80, 25, 12, 9), zigzag(-104, 80, 25, 12, 9))
			a.lines(14, theme.Black, zigzag(-52, 0, 21, 12, 9))
			a.lines(8, theme.Freed, zigzag(-52, 0, 21, 12, 9))
		}},
		{"Compounds with flavour come of it", func(a art) {
			a.box(-110, 20, 220, 104, theme.Paste, 5)
			for i := range 4 {
				x := -78 + 52*float64(i)
				a.lines(6, theme.Freed, coil2(x, 0))
				a.Disc(x, -136, 8, theme.Freed)
			}
		}},
	}},
	"crystals": {parts: []part{
		{"On ageing Cheddar: calcium lactate", func(a art) {
			a.box(-116, -50, 232, 160, theme.Paste, 5)
			for i := range 9 {
				a.star(-104+26*float64(i), -58-5*float64(i%2), 14, outline)
			}
			for _, p := range [][3]float64{{-70, 0, 14}, {-10, 40, 17}, {60, 4, 15}, {-60, 74, 12}, {80, 76, 14}} {
				a.star(p[0], p[1], p[2], outline)
			}
		}},
		{"In long-aged Gouda: tyrosine, hard and crunchy", func(a art) {
			a.wedge(-120, -96, 240, 200, theme.Ripe, theme.Paste, 20)
			a.round(34, 2, 44, theme.White, outline)
			for _, p := range [][3]float64{{-60, -34, 22}, {-46, 46, 18}, {92, -44, 16}, {90, 54, 18}, {34, 2, 22}} {
				a.star(p[0], p[1], p[2], 5)
			}
		}},
		{"Pearls up to 6 mm wide, perhaps leucine", func(a art) {
			a.box(-116, -90, 232, 190, theme.Paste, 5)
			for _, p := range [][3]float64{{-62, -38, 26}, {24, -50, 18}, {78, 6, 28}, {-20, 34, 21}, {-78, 62, 15}, {42, 68, 17}} {
				a.round(p[0], p[1], p[2], theme.White, outline)
			}
		}},
	}},
	"melting": {inTurn: true, parts: []part{
		{"Cold: fat and protein are stiff", func(a art) {
			a.box(-126, -126, 252, 252, theme.White, 5)
			a.net(110, 55, 10)
			for x := -55.0; x <= 55; x += 55 {
				a.fat([3]float64{x + 27, -28, 17}, [3]float64{x - 27, 28, 17}, [3]float64{x, -84, 17}, [3]float64{x, 84, 17})
			}
		}},
		{"Heat breaks the protein net", func(a art) {
			a.lines(10, theme.Casein, []point{{-116, -120}, {-60, -112}, {-20, -126}}, []point{{30, -118}, {84, -126}, {118, -104}}, []point{{-100, -60}, {-70, -20}, {-92, 30}},
				[]point{{-20, -64}, {30, -50}, {44, -10}}, []point{{90, -56}, {104, 0}}, []point{{-40, 30}, {10, 44}, {60, 26}}, []point{{84, 50}, {116, 40}})
			a.fat([3]float64{-46, -76, 21}, [3]float64{62, -80, 18}, [3]float64{-14, -14, 24}, [3]float64{74, 0, 20}, [3]float64{-104, 62, 15}, [3]float64{36, 78, 18}, [3]float64{-56, 76, 17})
			a.flames(136, 18, 76)
		}},
		{"It flows as a viscous liquid", func(a art) { a.melted(1.28) }},
	}},
}

// coil2 is a curl that rises from a surface.
func coil2(x, y float64) (line []point) {
	const rises, bends = 9, 1.4
	for i := range rises + 1 {
		line = append(line, point{x + 10*math.Sin(float64(i)/rises*bends*math.Pi*2), y - 118*float64(i)/rises})
	}
	return line
}
