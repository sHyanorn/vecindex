// Command hub counts what one row amid all others does to a graph. It builds an index of made-up rows
// of length one, with such a row at one of several places or without it, and searches for each row by
// its own vector.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const n, dim, queries, k = 20_000, 64, 500, 10

// rows returns count rows of length one. Without lean they point anywhere, and the cosine of two is
// about 0. With it each is 0.8 of one direction and 0.6 of its own, as the vectors of many text models
// are, and the cosine of two is about 0.64.
func rows(r *rand.Rand, count int, lean bool) []float32 {
	out := make([]float32, 0, count*dim)
	for range count {
		v := make([]float32, dim)
		var sum float64
		for j := range v {
			g := r.NormFloat64()
			if lean && j == 0 {
				g = 0
			}
			v[j], sum = float32(g), sum+g*g
		}
		own := 1.0
		if lean {
			own = 0.6
		}
		for j := range v {
			v[j] *= float32(own / math.Sqrt(sum))
		}
		if lean {
			v[0] = 0.8
		}
		out = append(out, v...)
	}
	return out
}

// score ranks as the metric does.
func score(m hnsw.Metric, a, b []float32) float64 {
	switch m {
	case hnsw.L2:
		return -float64(vec.L2Sq32(a, b))
	case hnsw.Cosine:
		return float64(vec.Dot32(a, b)) / math.Sqrt(float64(vec.Dot32(a, a))*float64(vec.Dot32(b, b)))
	}
	return float64(vec.Dot32(a, b))
}

func each(count int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for i := int(next.Add(1) - 1); i < count; i = int(next.Add(1) - 1) {
				f(i)
			}
		})
	}
	wg.Wait()
}

type searcher interface {
	Search(q []float32, k, ef int, skip func(int32) bool) []vec.Hit
}

// count returns the share of rows that a search for themselves does not return at ef 200 and 1,000,
// and recall@10 at 200 and 1,000 over queries of the same kind, both without the row at hub.
func count(x searcher, m hnsw.Metric, data, qs []float32, hub int) (miss, recall [2]float64) {
	row := func(i int) []float32 { return data[i*dim : (i+1)*dim] }
	total := len(data) / dim
	skip := func(i int32) bool { return int(i) == hub }
	for e, ef := range []int{200, 1000} {
		var missed, found atomic.Int64
		each(total, func(i int) {
			if i != hub && !slices.ContainsFunc(x.Search(row(i), k, ef, nil), func(h vec.Hit) bool { return int(h.ID) == i }) {
				missed.Add(1)
			}
		})
		each(queries, func(q int) {
			v := qs[q*dim : (q+1)*dim]
			all := make([]vec.Hit, 0, total)
			for i := range total {
				if i != hub {
					all = append(all, vec.Hit{ID: int32(i), Score: score(m, v, row(i))})
				}
			}
			slices.SortFunc(all, func(a, b vec.Hit) int {
				if a.Score > b.Score {
					return -1
				}
				if a.Score < b.Score {
					return 1
				}
				return int(a.ID - b.ID)
			})
			for _, h := range x.Search(v, k, ef, skip) {
				if slices.ContainsFunc(all[:k], func(a vec.Hit) bool { return a.ID == h.ID }) {
					found.Add(1)
				}
			}
		})
		miss[e] = 100 * float64(missed.Load()) / n
		recall[e] = float64(found.Load()) / (queries * k)
	}
	return
}

func main() {
	fmt.Println("rows\tmetric\tthe row\tat\tseed\tmissed %, ef 200\tef 1000\trecall@10, ef 200\tef 1000")
	type job struct {
		rows string
		m    hnsw.Metric
		name string
		hub  string
	}
	places := []int{-1, 0, 100, 1000, n / 2, n}
	for _, j := range []job{
		{"any way", hnsw.L2, "L2", "zeros"}, {"any way", hnsw.L2, "L2", "a tenth as long"},
		{"one way", hnsw.L2, "L2", "mean"}, {"one way", hnsw.Cosine, "Cosine", "mean"},
		{"any way", hnsw.InnerProduct, "InnerProduct", "zeros"}, {"one way", hnsw.InnerProduct, "InnerProduct", "mean"},
		{"one way", hnsw.L2, "L2", "zeros"},
	} {
		for seed := uint64(1); seed <= 3; seed++ {
			r := rand.New(rand.NewPCG(seed, 1))
			base, qs := rows(r, n, j.rows == "one way"), rows(r, queries, j.rows == "one way")
			hub := make([]float32, dim)
			switch j.hub {
			case "mean":
				for i, v := range base {
					hub[i%dim] += v / n
				}
			case "a tenth as long":
				for i, v := range rows(r, 1, false) {
					hub[i] = v / 10
				}
			}
			for _, at := range places {
				data, place := base, "none"
				if at >= 0 {
					data, place = slices.Insert(slices.Clone(base), at*dim, hub...), fmt.Sprint(at+1)
				}
				x, err := hnsw.Build(data, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: seed, Workers: 1, Metric: j.m})
				if err != nil {
					panic(err)
				}
				line := func(place string, x searcher) {
					miss, recall := count(x, j.m, data, qs, at)
					fmt.Printf("%s\t%s\t%s\t%s\t%d\t%.2f\t%.2f\t%.3f\t%.3f\n", j.rows, j.name, j.hub, place, seed, miss[0], miss[1], recall[0], recall[1])
				}
				line(place, x)
				if at == 0 { // and without it again
					m, err := hnsw.NewMutableFrom(x, n+1, hnsw.Config{M: 16, EfConstruction: 200, Seed: seed, Workers: 1, Metric: j.m})
					if err == nil {
						err = m.Delete(0)
					}
					if err != nil {
						panic(err)
					}
					m.Repair()
					line("1, deleted", m)
				}
			}
		}
	}
}
