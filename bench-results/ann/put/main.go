// Command put measures a Put of one document, how long a store takes to fill, and
// which rows a search for themselves misses (README.md).
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"runtime"
	"runtime/pprof"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	"github.com/sHyanorn/vecindex/vec"
)

var (
	data    = flag.String("data", "", "directory of docs.jsonl, rows.f32 and q.f32, or of base.f32 and query.f32 of ../fill")
	dir     = flag.String("dir", "", "the store")
	step    = flag.String("step", "", "fill, put or self")
	n       = flag.Int("n", 0, "documents in the store")
	puts    = flag.Int("puts", 1500, "put: how many, one after the other")
	replace = flag.Bool("replace", false, "put: each in place of a random document")
	among   = flag.Bool("among", false, "put: two goroutines search without pause meanwhile")
	sift    = flag.Bool("sift", false, "128 values by L2, without texts")
	inBytes = flag.Bool("bytes", false, "a store of OpenBytes")
	prof    = flag.String("prof", "", "fill, put: write a CPU profile to this file")

	dim    = 384
	metric = hnsw.Cosine

	// openBytes is store.OpenBytes where bytes.go is built too: versions before 0.15.0 do
	// not have it.
	openBytes func(dir string, dim int, metric hnsw.Metric) (*store.Store, error)
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func matrix(path string, from, n int) []float32 {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	b := make([]byte, n*dim*4)
	_, err = io.ReadFull(io.NewSectionReader(f, int64(from*dim*4), int64(len(b))), b)
	check(err)
	v := make([]float32, n*dim)
	_, err = binary.Decode(b, binary.LittleEndian, v)
	check(err)
	return v
}

func row(rows []float32, i int) []float32 { return rows[i*dim:][:dim:dim] }

// load returns n documents from the from-th on.
func load(from, n int) []store.Doc {
	docs := make([]store.Doc, n)
	if *sift {
		rows := matrix(*data+"/base.f32", from, n)
		for i := range docs {
			docs[i] = store.Doc{ID: fmt.Sprint("doc-", from+i), Vector: row(rows, i)}
		}
		return docs
	}
	f, err := os.Open(*data + "/docs.jsonl")
	check(err)
	defer f.Close()
	rows, r := matrix(*data+"/rows.f32", from, n), bufio.NewScanner(f)
	for i := 0; i < from+n; i++ {
		if !r.Scan() {
			panic("too few documents")
		}
		if i >= from {
			check(json.Unmarshal(r.Bytes(), &docs[i-from]))
			docs[i-from].Vector = row(rows, i-from)
		}
	}
	return docs
}

// cut tells whether searches of s go along the ring, which 0.12.0 does not have.
func cut(s *store.Store) string {
	x := reflect.ValueOf(s).Elem().FieldByName("index").Elem().FieldByName("x").Elem()
	if f := x.FieldByName("cut"); f.IsValid() {
		return fmt.Sprint(f.FieldByName("v").Uint() == 1)
	}
	return "-"
}

func cpu() float64 {
	var u syscall.Rusage
	check(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return time.Duration(u.Utime.Nano() + u.Stime.Nano()).Seconds()
}

func ms(d time.Duration) float64 { return float64(d) / 1e6 }

func times(d []time.Duration) string {
	slices.Sort(d)
	return fmt.Sprintf("%.3f\t%.3f\t%.1f", ms(d[len(d)/2]), ms(d[len(d)*99/100]), ms(d[len(d)-1]))
}

func profile() func() {
	if *prof == "" {
		return func() {}
	}
	f, err := os.Create(*prof)
	check(err)
	check(pprof.StartCPUProfile(f))
	return pprof.StopCPUProfile
}

func main() {
	flag.Parse()
	if *sift {
		dim, metric = 128, hnsw.L2
	}
	map[string]func(){"fill": fill, "put": put, "self": self}[*step]()
}

func open() *store.Store {
	open := store.Open
	if *inBytes {
		open = openBytes
	}
	s, err := open(*dir, dim, metric)
	check(err)
	return s
}

// fill prints the seconds, those of all cores, and whether searches go along the ring.
func fill() {
	docs, s := load(0, *n), open()
	runtime.GC()
	stop, t, c := profile(), time.Now(), cpu()
	for part := range slices.Chunk(docs, 1000) {
		check(s.Put(part...))
	}
	took, used := time.Since(t).Seconds(), cpu()-c
	stop()
	fmt.Printf("%.2f\t%.2f\t%s\n", took, used, cut(s))
	check(s.Close())
}

// put prints the median, the 99th percentile and the longest of the Puts in ms, the
// median of as many syncs of a file with as many bytes each, and whether searches go
// along the ring before and after, and how many searches ran beside. It ends without Close, so `save` stays as it was.
func put() {
	docs, s := load(*n, *puts), open()
	if s.Len() != *n {
		panic(s.Len())
	}
	r := rand.New(rand.NewPCG(1, 1))
	if *replace {
		for i, k := range r.Perm(*n)[:*puts] {
			if docs[i].ID = fmt.Sprintf("complaint-%06d", k); *sift {
				docs[i].ID = fmt.Sprint("doc-", k)
			}
		}
	}
	var end atomic.Bool
	var wg sync.WaitGroup
	var searches atomic.Int64
	if *among {
		q := queries()
		for g := range 2 {
			wg.Go(func() {
				for i := g; !end.Load(); i += 7 {
					must(s.Search(row(q, i%1000), 10, nil))
					searches.Add(1)
				}
			})
		}
	}
	runtime.GC()
	before, took, stop := cut(s), make([]time.Duration, *puts), profile()
	for i, d := range docs {
		t := time.Now()
		check(s.Put(d))
		took[i] = time.Since(t)
	}
	stop()
	end.Store(true)
	wg.Wait()
	after, f := cut(s), must(os.CreateTemp(*dir, "sync"))
	defer os.Remove(f.Name())
	syncs := make([]time.Duration, *puts)
	for i := range syncs {
		t := time.Now()
		must(f.Write(make([]byte, 2500)))
		check(f.Sync())
		syncs[i] = time.Since(t)
	}
	slices.Sort(syncs)
	fmt.Printf("%s\t%.3f\t%s\t%s\t%d\n", times(took), ms(syncs[*puts/2]), before, after, searches.Load())
}

// queries returns 1,000 that are not in the store.
func queries() []float32 {
	if *sift {
		return matrix(*data+"/query.f32", 0, 1000)
	}
	return matrix(*data+"/q.f32", 0, 1000)
}

func must[T any](v T, err error) T {
	check(err)
	return v
}

// self searches for each document by its own vector, without a filter, for ten hits,
// at each ef. A document is missed if it is not among them and the last is not equal
// to the query, as it is where ten copies of the document are. A missed one is
// lonely if no other has a cosine above 0.95 with it. The last ef is the least at which
// a store of this size compares the query with every document. For each it also prints
// the times and recall@10 of 1,000 queries that are not in the store, one at a time. With
// bytes a hit counts by its float32 vector.
func self() {
	docs, s := load(0, *n), open()
	q, same := queries(), 1-1e-6
	if *sift {
		same = 0
	}
	least := make([]float64, 1000) // the score of the tenth best
	each(len(least), func(i int) {
		scores := make([]float64, *n)
		for k, d := range docs {
			if scores[k] = float64(vec.Dot32(row(q, i), d.Vector)); *sift {
				scores[k] = -float64(vec.L2Sq32(row(q, i), d.Vector))
			}
		}
		slices.Sort(scores)
		least[i] = scores[*n-10]
	})
	vectors := map[string][]float32{}
	for _, d := range docs {
		vectors[d.ID] = d.Vector
	}
	efs := []int{200, 1000, 4000}
	if *n <= 200000 { // more would take hours, for searches that miss nothing
		efs = append(efs, *n/16+1)
	}
	for _, ef := range efs {
		s.SetEf(ef)
		var missed, lonely, crowded atomic.Int64
		each(*n, func(i int) {
			hits := must(s.Search(docs[i].Vector, 10, nil))
			if slices.ContainsFunc(hits, func(h store.Hit) bool { return h.ID == docs[i].ID }) {
				return
			}
			if hits[9].Score >= same {
				crowded.Add(1)
				return
			}
			missed.Add(1)
			best := math.Inf(-1)
			for k, d := range docs {
				if k != i {
					best = max(best, float64(vec.Dot32(docs[i].Vector, d.Vector)))
				}
			}
			if best <= 0.95 {
				lonely.Add(1)
			}
		})
		found, took := 0, make([]time.Duration, 1000)
		for i := range took {
			t := time.Now()
			hits := must(s.Search(row(q, i), 10, nil))
			took[i] = time.Since(t)
			for _, h := range hits {
				if *inBytes {
					h.Score = float64(vec.Dot32(row(q, i), vectors[h.ID]))
				}
				if h.Score >= least[i]-1e-6 { // both round the cosine in their own way
					found++
				}
			}
		}
		alone := fmt.Sprint(lonely.Load())
		if *sift {
			alone = "-"
		}
		fmt.Printf("%d\t%d\t%s\t%d\t%.4f\t%s\t%s\n", ef, missed.Load(), alone, crowded.Load(), float64(found)/10000, times(took), cut(s))
	}
}

// each calls do for 0 to n-1 on all cores.
func each(n int, do func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := next.Add(1) - 1; int(i) < n; i = next.Add(1) - 1 {
				do(int(i))
			}
		})
	}
	wg.Wait()
}
