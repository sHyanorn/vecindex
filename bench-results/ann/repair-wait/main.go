//go:build ignore

// main.go times a repair at the share 0.1 on a Mutable of 100,000
// rows of 100 values at M 16, and the searches that run beside it. It is
// left out of the module's packages; run it with go run main.go -file F
// (README.md).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

const n, dim, nq = 100000, 100, 1000

// synth returns rows unit rows of dim Gaussian values from PCG(1, 1).
func synth(rows int) []float32 {
	r := rand.New(rand.NewPCG(1, 1))
	out := make([]float32, rows*dim)
	for i := range rows {
		row := out[i*dim : (i+1)*dim]
		var ss float64
		for j := range row {
			v := r.NormFloat64()
			row[j] = float32(v)
			ss += v * v
		}
		norm := float32(math.Sqrt(ss))
		for j := range row {
			row[j] /= norm
		}
	}
	return out
}

type span struct{ start, end time.Time }

func main() {
	file := flag.String("file", "", "the saved index; built and written if missing")
	searchers := flag.Int("searchers", 2, "search goroutines")
	workers := flag.Int("workers", 2, "repair workers")
	runs := flag.Int("runs", 5, "repairs to time")
	flag.Parse()
	all := synth(n + nq)
	rows, queries := all[:n*dim], all[n*dim:]
	if _, err := os.Stat(*file); err != nil {
		t0 := time.Now()
		m, err := hnsw.NewMutable(dim, n, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: *workers})
		if err != nil {
			log.Fatal(err)
		}
		for i := range n {
			if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
				log.Fatal(err)
			}
		}
		var b bytes.Buffer
		if _, err := m.WriteTo(&b); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(*file, b.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
		log.Printf("built %d rows in %v", n, time.Since(t0))
	}
	saved, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("run\trepair_ms\tlongest_search_during_ms\tsearches_during\tlongest_search_outside_ms\tp999_outside_ms\tmedian_search_outside_ms\toutside_over_5ms\n")
	for run := range *runs {
		m, err := hnsw.ReadMutable(bytes.NewReader(saved), *workers)
		if err != nil {
			log.Fatal(err)
		}
		m.SetRepairShare(0.1)
		perm := rand.New(rand.NewPCG(2, uint64(run))).Perm(n)
		// The 10,000th delete reaches the share 0.1 of the 100,000 nodes and repairs.
		for _, l := range perm[:n/10-1] {
			if err := m.Delete(int32(l)); err != nil {
				log.Fatal(err)
			}
		}
		if m.Deleted() != n/10-1 {
			log.Fatalf("a repair ran early: %d deleted", m.Deleted())
		}
		stop := make(chan struct{})
		spans := make([][]span, *searchers)
		var wg sync.WaitGroup
		for g := range spans {
			wg.Go(func() {
				for i := g; ; i += len(spans) {
					select {
					case <-stop:
						return
					default:
					}
					s := time.Now()
					m.Search(queries[i%nq*dim:][:dim], 10, 40, nil)
					spans[g] = append(spans[g], span{s, time.Now()})
				}
			})
		}
		time.Sleep(500 * time.Millisecond)
		r0 := time.Now()
		if err := m.Delete(int32(perm[n/10-1])); err != nil {
			log.Fatal(err)
		}
		r1 := time.Now()
		time.Sleep(500 * time.Millisecond)
		close(stop)
		wg.Wait()
		if m.Deleted() != 0 {
			log.Fatalf("no repair: %d deleted", m.Deleted())
		}
		var during time.Duration
		var outside []time.Duration
		nd := 0
		for _, ss := range spans {
			for _, s := range ss {
				d := s.end.Sub(s.start)
				if s.end.After(r0) && s.start.Before(r1) {
					during = max(during, d)
					nd++
				} else {
					outside = append(outside, d)
				}
			}
		}
		if len(outside) == 0 {
			fmt.Printf("%d\t%.3f\n", run, float64(r1.Sub(r0))/1e6)
			continue
		}
		slices.Sort(outside)
		ms := func(d time.Duration) string { return fmt.Sprintf("%.3f", float64(d)/1e6) }
		over := len(outside) - slices.IndexFunc(outside, func(d time.Duration) bool { return d > 5*time.Millisecond })
		if !slices.ContainsFunc(outside, func(d time.Duration) bool { return d > 5*time.Millisecond }) {
			over = 0
		}
		fmt.Printf("%d\t%s\t%s\t%d\t%s\t%s\t%s\t%d\n", run, ms(r1.Sub(r0)), ms(during), nd, ms(outside[len(outside)-1]), ms(outside[len(outside)*999/1000]), ms(outside[len(outside)/2]), over)
	}
}
