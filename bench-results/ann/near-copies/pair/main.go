// Command pair times searches of one Index by two versions of the library, x/a and
// x/b, in turns query by query, so that both see the machine at the same speed. See
// ../../ring/pair.sh.
//
//	pair FILE DIM EFS
//
// FILE.index and FILE.rows are those of saved, the rows and then 1,000 queries. For
// each ef and version it prints what each query takes at least in 3 passes, in ns,
// after one that is not timed.
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	a "x/a/hnsw"
	b "x/b/hnsw"
)

func main() {
	file, dim := os.Args[1], must(strconv.Atoi(os.Args[2]))
	graph := must(os.ReadFile(file + ".index"))
	raw := must(os.ReadFile(file + ".rows"))
	rows := make([]float32, len(raw)/4)
	must(binary.Decode(raw, binary.LittleEndian, rows))
	const n = 1000
	queries := rows[len(rows)-n*dim:]
	rows = rows[:len(rows)-n*dim]
	x, y := must(a.View(graph, rows, dim)), must(b.View(graph, rows, dim))
	for _, f := range strings.Split(os.Args[3], ",") {
		ef := must(strconv.Atoi(f))
		search := [2]func(q []float32){
			func(q []float32) { x.Search(q, 10, ef, nil) },
			func(q []float32) { y.Search(q, 10, ef, nil) },
		}
		least := [2][n]time.Duration{}
		for pass := range 4 {
			for i := range n {
				for turn := range 2 {
					v := (turn + i + pass) % 2
					t := time.Now()
					search[v](queries[i*dim:][:dim])
					took := time.Since(t)
					if pass < 2 {
						least[v][i] = math.MaxInt64 // the first pass does not count
					}
					if pass > 0 {
						least[v][i] = min(least[v][i], took)
					}
				}
			}
		}
		for v, name := range []string{"base", "ring"} {
			fmt.Printf("%s, ef %d\t%s", filepath.Base(file), ef, name)
			for _, t := range least[v] {
				fmt.Printf("\t%d", t)
			}
			fmt.Println()
		}
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}
