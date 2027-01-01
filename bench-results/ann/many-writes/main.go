// manywrites gives a store many writes and compares it with a new one of the same documents.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

var (
	dir   = flag.String("dir", "", "an empty directory for the stores")
	rows  = flag.Int("rows", 1250000, "make writes up to this many rows")
	seed  = flag.Uint64("seed", 1, "of the writes")
	every = flag.Int("every", 250000, "rows between checks")
	from  = flag.Int("from", 0, "go on with the store in dir, to which a run that ended at this many rows has written")
	bytes = flag.Bool("bytes", false, "a store of one byte a value")

	costs  = flag.String("cost", "", "time writes to the index in this file instead, and make it if it is not there")
	public = flag.String("public", "", "with -cost, a file of float32 values")
	width  = flag.Int("dim", dim, "and how many of them a row has")
)

const (
	add = iota
	replace
	remove
)

type item struct{ slot, ver uint32 }

var (
	cur, att [slots]uint32 // the version in the store, and the last one tried
	live     int
)

// openBytes is store.OpenBytes from 0.15.0 on (bytes.go).
var openBytes func(dir string, dim int, metric hnsw.Metric) (*store.Store, error)

func die(err error) {
	if err != nil {
		fmt.Println("ERROR", err)
		os.Exit(1)
	}
}

func put(s *store.Store, items []item) {
	docs := make([]store.Doc, len(items))
	for i, it := range items {
		v := make([]float32, dim)
		gen(it.slot, it.ver, v)
		docs[i] = store.Doc{ID: id(it.slot, it.ver), Text: fmt.Sprint(it.slot), Vector: v}
	}
	die(s.Put(docs...))
}

func do(s *store.Store, del bool, items []item) {
	if len(items) == 0 {
		return
	}
	if !del && s != nil {
		put(s, items)
	}
	var ids []string
	for _, it := range items {
		if cur[it.slot] != 0 {
			live--
		}
		if cur[it.slot] = 0; del {
			ids = append(ids, id(it.slot, it.ver))
		} else {
			cur[it.slot], att[it.slot] = it.ver, max(att[it.slot], it.ver)
			live++
		}
	}
	if del && s != nil {
		die(s.Delete(ids...))
	}
}

// made makes the writes: 82% are runs of 50 to 999 single ones, 15% calls of 100 to 1,999 rows
// and 3% calls of 5,000 to 24,999. Of them a quarter adds documents, a quarter deletes some and
// half replaces them. Below 135,000 live documents half adds, and above 165,000 half deletes.
func made(step func(del bool, items []item), done func() bool) {
	r := rand.New(rand.NewPCG(*seed, 2))
	one := func(kind, n int) {
		if kind == add {
			n = min(n, (slots-live)/2)
		} else {
			n = min(n, live/2)
		}
		var items []item
		seen := map[uint32]bool{}
		for tries := 0; len(items) < n && tries < 50*n+1000; tries++ {
			slot := r.Uint32N(slots)
			if seen[slot] || (cur[slot] == 0) != (kind == add) {
				continue
			}
			ver := cur[slot]
			if kind != remove {
				ver = att[slot] + 1
				if slot%2 == 1 && cur[slot] == 0 {
					ver = (att[slot]/8 + 1) * 8
				} else if slot%2 == 1 && ver/8 != cur[slot]/8 {
					continue // its ID must be deleted first
				}
			}
			seen[slot] = true
			items = append(items, item{slot, ver})
		}
		step(kind == remove, items)
	}
	kind := func() int {
		low, high := 0.25, 0.5
		if live < 135000 {
			low, high = 0.5, 0.55
		} else if live > 165000 {
			low, high = 0.05, 0.55
		}
		switch x := r.Float64(); {
		case x < low:
			return add
		case x < high:
			return remove
		}
		return replace
	}
	for !done() {
		switch x := r.Float64(); {
		case live < 120000:
			one(add, 2000)
		case x < 0.82:
			for range 50 + r.IntN(950) {
				one(kind(), 1)
			}
		case x < 0.97:
			one(kind(), 100+r.IntN(1900))
		default:
			one(kind(), 5000+r.IntN(20000))
		}
	}
}

func parallel(n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				f(i)
			}
		})
	}
	wg.Wait()
}

func unit(v []float32) []float32 {
	n, u := 0.0, make([]float32, len(v))
	for _, a := range v {
		n += float64(a) * float64(a)
	}
	for i, a := range v {
		u[i] = float32(float64(a) / math.Sqrt(n))
	}
	return u
}

func dot(a, b []float32) (s float32) {
	for i, x := range a {
		s += x * b[i]
	}
	return
}

func search(s *store.Store, q []float32) (slot []int, score []float64) {
	hits, err := s.Search(q, 10, nil)
	die(err)
	for _, h := range hits {
		var x int
		fmt.Sscan(h.Text, &x)
		slot, score = append(slot, x), append(score, h.Score)
	}
	return
}

// check prints recall@10 of 600 queries beside random rows, against all rows, and the rows
// (plain, in small groups, in heavy ones) that a search for their own vector does not find.
func check(s *store.Store, name string) {
	vec := make([][]float32, slots)
	kind := make([]int, slots)
	parallel(slots, func(i int) {
		if cur[i] != 0 {
			v := make([]float32, dim)
			kind[i] = gen(uint32(i), cur[i], v)
			vec[i] = unit(v)
		}
	})
	r := rand.New(rand.NewPCG(77, 3))
	qs, tenth := make([][]float32, 600), make([]float32, 600)
	for i := range qs {
		slot := r.IntN(slots)
		for cur[slot] == 0 {
			slot = r.IntN(slots)
		}
		qs[i] = make([]float32, dim)
		gen(1<<24+r.Uint32N(1<<24), cur[slot], qs[i])
	}
	parallel(len(qs), func(i int) {
		var all []float32
		u := unit(qs[i])
		for _, v := range vec {
			if v != nil {
				all = append(all, dot(u, v))
			}
		}
		slices.Sort(all)
		tenth[i] = all[len(all)-10]
	})
	out := fmt.Sprintf("%s live %d recall@10", name, live)
	for _, ef := range []int{20, 200, 1000} {
		s.SetEf(ef)
		var n atomic.Int64
		parallel(len(qs), func(i int) {
			u := unit(qs[i])
			slot, _ := search(s, qs[i])
			for _, x := range slot {
				if vec[x] != nil && dot(u, vec[x]) >= tenth[i]-2e-6 {
					n.Add(1)
				}
			}
		})
		out += fmt.Sprintf(" ef%d %.4f", ef, float64(n.Load())/6000)
	}
	todo := make([]int, 0, live)
	for i, v := range cur {
		if v != 0 {
			todo = append(todo, i)
		}
	}
	for _, ef := range []int{200, 1000} {
		s.SetEf(ef)
		var mu sync.Mutex
		var miss []int
		var by [3]int
		parallel(len(todo), func(i int) {
			x := todo[i]
			slot, score := search(s, vec[x])
			if slices.Contains(slot, x) || len(score) == 10 && score[9] >= 1-1e-7 {
				return
			}
			mu.Lock()
			miss = append(miss, x)
			by[kind[x]]++
			mu.Unlock()
		})
		todo = miss
		out += fmt.Sprintf(" not found at ef%d %v", ef, by)
	}
	s.SetEf(200)
	fmt.Println(out)
}

func main() {
	flag.Parse()
	if *costs != "" {
		cost(*costs, *public, *width)
		return
	}
	open := store.Open
	if *bytes {
		if open = openBytes; open == nil {
			die(errors.New("this version has no store of one byte a value"))
		}
	}
	var s *store.Store // none while the writes of the run before are made again without it
	n, next, t := 0, *every, time.Now()
	begin := func() {
		if s == nil && n >= *from {
			var err error
			s, err = open(*dir+"/lived", dim, hnsw.Cosine)
			die(err)
			if n > 0 {
				check(s, fmt.Sprintf("%d rows written before:", n))
			}
		}
	}
	begin()
	step := func(del bool, items []item) {
		do(s, del, items)
		n += len(items)
		begin()
		if n >= next {
			if s != nil && n > *from {
				check(s, fmt.Sprintf("%d rows written, %.0f s:", n, time.Since(t).Seconds()))
			}
			next += *every
		}
	}
	made(step, func() bool { return n >= *rows })
	check(s, fmt.Sprintf("end, %d rows written:", n))
	die(s.Close())
	f, err := open(*dir+"/new", dim, hnsw.Cosine)
	die(err)
	var all []item
	for i, v := range cur {
		if v != 0 {
			all = append(all, item{uint32(i), v})
		}
	}
	for b := range slices.Chunk(all, 1000) {
		put(f, b)
	}
	check(f, "new store of the same rows:")
	die(f.Close())
}
