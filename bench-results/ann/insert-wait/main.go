//go:build ignore

// main.go counts the searches of three goroutines on a Mutable that starts
// with 100,000 rows of 128 values at M 16, with no writer, beside one
// goroutine that inserts into another Mutable, and beside one that inserts
// into the same one, in phases that alternate with phases with no writer.
// Its last line gives the mean searches per second of the phases of each
// writer against that of the phases with no writer, and the rows each
// Mutable ends with; a line before the phases gives the heap each Mutable
// takes. It is left out of the module's packages; run it from
// the repository's root with go run bench-results/ann/insert-wait/main.go
// (README.md).
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const (
	n, dim, nq, extra = 100000, 128, 1000, 50000
	searchers         = 3
	k, ef             = 10, 40
	phase             = 5 * time.Second
	cycles            = 3
)

var cfg = hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1}

// synth returns rows unit rows of dim Gaussian values from PCG(1, 1).
func synth(rows int) []float32 {
	r := rand.New(rand.NewPCG(1, 1))
	out := make([]float32, rows*dim)
	for i := range out {
		out[i] = float32(r.NormFloat64())
	}
	if err := vec.Normalize(out, dim); err != nil {
		log.Fatal(err)
	}
	return out
}

// heap returns the bytes of live heap objects after a garbage collection.
func heap() int64 {
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return int64(ms.HeapAlloc)
}

func load() string {
	b, _ := os.ReadFile("/proc/loadavg")
	return strings.Fields(string(b))[0]
}

func main() {
	all := synth(n + nq + extra)
	rows, queries, more := all[:n*dim], all[n*dim:(n+nq)*dim], all[(n+nq)*dim:]
	t0 := time.Now()
	x, err := hnsw.Build(rows, dim, cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("# %s %s GOMAXPROCS %d, %d unit rows of %d values from PCG(1, 1), M %d, efConstruction %d, seed %d, Build on one goroutine in %.1f s; %d searchers at k %d, ef %d; phases of %v\n",
		t0.UTC().Format(time.RFC3339), runtime.Version(), runtime.GOMAXPROCS(0), n, dim, cfg.M, cfg.EfConstruction, cfg.Seed, time.Since(t0).Seconds(), searchers, k, ef, phase)
	h0 := heap()
	searched, err := hnsw.NewMutableFrom(x, n+extra, cfg)
	if err != nil {
		log.Fatal(err)
	}
	h1 := heap()
	other, err := hnsw.NewMutableFrom(x, n+extra, cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("# heap of each Mutable of %d slots: %d and %d bytes\n", n+extra, h1-h0, heap()-h1)
	inserted := 0 // rows of more inserted so far, into both indexes in turn
	fmt.Println("phase\twriter\tsearches_per_s\tp50_ms\tp99_ms\tmax_ms\tinserts_per_s\tload1_before\tload1_after")
	phases := []string{"none"}
	for range cycles {
		phases = append(phases, "other", "none", "same", "none")
	}
	rate := make([]float64, len(phases))
	grew := map[string]int{} // rows inserted into each Mutable
	for i, writer := range phases {
		var into *hnsw.Mutable
		switch writer {
		case "other":
			into = other
		case "same":
			into = searched
		}
		l0 := load()
		done := make(chan struct{})
		var wg sync.WaitGroup
		lat := make([][]time.Duration, searchers)
		for g := range searchers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := g; ; j = (j + searchers) % nq {
					select {
					case <-done:
						return
					default:
					}
					t := time.Now()
					searched.Search(queries[j*dim:(j+1)*dim], k, ef, nil)
					lat[g] = append(lat[g], time.Since(t))
				}
			}()
		}
		ins := 0
		start := time.Now()
		for time.Since(start) < phase {
			if into == nil {
				time.Sleep(phase - time.Since(start))
				continue
			}
			j := inserted % extra
			if err := into.Insert(int32(n+inserted), more[j*dim:(j+1)*dim]); err != nil {
				log.Fatal(err)
			}
			inserted++
			ins++
		}
		grew[writer] += ins
		close(done)
		wg.Wait()
		took := time.Since(start).Seconds()
		ls := slices.Concat(lat...)
		slices.Sort(ls)
		ms := func(d time.Duration) float64 { return d.Seconds() * 1000 }
		rate[i] = float64(len(ls)) / took
		fmt.Printf("%d\t%s\t%.0f\t%.3f\t%.3f\t%.3f\t%.0f\t%s\t%s\n", i+1, writer, rate[i], ms(ls[len(ls)/2]), ms(ls[len(ls)*99/100]), ms(ls[len(ls)-1]), float64(ins)/took, l0, load())
	}
	// The mean searches per second of each writer's phases.
	sum, count := map[string]float64{}, map[string]int{}
	for i, writer := range phases {
		sum[writer] += rate[i]
		count[writer]++
	}
	mean := func(writer string) float64 { return sum[writer] / float64(count[writer]) }
	fmt.Printf("# mean searches per second over the phases: none %.0f; other %.0f, %.2f of none; same %.0f, %.2f of none; the searched Mutable grew from %d to %d rows, the other from %d to %d\n",
		mean("none"), mean("other"), mean("other")/mean("none"), mean("same"), mean("same")/mean("none"), n, n+grew["same"], n, n+grew["other"])
}
