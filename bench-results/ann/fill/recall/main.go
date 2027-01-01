// Command recall makes the comparison of D066: over the same rows and levels an
// index by Insert, row by row, and one by InsertAll in calls of up to 1,000 rows.
// Its argument is the directory of base.f32 and query.f32. With a second one, small,
// it makes that of D069, with small M and EfConstruction, and beside it a third index
// by Insert with levels from another seed, which shows what chance does.
package main

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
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

func lengths(r *rand.Rand, length func() float64) set {
	var flat []float32
	for range 30000 {
		v := normal(r, float32(length()))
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
	small := len(os.Args) > 2
	ways := 2
	var base, sift []float32
	if small {
		ways = 3
	} else {
		base, sift = matrix(os.Args[1]+"/base.f32"), matrix(os.Args[1]+"/query.f32")
	}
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
		{"lengths", 64, hnsw.InnerProduct, func(draw int) set {
			r := rand.New(rand.NewPCG(uint64(101+draw), 5))
			return lengths(r, func() float64 { return float64(1 + 9*r.Float32()) })
		}},
		{"spread", 64, hnsw.InnerProduct, func(draw int) set {
			r := rand.New(rand.NewPCG(uint64(101+draw), 6))
			return lengths(r, func() float64 { return math.Pow(1000, r.Float64()) })
		}},
	}
	type run struct{ set, m, efc int }
	var runs []run
	if small {
		runs = []run{{2, 4, 20}, {3, 4, 20}, {4, 4, 20}, {2, 16, 40}, {3, 16, 40}, {4, 16, 40}, {5, 2, 4}}
	} else {
		for i := range 5 {
			runs = append(runs, run{i, 16, 200})
		}
	}
	efs := []int{10, 50, 200}
	lines, broken := 0, 0
	head := "set\tdraw\tef\tInsert\tInsertAll\tdifference"
	if small {
		head = "M\tEfConstruction\t" + head + "\tof other levels"
	}
	fmt.Println(head)
	for _, p := range runs {
		c := sets[p.set]
		row := func(draw string, ef int, recall []float64, verdict string) {
			if small {
				fmt.Printf("%d\t%d\t", p.m, p.efc)
			}
			fmt.Printf("%s\t%s\t%d\t%.4f\t%.4f\t%+.4f", c.name, draw, ef, recall[0], recall[1], recall[1]-recall[0])
			if small {
				fmt.Printf("\t%+.4f", recall[2]-recall[0])
			}
			fmt.Println(verdict)
		}
		var got [3][3][3]float64 // per draw, ef and way
		for draw := range 3 {
			s := c.draw(draw)
			n := len(s.rows) / c.dim
			ix := make([]*hnsw.Mutable, ways)
			each(ways, func(way int) {
				m, err := hnsw.NewMutable(c.dim, n, hnsw.Config{M: p.m, EfConstruction: p.efc, Seed: uint64(1 + draw + way/2*10), Workers: 3, Metric: c.metric})
				check(err)
				ix[way] = m
				from := 0
				for _, k := range s.calls {
					labels := make([]int32, k)
					for i := range labels {
						labels[i] = int32(from + i)
						if way != 1 {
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
			var hits [3][3]atomic.Int64
			queries := len(s.queries) / c.dim
			each(queries, func(i int) {
				q := s.queries[i*c.dim:][:c.dim]
				// With ef as many as there are rows SearchFiltered scores each row.
				exact, err := ix[0].SearchFiltered(q, 10, n, all)
				check(err)
				best := slices.MinFunc(exact, func(a, b vec.Hit) int { return cmp.Compare(a.Score, b.Score) }).Score
				for way, m := range ix {
					for e, ef := range efs {
						found, err := m.Search(q, 10, ef, nil)
						check(err)
						for _, h := range found {
							if h.Score >= best {
								hits[way][e].Add(1)
							}
						}
					}
				}
			})
			for e, ef := range efs {
				for way := range ix {
					got[draw][e][way] = float64(hits[way][e].Load()) / float64(10*queries)
				}
				row(fmt.Sprint(draw+1), ef, got[draw][e][:], "")
			}
		}
		for e, ef := range efs {
			var mean [3]float64
			for way := range mean {
				mean[way] = (got[0][e][way] + got[1][e][way] + got[2][e][way]) / 3
			}
			verdict := "\tnoted"
			if c.name != "spread" {
				verdict = "\tholds"
				lines++
				if mean[1] < mean[0]-.003 {
					verdict = "\tBROKEN"
					broken++
				}
			}
			row("mean", ef, mean[:], verdict)
		}
	}
	fmt.Printf("%d of %d lines broken\n", broken, lines)
}
