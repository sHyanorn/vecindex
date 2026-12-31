// Command float32 times what vecindex does with float32 rows (compare.py). For each
// line on stdin it prints the nanoseconds: of "search" for the 1,000 queries of a set
// one after the other through a graph over all its rows, and of "insert" for its
// first 50,000 rows into a new Mutable, 1,000 at a time on all cores.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"

	"github.com/sHyanorn/vecindex/hnsw"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// matrix reads a file of bench/py/bytes_rows.py.
func matrix(path string) (v []float32, dim int) {
	b := must(os.ReadFile(path))
	return unsafe.Slice((*float32)(unsafe.Pointer(&b[24])), (len(b)-24)/4), int(binary.LittleEndian.Uint64(b[16:]))
}

func main() {
	rows, dim := matrix(os.Args[1] + "/train.f32")
	queries, _ := matrix(os.Args[1] + "/test.f32")
	x := must(hnsw.View(must(os.ReadFile(os.Args[2])), rows, dim))
	fmt.Println("ready")
	for in := bufio.NewScanner(os.Stdin); in.Scan(); {
		runtime.GC()
		began := time.Now()
		if in.Text() == "search" {
			for q := 0; q < len(queries); q += dim {
				x.Search(queries[q:q+dim], 10, 100, nil)
			}
		} else {
			const n, some = 50_000, 1_000
			m := must(hnsw.NewMutable(dim, n, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: x.Metric()}))
			for l := 0; l < n; l += some {
				labels := make([]int32, some)
				for k := range labels {
					labels[k] = int32(l + k)
				}
				must(0, m.InsertAll(labels, rows[l*dim:(l+some)*dim]))
			}
		}
		fmt.Println(time.Since(began).Nanoseconds())
	}
}
