// Command short times a search of a graph and a scan over rows in two versions of the
// library, for D110. They take turns after each pass over the same rows and the same
// graph. It prints the microseconds of each, the least of 200 passes. "again" is the
// version before a second time, and shows the noise. See run.sh.
package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	hnswafter "x/after/hnsw"
	vecafter "x/after/vec"
	hnswbefore "x/before/hnsw"
	vecbefore "x/before/vec"
)

const (
	dim  = 128
	rows = 20000
	near = 2000 // rows of the scan: 1 MB, which a cache holds, so that the calls count and not the memory
)

var sum float32

func main() {
	r := rand.New(rand.NewPCG(110, 110))
	values := func(n int) []float32 {
		v := make([]float32, n*dim)
		for i := range v {
			v[i] = float32(r.NormFloat64())
		}
		return v
	}
	data, queries := values(rows), values(50)
	x, err := hnswbefore.Build(data, dim, hnswbefore.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
	if err != nil {
		log.Fatal(err)
	}
	var file bytes.Buffer
	if _, err := x.WriteAligned(&file); err != nil {
		log.Fatal(err)
	}
	before, err := hnswbefore.View(file.Bytes(), data, dim)
	if err != nil {
		log.Fatal(err)
	}
	after, err := hnswafter.View(file.Bytes(), data, dim)
	if err != nil {
		log.Fatal(err)
	}
	searchBefore := func() {
		for i := 0; i < len(queries); i += dim {
			before.Search(queries[i:i+dim], 10, 100, nil)
		}
	}
	searchAfter := func() {
		for i := 0; i < len(queries); i += dim {
			after.Search(queries[i:i+dim], 10, 100, nil)
		}
	}
	scanBefore := func() {
		for i := 0; i < 10*dim; i += dim {
			for j := 0; j < near*dim; j += dim {
				sum += vecbefore.Dot32(queries[i:i+dim], data[j:j+dim])
			}
		}
	}
	scanAfter := func() {
		for i := 0; i < 10*dim; i += dim {
			for j := 0; j < near*dim; j += dim {
				sum += vecafter.Dot32(queries[i:i+dim], data[j:j+dim])
			}
		}
	}
	turns("search", 50, searchBefore, searchAfter)
	turns("scan", 10, scanBefore, scanAfter)
}

func turns(what string, calls int, before, after func()) {
	names := []string{"before", "after", "again"}
	best := []time.Duration{time.Hour, time.Hour, time.Hour}
	for pass := range 200 {
		for i := range names {
			i = (i + pass) % len(names)
			f := before
			if names[i] == "after" {
				f = after
			}
			start := time.Now()
			f()
			best[i] = min(best[i], time.Since(start))
		}
	}
	for i, name := range names {
		fmt.Printf("%s\t%s\t%.3f\n", name, what, float64(best[i].Nanoseconds())/1000/float64(calls))
	}
}
