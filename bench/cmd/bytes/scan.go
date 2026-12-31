package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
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
	block = 256 // rows a goroutine decodes and scores at a time
)

var depths = []int{10, 20, 30, 50, 100, 200} // how many of the best by code are looked at for the ten nearest

func scanSets(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	apart := fs.Bool("apart", false, "the forms that keep some values of a row in float32")
	fs.Parse(args)
	if *apart {
		forms = apartForms
	}
	head()
	for _, arg := range fs.Args() {
		s, err := load(arg)
		if err != nil {
			return err
		}
		s.scan(s.name, s.rows.Data)
	}
	return nil
}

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

func head() {
	fmt.Print("set\tmetric\trows\tvalues\tform\tquery")
	for _, d := range depths {
		fmt.Printf("\ttop%d", d)
	}
	fmt.Println()
}

// scan prints for each form how many of the ten nearest rows are among the
// best by code, for a query in float32 and one coded like a row. The forms
// with a range over all rows get it from fitted.
func (s set) scan(name string, fitted []float32) {
	dim := s.rows.Cols
	if s.metric == hnsw.Cosine { // the user of a range over all rows scales them first
		fitted = slices.Clone(fitted)
		if err := vec.Normalize(fitted, dim); err != nil {
			panic(err)
		}
	}
	truth := s.nearest()
	for _, f := range forms {
		code := f.fit(fitted, dim)
		coded := slices.Clone(s.test.Data)
		for i := 0; i < len(coded); i += dim {
			q := coded[i : i+dim]
			if s.metric == hnsw.Cosine {
				vec.Normalize(q, dim)
			}
			// A product ranks alike whatever the query is multiplied by, so
			// the query has a range of its own where the rows share one.
			if s.metric != hnsw.L2 && (f.name == "one" || f.name == "one-offset") {
				f.fit(q, dim)(q)
			} else {
				code(q)
			}
		}
		for _, q := range []struct {
			name string
			data []float32
		}{{"float32", s.test.Data}, {"byte", coded}} {
			if f.name == "float32" && q.name == "byte" {
				continue
			}
			best := s.best(q.data, depths[len(depths)-1], code)
			fmt.Printf("%s\t%s\t%d\t%d\t%s\t%s", name, [...]string{"ip", "l2", "cosine"}[s.metric], s.rows.Rows, dim, f.name, q.name)
			for _, d := range depths {
				found := 0
				for i, b := range best {
					within := 0
					for _, h := range b[:min(d, len(b))] {
						if s.exact(i, h.ID) >= truth[i] {
							within++
						}
					}
					found += min(within, k)
				}
				fmt.Printf("\t%.4f", float64(found)/float64(k*len(best)))
			}
			fmt.Println()
		}
	}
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
	for i, b := range s.best(s.test.Data, 100, func([]float32) {}) {
		var d []float64
		for _, h := range b {
			d = append(d, s.exact(i, h.ID))
		}
		slices.Sort(d)
		out[i] = d[len(d)-k]
	}
	return out
}

// best returns per query the n rows with the best scores once code has
// replaced them, best first.
func (s set) best(queries []float32, n int, code func([]float32)) [][]vec.Hit {
	dim := s.rows.Cols
	workers := runtime.GOMAXPROCS(0)
	all := make([][][]vec.Hit, workers)
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			top := make([][]vec.Hit, s.test.Rows)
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
					code(x)
					inv[r] = float32(1 / math.Sqrt(vec.Dot(x, x)))
				}
				for i := range top {
					q := queries[i*dim : (i+1)*dim]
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
						top[i] = keep(top[i], vec.Hit{ID: int32(from + r), Score: float64(v)}, n)
					}
				}
			}
			all[w] = top
		})
	}
	wg.Wait()
	out := make([][]vec.Hit, s.test.Rows)
	for i := range out {
		for _, top := range all {
			out[i] = append(out[i], top[i]...)
		}
		slices.SortFunc(out[i], func(a, b vec.Hit) int {
			if better(a, b) {
				return -1
			}
			return 1
		})
		out[i] = out[i][:min(n, len(out[i]))]
	}
	return out
}

func better(a, b vec.Hit) bool { return a.Score > b.Score || a.Score == b.Score && a.ID < b.ID }

// keep puts x into h, a heap of the n best with the worst on top.
func keep(h []vec.Hit, x vec.Hit, n int) []vec.Hit {
	if len(h) < n {
		h = append(h, x)
		for i := len(h) - 1; i > 0 && better(h[(i-1)/2], h[i]); i = (i - 1) / 2 {
			h[i], h[(i-1)/2] = h[(i-1)/2], h[i]
		}
		return h
	}
	if !better(x, h[0]) {
		return h
	}
	h[0] = x
	for i := 0; ; {
		w := i
		for c := 2*i + 1; c <= 2*i+2 && c < n; c++ {
			if better(h[w], h[c]) {
				w = c
			}
		}
		if w == i {
			return h
		}
		h[i], h[w] = h[w], h[i]
		i = w
	}
}

// misfits scans the first 100,000 rows of a set by each metric, as they are
// and after changes that a range can fit badly. The forms with a range over
// all rows get it from the first hundredth of the rows where the store has
// seen no more, and otherwise from all.
func misfits(args []string) error {
	fs := flag.NewFlagSet("misfits", flag.ExitOnError)
	apart := fs.Bool("apart", false, "the forms that keep some values of a row in float32")
	fs.Parse(args)
	if *apart {
		forms = apartForms
	}
	base, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	const n = 100_000
	dim := base.rows.Cols
	head()
	for _, c := range []struct {
		name  string
		seen  int // rows that set the range
		apply func(rows, queries []float32, r *rand.Rand)
	}{
		{"as given", n, func(_, _ []float32, _ *rand.Rand) {}},
		{"grows tenfold, range of all", n, grow},
		{"grows tenfold, range of the first 1%", n / 100, grow},
		{"one value x100 in one row", n, func(rows, _ []float32, r *rand.Rand) { rows[r.IntN(len(rows))] *= 100 }},
		{"one value x100 in 1% of rows", n, func(rows, _ []float32, r *rand.Rand) {
			for range n / 100 {
				rows[r.IntN(len(rows))] *= 100
			}
		}},
		{"one dimension x30", n, func(rows, queries []float32, _ *rand.Rand) {
			for _, d := range [][]float32{rows, queries} {
				for i := 0; i < len(d); i += dim {
					d[i] *= 30
				}
			}
		}},
		{"lengths exp(N(0,1))", n, func(rows, _ []float32, r *rand.Rand) {
			for i := 0; i < len(rows); i += dim {
				scale(rows[i:i+dim], math.Exp(r.NormFloat64()))
			}
		}},
		{"far from zero, all values + 1", n, func(rows, queries []float32, _ *rand.Rand) {
			for _, d := range [][]float32{rows, queries} {
				for i := range d {
					d[i]++
				}
			}
		}},
	} {
		s := base
		s.rows.Rows = n
		s.rows.Data = slices.Clone(base.rows.Data[:n*dim])
		s.test.Data = slices.Clone(base.test.Data)
		c.apply(s.rows.Data, s.test.Data, rand.New(rand.NewPCG(1, 2)))
		for _, s.metric = range []hnsw.Metric{hnsw.L2, hnsw.Cosine, hnsw.InnerProduct} {
			s.scan(c.name, s.rows.Data[:c.seen*dim])
		}
	}
	return nil
}

// grow makes the rows longer one after the other, the last ten times as long
// as the first, and the queries as long as rows anywhere among them.
func grow(rows, queries []float32, r *rand.Rand) {
	dim := len(queries) / 1000
	n := len(rows) / dim
	for i := range n {
		scale(rows[i*dim:(i+1)*dim], math.Pow(10, float64(i)/float64(n-1)))
	}
	for i := 0; i < len(queries); i += dim {
		scale(queries[i:i+dim], math.Pow(10, r.Float64()))
	}
}

func scale(x []float32, by float64) {
	for j := range x {
		x[j] = float32(float64(x[j]) * by)
	}
}
