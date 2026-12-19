// Command mfrommeasure times getting a Mutable over rows by NewMutableFrom on
// a built index against NewMutable and an Insert per row, in one process.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

func cpu() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func load() string {
	b, _ := os.ReadFile("/proc/loadavg")
	var a, b5, c float64
	fmt.Sscan(string(b), &a, &b5, &c)
	return fmt.Sprintf("%.2f", a)
}

func main() {
	rows := flag.Int("rows", 100000, "rows")
	dim := flag.Int("dim", 100, "values per row")
	reps := flag.Int("reps", 3, "repetitions")
	workers := flag.Int("workers", 4, "Build's goroutines")
	flag.Parse()
	data := ann.Synth(*rows, *dim, 1).Data
	capacity := *rows + *rows/10
	cfg := hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: *workers}
	fmt.Printf("# %s %s GOMAXPROCS %d, ann.Synth(%d, %d, 1), M 16, efConstruction 200, capacity %d, Build on %d goroutines\n",
		time.Now().UTC().Format(time.RFC3339), runtime.Version(), runtime.GOMAXPROCS(0), *rows, *dim, capacity, *workers)
	fmt.Println("rep\tstep\twall_s\tcpu_s\tload1_before\tload1_after")
	step := func(rep int, name string, f func()) {
		runtime.GC()
		l0, w0, c0 := load(), time.Now(), cpu()
		f()
		fmt.Printf("%d\t%s\t%.3f\t%.3f\t%s\t%s\n", rep, name, time.Since(w0).Seconds(), (cpu() - c0).Seconds(), l0, load())
	}
	for rep := 1; rep <= *reps; rep++ {
		var ix *hnsw.Index
		var from, ins *hnsw.Mutable
		build := func() {
			var err error
			if ix, err = hnsw.Build(data, *dim, cfg); err != nil {
				panic(err)
			}
		}
		mfrom := func() {
			var err error
			if from, err = hnsw.NewMutableFrom(ix, capacity, cfg); err != nil {
				panic(err)
			}
		}
		insert := func() {
			var err error
			if ins, err = hnsw.NewMutable(*dim, capacity, cfg); err != nil {
				panic(err)
			}
			for i := range *rows {
				if err := ins.Insert(int32(i), data[i**dim:(i+1)**dim]); err != nil {
					panic(err)
				}
			}
		}
		if rep%2 == 0 {
			step(rep, "Insert per row", insert)
			step(rep, "Build", build)
			step(rep, "NewMutableFrom", mfrom)
		} else {
			step(rep, "Build", build)
			step(rep, "NewMutableFrom", mfrom)
			step(rep, "Insert per row", insert)
		}
		if from.Len() != *rows || ins.Len() != *rows {
			panic("wrong length")
		}
		for i := range 100 {
			q := data[i**dim : (i+1)**dim]
			a, b := ix.Search(q, 10, 40, nil), from.Search(q, 10, 40, nil)
			for j := range a {
				if a[j] != b[j] {
					panic("hits differ")
				}
			}
		}
	}
}
