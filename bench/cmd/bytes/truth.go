package main

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const (
	k     = 10
	block = 256 // rows a goroutine scores at a time
)

var depths = []int{10, 20, 30, 50, 100, 200} // how many of the best by bytes are looked at for the ten nearest

// truthFile writes the scores of the tenth best rows for py/bytes_duel.py.
func truthFile(args []string) error {
	for _, arg := range args {
		s, err := load(arg)
		if err != nil {
			return err
		}
		_, dir, _ := strings.Cut(arg, ":")
		if err := ann.WriteMatrix(dir+"/truth.f64", ann.Matrix[float64]{Rows: s.test.Rows, Cols: 1, Data: s.nearest()}); err != nil {
			return err
		}
	}
	return nil
}

// exact is the score of row r for query i in float64.
func (s set) exact(i int, r int32) float64 {
	q, x := s.test.Row(i), s.rows.Row(int(r))
	switch s.metric {
	case hnsw.L2:
		var sum float64
		for j, v := range q {
			d := float64(v) - float64(x[j])
			sum += float64(d * d)
		}
		return -sum
	case hnsw.Cosine:
		return vec.Dot(q, x) / math.Sqrt(vec.Dot(x, x))
	}
	return vec.Dot(q, x)
}

// nearest returns per query the tenth best score in float64. The 100 best by
// float32 hold the ten best: they lie further apart than its rounding.
func (s set) nearest() []float64 {
	out := make([]float64, s.test.Rows)
	for i, b := range s.best(100) {
		var d []float64
		for _, h := range b {
			d = append(d, s.exact(i, h.ID))
		}
		slices.Sort(d)
		out[i] = d[len(d)-k]
	}
	return out
}

// best returns per query the n rows with the best scores by float32, best first.
func (s set) best(n int) [][]vec.Hit {
	dim := s.rows.Cols
	workers := runtime.GOMAXPROCS(0)
	all := make([][]*vec.Top, workers)
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			top := make([]*vec.Top, s.test.Rows)
			for i := range top {
				top[i] = vec.NewTop(n)
			}
			buf, ids, score := make([]float32, block*dim), make([]int32, block), make([]float32, block)
			inv := make([]float32, block)
			for i := range ids {
				ids[i] = int32(i)
			}
			for {
				from := int(next.Add(block)) - block
				if from >= s.rows.Rows {
					break
				}
				m := min(block, s.rows.Rows-from)
				rows := buf[:copy(buf, s.rows.Data[from*dim:(from+m)*dim])]
				if s.metric == hnsw.Cosine {
					vec.Normalize(rows, dim)
				}
				for r := range m {
					x := rows[r*dim : (r+1)*dim]
					inv[r] = float32(1 / math.Sqrt(vec.Dot(x, x)))
				}
				for i := range top {
					q := s.test.Row(i)
					if s.metric == hnsw.L2 {
						vec.L2Sq32Rows(q, rows, ids[:m], score[:m])
					} else {
						vec.Dot32Rows(q, rows, ids[:m], score[:m])
					}
					for r, v := range score[:m] {
						switch s.metric {
						case hnsw.L2:
							v = -v
						case hnsw.Cosine:
							v *= inv[r]
						}
						top[i].Push(vec.Hit{ID: int32(from + r), Score: float64(v)})
					}
				}
			}
			all[w] = top
		})
	}
	wg.Wait()
	out := make([][]vec.Hit, s.test.Rows)
	for i := range out {
		best := vec.NewTop(n)
		for _, top := range all {
			for _, h := range top[i].Hits() {
				best.Push(h)
			}
		}
		out[i] = best.Hits()
	}
	return out
}
