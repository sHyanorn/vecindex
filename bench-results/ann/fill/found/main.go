// Command found fills an index as a store does, 1,000 rows at a time by InsertAll, and
// tells what searches find (D120): recall@10 of the queries at five ef, where a hit
// counts if its score is at least that of the tenth best row, and how many rows a search
// for themselves at ef 1000 does not return among ten. Before these it prints the starts
// of two SHA-256: of the index's file, which has the lists but not the ring, and of all
// hits.
//
//	found [-one] NAME DIR DIM METRIC N [SEED...]
//
// DIR has base.f32, whose first N rows go in, and query.f32. Without seeds they are 1, 2
// and 3. With -one the rows go in one by one, by Insert.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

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

func number(s string) int {
	n, err := strconv.Atoi(s)
	check(err)
	return n
}

func main() {
	one := flag.Bool("one", false, "")
	flag.Parse()
	size, a := 1000, flag.Args()
	if *one {
		size = 1
	}
	name, dim, metric, n := a[0], number(a[2]), hnsw.Metric(number(a[3])), number(a[4])
	seeds := a[5:]
	if len(seeds) == 0 {
		seeds = []string{"1", "2", "3"}
	}
	rows, queries := matrix(a[1] + "/base.f32")[:n*dim], matrix(a[1]+"/query.f32")
	row := func(i int) []float32 { return rows[i*dim:][:dim:dim] }
	query := func(i int) []float32 { return queries[i*dim:][:dim:dim] }
	tenth := make([]float64, len(queries)/dim) // the score of the tenth best row
	labels := make([]int32, n)
	for i := range labels {
		labels[i] = int32(i)
	}
	for _, seed := range seeds {
		m, err := hnsw.NewMutable(dim, n, hnsw.Config{M: 16, EfConstruction: 200, Seed: uint64(number(seed)), Workers: runtime.GOMAXPROCS(0), Metric: metric})
		check(err)
		for c := range slices.Chunk(labels, size) {
			check(m.InsertAll(c, rows[int(c[0])*dim:][:len(c)*dim]))
		}
		if tenth[0] == 0 { // with ef as many as there are rows SearchFiltered scores each row
			each(len(tenth), func(i int) {
				hits, err := m.SearchFiltered(query(i), 10, n, labels)
				check(err)
				tenth[i] = hits[9].Score
			})
		}
		file := sha256.New()
		_, err = m.WriteTo(file)
		check(err)
		found := make([][5][]vec.Hit, len(tenth))
		efs := []int{20, 50, 100, 200, 1000}
		each(len(tenth), func(i int) {
			for k, ef := range efs {
				hits, err := m.Search(query(i), 10, ef, nil)
				check(err)
				found[i][k] = hits
			}
		})
		var miss atomic.Int64
		own := make([][]vec.Hit, n)
		each(n, func(i int) {
			hits, err := m.Search(row(i), 10, 1000, nil)
			check(err)
			own[i] = hits
			if !slices.ContainsFunc(own[i], func(h vec.Hit) bool { return h.ID == int32(i) }) {
				miss.Add(1)
			}
		})
		hits := sha256.New()
		fmt.Fprint(hits, found, own)
		fmt.Printf("%s\t%s\t%x\t%x", name, seed, file.Sum(nil)[:4], hits.Sum(nil)[:4])
		for k := range efs {
			right := 0
			for i, f := range found {
				for _, h := range f[k] {
					if h.Score >= tenth[i] {
						right++
					}
				}
			}
			fmt.Printf("\t%.5f", float64(right)/float64(10*len(tenth)))
		}
		fmt.Printf("\t%d\n", miss.Load())
	}
}
