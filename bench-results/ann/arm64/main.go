// Command arm64 is bench.py's serve for vecindex: it builds an index over the
// rows in DIR/train.f32 on one thread and prints the seconds that took. Then for
// each line "ef reps" on stdin it searches every query in DIR/test.f32 reps
// times, prints the nanoseconds and writes the IDs found to DIR/vecindex.ids.
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

const dim, k = 128, 10

func floats(path string) []float32 {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	v := make([]float32, len(b)/4)
	if _, err := binary.Decode(b, binary.LittleEndian, v); err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	runtime.GOMAXPROCS(1)
	dir := os.Args[1]
	train, test := floats(dir+"/train.f32"), floats(dir+"/test.f32")
	start := time.Now()
	x, err := hnsw.Build(train, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.L2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(time.Since(start).Seconds())
	ids := make([]int32, len(test)/dim*k)
	for {
		var ef, reps int
		if _, err := fmt.Scan(&ef, &reps); err != nil {
			return
		}
		start := time.Now()
		for range reps {
			for q := range len(test) / dim {
				for i, h := range x.Search(test[q*dim:][:dim], k, ef, nil) {
					ids[q*k+i] = h.ID
				}
			}
		}
		spent := time.Since(start).Nanoseconds()
		b, err := binary.Append(nil, binary.LittleEndian, ids)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(dir+"/vecindex.ids", b, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println(spent)
	}
}
