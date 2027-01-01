// pf n: where the time of filling goes, for 768 values: Build, InsertAll into ready slots, and a store
package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"strconv"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	. "gobench/common"
)

func cpu() float64 {
	var u syscall.Rusage
	syscall.Getrusage(0, &u)
	return float64(u.Utime.Sec+u.Stime.Sec) + float64(u.Utime.Usec+u.Stime.Usec)/1e6
}

func main() {
	n := Must(strconv.Atoi(os.Args[1]))
	s, train := Load(os.Getenv("S"), "cohere", false)
	data := F32(train)[:n*s.Dim]
	cfg := hnsw.Config{M: 16, EfConstruction: 200, Workers: 4, Metric: hnsw.Cosine}
	run := func(what string, do func()) {
		f := Must(os.Create(os.Getenv("S") + "/out/pf-" + what))
		t, c := time.Now(), cpu()
		Check(pprof.StartCPUProfile(f))
		do()
		pprof.StopCPUProfile()
		d := time.Since(t).Seconds()
		fmt.Printf("%-10s %6.1f s, %.2f cores busy\n", what, d, (cpu()-c)/d)
	}
	run("build", func() { Must(hnsw.Build(data, s.Dim, cfg)) })
	run("insertall", func() {
		m := Must(hnsw.NewMutable(s.Dim, n, cfg))
		labels := make([]int32, 1000)
		for a := 0; a < n; a += 1000 {
			for i := range labels {
				labels[i] = int32(a + i)
			}
			Check(m.InsertAll(labels, data[a*s.Dim:(a+1000)*s.Dim]))
		}
	})
	for _, batch := range []int{1000, 20000} {
		run("store"+strconv.Itoa(batch), func() {
			dir := Must(os.MkdirTemp(os.Getenv("S")+"/work", "pf"))
			defer os.RemoveAll(dir)
			db := Must(store.Open(dir, s.Dim, hnsw.Cosine))
			for a := 0; a < n; a += batch {
				var d []store.Doc
				for i := a; i < a+batch; i++ {
					d = append(d, store.Doc{ID: strconv.Itoa(i), Vector: data[i*s.Dim : (i+1)*s.Dim]})
				}
				Check(db.Put(d...))
			}
			Check(db.Close())
		})
	}
}
