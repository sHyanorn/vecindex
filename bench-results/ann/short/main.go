// Command short times a search of a graph and a scan over rows, for D110. It prints
// the microseconds of each, the least of 200 passes. See run.sh.
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const (
	dim  = 128
	rows = 20000
	near = 2000 // rows of the scan: 1 MB, which a cache holds, so that the calls count and not the memory
)

var sum float32

func main() {
	r := rand.New(rand.NewPCG(110, 110))
	data := make([]float32, rows*dim)
	for i := range data {
		data[i] = float32(r.NormFloat64())
	}
	x, err := hnsw.Build(data, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
	if err != nil {
		log.Fatal(err)
	}
	queries := make([]float32, 50*dim)
	for i := range queries {
		queries[i] = float32(r.NormFloat64())
	}
	least := func(what string, calls int, f func()) {
		best := time.Hour
		for range 200 {
			start := time.Now()
			f()
			best = min(best, time.Since(start))
		}
		fmt.Printf("%s\t%.3f\n", what, float64(best.Nanoseconds())/1000/float64(calls))
	}
	least("search", 50, func() {
		for i := 0; i < len(queries); i += dim {
			x.Search(queries[i:i+dim], 10, 100, nil)
		}
	})
	least("scan", 10, func() {
		for i := 0; i < 10*dim; i += dim {
			q := queries[i : i+dim]
			for j := 0; j < near*dim; j += dim {
				sum += vec.Dot32(q, data[j:j+dim])
			}
		}
	})
}
