// Command avx512 is hnswlib/main.cpp over a graph of vecindex: for each line
// "ef reps" on stdin it searches every query reps times and prints ef,
// recall@10, microseconds and distances per query, and the right hits of
// each query. It counts distances only as run.sh builds it with -tags count.
//
// usage: avx512 DIR GRAPH angular|euclidean
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"runtime/debug"
	"time"
	"unsafe"

	"x/lib/hnsw"
)

// distances is the number of distances computed since the start; count.go
// sets it.
var distances = func() int { return 0 }

// matrix reads a file of bench/ann/file.go: 8 bytes of magic, rows, columns
// and the values, all little-endian.
func matrix[T float32 | float64](path string) (cols int, values []T) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	head := make([]uint64, 3)
	if _, err := io.ReadFull(f, unsafe.Slice((*byte)(unsafe.Pointer(&head[0])), 24)); err != nil {
		log.Fatal(err)
	}
	values = make([]T, head[1]*head[2])
	if _, err := io.ReadFull(f, unsafe.Slice((*byte)(unsafe.Pointer(&values[0])), uintptr(len(values))*unsafe.Sizeof(values[0]))); err != nil {
		log.Fatal(err)
	}
	return int(head[2]), values
}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: avx512 DIR GRAPH angular|euclidean")
	}
	dir, l2 := os.Args[1], os.Args[3] == "euclidean"
	dim, train := matrix[float32](dir + "/train.f32")
	_, test := matrix[float32](dir + "/test.f32")
	depth, truth := matrix[float64](dir + "/truth-dist.f64")
	file, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	x, err := hnsw.Read(bytes.NewReader(file), train, dim) // WriteTo's format, for inner product
	if l2 {
		x, err = hnsw.View(file, train, dim) // WriteAligned's
	}
	if err != nil {
		log.Fatal(err)
	}
	debug.SetGCPercent(-1)
	n := len(test) / dim
	fmt.Println("ready")
	in := bufio.NewReader(os.Stdin)
	for {
		var ef, reps int
		if _, err := fmt.Fscan(in, &ef, &reps); err != nil {
			return
		}
		before := distances()
		ids := make([]int32, 0, 10*n)
		var spent time.Duration
		for r := range reps {
			for i := range n {
				q := test[i*dim : (i+1)*dim]
				start := time.Now()
				hits := x.Search(q, 10, ef, nil)
				spent += time.Since(start)
				if r == 0 {
					for _, h := range hits {
						ids = append(ids, h.ID)
					}
				}
			}
		}
		calls := float64(n * reps)
		counted := float64(distances()-before) / calls
		right, each := 0, make([]byte, n)
		for i := range n {
			found := 0
			for _, id := range ids[10*i : 10*i+10] {
				s := 0.0
				for j, a := range test[i*dim : (i+1)*dim] {
					if b := train[int(id)*dim+j]; l2 {
						s += (float64(a) - float64(b)) * (float64(a) - float64(b))
					} else {
						s += float64(a) * float64(b)
					}
				}
				if l2 {
					s = math.Sqrt(s)
				} else {
					s = 1 - s
				}
				if s <= truth[i*depth+9]+1e-3 {
					found++
				}
			}
			right += found
			if each[i] = byte('0' + found); found == 10 {
				each[i] = 'X'
			}
		}
		if counted == 0 {
			each = []byte("-")
		}
		fmt.Printf("%d %.4f %.2f %.1f %s\n", ef, float64(right)/float64(10*n), float64(spent.Nanoseconds())/calls/1000, counted, each)
	}
}
