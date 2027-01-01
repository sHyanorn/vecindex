package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// A vector follows from its slot and its version.
const (
	dim     = 192
	slots   = 180000
	centres = 1000
	genSeed = 20270101
)

const (
	plain = iota
	small // one of about 13 near copies
	heavy // one of about 360 near copies, more than ef
)

var (
	sigma, mean [dim]float64
	centre      [centres][9][dim]float32 // a centre and 8 around it
	zipfT       []float64
)

func init() {
	r := rand.New(rand.NewPCG(genSeed, 1))
	for j, p := range r.Perm(dim) {
		sigma[j] = math.Pow(1+float64(p), -0.35)
		mean[j] = 0.4 * sigma[j] * r.NormFloat64()
	}
	for c := range centre {
		for s := range centre[c] {
			for j := range dim {
				if s == 0 {
					centre[c][s][j] = float32(sigma[j] * r.NormFloat64())
				} else {
					centre[c][s][j] = centre[c][0][j] + float32(0.6*sigma[j]*r.NormFloat64())
				}
			}
		}
	}
	sum := 0.0
	for i := range 300 {
		sum += 1 / math.Pow(float64(i+1), 0.9)
		zipfT = append(zipfT, sum)
	}
}

func zipf(r *rand.Rand) int {
	x := r.Float64() * zipfT[len(zipfT)-1]
	for i, s := range zipfT {
		if x < s {
			return i
		}
	}
	return len(zipfT) - 1
}

// gen returns the kind of (slot, ver), and fills v if it is not nil.
func gen(slot, ver uint32, v []float32) int {
	r := rand.New(rand.NewPCG(genSeed+uint64(slot), uint64(ver)))
	kind, shift := plain, 7*int(ver) // the topics move on
	if *still {
		shift = 0
	}
	c, sub := (zipf(r)+shift)%centres, r.IntN(9)
	x := r.Float64()
	noise, scale := 0.9, 0.5+1.5*r.Float64()
	switch {
	case x < 0.01:
		kind, c, sub, noise = heavy, r.IntN(5), 1, 0.01
	case x < 0.04:
		kind, c, sub, noise = small, 100+r.IntN(400), 2, 0.01
	}
	if v == nil {
		return kind
	}
	if r.Float64() >= 0.5 { // the draws for the fields, which are left out here
		zipf(r)
	}
	r.Float64()
	r.IntN(5)
	for j := range v {
		v[j] = float32(scale * (mean[j] + float64(centre[c][sub][j]) + noise*sigma[j]*r.NormFloat64()))
	}
	return kind
}

// id: an odd slot gets a new ID after each delete, an even one keeps its own.
func id(slot, ver uint32) string {
	if slot%2 == 1 {
		return fmt.Sprintf("d%06d.%d", slot, ver/8)
	}
	return fmt.Sprintf("d%06d", slot)
}
