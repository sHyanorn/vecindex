// Command storecompare puts the documents of docs.py into package store or
// into chromem-go, opens them again and searches them, one step per process.
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/philippgille/chromem-go"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	"github.com/sHyanorn/vecindex/vec"
)

const dim = 384

type doc struct {
	ID, Text string
	Fields   map[string]string
	Vector   []float32
}

type hit struct {
	id    string
	score float64
}

// db is what both libraries do.
type db struct {
	put    func([]doc) error
	search func(q []float32, k int, where map[string]string) ([]hit, error)
	count  func() int
	close  func() error
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func openStore(dir string) db {
	s, err := store.Open(dir, dim, hnsw.Cosine)
	check(err)
	return db{
		put: func(docs []doc) error {
			ds := make([]store.Doc, len(docs))
			for i, d := range docs {
				ds[i] = store.Doc(d)
			}
			return s.Put(ds...)
		},
		search: func(q []float32, k int, where map[string]string) ([]hit, error) {
			found, err := s.Search(q, k, where)
			hits := make([]hit, len(found))
			for i, h := range found {
				hits[i] = hit{h.ID, h.Score}
			}
			return hits, err
		},
		count: s.Len, close: s.Close,
	}
}

func openChromem(dir string) db {
	d, err := chromem.NewPersistentDB(dir, false)
	check(err)
	none := func(context.Context, string) ([]float32, error) { panic("every document has a vector") }
	c, err := d.GetOrCreateCollection("docs", nil, none)
	check(err)
	ctx := context.Background()
	return db{
		put: func(docs []doc) error {
			ds := make([]chromem.Document, len(docs))
			for i, d := range docs {
				ds[i] = chromem.Document{ID: d.ID, Content: d.Text, Metadata: d.Fields, Embedding: d.Vector}
			}
			return c.AddDocuments(ctx, ds, runtime.NumCPU())
		},
		search: func(q []float32, k int, where map[string]string) ([]hit, error) {
			found, err := c.QueryEmbedding(ctx, q, k, where, nil)
			hits := make([]hit, len(found))
			for i, h := range found {
				hits[i] = hit{h.ID, float64(h.Similarity)}
			}
			return hits, err
		},
		count: c.Count, close: func() error { return nil },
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

func load(data string) []doc {
	f, err := os.Open(filepath.Join(data, "docs.jsonl"))
	check(err)
	defer f.Close()
	rows := matrix(filepath.Join(data, "rows.f32"))
	var docs []doc
	for r := bufio.NewScanner(f); r.Scan(); {
		var d doc
		check(json.Unmarshal(r.Bytes(), &d))
		d.Vector = rows[len(docs)*dim:][:dim:dim]
		docs = append(docs, d)
	}
	return docs
}

// memory returns the live heap and the resident memory, in MB.
func memory() (heap, rss float64) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	b, err := os.ReadFile("/proc/self/status")
	check(err)
	_, after, _ := strings.Cut(string(b), "VmRSS:")
	fmt.Sscan(after, &rss)
	return float64(m.HeapAlloc) / 1e6, rss * 1024 / 1e6
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func times(d []time.Duration) string {
	slices.Sort(d)
	return fmt.Sprintf("p50 %.3f ms\tp99 %.3f ms\tlongest %.1f ms", ms(d[len(d)/2]), ms(d[len(d)*99/100]), ms(d[len(d)-1]))
}

func main() {
	lib := flag.String("lib", "store", "store or chromem")
	step := flag.String("step", "", "put, search, both, of reads beside writes, filters or memory")
	data := flag.String("data", "", "directory of docs.py")
	dir := flag.String("dir", "", "directory of the documents")
	batch := flag.Int("batch", 1000, "documents per put")
	kill := flag.Bool("kill", false, "put: end without a Close")
	prof := flag.String("prof", "", "put: write a CPU profile to this file")
	queries := flag.Int("queries", 1000, "queries of a search")
	flag.Parse()
	open := map[string]func(string) db{"store": openStore, "chromem": openChromem}[*lib]
	say := func(format string, a ...any) {
		fmt.Printf("%s\t%s\t%s\n", *lib, *step, fmt.Sprintf(format, a...))
	}
	switch *step {
	case "put":
		docs := load(*data)
		d := open(*dir)
		if *prof != "" {
			f, err := os.Create(*prof)
			check(err)
			check(pprof.StartCPUProfile(f))
		}
		t := time.Now()
		for part := range slices.Chunk(docs, *batch) {
			check(d.put(part))
		}
		took := time.Since(t)
		pprof.StopCPUProfile()
		if *kill {
			say("%d documents, %d a put: %.1f s, no Close", len(docs), *batch, took.Seconds())
			return
		}
		t = time.Now()
		check(d.close())
		closed := time.Since(t)
		files, size := 0, int64(0)
		check(filepath.WalkDir(*dir, func(path string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				var i fs.FileInfo
				i, err = e.Info()
				files, size = files+1, size+i.Size()
			}
			return err
		}))
		say("%d documents, %d a put: %.1f s, close %.2f s, %d files, %.0f MB", len(docs), *batch, took.Seconds(), closed.Seconds(), files, float64(size)/1e6)
	case "search":
		t := time.Now()
		d := open(*dir)
		took := time.Since(t)
		heap, rss := memory()
		say("open: %.2f s, %d documents, heap %.0f MB, resident %.0f MB", took.Seconds(), d.count(), heap, rss)
		docs, q := load(*data), matrix(filepath.Join(*data, "q.f32"))
		for _, where := range []map[string]string{nil,
			{"product": "Credit reporting, credit repair services, or other personal consumer reports"},
			{"product": "Mortgage"},
			{"state": "CA"},
			{"state": "CA", "product": "Mortgage"},
			{"state": "WY"},
		} {
			var rows []doc
			for _, d := range docs {
				ok := true
				for name, value := range where {
					ok = ok && d.Fields[name] == value
				}
				if ok {
					rows = append(rows, d)
				}
			}
			found, d1 := 0, make([]time.Duration, *queries)
			for i := range *queries {
				q := q[i*dim:][:dim]
				t := time.Now()
				hits, err := d.search(q, 10, where)
				d1[i] = time.Since(t)
				check(err)
				exact := make([]float64, len(rows))
				for j, r := range rows {
					exact[j] = float64(vec.Dot32(q, r.Vector))
				}
				slices.Sort(exact)
				least := exact[max(0, len(exact)-10)]
				for _, h := range hits {
					if h.score >= least-1e-6 { // both round the cosine in their own way
						found++
					}
				}
			}
			// Four clients at once, over the same queries.
			var wg sync.WaitGroup
			t := time.Now()
			for w := range 4 {
				wg.Go(func() {
					for i := w; i < *queries; i += 4 {
						_, err := d.search(q[i*dim:][:dim], 10, where)
						check(err)
					}
				})
			}
			wg.Wait()
			name, _ := json.Marshal(where)
			say("where %s, %d documents: recall@10 %.4f\t%s\t%.0f queries/s of 4 clients", name, len(rows), float64(found)/float64(*queries*min(10, len(rows))), times(d1), float64(*queries)/time.Since(t).Seconds())
		}
	case "both":
		docs, q := load(*data), matrix(filepath.Join(*data, "q.f32"))
		d := open(*dir)
		for _, writes := range []bool{false, true} {
			var stop atomic.Bool
			var wg sync.WaitGroup
			lat := make([][]time.Duration, 2)
			for w := range 2 {
				wg.Go(func() {
					for i := w; !stop.Load(); i += 2 {
						t := time.Now()
						_, err := d.search(q[i%1000*dim:][:dim], 10, nil)
						check(err)
						lat[w] = append(lat[w], time.Since(t))
					}
				})
			}
			// Random documents get the vectors of others, one after the other.
			var puts []time.Duration
			r := rand.New(rand.NewPCG(1, 1))
			for t := time.Now(); time.Since(t) < 20*time.Second; {
				if !writes {
					time.Sleep(time.Millisecond)
					continue
				}
				e := docs[r.IntN(len(docs))]
				e.Vector = docs[r.IntN(len(docs))].Vector
				t := time.Now()
				check(d.put([]doc{e}))
				puts = append(puts, time.Since(t))
			}
			stop.Store(true)
			wg.Wait()
			s := slices.Concat(lat...)
			say("a writer %v, 20 s: %d searches of 2 clients\t%s", writes, len(s), times(s))
			if writes {
				say("%d documents replaced\t%s", len(puts), times(puts))
			}
		}
		check(d.close())
	case "memory":
		// Nothing but the store and the queries is in memory.
		d, q := open(*dir), matrix(filepath.Join(*data, "q.f32"))
		heap, rss := memory()
		say("open: heap %.0f MB, resident %.0f MB", heap, rss)
		for i := range 12_000 { // with a save among them
			v := q[i%1000*dim:][:dim]
			check(d.put([]doc{{fmt.Sprintf("complaint-%06d", i), strings.Repeat("a", 500), nil, v}}))
			for range 3 {
				_, err := d.search(v, 10, nil)
				check(err)
			}
		}
		heap, rss = memory()
		say("12000 documents replaced, 36000 searches: heap %.0f MB, resident %.0f MB", heap, rss)
		check(d.close())
	case "filters":
		docs, q := load(*data), matrix(filepath.Join(*data, "q.f32"))
		r := rand.New(rand.NewPCG(1, 1))
		for _, d := range docs {
			a, b := r.IntN(10) < 6, r.IntN(10) < 7
			for name, has := range map[string]bool{"six": a, "seven": b, "both": a && b} {
				if has {
					d.Fields[name] = ""
				}
			}
		}
		// For each of ten queries a field of the 30,000 documents farthest from it.
		for i := range 10 {
			scores := make([]float32, len(docs))
			for j, d := range docs {
				scores[j] = vec.Dot32(q[i*dim:][:dim], d.Vector)
			}
			limit := slices.Sorted(slices.Values(scores))[30_000]
			for j, d := range docs {
				if scores[j] < limit {
					d.Fields[fmt.Sprint("far from ", i)] = ""
				}
			}
		}
		d := open(*dir)
		for part := range slices.Chunk(docs, *batch) {
			check(d.put(part))
		}
		measure := func(name string, which func(i int) (query int, where map[string]string)) {
			took := make([]time.Duration, *queries)
			for i := range took {
				n, where := which(i)
				t := time.Now()
				hits, err := d.search(q[n*dim:][:dim], 10, where)
				took[i] = time.Since(t)
				check(err)
				if len(hits) != 10 {
					panic(len(hits))
				}
			}
			say("%s\t%s", name, times(took))
		}
		measure("the 30,000 documents farthest from the query", func(i int) (int, map[string]string) {
			return i % 10, map[string]string{fmt.Sprint("far from ", i%10): ""}
		})
		measure("two fields, of 60,000 and 70,000 documents", func(i int) (int, map[string]string) {
			return i, map[string]string{"six": "", "seven": ""}
		})
		measure("one field, of the documents with both", func(i int) (int, map[string]string) {
			return i, map[string]string{"both": ""}
		})
		check(d.close())
	}
}
