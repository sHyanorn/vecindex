package ann

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/vec"
)

// Dist is the benchmark's distance between two unit rows: one minus their
// inner product in float64, summed in vec.Dot's fixed order, so it is the
// same on every platform. On rows scaled to unit length it is 1 − cosine
// to within about 1e-7 (CheckUnit).
func Dist(a, b []float32) float64 { return 1 - vec.Dot(a, b) }

// UnitTol bounds |‖row‖ − 1| for a row scaled to unit length in float64
// and rounded to float32, whose norm is then 1 to within about 1e-7.
const UnitTol = 1e-5

// CheckUnit returns an error naming the first row of m whose norm differs
// from 1 by more than UnitTol.
func CheckUnit(m Matrix[float32]) error {
	for i := range m.Rows {
		r := m.Row(i)
		if n := math.Sqrt(vec.Dot(r, r)); !(math.Abs(n-1) <= UnitTol) {
			return fmt.Errorf("row %d has norm %v, want 1 within %g: rows must be scaled to unit length", i, n, UnitTol)
		}
	}
	return nil
}

// neighbor is a row and its distance to a query.
type neighbor struct {
	d  float64
	id int32
}

func worse(a, b neighbor) bool { return a.d > b.d || (a.d == b.d && a.id > b.id) }

// Truth returns, per query of test, the k rows of train nearest by Dist,
// nearest first, ties to the lower ID, and their distances; workers
// goroutines share the queries.
func Truth(train, test Matrix[float32], k, workers int) (Matrix[int32], Matrix[float64]) {
	k = min(k, train.Rows)
	ids := Matrix[int32]{Rows: test.Rows, Cols: k, Data: make([]int32, test.Rows*k)}
	ds := Matrix[float64]{Rows: test.Rows, Cols: k, Data: make([]float64, test.Rows*k)}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range max(1, workers) {
		wg.Go(func() {
			h := make([]neighbor, 0, k)
			for i := int(next.Add(1) - 1); i < test.Rows; i = int(next.Add(1) - 1) {
				h = nearest(train, test.Row(i), k, h[:0])
				for j := len(h) - 1; j >= 0; j-- { // pop worst first into the last slot
					ids.Data[i*k+j], ds.Data[i*k+j] = h[0].id, h[0].d
					h = popWorst(h)
				}
			}
		})
	}
	wg.Wait()
	return ids, ds
}

// nearest returns a heap, worst on top, of the k rows nearest q.
func nearest(train Matrix[float32], q []float32, k int, h []neighbor) []neighbor {
	for r := range train.Rows {
		c := neighbor{Dist(q, train.Row(r)), int32(r)}
		if len(h) < k {
			h = pushWorst(h, c)
		} else if worse(h[0], c) {
			h[0] = c
			siftDown(h)
		}
	}
	return h
}

func pushWorst(h []neighbor, c neighbor) []neighbor {
	h = append(h, c)
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if !worse(h[i], h[p]) {
			break
		}
		h[i], h[p] = h[p], h[i]
		i = p
	}
	return h
}

func popWorst(h []neighbor) []neighbor {
	h[0] = h[len(h)-1]
	h = h[:len(h)-1]
	siftDown(h)
	return h
}

func siftDown(h []neighbor) {
	for i := 0; ; {
		w, l, r := i, 2*i+1, 2*i+2
		if l < len(h) && worse(h[l], h[w]) {
			w = l
		}
		if r < len(h) && worse(h[r], h[w]) {
			w = r
		}
		if w == i {
			return
		}
		h[i], h[w] = h[w], h[i]
		i = w
	}
}
