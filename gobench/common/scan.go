package common

import "sort"

// Scan returns the ten nearest rows, by L2 or by cosine.
func Scan(data []float32, dim int, q []float32, l2 bool) []int32 {
	type h struct {
		d float64
		i int32
	}
	best := []h{}
	for i := 0; i*dim < len(data); i++ {
		r := data[i*dim : (i+1)*dim]
		var d, n float64
		if l2 {
			var s float32
			for j, x := range r {
				e := x - q[j]
				s += e * e
			}
			d = float64(s)
		} else {
			var s, t float32
			for j, x := range r {
				s += x * q[j]
				t += x * x
			}
			n = float64(t)
			d = -float64(s) * abs(float64(s)) / n
		}
		if len(best) < 10 || d < best[9].d {
			k := sort.Search(len(best), func(k int) bool { return best[k].d > d })
			best = append(best, h{})
			copy(best[k+1:], best[k:])
			best[k] = h{d, int32(i)}
			best = best[:min(10, len(best))]
		}
	}
	o := make([]int32, len(best))
	for i, b := range best {
		o[i] = b.i
	}
	return o
}
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
