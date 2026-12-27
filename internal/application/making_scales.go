package application

import (
	"math"
	"strconv"
	"strings"

	"inkfromage/internal/domain/making"
)

// scale is a graph's from end to end in even steps. In powers it goes by powers of ten.
type scale struct {
	from, to, step float64
	powers, logged bool // logged is for values that are themselves the powers
	cold           bool // that there may be less than nought
}

// inPowers starts the unit of values that are themselves powers of ten.
const inPowers = "log10 "

// hair is what a sum may be out by for being kept in binary.
const hair = 1e-9

// along is a scale that holds low and high, from nought where that is asked for or near.
func along(low, high float64, nought bool) scale {
	const steps, near = 5, 0.25
	if nought || low >= 0 && low < near*high {
		low = min(low, 0)
		if low > -hair {
			low = 0
		}
	}
	if high <= low {
		high = low + 1
	}
	step := round((high - low) / steps)
	return scale{from: math.Floor(low/step+hair) * step, to: math.Ceil(high/step-hair) * step, step: step}
}

// round is the least easy step that is no smaller than one worked out.
func round(step float64) float64 {
	const ten = 10
	unit := math.Pow(ten, math.Floor(math.Log10(step)))
	for _, easy := range []float64{1, 2, 2.5, 5} {
		if easy*unit >= step-hair*unit {
			return easy * unit
		}
	}
	return ten * unit
}

// scaleOf is the one that the values of lines go by with what they may be out by.
func scaleOf(lines []making.Line, nought bool) scale {
	s := scale{powers: countsMicrobes(lines[0].Unit), logged: strings.HasPrefix(lines[0].Unit, inPowers), cold: lines[0].Unit == degrees}
	low, high := math.Inf(1), math.Inf(-1)
	for _, l := range lines {
		for _, p := range l.Points {
			from, to := s.reach(p)
			low, high = min(low, from), max(high, to)
		}
	}
	if !s.powers {
		return along(low, high, nought)
	}
	const steps = 4
	step := max(1, math.Ceil((high-low)/steps-hair))
	s.from, s.to, s.step = math.Floor(low/step)*step, math.Ceil(high/step)*step, step
	return s
}

// count is a value as the scale goes by it.
func (s scale) count(v float64) float64 {
	if s.powers && !s.logged {
		return math.Log10(max(v, 1)) // fewer than one is none
	}
	return v
}

// degrees is the unit of what may be less than nought.
const degrees = "°C"

// reach is what a value lies between by what its paper gives after ± or as the least and the
// most. There is never less than none of a thing, however much its amounts differ.
func (s scale) reach(p making.Point) (low, high float64) {
	low, high, ranges := p.Between()
	if !ranges {
		_, by, _ := p.Give()
		low, high = p.Value-by, p.Value+by
	}
	if !s.cold {
		low = max(low, min(p.Value, 0))
	}
	return s.count(low), s.count(high)
}

// part is how far along the scale a value is, from 0 to 1.
func (s scale) part(v float64) float64 { return (v - s.from) / (s.to - s.from) }

// marks are the figures along the scale.
func (s scale) marks() (out []Mark) {
	const most, ten = 6, 10
	places := 0
	for at := s.step; places < most && math.Abs(at-math.Round(at)) > hair*ten; at *= ten {
		places++
	}
	for i := range int(math.Round((s.to-s.from)/s.step)) + 1 {
		v := s.from + float64(i)*s.step
		label := strconv.FormatFloat(v, 'f', places, 64)
		if s.powers {
			label = tens(int(math.Round(v)))
		}
		out = append(out, Mark{At: s.part(v), Label: label})
	}
	return out
}

// tens writes a power of ten as a number: 10k for ten thousand, M for million, B for billion.
func tens(power int) string {
	const each = 3
	thousands := []string{"", "k", "M", "B", "T"}
	at := min(power/each, len(thousands)-1)
	return strconv.Itoa(int(math.Pow10(power-at*each))) + thousands[at]
}
