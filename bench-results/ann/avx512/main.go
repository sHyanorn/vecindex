// Command avx512 is hnswlib/main.cpp over a graph of vecindex: for each line
// "ef reps" on stdin it searches every query reps times, on as many
// goroutines as it has CPUs, and prints ef, recall@10, microseconds per query
// on each CPU, distances per query, the right hits of each query and a
// checksum of all hits, IDs and scores. It counts distances only as build.sh
// builds it with -tags count.
//
// usage: avx512 DIR GRAPH angular|euclidean|codes
//
// codes searches an angular graph by the int8 codes of its rows (D009).
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"x/lib/hnsw"
	"x/lib/vec"
)

// distances is the number of distances that Search computed since the start,
// and counting says that they are counted; count.go sets both.
var (
	distances = func() int { return 0 }
	counting  bool
)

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

// byCodes returns a search by the int8 codes of rows, and the count of its
// distances.
func byCodes(x *hnsw.Index, rows []float32, dim int) (func(q []float32, ef int) []vec.Hit, *atomic.Int64) {
	code, err := vec.FitInt8(rows, dim)
	if err != nil {
		log.Fatal(err)
	}
	codes := make([]int8, len(rows))
	for i := 0; i < len(rows); i += dim {
		code.Encode(rows[i:i+dim], codes[i:i+dim])
	}
	count := new(atomic.Int64)
	return func(q []float32, ef int) []vec.Hit {
		v, n := make([]int16, dim), 0
		code.Query(q, v)
		hits := x.SearchFunc(func(i int32) float32 {
			n++
			return -float32(vec.DotInt8(codes[int(i)*dim:][:dim], v))
		}, ef, nil)
		if counting {
			count.Add(int64(n))
		}
		return hits[:10]
	}, count
}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: avx512 DIR GRAPH angular|euclidean|codes")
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
	search := func(q []float32, ef int) []vec.Hit { return x.Search(q, 10, ef, nil) }
	if os.Args[3] == "codes" {
		s, count := byCodes(x, train, dim)
		search, distances = s, func() int { return int(count.Load()) }
	}
	debug.SetGCPercent(-1)
	n, workers := len(test)/dim, runtime.NumCPU()
	fmt.Println("ready")
	in := bufio.NewReader(os.Stdin)
	for {
		var ef, reps int
		if _, err := fmt.Fscan(in, &ef, &reps); err != nil {
			return
		}
		before := distances()
		hits := make([][]vec.Hit, n)
		var next atomic.Int64
		var wg sync.WaitGroup
		start := time.Now()
		for range workers {
			wg.Go(func() {
				for i := int(next.Add(1)) - 1; i < n*reps; i = int(next.Add(1)) - 1 {
					q := i % n
					h := search(test[q*dim:(q+1)*dim], ef)
					if i < n {
						hits[q] = h
					}
				}
			})
		}
		wg.Wait()
		calls := float64(n * reps)
		spent := float64(time.Since(start).Nanoseconds()) / 1000 * float64(workers) / calls
		counted := float64(distances()-before) / calls
		right, each, sum := 0, make([]byte, n), crc32.NewIEEE()
		for i := range n {
			found := 0
			for _, h := range hits[i] {
				binary.Write(sum, binary.LittleEndian, []uint64{uint64(h.ID), math.Float64bits(h.Score)})
				s := 0.0
				for j, a := range test[i*dim : (i+1)*dim] {
					if b := train[int(h.ID)*dim+j]; l2 {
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
		if !counting {
			each = []byte("-")
		}
		fmt.Printf("%d %.4f %.2f %.1f %s %08x\n", ef, float64(right)/float64(10*n), spent, counted, each, sum.Sum32())
	}
}
