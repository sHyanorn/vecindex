package main

import (
	"math"

	"github.com/sHyanorn/vecindex/vec"
)

// A form codes rows. fit looks at the rows that set its range and returns a
// function that replaces a row by what its code stands for.
type form struct {
	name string
	fit  func(rows []float32, dim int) func([]float32)
}

var forms = []form{
	{"float32", func([]float32, int) func([]float32) { return func([]float32) {} }},
	{"one", func(rows []float32, dim int) func([]float32) {
		a := largest(rows)
		return func(x []float32) { even(x, a) }
	}},
	{"one-offset", func(rows []float32, dim int) func([]float32) {
		lo, hi := ends(rows)
		return func(x []float32) { steps(x, lo, hi) }
	}},
	{"dim", func(rows []float32, dim int) func([]float32) {
		r, err := vec.FitInt8(rows, dim)
		if err != nil {
			panic(err)
		}
		return func(x []float32) {
			for j := range x {
				steps(x[j:j+1], r.Min[j], r.Max[j])
			}
		}
	}},
	{"row", func([]float32, int) func([]float32) {
		return func(x []float32) { even(x, largest(x)) }
	}},
	{"row-offset", func([]float32, int) func([]float32) {
		return func(x []float32) { lo, hi := ends(x); steps(x, lo, hi) }
	}},
}

func largest(x []float32) float32 {
	lo, hi := ends(x)
	return max(-lo, hi)
}

func ends(x []float32) (lo, hi float32) {
	lo, hi = x[0], x[0]
	for _, v := range x {
		lo, hi = min(lo, v), max(hi, v)
	}
	return lo, hi
}

// even codes x in 127 equal steps to each side of 0, up to a, and back.
func even(x []float32, a float32) {
	s := float64(a) / 127
	for j, v := range x {
		c := 0.0
		if s > 0 {
			c = min(max(math.RoundToEven(float64(v)/s), -127), 127)
		}
		x[j] = float32(c * s)
	}
}

// steps codes x in 255 equal steps from lo to hi, and back.
func steps(x []float32, lo, hi float32) {
	s := (float64(hi) - float64(lo)) / 255
	for j, v := range x {
		c := 0.0
		if s > 0 {
			c = min(max(math.RoundToEven((float64(v)-float64(lo))/s), 0), 255)
		}
		x[j] = float32(float64(lo) + float64(c*s))
	}
}
