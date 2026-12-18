//go:build ignore

// alloc.go reports the memory a repair at the share 0.1 allocates on the
// index of main.go: it loads the file its argument names, deletes 9,999
// labels drawn as main.go draws them and measures the 10,000th delete,
// which repairs. Run it with go run alloc.go F.
package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"runtime"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

func main() {
	saved, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	const n = 100000
	for run := range 3 {
		m, err := hnsw.ReadMutable(bytes.NewReader(saved), 2)
		if err != nil {
			log.Fatal(err)
		}
		m.SetRepairShare(0.1)
		perm := rand.New(rand.NewPCG(2, uint64(run))).Perm(n)
		for _, l := range perm[:n/10-1] {
			if err := m.Delete(int32(l)); err != nil {
				log.Fatal(err)
			}
		}
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t := time.Now()
		if err := m.Delete(int32(perm[n/10-1])); err != nil {
			log.Fatal(err)
		}
		d := time.Since(t)
		runtime.ReadMemStats(&b)
		if m.Deleted() != 0 {
			log.Fatal("no repair")
		}
		fmt.Printf("run %d: repair %v, allocated %.2f MiB in %d objects; heap in use %.1f MiB before, %.1f MiB after\n", run, d, float64(b.TotalAlloc-a.TotalAlloc)/(1<<20), b.Mallocs-a.Mallocs, float64(a.HeapInuse)/(1<<20), float64(b.HeapInuse)/(1<<20))
		if err := m.Check(); err != nil {
			log.Fatal(err)
		}
	}
}
