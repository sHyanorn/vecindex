// Command rounds counts for D076 what searches find after 20 rounds that each delete a
// random tenth of the rows and insert it again. Its arguments are the directory of
// base.f32 and query.f32 and, for the size of chance, the name of a set and what to add to
// the seeds of the levels. compare.py puts the tables of two versions side by side.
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
	if len(os.Args) == 3 && os.Args[2] == "exact" {
		// How many rows no search for them returns, however exact it is: by InnerProduct
		// ten longer ones can come first.
		for draw := range 3 {
			rows, d := sets[4].draw(draw).rows, sets[4].dim
			var none atomic.Int64
			each(len(rows)/d, func(i int) {
				q, better := rows[i*d:][:d], 0
				own := vec.Dot32(q, q)
				for j := 0; j < len(rows) && better < 10; j += d {
					if vec.Dot32(q, rows[j:][:d]) > own {
						better++
					}
				}
				none.Add(int64(better / 10))
			})
			fmt.Printf("%s, draw %d: %d of %d rows have ten better ones\n", sets[4].name, draw+1, none.Load(), len(rows)/d)
		}
		return
	}
	fmt.Println("set\tdraw\tright at ef 10\t50\t200\tof\trows missed\tand amid the next repair\tof")
	other := 0
	for _, c := range sets {
		if len(os.Args) > 3 {
			if _, err := fmt.Sscan(os.Args[3], &other); err != nil || c.name != os.Args[2] {
				continue
			}
		}
		for draw := range 3 {
			s := c.draw(draw)
			n := len(s.rows) / c.dim
			m, err := hnsw.NewMutable(c.dim, n+n/4, hnsw.Config{M: 16, EfConstruction: 200, Seed: uint64(1 + draw + other), Workers: runtime.GOMAXPROCS(0), Metric: c.metric})
			check(err)
			all := make([]int32, n)
			for i := range all {
				all[i] = int32(i)
			}
			for labels, from := all, 0; from < n; labels = all[from:] {
				k := s.calls[0]
				s.calls = s.calls[1:]
				check(m.InsertAll(labels[:k], s.rows[from*c.dim:][:k*c.dim]))
				from += k
			}
			r := rand.New(rand.NewPCG(uint64(101+draw), 6))
			again := func(labels []int32) {
				var rows []float32
				for _, l := range labels {
					check(m.Delete(l))
					rows = append(rows, s.rows[int(l)*c.dim:][:c.dim]...)
				}
				check(m.InsertAll(labels, rows))
			}
			for range 20 {
				some := slices.Clone(all)
				r.Shuffle(n, func(i, j int) { some[i], some[j] = some[j], some[i] })
				for labels := range slices.Chunk(some[:n/10], 128) {
					again(labels)
				}
			}
			check(m.Check())
			var hits [3]atomic.Int64
			queries := len(s.queries) / c.dim
			each(queries, func(i int) {
				q := s.queries[i*c.dim:][:c.dim]
				// With ef as many as there are rows SearchFiltered scores each row.
				best := slices.MinFunc(m.SearchFiltered(q, 10, 2*n, all), func(a, b vec.Hit) int { return cmp.Compare(a.Score, b.Score) }).Score
				for e, ef := range efs {
					for _, h := range m.Search(q, 10, ef, nil) {
						if h.Score >= best {
							hits[e].Add(1)
						}
					}
				}
			})
			// missed counts the rows, every step-th, that a search for them does not return.
			missed := func(step int) int64 {
				var miss atomic.Int64
				each(n/step, func(i int) {
					l := int32(i * step)
					if !slices.ContainsFunc(m.Search(s.rows[int(l)*c.dim:][:c.dim], 10, 100, nil), func(h vec.Hit) bool { return h.ID == l }) {
						miss.Add(1)
					}
				})
				return miss.Load()
			}
			miss := missed(1)
			// The next repair begins after a ninth of the rows at most: ten looks on the way.
			var amid int64
			some := slices.Clone(all)
			r.Shuffle(n, func(i, j int) { some[i], some[j] = some[j], some[i] })
			for range 10 {
				for labels := range slices.Chunk(some[:n/90], 128) {
					again(labels)
				}
				some = some[n/90:]
				amid += missed(5)
			}
			check(errors.Join(err, m.Check()))
			fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", c.name, draw+1, hits[0].Load(), hits[1].Load(), hits[2].Load(), 10*queries, miss, amid, 10*(n/5))
		}
	}
}
