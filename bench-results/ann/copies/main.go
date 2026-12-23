// Command copies measures what equal rows do to an index, with the code
// before chains of copies and with them (D036). See README.md and run.sh.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"x/after/hnsw"
	"x/after/vec"
	before "x/before/hnsw"
	oldvec "x/before/vec"
)

const k = 10

func must[T any](v T, err error) T {
	check(err)
	return v
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// set is rows and queries of dim values.
type set struct {
	dim           int
	rows, queries []float32
	near          float64 // scores this close to the k-th best count as right
}

func (s set) n() int              { return len(s.rows) / s.dim }
func (s set) nq() int             { return len(s.queries) / s.dim }
func (s set) row(i int) []float32 { return s.rows[i*s.dim : (i+1)*s.dim] }
func (s set) q(i int) []float32   { return s.queries[i*s.dim : (i+1)*s.dim] }

// synthetic returns 20,000 rows of 64 values around 50 centers, of which
// every 200th is there size times, each further time moved by noise, a share
// of 4.2, about the distance from a row to the next. With lengths "rows" each
// of the 20,000 has a length of its own, over a factor of 10, and with "each"
// every copy too.
func synthetic(size int, noise float64, lengths string) set {
	const dim, rows = 64, 20000
	r, other := rand.New(rand.NewSource(7)), rand.New(rand.NewSource(8))
	vector := func(c []float32, s float64) []float32 {
		v := make([]float32, dim)
		for i := range v {
			v[i] = float32(r.NormFloat64() * s)
			if c != nil {
				v[i] += c[i]
			}
		}
		return v
	}
	scale := func(v []float32) []float32 {
		a, w := float32(math.Exp(other.Float64()*2.3-1.15)), make([]float32, dim)
		for j := range v {
			w[j] = v[j] * a
		}
		return w
	}
	centers := make([][]float32, 50)
	for i := range centers {
		centers[i] = vector(nil, 1)
	}
	var all [][]float32
	for i := range rows {
		v, times := vector(centers[i%50], .5), 1
		if lengths == "rows" {
			v = scale(v)
		}
		if i%200 == 0 {
			times = size
		}
		for t := range times {
			w := v
			if t > 0 && noise > 0 {
				w = slices.Clone(v)
				for j := range w {
					w[j] += float32(other.NormFloat64() * noise * 4.2 / math.Sqrt(dim))
				}
			}
			if lengths == "each" {
				w = scale(w)
			}
			all = append(all, w)
		}
	}
	r.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	s := set{dim: dim, near: max(1e-6, 20*noise)}
	for _, v := range all {
		s.rows = append(s.rows, v...)
	}
	for i := range 500 {
		s.queries = append(s.queries, vector(centers[i%50], .5)...)
	}
	return s
}

func readFloats(name string) []float32 {
	b := must(os.ReadFile(name))
	v := make([]float32, len(b)/4)
	must(binary.Decode(b, binary.LittleEndian, v))
	return v
}

// distinct returns s with each row once.
func (s set) distinct() set {
	seen := map[string]bool{}
	d := s
	d.rows = nil
	for i := range s.n() {
		key := string(must(binary.Append(nil, binary.LittleEndian, s.row(i))))
		if !seen[key] {
			seen[key] = true
			d.rows = append(d.rows, s.row(i)...)
		}
	}
	return d
}

func score(m hnsw.Metric, q, r []float32) float64 {
	switch m {
	case hnsw.L2:
		var s float64
		for i := range q {
			d := float64(q[i]) - float64(r[i])
			s -= d * d
		}
		return s
	case hnsw.Cosine:
		return vec.Dot(q, r) / math.Sqrt(vec.Dot(q, q)*vec.Dot(r, r))
	}
	return vec.Dot(q, r)
}

// truth returns the k-th best score of each query and its best.
func (s set) truth(m hnsw.Metric) (kth, best []float64) {
	kth, best = make([]float64, s.nq()), make([]float64, s.nq())
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			all := make([]float64, s.n())
			for i := w; i < s.nq(); i += 4 {
				for j := range all {
					all[j] = -score(m, s.q(i), s.row(j))
				}
				slices.Sort(all)
				kth[i], best[i] = -all[k-1], -all[0]
			}
		})
	}
	wg.Wait()
	return kth, best
}

type search func(q []float32, k, ef int) []int32

// count prints how many hits of the searches are right, and the queries with
// none right, fewer than 5 right and without the best row.
func (s set) count(name string, m hnsw.Metric, kth, best []float64, find search, efs ...int) {
	for _, ef := range efs {
		right, none, half, noBest := 0, 0, 0, 0
		for i := range s.nq() {
			c, b := 0, false
			for _, id := range find(s.q(i), k, ef) {
				v := score(m, s.q(i), s.row(int(id)))
				if v >= kth[i]-s.near {
					c++
				}
				b = b || v >= best[i]-s.near
			}
			right += c
			if c == 0 {
				none++
			}
			if c < k/2 {
				half++
			}
			if !b {
				noBest++
			}
		}
		fmt.Printf("%s\tef %d\t%d of %d right\t%d none\t%d under half\t%d without the best\n", name, ef, right, k*s.nq(), none, half, noBest)
	}
}

func config(m hnsw.Metric, workers int) hnsw.Config {
	return hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: workers, Metric: m}
}

func old(c hnsw.Config) before.Config {
	return before.Config{M: c.M, EfConstruction: c.EfConstruction, Seed: c.Seed, Workers: c.Workers, Metric: before.Metric(c.Metric)}
}

func of(x interface {
	Search([]float32, int, int, func(int32) bool) []vec.Hit
}) search {
	return func(q []float32, k, ef int) (ids []int32) {
		for _, h := range x.Search(q, k, ef, nil) {
			ids = append(ids, h.ID)
		}
		return ids
	}
}

func ofOld(x interface {
	Search([]float32, int, int, func(int32) bool) []oldvec.Hit
}) search {
	return func(q []float32, k, ef int) (ids []int32) {
		for _, h := range x.Search(q, k, ef, nil) {
			ids = append(ids, h.ID)
		}
		return ids
	}
}

func lost(marks []bool) (n int) {
	for _, ok := range marks {
		if !ok {
			n++
		}
	}
	return n
}

// lostBefore counts the rows that no search of x returns, as the code after
// counts them.
func lostBefore(x *before.Index, s set) int {
	var file bytes.Buffer
	must(x.WriteAligned(&file))
	return lost(must(hnsw.View(file.Bytes(), s.rows, s.dim)).Reachable())
}

// compare counts s before and after, and after without its copies.
func compare(name string, s set, m hnsw.Metric, efs ...int) {
	kth, best := s.truth(m)
	x := must(before.Build(s.rows, s.dim, old(config(m, 4))))
	s.count(fmt.Sprintf("%s\tbefore\t%d rows, %d lost", name, s.n(), lostBefore(x, s)), m, kth, best, ofOld(x), efs...)
	y := must(hnsw.Build(s.rows, s.dim, config(m, 4)))
	s.count(fmt.Sprintf("%s\tafter\t%d rows, %d lost", name, s.n(), lost(y.Reachable())), m, kth, best, of(y), efs...)
	if d := s.distinct(); d.n() < s.n() && s.near < 1e-5 {
		kth, best = d.truth(m)
		y = must(hnsw.Build(d.rows, d.dim, config(m, 4)))
		d.count(fmt.Sprintf("%s\twithout copies\t%d rows, %d lost", name, d.n(), lost(y.Reachable())), m, kth, best, of(y), efs...)
	}
}

func groups() {
	for _, size := range []int{1, 17, 25, 33, 34, 100, 300} {
		compare(fmt.Sprintf("L2, %d of each", size), synthetic(size, 0, ""), hnsw.L2, 40, 100, 1000)
	}
	compare("inner product, rows of any length, 300 of each", synthetic(300, 0, "rows"), hnsw.InnerProduct, 100)
	compare("Cosine, each copy of its own length, 300 of each", synthetic(300, 0, "each"), hnsw.Cosine, 100)
}

func near() {
	for _, noise := range []float64{1e-6, 1e-4, 1e-3, 1e-2, 1e-1} {
		compare(fmt.Sprintf("L2, 300 of each, moved by %g", noise), synthetic(300, noise, ""), hnsw.L2, 100, 1000)
	}
	for _, size := range []int{10, 34, 100} {
		compare(fmt.Sprintf("L2, %d of each, moved by 0.001", size), synthetic(size, 1e-3, ""), hnsw.L2, 100, 1000)
	}
}

// write saves the sets that peers.py reads.
func write(dir string) {
	sets := map[string]set{}
	for _, size := range []int{1, 34, 100, 300} {
		sets[fmt.Sprint(size)] = synthetic(size, 0, "")
	}
	for _, noise := range []float64{1e-6, 1e-4, 1e-3, 1e-2, 1e-1} {
		sets[fmt.Sprintf("300-%g", noise)] = synthetic(300, noise, "")
	}
	for _, size := range []int{10, 34, 100} {
		sets[fmt.Sprintf("%d-0.001", size)] = synthetic(size, 1e-3, "")
	}
	for name, s := range sets {
		check(os.MkdirAll(filepath.Join(dir, name), 0o755))
		for f, v := range map[string][]float32{"rows.f32": s.rows, "q.f32": s.queries} {
			check(os.WriteFile(filepath.Join(dir, name, f), must(binary.Append(nil, binary.LittleEndian, v)), 0o644))
		}
	}
}

// turns returns the time that the queries take with after over that with
// before, which take turns every 50 queries.
func (s set) turns(after, before search, ef, passes int) float64 {
	var took [2]time.Duration
	for pass := range passes {
		for i := 0; i < s.nq(); i += 50 {
			for turn := range 2 {
				which := (turn + pass) % 2
				t := time.Now()
				for j := i; j < i+50; j++ {
					[]search{before, after}[which](s.q(j), k, ef)
				}
				took[which] += time.Since(t)
			}
		}
	}
	return took[1].Seconds() / took[0].Seconds()
}

// summary prints the median of v and how far it spreads.
func summary(name string, v []float64) {
	slices.Sort(v)
	n := len(v)
	fmt.Printf("%s\ttime after / before: median of %d rounds %.3f, middle half %.3f to %.3f, all %.3f to %.3f\n", name, n, (v[(n-1)/2]+v[n/2])/2, v[n/4], v[n-1-n/4], v[0], v[n-1])
}

// cost times searches of s, which has copies, on the graphs of both versions.
func cost(name string, s set, m hnsw.Metric) {
	var p, q bytes.Buffer
	must(must(before.Build(s.rows, s.dim, old(config(m, 4)))).WriteAligned(&p))
	must(must(hnsw.Build(s.rows, s.dim, config(m, 4))).WriteAligned(&q))
	ratios := map[int][]float64{}
	for range 8 {
		x := must(before.View(slices.Clone(p.Bytes()), s.rows, s.dim))
		y := must(hnsw.View(slices.Clone(q.Bytes()), s.rows, s.dim))
		for _, ef := range []int{40, 100} {
			ratios[ef] = append(ratios[ef], s.turns(of(y), ofOld(x), ef, 4))
		}
	}
	for _, ef := range []int{40, 100} {
		summary(fmt.Sprintf("%s\tsearch at ef %d", name, ef), ratios[ef])
	}
}

// speed builds and searches rows without copies with both versions in turns,
// on one goroutine, and requires the same graphs.
func speed() {
	r := rand.New(rand.NewSource(1))
	wide := set{dim: 384}
	mix := make([]float32, 32*wide.dim)
	for i := range mix {
		mix[i] = float32(r.NormFloat64())
	}
	for i := range 20500 {
		v := make([]float32, wide.dim)
		for j := range 32 {
			z := float32(r.NormFloat64())
			for d := range v {
				v[d] += z * mix[j*wide.dim+d]
			}
		}
		if i < 20000 {
			wide.rows = append(wide.rows, v...)
		} else {
			wide.queries = append(wide.queries, v...)
		}
	}
	for _, c := range []struct {
		name string
		s    set
		m    hnsw.Metric
	}{{"L2, 20,000 rows of 64 values", synthetic(1, 0, ""), hnsw.L2}, {"Cosine, 20,000 rows of 384 values", wide, hnsw.Cosine}} {
		ratios := map[string][]float64{}
		few := c.s
		few.rows = few.rows[:4000*few.dim]
		// build builds s before and after, in this order in even rounds.
		build := func(s set, round int) (x *before.Index, y *hnsw.Index, a, b time.Duration) {
			for turn := range 2 {
				runtime.GC()
				t := time.Now()
				if (turn+round)%2 == 0 {
					x = must(before.Build(s.rows, s.dim, old(config(c.m, 1))))
					a = time.Since(t)
				} else {
					y = must(hnsw.Build(s.rows, s.dim, config(c.m, 1)))
					b = time.Since(t)
				}
			}
			var p, q bytes.Buffer
			must(x.WriteAligned(&p))
			must(y.WriteAligned(&q))
			if !bytes.Equal(p.Bytes(), q.Bytes()) {
				log.Fatal("the graphs differ")
			}
			return x, y, a, b
		}
		for round := range 40 {
			_, _, a, b := build(few, round)
			ratios["build of 4,000 rows"] = append(ratios["build of 4,000 rows"], b.Seconds()/a.Seconds())
			ratios["before"] = append(ratios["before"], a.Seconds())
			ratios["after"] = append(ratios["after"], b.Seconds())
		}
		x, _, _, _ := build(c.s, 0)
		var file bytes.Buffer
		must(x.WriteAligned(&file))
		for round := range 12 { // each with the graphs at other addresses
			var y *hnsw.Index
			for turn := range 2 {
				if (turn+round)%2 == 0 {
					x = must(before.View(slices.Clone(file.Bytes()), c.s.rows, c.s.dim))
				} else {
					y = must(hnsw.View(slices.Clone(file.Bytes()), c.s.rows, c.s.dim))
				}
			}
			for _, ef := range []int{10, 100} {
				name := fmt.Sprintf("search at ef %d", ef)
				ratios[name] = append(ratios[name], c.s.turns(of(y), ofOld(x), ef, 4+60/ef))
			}
		}
		a, b := slices.Min(ratios["before"]), slices.Min(ratios["after"])
		fmt.Printf("%s\tthe fastest build of 4,000 rows took %.3f s before and %.3f s after, %.3f\n", c.name, a, b, b/a)
		for _, name := range []string{"build of 4,000 rows", "search at ef 10", "search at ef 100"} {
			summary(c.name+"\t"+name, ratios[name])
		}
	}
}

// chain times searches that reach a row held 100,000 times among 20,000.
func chain() {
	const copies = 100000
	s := synthetic(1, 0, "")
	q := s.row(0)
	alone := must(hnsw.Build(s.rows, s.dim, config(hnsw.L2, 4)))
	rows := slices.Clone(s.rows)
	for range copies {
		rows = append(rows, q...)
	}
	t := time.Now()
	x := must(hnsw.Build(rows, s.dim, config(hnsw.L2, 1)))
	fmt.Printf("a build on one goroutine of 20,000 rows and %d copies of one takes %.2f s\n", copies, time.Since(t).Seconds())
	first := int32(s.n()) // the copy inserted first is the last of its chain
	for _, c := range []struct {
		name string
		x    *hnsw.Index
		k    int
		skip func(int32) bool
	}{
		{"without the copies, k 10", alone, 10, nil},
		{"k 10", x, 10, nil},
		{"without the copies, k 1000", alone, 1000, nil},
		{"k 1000", x, 1000, nil},
		{"k 10, a filter that takes the other rows only", x, 10, func(i int32) bool { return i == 0 || i >= first }},
		{"k 10, a filter that takes the last copy and the other rows", x, 10, func(i int32) bool { return i == 0 || i > first }},
		{"k 1000, a filter that takes the last copy and the other rows", x, 1000, func(i int32) bool { return i == 0 || i > first }},
		{"k 10, a filter that takes the last copy and nothing else", x, 10, func(i int32) bool { return i != first }},
	} {
		var hits []vec.Hit
		best := time.Hour
		for range 20 {
			t := time.Now()
			hits = c.x.Search(q, c.k, 100, c.skip)
			best = min(best, time.Since(t))
		}
		fmt.Printf("%s, ef 100\t%d hits, the first %d at %.2f\t%v\n", c.name, len(hits), hits[0].ID, -hits[0].Score, best)
	}
}

// filter searches rows of which each is there twice, with a filter that takes
// one of the two, and the rows alone without one, and counts the distances.
func filter(name string, s set) {
	n := int32(s.n())
	kth, best := s.truth(hnsw.L2)
	alone := must(hnsw.Build(s.rows, s.dim, config(hnsw.L2, 4)))
	s.rows = append(slices.Clone(s.rows), s.rows...) // row i also as row n+i
	x := must(before.Build(s.rows, s.dim, old(config(hnsw.L2, 4))))
	y := must(hnsw.Build(s.rows, s.dim, config(hnsw.L2, 4)))
	calls := 0
	// SearchFunc by the index's metric goes through the graph as Search does.
	counted := func(q []float32) func(int32) float32 {
		return func(i int32) float32 { calls++; return vec.L2Sq32(q, s.row(int(i))) }
	}
	after := func(x *hnsw.Index, skip func(int32) bool) search {
		return func(q []float32, k, ef int) (ids []int32) {
			for _, h := range x.SearchFunc(counted(q), ef, skip)[:k] {
				ids = append(ids, h.ID)
			}
			return ids
		}
	}
	report := func(name string, find search) {
		calls = 0
		s.count(name, hnsw.L2, kth, best, find, 100)
		fmt.Printf("%s\tef 100\t%d distances a query\n", name, calls/s.nq())
	}
	report(name+"\twithout copies, no filter", after(alone, nil))
	for _, f := range []struct {
		name string
		skip func(int32) bool
	}{{"the first", func(i int32) bool { return i >= n }}, {"the second", func(i int32) bool { return i < n }}} {
		name := fmt.Sprintf("%s\ta filter that takes %s of each two", name, f.name)
		report(name+"\tbefore", func(q []float32, k, ef int) (ids []int32) {
			for _, h := range x.SearchFunc(counted(q), ef, f.skip)[:k] {
				ids = append(ids, h.ID)
			}
			return ids
		})
		report(name+"\tafter", after(y, f.skip))
		var ratios []float64
		for range 12 {
			ratios = append(ratios, s.turns(
				func(q []float32, k, ef int) []int32 { y.Search(q, k, ef, f.skip); return nil },
				func(q []float32, k, ef int) []int32 { x.Search(q, k, ef, f.skip); return nil }, 100, 4))
		}
		summary(name+"\tsearch at ef 100", ratios)
	}
}

// back hands an index from the code after to the one before, which inserts,
// deletes and repairs, and back again after each step.
func back() {
	s := synthetic(300, 0, "")
	kth, best := s.truth(hnsw.L2)
	n := s.n()
	m := must(hnsw.NewMutableFrom(must(hnsw.Build(s.rows, s.dim, config(hnsw.L2, 4))), n+n/10, config(hnsw.L2, 4)))
	var file bytes.Buffer
	must(m.WriteTo(&file))
	b := must(before.ReadMutable(bytes.NewReader(file.Bytes()), 4))
	check(b.Check())
	report := func(name string, find search, lost int) {
		s.count(fmt.Sprintf("%s\t%d lost", name, lost), hnsw.L2, kth, best, func(q []float32, k, ef int) []int32 {
			ids := find(q, k, ef)
			for i := range ids {
				ids[i] %= int32(n)
			}
			return ids
		}, 100)
	}
	reopen := func() *hnsw.Mutable {
		var file bytes.Buffer
		must(b.WriteTo(&file))
		m := must(hnsw.ReadMutable(&file, 4))
		check(m.Check())
		if !slices.Equal(m.Labels(), b.Labels()) {
			log.Fatal("the labels differ")
		}
		return m
	}
	report("saved after, opened before", ofOld(b), reopen().Unreachable())
	// Every tenth row comes under a new label and goes under the old one, so
	// the rows, and which hits are right, stay the same.
	for i := 0; i < n; i += 10 {
		check(b.Insert(int32(i+n), s.row(i)))
	}
	m = reopen()
	report("4,990 rows inserted before, opened after", of(m), m.Unreachable())
	b.SetRepairShare(0)
	for i := 0; i < n; i += 10 {
		check(b.Delete(int32(i)))
	}
	m = reopen()
	report("then 4,990 deleted before, opened after", of(m), m.Unreachable())
	b.Repair()
	m = reopen()
	report("then repaired before, opened there", ofOld(b), m.Unreachable())
	report("then repaired before, opened after", of(m), m.Unreachable())
	t := time.Now()
	m.Repair()
	took := time.Since(t)
	check(m.Check())
	report(fmt.Sprintf("then repaired after, in %.1f s", took.Seconds()), of(m), m.Unreachable())
}

// fixture writes hnsw/testdata/changed-by-v0.9.0.mutable: 300 rows, every
// third the same, saved after; before deletes the labels below 30, inserts
// 300 to 349, repairs, and deletes 30 to 39.
func fixture(name string) {
	row := func(l int) []float32 {
		if l%3 == 0 {
			l = 0
		}
		return []float32{float32(l % 7), float32(l % 11), float32(l % 13), float32(l) / 100}
	}
	m := must(hnsw.NewMutable(4, 360, hnsw.Config{M: 4, EfConstruction: 32, Seed: 1, Metric: hnsw.L2}))
	for l := range 300 {
		check(m.Insert(int32(l), row(l)))
	}
	var file bytes.Buffer
	must(m.WriteTo(&file))
	b := must(before.ReadMutable(&file, 1))
	b.SetRepairShare(0)
	for l := range 30 {
		check(b.Delete(int32(l)))
	}
	for l := 300; l < 350; l++ {
		check(b.Insert(int32(l), row(l)))
	}
	b.Repair()
	for l := 30; l < 40; l++ {
		check(b.Delete(int32(l)))
	}
	file.Reset()
	must(b.WriteTo(&file))
	check(os.WriteFile(name, file.Bytes(), 0o644))
}

// mend times Repair on an index that the code before built over s, and the
// first inserts after a load.
func mend(name string, s set, m hnsw.Metric, efs ...int) {
	kth, best := s.truth(m)
	b := must(before.NewMutableFrom(must(before.Build(s.rows, s.dim, old(config(m, 4)))), s.n()+2, old(config(m, 4))))
	var file bytes.Buffer
	must(b.WriteTo(&file))
	x := must(hnsw.ReadMutable(bytes.NewReader(file.Bytes()), 4))
	s.count(fmt.Sprintf("%s\tbuilt before, opened after\t%d lost", name, x.Unreachable()), m, kth, best, of(x), efs...)
	t := time.Now()
	x.Repair()
	took := time.Since(t)
	check(x.Check())
	s.count(fmt.Sprintf("%s\tthen repaired, in %.1f s\t%d lost", name, took.Seconds(), x.Unreachable()), m, kth, best, of(x), efs...)
	file.Reset()
	must(x.WriteTo(&file))
	x = must(hnsw.ReadMutable(bytes.NewReader(file.Bytes()), 4))
	for i := range 2 {
		t = time.Now()
		check(x.Insert(int32(s.n()+i), s.q(i)))
		fmt.Printf("%s\tinsert %d after a load takes %v\n", name, i+1, time.Since(t))
	}
}

// flip opens a file of WriteAligned and one of Mutable.WriteTo 1,500 times
// with one bit changed.
func flip() {
	s := synthetic(1, 0, "")
	s.rows = s.rows[:2000*s.dim]
	x := must(hnsw.Build(s.rows, s.dim, config(hnsw.L2, 1)))
	var a, b bytes.Buffer
	must(x.WriteAligned(&a))
	must(must(hnsw.NewMutableFrom(x, 2000, config(hnsw.L2, 1))).WriteTo(&b))
	r := rand.New(rand.NewSource(1))
	view, read := 0, 0
	for range 1500 {
		buf := slices.Clone(a.Bytes())
		buf[r.Intn(len(buf))] ^= 1 << r.Intn(8)
		if _, err := hnsw.View(buf, s.rows, s.dim); err == nil {
			view++
		}
		buf = slices.Clone(b.Bytes())
		buf[r.Intn(len(buf))] ^= 1 << r.Intn(8)
		if _, err := hnsw.ReadMutable(bytes.NewReader(buf), 1); err == nil {
			read++
		}
	}
	fmt.Printf("one bit changed, 1,500 times each: View opened %d, ReadMutable %d\n", view, read)
}

func main() {
	dir := flag.String("dir", "", "directory of rows.f32 and q.f32, rows of 384 values, or of what write writes")
	flag.Parse()
	data := func() set {
		return set{dim: 384, near: 1e-6, rows: readFloats(filepath.Join(*dir, "rows.f32")), queries: readFloats(filepath.Join(*dir, "q.f32"))}
	}
	switch flag.Arg(0) {
	case "groups":
		groups()
	case "near":
		near()
	case "write":
		write(*dir)
	case "speed":
		speed()
	case "chain":
		chain()
	case "filter":
		filter("rows around centers", synthetic(1, 0, ""))
		r, s := rand.New(rand.NewSource(1)), set{dim: 32, near: 1e-6}
		for range 20000 * s.dim {
			s.rows = append(s.rows, float32(r.NormFloat64()))
		}
		for range 500 * s.dim {
			s.queries = append(s.queries, float32(r.NormFloat64()))
		}
		filter("random rows", s)
	case "back":
		back()
	case "fixture":
		fixture(flag.Arg(1))
	case "flip":
		flip()
	case "complaints":
		compare("complaints", data(), hnsw.Cosine, 40, 100, 200, 400, 1000)
	case "cost":
		cost("complaints", data(), hnsw.Cosine)
	case "mend":
		mend("complaints", data(), hnsw.Cosine, 100)
	default:
		log.Fatal("no such measurement")
	}
}
