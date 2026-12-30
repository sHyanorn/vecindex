// Command querycheck times searches one after the other on one goroutine (compare.py).
// It makes rows of normally distributed values, and takes the graph over them from a
// file, which it writes if there is none. For each line on stdin, "EF ALLOWED FIRST
// COUNT", it makes COUNT searches for the ten nearest from query FIRST on, within
// ALLOWED rows if that is not 0, and prints the nanoseconds.
//
// The results of a search are dropped, so this builds against versions whose
// searches return an error and those whose do not.
package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

const rows, queries = 20_000, 1_000

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	graph, dim, metric := os.Args[1], must(strconv.Atoi(os.Args[2])), hnsw.Metric(must(strconv.Atoi(os.Args[3])))
	r := rand.New(rand.NewPCG(1, 2))
	values := make([]float32, (rows+queries)*dim)
	for i := range values {
		values[i] = float32(r.NormFloat64())
	}
	data, q := values[:rows*dim], values[rows*dim:]
	if _, err := os.Stat(graph); err != nil {
		x := must(hnsw.Build(data, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: metric}))
		f := must(os.Create(graph))
		must(x.WriteAligned(f))
		must(0, f.Close())
		return
	}
	x := must(hnsw.View(must(os.ReadFile(graph)), data, dim))
	fmt.Println("ready")
	for in := bufio.NewScanner(os.Stdin); in.Scan(); {
		var ef, some, first, count int
		must(fmt.Sscan(in.Text(), &ef, &some, &first, &count))
		allowed := make([]int32, some)
		for i := range allowed {
			allowed[i] = int32(i * (rows / some))
		}
		runtime.GC()
		began := time.Now()
		for i := range count {
			v := q[(first+i)%queries*dim:][:dim]
			if some > 0 {
				x.SearchFiltered(v, 10, ef, allowed)
			} else {
				x.Search(v, 10, ef, nil)
			}
		}
		fmt.Println(time.Since(began).Nanoseconds())
	}
}
