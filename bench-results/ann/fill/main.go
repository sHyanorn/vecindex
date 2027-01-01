// Command fill puts rows, of sift or others, into a store, kills processes that do, and opens
// what is left (README.md).
package main

import (
	"bufio"
	"encoding/binary"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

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
	with := store.Open
	if *coded {
		with = store.OpenBytes
	}
	s, err := with(dir, dim, hnsw.Metric(*metric))
	check(err)
	return s
}

func doc(rows []float32, r int) store.Doc {
	return store.Doc{ID: fmt.Sprintf("doc-%d", r), Vector: rows[r*dim:][:dim:dim]}
}

var (
	data = flag.String("data", "", "directory of base.f32 and query.f32")
	dir  = flag.String("dir", "", "the store")
	step = flag.String("step", "put", "put, build, insert, open, writer or kill")
	from = flag.Int("from", 0, "the first row")
	n    = flag.Int("n", 200000, "rows, or kills")

	metric = flag.Uint("metric", uint(hnsw.L2), "the hnsw.Metric")
	coded  = flag.Bool("bytes", false, "keep the vectors in one byte a value")
	other  = flag.Int("vectors", 0, "give each document the vector of a row so many further on")
	batch  = flag.Int("batch", 1000, "documents of a Put")
	among  = flag.Bool("among", false, "two goroutines search without pause meanwhile, and one puts a document every 20 ms")
	prof   = flag.String("prof", "", "write a CPU profile of the Puts to this file")
	leave  = flag.Bool("leave", false, "end without Close, as a kill does")
)

var dim int // values of a row

func main() {
	flag.IntVar(&dim, "dim", 128, "values of a row")
	flag.Parse()
	rows := matrix(*data + "/base.f32")
	switch *step {
	case "put":
		put(rows)
	case "build":
		t := time.Now()
		cfg := hnsw.Config{M: 16, EfConstruction: 200, Workers: runtime.GOMAXPROCS(0), Metric: hnsw.Metric(*metric), Bytes: *coded}
		_, err := hnsw.Build(rows[:*n*dim], dim, cfg)
		check(err)
		fmt.Printf("%.2f s\n", time.Since(t).Seconds())
	case "insert": // one by one, without a store
		m, err := hnsw.NewMutable(dim, *n, hnsw.Config{M: 16, EfConstruction: 200, Workers: runtime.GOMAXPROCS(0), Metric: hnsw.Metric(*metric), Bytes: *coded})
		check(err)
		t := time.Now()
		for r := range *n {
			check(m.Insert(int32(r), doc(rows, r).Vector))
		}
		fmt.Printf("%.2f s\n", time.Since(t).Seconds())
	case "open": // each document that a store should hold, and how long Open takes
		t := time.Now()
		s := open(*dir)
		took := time.Since(t)
		there, _ := whole(s, rows)
		found := 0
		for r := 0; r < there; r += 200 {
			hits, err := s.Search(doc(rows, r).Vector, 1, nil)
			check(err)
			if hits[0].Score == 0 {
				found++
			}
		}
		fmt.Printf("%.2f s, documents 0 to %d as they were put and %d in all, %d of %d searches find a row like their own\n", took.Seconds(), there-1, s.Len(), found, (there+199)/200)
		check(s.Close())
	case "writer":
		s := open(*dir)
		for r := *from; r+*batch <= 200000; r += *batch {
			put1(s, rows, r)
			fmt.Println(r + *batch)
		}
	case "kill":
		kill(rows)
	}
}

func put1(s *store.Store, rows []float32, r int) {
	docs := make([]store.Doc, *batch)
	for i := range docs {
		docs[i] = doc(rows, r+i)
	}
	check(s.Put(docs...))
}

// whole returns how many documents from the first on s holds with their vectors.
func whole(s *store.Store, rows []float32) (there int, all bool) {
	for ; there < len(rows)/dim; there++ {
		d := doc(rows, there)
		if got, ok := s.Get(d.ID); !ok || !slices.Equal(got.Vector, d.Vector) {
			break
		}
	}
	return there, there == s.Len()
}

// kill starts processes that put documents, in calls of 100, 1,000 or 10,000, and
// kills each at a random moment. What a process confirmed has to be there, and of
// the call under way all or nothing. The next one goes on from there.
func kill(rows []float32) {
	r := rand.New(rand.NewPCG(uint64(*n), 1))
	have, stores, lost, part, under, early := 0, 1, 0, 0, 0, 0
	for k := range *n {
		size := []int{100, 1000, 10000}[r.IntN(3)]
		if have+size > 200000 {
			check(os.RemoveAll(*dir))
			have, stores = 0, stores+1
		}
		cmd := exec.Command(os.Args[0], "-data", *data, "-dir", *dir, "-step", "writer", "-from", fmt.Sprint(have), "-batch", fmt.Sprint(size))
		cmd.Stderr = os.Stderr
		out, err := cmd.StdoutPipe()
		check(err)
		check(cmd.Start())
		confirmed := have
		lines := bufio.NewScanner(out)
		wait := time.Duration(300+r.IntN(2500)) * time.Millisecond
		time.AfterFunc(wait, func() { cmd.Process.Kill() })
		for lines.Scan() {
			fmt.Sscan(lines.Text(), &confirmed)
		}
		cmd.Wait()
		if !cmd.ProcessState.Sys().(syscall.WaitStatus).Signaled() && confirmed+size <= 200000 {
			panic("a writer ended by itself")
		}
		s := open(*dir)
		there, all := whole(s, rows)
		check(s.Close())
		verdict := "all there"
		switch {
		case there < confirmed:
			lost++
			verdict = "LOST"
		case !all || (there-have)%size != 0 || there > confirmed+size:
			part++
			verdict = "IN PART"
		case there > confirmed:
			under++
			verdict = "all there, and the call under way"
		}
		if confirmed == have {
			early++
		}
		fmt.Printf("kill %d after %v, calls of %d: %d there before, %d confirmed since, %d there: %s\n", k+1, wait, size, have, confirmed-have, there, verdict)
		have = there
	}
	fmt.Printf("%d kills over %d stores: %d lost a confirmed document, %d left a call in part, %d left the whole call under way, %d came before the first call was confirmed\n", *n, stores, lost, part, under, early)
}

func put(rows []float32) {
	s := open(*dir)
	docs := make([]store.Doc, *n)
	for i := range docs {
		docs[i] = doc(rows, *from+i)
		docs[i].Vector = doc(rows, *from+i+*other).Vector
	}
	runtime.GC()
	var stop atomic.Bool
	var wg sync.WaitGroup
	var searches [2][]time.Duration
	var others []time.Duration
	if *among {
		queries := matrix(*data + "/query.f32")
		for g := range searches {
			wg.Go(func() {
				for i := g; !stop.Load(); i += 7 {
					t := time.Now()
					_, err := s.Search(queries[i%1000*dim:][:dim], 10, nil)
					check(err)
					searches[g] = append(searches[g], time.Since(t))
				}
			})
		}
		wg.Go(func() {
			for i := 0; !stop.Load(); i++ {
				d := doc(rows, len(rows)/dim-1-i%100)
				t := time.Now()
				check(s.Put(d))
				others = append(others, time.Since(t))
				time.Sleep(20 * time.Millisecond)
			}
		})
	}
	if *prof != "" {
		f, err := os.Create(*prof)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	t, longest := time.Now(), time.Duration(0)
	for b := range slices.Chunk(docs, *batch) {
		p := time.Now()
		check(s.Put(b...))
		longest = max(longest, time.Since(p))
	}
	took := time.Since(t)
	stop.Store(true)
	wg.Wait()
	status, _ := os.ReadFile("/proc/self/status")
	_, peak, _ := strings.Cut(string(status), "VmHWM:")
	var kb float64
	fmt.Sscan(peak, &kb)
	fmt.Printf("%.2f s, the longest Put %.3f s, peak memory %.0f MB", took.Seconds(), longest.Seconds(), kb*1024/1e6)
	if *among {
		all := append(searches[0], searches[1]...)
		for _, d := range [][]time.Duration{all, others} {
			slices.Sort(d)
		}
		ms := func(d time.Duration) float64 { return float64(d) / 1e6 }
		fmt.Printf(", %d searches: median %.2f ms, 99th percentile %.2f, longest %.2f, 99.9th percentile %.2f, %d other Puts: median %.1f ms, longest %.1f", len(all), ms(all[len(all)/2]), ms(all[len(all)*99/100]), ms(all[len(all)-1]), ms(all[len(all)*999/1000]), len(others), ms(others[len(others)/2]), ms(others[len(others)-1]))
	}
	if !*leave {
		check(s.Close())
		size := int64(0)
		files, err := os.ReadDir(*dir)
		check(err)
		for _, f := range files {
			info, err := f.Info()
			check(err)
			size += info.Size()
		}
		fmt.Printf(", files of %.0f MB after Close", float64(size)/1e6)
	}
	fmt.Println()
}
