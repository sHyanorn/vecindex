//go:build ignore

// main.go times a Mutable's inserts and searches around deletes and inserts
// of the same rows (docs/DECISIONS.md D021). It inserts 50,000 unit rows of
// 32 uniform values at M 16, then runs 20 rounds that each delete 5% of the
// rows and insert them again, timing the inserts of the build and of the
// rounds. Then three goroutines search at k 10 and ef 40 for 6 s with no
// writer and for 6 s beside a goroutine that deletes 5% of the rows and
// inserts them again in turns, counting the searches that end during its
// deletes and during its inserts. It prints a header and a line of rates,
// with the recall@10 at ef 40 after the build and after the rounds. It is
// left out of the module's packages; run it from the repository's root
// with go run bench-results/ann/reinsert/main.go (README.md).
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const (
	n, dim, nq = 50000, 32, 1000
	count      = n / 20
	rounds     = 20
	searchers  = 3
	k, ef      = 10, 40
	window     = 6 * time.Second
)

// synth returns rows unit rows of dim values uniform on [-1, 1) from
// PCG(7, 2), as bench/ann.Synth makes them.
func synth(rows int) []float32 {
	r := rand.NewPCG(7, 2)
	out := make([]float32, rows*dim)
	for i := range out {
		out[i] = float32(int32(r.Uint64()>>40)-1<<23) / (1 << 23)
	}
	if err := vec.Normalize(out, dim); err != nil {
		log.Fatal(err)
	}
	return out
}

func main() {
	all := synth(n + nq)
	data, queries := all[:n*dim], all[n*dim:]
	row := func(l int32) []float32 { return data[int(l)*dim : (int(l)+1)*dim] }
	truth := exact(data, queries)
	m, err := hnsw.NewMutable(dim, n+n/4, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 4})
	if err != nil {
		log.Fatal(err)
	}
	t := time.Now()
	for i := range int32(n) {
		if err := m.Insert(i, row(i)); err != nil {
			log.Fatal(err)
		}
	}
	build := time.Since(t)
	recall0 := recall(m, queries, truth)
	sched := rand.New(rand.NewPCG(1, 0x5eed))
	var del, ins time.Duration
	for range rounds {
		labels := sched.Perm(n)[:count]
		t := time.Now()
		for _, l := range labels {
			if err := m.Delete(int32(l)); err != nil {
				log.Fatal(err)
			}
		}
		u := time.Now()
		for _, l := range labels {
			if err := m.Insert(int32(l), row(int32(l))); err != nil {
				log.Fatal(err)
			}
		}
		del, ins = del+u.Sub(t), ins+time.Since(u)
	}
	recall1 := recall(m, queries, truth)

	var phase atomic.Int32 // 0 no writer, 1 deletes, 2 inserts
	var done [3]atomic.Int64
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for g := range searchers {
		wg.Go(func() {
			for q := g; ; q = (q + 1) % nq {
				select {
				case <-stop:
					return
				default:
				}
				m.Search(queries[q*dim:(q+1)*dim], k, ef, nil)
				done[phase.Load()].Add(1)
			}
		})
	}
	time.Sleep(window)
	spent := [3]time.Duration{window, 0, 0}
	for end := time.Now().Add(window); time.Now().Before(end); {
		labels := sched.Perm(n)[:count]
		t := time.Now()
		phase.Store(1)
		for _, l := range labels {
			if err := m.Delete(int32(l)); err != nil {
				log.Fatal(err)
			}
		}
		u := time.Now()
		phase.Store(2)
		for _, l := range labels {
			if err := m.Insert(int32(l), row(int32(l))); err != nil {
				log.Fatal(err)
			}
		}
		spent[1], spent[2] = spent[1]+u.Sub(t), spent[2]+time.Since(u)
	}
	close(stop)
	wg.Wait()
	load, _ := os.ReadFile("/proc/loadavg")
	fmt.Println("build_inserts_per_s\tround_inserts_per_s\tround_deletes_per_s\tsearches_per_s_no_writer\tsearches_per_s_deletes\tsearches_per_s_inserts\trecall_build\trecall_rounds\tload")
	fmt.Printf("%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.0f\t%.4f\t%.4f\t%s\n", n/build.Seconds(), rounds*count/ins.Seconds(), rounds*count/del.Seconds(),
		float64(done[0].Load())/spent[0].Seconds(), float64(done[1].Load())/spent[1].Seconds(), float64(done[2].Load())/spent[2].Seconds(),
		recall0, recall1, string(load[:len(load)-1]))
}

// exact returns each query's 10 rows of highest inner product, in float64.
func exact(data, queries []float32) [][]int32 {
	out := make([][]int32, nq)
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			ids := make([]int32, n)
			score := make([]float64, n)
			for q := w; q < nq; q += 4 {
				for i := range n {
					ids[i], score[i] = int32(i), vec.Dot(queries[q*dim:(q+1)*dim], data[i*dim:(i+1)*dim])
				}
				slices.SortFunc(ids, func(a, b int32) int {
					if score[a] != score[b] {
						if score[a] > score[b] {
							return -1
						}
						return 1
					}
					return int(a - b)
				})
				out[q] = slices.Clone(ids[:k])
			}
		})
	}
	wg.Wait()
	return out
}

// recall returns the share of the true 10 that searches at ef return.
func recall(m *hnsw.Mutable, queries []float32, truth [][]int32) float64 {
	hit := 0
	for q := range nq {
		for _, h := range m.Search(queries[q*dim:(q+1)*dim], k, ef, nil) {
			if slices.Contains(truth[q], h.ID) {
				hit++
			}
		}
	}
	return float64(hit) / float64(nq*k)
}
