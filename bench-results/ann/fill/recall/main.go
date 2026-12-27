// Command recall makes the comparison of D066: over the same rows and levels an
// index by Insert, row by row, and one by InsertAll in calls of up to 1,000 rows.
// Its argument is the directory of base.f32 and query.f32.
package main

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func matrix(path string) []float32 {
	b, err := os.ReadFile(path)
	check(err)
	v := make([]float32, len(b)/4)
	_, err = binary.Decode(b, binary.LittleEndian, v)
	check(err)
	return v
}

type set struct {
	rows, queries []float32
	calls         []int // rows of each call
}

// calls returns calls of 1,000 rows for n rows.
func calls(n int) (c []int) {
	for ; n > 0; n -= 1000 {
		c = append(c, min(n, 1000))
	}
	return c
}

func normal(r *rand.Rand, scale float32) (v [64]float32) {
	for i := range v {
		v[i] = scale * float32(r.NormFloat64())
	}
	return v
}

// moved returns 5,000 rows of the set, every other one moved by 0.001 and the rest
// by 0.3, times a draw of N(0, 1) for each value.
func moved(r *rand.Rand, rows []float32) (q []float32) {
	for i := range 5000 {
		by := normal(r, []float32{.001, .3}[i%2])
		for j, v := range rows[r.IntN(len(rows)/64)*64:][:64] {
			q = append(q, v+by[j])
		}
	}
	return q
}

func groups(r *rand.Rand, shuffled bool) set {
	var rows [][64]float32
	var c []int
	for range 100 {
		of := normal(r, 1)
		for range 300 {
			v := normal(r, .001)
			for j := range v {
				v[j] += of[j]
			}
			rows = append(rows, v)
		}
		for range 200 {
			rows = append(rows, normal(r, 1))
		}
		c = append(c, 300, 200)
	}
	if shuffled {
		r.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
		c = calls(len(rows))
	}
	var flat []float32
	for _, v := range rows {
		flat = append(flat, v[:]...)
	}
	return set{flat, moved(r, flat), c}
}

func lengths(r *rand.Rand) set {
	var flat []float32
	for range 30000 {
		v := normal(r, 1+9*r.Float32())
		flat = append(flat, v[:]...)
	}
	return set{flat, moved(r, flat), calls(30000)}
}

// each runs f for 0 to n-1 on all cores.
func each(n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := next.Add(1) - 1; int(i) < n; i = next.Add(1) - 1 {
				f(int(i))
			}
		})
	}
	wg.Wait()
}

func main() {
	base, sift := matrix(os.Args[1]+"/base.f32"), matrix(os.Args[1]+"/query.f32")
	sets := []struct {
		name   string
		dim    int
		metric hnsw.Metric
		draw   func(draw int) set
	}{
		{"sift", 128, hnsw.L2, func(int) set { return set{base[:200000*128], sift, calls(200000)} }},
		{"synth", 100, hnsw.InnerProduct, func(draw int) set {
			all := ann.Synth(105000, 100, uint64(101+draw)).Data
			return set{all[:100000*100], all[100000*100:], calls(100000)}
		}},
		{"groups", 64, hnsw.Cosine, func(draw int) set { return groups(rand.New(rand.NewPCG(uint64(101+draw), 3)), false) }},
		{"shuffled", 64, hnsw.Cosine, func(draw int) set { return groups(rand.New(rand.NewPCG(uint64(101+draw), 4)), true) }},
		{"lengths", 64, hnsw.InnerProduct, func(draw int) set { return lengths(rand.New(rand.NewPCG(uint64(101+draw), 5))) }},
	}
	efs := []int{10, 50, 200}
	broken := 0
	fmt.Println("set\tdraw\tef\tInsert\tInsertAll\tdifference")
	for _, c := range sets {
		var got [3][2][3]float64 // per draw, way and ef
		for draw := range 3 {
			s := c.draw(draw)
			n := len(s.rows) / c.dim
			var ix [2]*hnsw.Mutable
			each(2, func(way int) {
				m, err := hnsw.NewMutable(c.dim, n, hnsw.Config{M: 16, EfConstruction: 200, Seed: uint64(1 + draw), Workers: 3, Metric: c.metric})
				check(err)
				ix[way] = m
				from := 0
				for _, k := range s.calls {
					labels := make([]int32, k)
					for i := range labels {
						labels[i] = int32(from + i)
						if way == 0 {
							err = errors.Join(err, m.Insert(labels[i], s.rows[(from+i)*c.dim:][:c.dim]))
						}
					}
					if way == 1 {
						err = errors.Join(err, m.InsertAll(labels, s.rows[from*c.dim:][:k*c.dim]))
					}
					from += k
				}
				check(errors.Join(err, m.Check()))
			})
			all := make([]int32, n)
			for i := range all {
				all[i] = int32(i)
			}
			var hits [2][3]atomic.Int64
			queries := len(s.queries) / c.dim
			each(queries, func(i int) {
				q := s.queries[i*c.dim:][:c.dim]
				// With ef as many as there are rows SearchFiltered scores each row.
				best := slices.MinFunc(ix[0].SearchFiltered(q, 10, n, all), func(a, b vec.Hit) int { return cmp.Compare(a.Score, b.Score) }).Score
				for way, m := range ix {
					for e, ef := range efs {
						for _, h := range m.Search(q, 10, ef, nil) {
							if h.Score >= best {
								hits[way][e].Add(1)
							}
						}
					}
				}
			})
			for e, ef := range efs {
				for way := range ix {
					got[draw][way][e] = float64(hits[way][e].Load()) / float64(10*queries)
				}
				fmt.Printf("%s\t%d\t%d\t%.4f\t%.4f\t%+.4f\n", c.name, draw+1, ef, got[draw][0][e], got[draw][1][e], got[draw][1][e]-got[draw][0][e])
			}
		}
		for e, ef := range efs {
			var mean [2]float64
			for way := range mean {
				mean[way] = (got[0][way][e] + got[1][way][e] + got[2][way][e]) / 3
			}
			verdict := "holds"
			if mean[1] < mean[0]-.003 {
				verdict = "BROKEN"
				broken++
			}
			fmt.Printf("%s\tmean\t%d\t%.4f\t%.4f\t%+.4f\t%s\n", c.name, ef, mean[0], mean[1], mean[1]-mean[0], verdict)
		}
	}
	fmt.Printf("%d of 15 lines broken\n", broken)
}
