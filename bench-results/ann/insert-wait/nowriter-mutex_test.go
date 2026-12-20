//go:build ignore

// nowriter-mutex_test.go is nowriter_test.go for the node mutexes of
// mutex.diff: copied into hnsw/ of a checkout of that diff without the build
// line above, it turns the mutexes on and off in turn. Run it with
// LOCKCOST=1 go test -run TestZZLockCost -v ./hnsw.
package hnsw

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// Searches of three goroutines on a Mutable of 100,000 rows of 128 values,
// in phases that alternate the node locks on and off.
func TestZZLockCost(t *testing.T) {
	if os.Getenv("LOCKCOST") == "" {
		t.Skip()
	}
	const n, dim, nq = 100000, 128, 1000
	r := rand.New(rand.NewPCG(1, 1))
	all := make([]float32, (n+nq)*dim)
	for i := range all {
		all[i] = float32(r.NormFloat64())
	}
	if err := vec.Normalize(all, dim); err != nil {
		t.Fatal(err)
	}
	cfg := Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 4}
	x, err := Build(all[:n*dim], dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutableFrom(x, n+50000, cfg)
	if err != nil {
		t.Fatal(err)
	}
	queries := all[n*dim:]
	locks := m.x.locks
	sum := [2]float64{}
	for p := range 20 {
		on := p%2 == 0
		if on {
			m.x.locks = locks
		} else {
			m.x.locks = nil
		}
		var count atomic.Int64
		done := make(chan struct{})
		var wg sync.WaitGroup
		for g := range 3 {
			wg.Go(func() {
				for j := g; ; j = (j + 3) % nq {
					select {
					case <-done:
						return
					default:
					}
					m.Search(queries[j*dim:(j+1)*dim], 10, 40, nil)
					count.Add(1)
				}
			})
		}
		start, c0 := time.Now(), cpu()
		time.Sleep(2 * time.Second)
		close(done)
		wg.Wait()
		_ = start
		rate := float64(count.Load()) / (cpu() - c0) // searches per CPU second
		b, _ := os.ReadFile("/proc/loadavg")
		fmt.Printf("phase %d locks %v %.0f per CPU s load %s", p, on, rate, b[:5])
		fmt.Println()
		if on {
			sum[0] += rate
		} else {
			sum[1] += rate
		}
	}
	fmt.Printf("mean with locks %.0f, without %.0f, ratio %.3f\n", sum[0]/10, sum[1]/10, sum[0]/sum[1])
	m.x.locks = locks
}

func cpu() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano()).Seconds()
}
