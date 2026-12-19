package ann

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// Dist is the benchmark's distance between two unit rows: one minus their
// inner product in float64, summed in vec.Dot's fixed order, so it is the
// same on every platform. On rows scaled to unit length it is 1 − cosine
// to within about 1e-7 (CheckUnit).
func Dist(a, b []float32) float64 { return 1 - vec.Dot(a, b) }

// L2Dist is the benchmark's distance between two rows of a euclidean set:
// their Euclidean distance in float64, the squares of the differences
// summed in order, so it is the same on every platform.
func L2Dist(a, b []float32) float64 {
	b = b[:len(a)]
	var s float64
	for i, v := range a {
		d := float64(v) - float64(b[i])
		s += float64(d * d) // no fused multiply-add
	}
	return math.Sqrt(s)
}

// Space is a dataset's distance, named as ann-benchmarks names it.
type Space struct {
	Name   string
	Dist   func(a, b []float32) float64 // the truth's and the recall's distance
	Metric hnsw.Metric                  // the one vecindex's graph is built with
}

var (
	// Angular is 1 − the inner product of unit rows (D013), which vecindex
	// searches by inner product.
	Angular = Space{"angular", Dist, hnsw.InnerProduct}
	// Euclidean is the Euclidean distance, which vecindex searches by L2
	// (D029).
	Euclidean = Space{"euclidean", L2Dist, hnsw.L2}
)

// ParseSpace returns the space named name.
func ParseSpace(name string) (Space, error) {
	for _, s := range []Space{Angular, Euclidean} {
		if s.Name == name {
			return s, nil
		}
	}
	return Space{}, fmt.Errorf("space %q, want angular or euclidean", name)
}

// ReadSpace returns the space of the dataset directory dir, named in its
// file space, which py/convert.py writes; a directory without the file,
// converted before it existed, is angular.
func ReadSpace(dir string) (Space, error) {
	b, err := os.ReadFile(filepath.Join(dir, "space"))
	if os.IsNotExist(err) {
		return Angular, nil
	}
	if err != nil {
		return Space{}, err
	}
	return ParseSpace(strings.TrimSpace(string(b)))
}

// Check returns an error naming the first row of m the space cannot take:
// one whose norm is not 1 for Angular (CheckUnit), one with a NaN or
// infinite value for Euclidean. Either reads every row once, which maps
// every page of a mapped matrix.
func (s Space) Check(m Matrix[float32]) error {
	if s.Name == Angular.Name {
		return CheckUnit(m)
	}
	for i, v := range m.Data {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return fmt.Errorf("row %d, column %d is %v", i/m.Cols, i%m.Cols, v)
		}
	}
	return nil
}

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

// Truth returns, per query of test, the k rows of train nearest by dist,
// nearest first, ties to the lower ID, and their distances; workers
// goroutines share the queries.
func Truth(train, test Matrix[float32], k, workers int, dist func(a, b []float32) float64) (Matrix[int32], Matrix[float64]) {
	k = min(k, train.Rows)
	ids := Matrix[int32]{Rows: test.Rows, Cols: k, Data: make([]int32, test.Rows*k)}
	ds := Matrix[float64]{Rows: test.Rows, Cols: k, Data: make([]float64, test.Rows*k)}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range max(1, workers) {
		wg.Go(func() {
			h := make([]neighbor, 0, k)
			for i := int(next.Add(1) - 1); i < test.Rows; i = int(next.Add(1) - 1) {
				h = nearest(train, test.Row(i), k, dist, h[:0])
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

// nearest returns a heap, worst on top, of the k rows nearest q by dist.
func nearest(train Matrix[float32], q []float32, k int, dist func(a, b []float32) float64, h []neighbor) []neighbor {
	for r := range train.Rows {
		c := neighbor{dist(q, train.Row(r)), int32(r)}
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
