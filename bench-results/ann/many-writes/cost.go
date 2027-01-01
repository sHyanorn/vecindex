package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const (
	n         = 100000
	queries   = 2000
	thousands = 44    // writes of 1,000, through about four repairs
	singles   = 22500 // writes of one, through two
)

// hits takes what Search returns, which is hits alone before 0.16.0.
func hits(r ...any) []vec.Hit {
	if len(r) > 1 && r[1] != nil {
		die(r[1].(error))
	}
	return r[0].([]vec.Hit)
}

// cost times the writes to a Mutable of 100,000 rows that begins with the graph in file, and
// then searches it. If there is no such file it makes one and ends. The rows are those of
// gen, each replaced by its next version, or with public the first of a file of float32 values,
// d each, which are deleted and inserted again. By L2 if d is 128, as for sift, else by Cosine.
//
// It prints the mean time of a write of 1,000 rows, as a Put of a store makes it, and of one
// row, for each ef the time of a search and recall@10, and the longest Delete on one
// core, which does a part of a repair.
func cost(file, public string, d int) {
	metric, again := hnsw.Cosine, public != ""
	if d == 128 {
		metric = hnsw.L2
	}
	rows := make([]float32, (n+queries)*d)
	if again {
		f, err := os.Open(public)
		die(err)
		die(binary.Read(f, binary.LittleEndian, rows))
		die(f.Close())
	} else {
		parallel(n+queries, func(i int) { gen(uint32(i), 1, rows[i*d:][:d]) })
	}
	ver := make([]uint32, n)
	workers := runtime.GOMAXPROCS(0)
	if _, err := os.Stat(file); err != nil {
		m, err := hnsw.NewMutable(d, n+n/4, hnsw.Config{M: 16, EfConstruction: 200, Workers: workers, Metric: metric})
		die(err)
		for at := 0; at < n; at += 1000 {
			labels := make([]int32, 1000)
			for i := range labels {
				labels[i] = int32(at + i)
			}
			die(m.InsertAll(labels, rows[at*d:][:1000*d]))
		}
		f, err := os.Create(file)
		die(err)
		_, err = m.WriteTo(f)
		die(err)
		die(f.Close())
		return
	}
	load := func(workers int) *hnsw.Mutable {
		f, err := os.Open(file)
		die(err)
		defer f.Close()
		m, err := hnsw.ReadMutable(f, workers)
		die(err)
		return m
	}
	m := load(workers)
	label := make([]int32, n) // of each row
	for i := range label {
		label[i], ver[i] = int32(i), 1
	}
	next := int32(n)
	r := rand.New(rand.NewPCG(5, 5))
	// write replaces the rows that some names, up to 128 at a time, as a store does.
	write := func(some []int) (took time.Duration) {
		fresh := make([]float32, len(some)*d)
		parallel(len(some), func(k int) {
			i := some[k]
			if !again {
				ver[i]++
				gen(uint32(i), ver[i], rows[i*d:][:d])
			}
			copy(fresh[k*d:], rows[i*d:][:d])
		})
		t := time.Now()
		for k := 0; k < len(some); k += 128 {
			part := some[k:min(k+128, len(some))]
			labels, old := make([]int32, len(part)), make([]int32, len(part))
			for j, i := range part {
				labels[j], old[j] = next, label[i]
				label[i] = next
				next++
			}
			gone := func() {
				for _, l := range old {
					die(m.Delete(l))
				}
			}
			if again { // else the new row would be a copy of the old one
				gone()
			}
			die(m.InsertAll(labels, fresh[k*d:][:len(part)*d]))
			if !again {
				gone()
			}
		}
		return time.Since(t)
	}
	debug.SetGCPercent(400)
	var took time.Duration
	for range thousands {
		took += write(r.Perm(n)[:1000])
	}
	fmt.Printf("thousand_ms\t%.4f\n", took.Seconds()*1000/thousands)
	took = 0
	for range singles {
		took += write([]int{r.IntN(n)})
	}
	fmt.Printf("single_ms\t%.5f\n", took.Seconds()*1000/singles)

	// score is by unit rows for Cosine.
	flat, ids := slices.Clone(rows), make([]int32, n)
	for i := range ids {
		ids[i] = int32(i)
	}
	rate := func(q []float32, ids []int32, out []float32) { vec.Dot32Rows(q, flat, ids, out) }
	if metric == hnsw.L2 {
		rate = func(q []float32, ids []int32, out []float32) {
			vec.L2Sq32Rows(q, flat, ids, out)
			for i := range out {
				out[i] = -out[i]
			}
		}
	} else {
		die(vec.Normalize(flat, d))
	}
	tenth := make([]float32, queries)
	parallel(queries, func(i int) {
		all := make([]float32, n)
		rate(flat[(n+i)*d:][:d], ids, all)
		slices.Sort(all)
		tenth[i] = all[n-10]
	})
	row := make(map[int32]int32, n)
	for i, l := range label {
		row[l] = int32(i)
	}
	for _, ef := range []int{10, 15, 20, 30, 40, 60, 80, 120, 200} {
		right, least := 0, time.Duration(math.MaxInt64)
		for pass := range 3 {
			t := time.Now()
			var found [][]vec.Hit
			for i := range queries {
				found = append(found, hits(m.Search(rows[(n+i)*d:][:d], 10, ef, nil)))
			}
			if least = min(least, time.Since(t)); pass > 0 {
				continue
			}
			for i, hits := range found {
				for _, h := range hits {
					var own [1]float32
					if rate(flat[(n+i)*d:][:d], []int32{row[h.ID]}, own[:]); own[0] >= tenth[i] {
						right++
					}
				}
			}
		}
		fmt.Printf("search_us_ef%d\t%.3f\t%.5f\n", ef, least.Seconds()*1e6/queries, float64(right)/queries/10)
	}

	// The parts of one repair on one core.
	m = load(1)
	longest := time.Duration(0)
	runtime.GC()
	debug.SetGCPercent(-1)
	for _, i := range r.Perm(n)[:n/4] {
		t := time.Now()
		die(m.Delete(int32(i)))
		longest = max(longest, time.Since(t))
	}
	fmt.Printf("longest_part_ms\t%.3f\n", longest.Seconds()*1000)
}
