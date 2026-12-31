// Command waits replaces the documents of a store while two goroutines search it, and
// tells how long each write and each search takes (README.md).
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

const dim = 128

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func matrix(path string) []float32 {
	b, err := os.ReadFile(path)
	check(err)
	v := make([]float32, len(b)/4)
	_, err = binary.Decode(b, binary.LittleEndian, v)
	check(err)
	return v
}

func open(dir string) *store.Store {
	s, err := store.Open(dir, dim, hnsw.L2)
	check(err)
	return s
}

var (
	data  = flag.String("data", "", "directory of base.f32 and query.f32")
	dir   = flag.String("dir", "", "the store")
	other = flag.String("other", "", "a second store, which the writes go to in place of the one searched")
	step  = flag.String("step", "replace", "fill, open, replace, new for documents with new IDs, or delete")
	n     = flag.Int("n", 100000, "documents of the store")
	batch = flag.Int("batch", 1, "documents of a Put")
	count = flag.Int("count", 25000, "documents to put")
	pace  = flag.Duration("pace", 0, "the time from the start of one Put to that of the next, 0 for no pause")
	among = flag.Int("searchers", 2, "goroutines that search without pause")
	idle  = flag.Duration("idle", 10*time.Second, "how long they search before the first Put, and after the last")
	prof  = flag.String("prof", "", "write a CPU profile of the Puts to this file")
)

func main() {
	flag.Parse()
	rows, queries := matrix(*data+"/base.f32"), matrix(*data+"/query.f32")
	start := time.Now()
	s := open(*dir)
	if *step == "open" { // how long that took, and the heap in use then, without the rows and queries read here
		took := time.Since(start)
		rows, queries = nil, nil
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		fmt.Printf("%d documents: Open took %.3f s, the live heap is %.1f MB\n", s.Len(), took.Seconds(), float64(m.HeapAlloc)/1e6)
		check(s.Close())
		return
	}
	if *step == "fill" {
		for r := 0; r < *n; r += 1000 {
			docs := make([]store.Doc, 1000)
			for i := range docs {
				docs[i] = store.Doc{ID: fmt.Sprintf("doc-%d", r+i), Vector: rows[(r+i)*dim:][:dim:dim]}
			}
			check(s.Put(docs...))
		}
		check(s.Close())
		return
	}
	w := s
	if *other != "" {
		w = open(*other)
	}
	var stop atomic.Bool
	var phase atomic.Int32
	took := make([][3][]time.Duration, *among) // of searches, before the first Put, beside the writes and after them
	var wg sync.WaitGroup
	for g := range *among {
		wg.Go(func() {
			for i := g * 5000; !stop.Load(); i++ {
				q := queries[i%(len(queries)/dim)*dim:][:dim]
				k := phase.Load()
				t := time.Now()
				_, err := s.Search(q, 10, nil)
				took[g][k] = append(took[g][k], time.Since(t))
				check(err)
			}
		})
	}
	time.Sleep(*idle)
	if *prof != "" {
		f, err := os.Create(*prof)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	// Each document gets its old vector, moved by about 0.3 of a row's length of 512.
	r := rand.New(rand.NewPCG(19, uint64(*n)))
	order := r.Perm(*n)
	var puts, bare []time.Duration // bare leaves out the log, and Puts with a save or more slots
	store.Traced = store.Parts{}
	phase.Store(1)
	cpu, start := used(), time.Now() // of the writes
	for at := 0; at < *count; at += *batch {
		docs := make([]store.Doc, *batch)
		for i := range docs {
			o := order[(at+i)%*n]
			v := slices.Clone(rows[o*dim:][:dim])
			for j := range v {
				v[j] += float32(r.NormFloat64() * 512 * 0.3 / math.Sqrt(dim))
			}
			docs[i] = store.Doc{ID: fmt.Sprintf("doc-%d", o), Vector: v}
			if *step == "new" {
				docs[i].ID = fmt.Sprintf("new-%d", at+i)
			}
		}
		if *pace > 0 {
			time.Sleep(time.Until(start.Add(time.Duration(at / *batch) * *pace)))
		}
		log, _ := store.Traced.Sum("log, write and sync")
		_, saves := store.Traced.Sum("save, all that a write waits for")
		_, grown := store.Traced.Sum("more slots")
		t := time.Now()
		if *step == "delete" {
			check(w.Delete(docs[0].ID))
		} else {
			check(w.Put(docs...))
		}
		took := time.Since(t)
		puts = append(puts, took)
		logged, _ := store.Traced.Sum("log, write and sync")
		_, k := store.Traced.Sum("save, all that a write waits for")
		if _, g := store.Traced.Sum("more slots"); k == saves && g == grown {
			bare = append(bare, took-(logged-log))
		}
	}
	wall := time.Since(start)
	cpu = used() - cpu
	phase.Store(2)
	if *among > 0 {
		time.Sleep(*idle)
	}
	stop.Store(true)
	wg.Wait()
	var times [3][]time.Duration
	for _, t := range took {
		for k := range t {
			times[k] = append(times[k], t[k]...)
		}
	}
	rate := func(k int, wall time.Duration) float64 { return float64(len(times[k])) / wall.Seconds() }
	fmt.Printf("%d documents, %d in each Put, %d put in %.1f s: %.0f a second, %.1f cores used\n", *n, *batch, *count, wall.Seconds(), float64(*count)/wall.Seconds(), cpu.Seconds()/wall.Seconds())
	what := map[bool]string{true: "Deletes", false: "Puts"}[*step == "delete"]
	tell(what, puts, wall)
	tell(what+", bare", bare, wall)
	if *among > 0 {
		tell("searches before", times[0], *idle)
		tell("searches beside", times[1], wall)
		tell("searches after", times[2], *idle)
		fmt.Printf("searches a second, beside the writes / before them: %.2f, after them / before them: %.2f\n", rate(1, wall)/rate(0, *idle), rate(2, *idle)/rate(0, *idle))
	}
	store.Traced.Print(wall)
}

func used() time.Duration {
	var u syscall.Rusage
	check(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func tell(what string, t []time.Duration, wall time.Duration) {
	if len(t) == 0 {
		return
	}
	slices.Sort(t)
	at := func(p float64) float64 { return t[min(len(t)-1, int(p*float64(len(t))))].Seconds() * 1000 }
	fmt.Printf("%-16s %7d, %6.0f a second; ms: median %.3f, 99%% %.3f, 99.9%% %.3f, the five longest", what, len(t), float64(len(t))/wall.Seconds(), at(0.5), at(0.99), at(0.999))
	for _, d := range t[max(0, len(t)-5):] {
		fmt.Printf(" %.1f", d.Seconds()*1000)
	}
	fmt.Println()
}
