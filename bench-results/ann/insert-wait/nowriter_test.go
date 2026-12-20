//go:build ignore

// nowriter_test.go measures what the per-node versions cost the searches of
// a Mutable that no insert changes. Copied into hnsw/ without the build
// line above, it searches a Mutable of 100,000 unit rows of 128 Gaussian
// values at M 16 on three goroutines at k 10 and ef 40, in 20 phases of 2 s
// that turn the versions on and off in turn, and prints each phase's
// searches per CPU second of the process and the mean of each half. Run it
// with NOWRITER=1 go test -run TestNoWriterCost -v ./hnsw (README.md).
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

func TestNoWriterCost(t *testing.T) {
	if os.Getenv("NOWRITER") == "" {
		t.Skip("set NOWRITER=1 to run")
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
	vers := m.x.vers
	defer func() { m.x.vers = vers }()
	var sum [2]float64 // searches per CPU second with the versions, and without
	for p := range 20 {
		on := p%2 == 0
		if on {
			m.x.vers = vers
		} else {
			m.x.vers = nil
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
		c0 := cpu()
		time.Sleep(2 * time.Second)
		close(done)
		wg.Wait()
		rate := float64(count.Load()) / (cpu() - c0)
		b, _ := os.ReadFile("/proc/loadavg")
		fmt.Printf("phase %d versions %v: %.0f searches per CPU second, load %s\n", p, on, rate, b[:5])
		if on {
			sum[0] += rate
		} else {
			sum[1] += rate
		}
	}
	fmt.Printf("mean with the versions %.0f, without %.0f, ratio %.3f\n", sum[0]/10, sum[1]/10, sum[0]/sum[1])
}

// cpu returns the user and system CPU time of the process so far.
func cpu() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano()).Seconds()
}
