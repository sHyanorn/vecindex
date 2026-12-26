// Command near counts the rows that an index loses in groups of nearly equal
// rows, the rows that a search for themselves misses, and the recall of other
// queries. See README.md and run.sh.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	randv2 "math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"x/lib/hnsw"
	"x/lib/vec"
)

const k = 10

var (
	name    = flag.String("name", "", "the version, printed on each line")
	dir     = flag.String("dir", "", "directory of train.f32 and test.f32 for real")
	rows    = flag.Int("rows", 0, "real: only the first rows, 0 for all; onehot: only as many rows, with -m and -efc")
	nq      = flag.Int("queries", 1000, "real: how many queries")
	metric  = flag.String("metric", "l2", "real: l2, ip or cosine")
	m       = flag.Int("m", 16, "links of a node")
	efc     = flag.Int("efc", 200, "efConstruction")
	seed    = flag.Uint64("seed", 1, "seed of the build")
	workers = flag.Int("workers", 1, "goroutines of the build")
	efs     = flag.String("ef", "10,20,40,80,160,320", "the values of ef for the recall")
	at      = flag.String("file", "", "pending and repairs: the file of the Mutable; saved and viewed: the files without their endings")
	only    = flag.String("only", "", "groups and uneven: only the set of this name")
	seeds   = flag.String("seeds", "1,2,3,4,5", "uneven: the seeds, each of rows, queries, levels and deletes")
	levels  = flag.Uint64("levels", 0, "uneven: added to the seed of the levels")
	each    = flag.String("each", "", "slowest and onehot: a file that gets the time of every insert in ns, in their order")
	keep    = flag.String("keep", "", "slowest, onehot and saved: a directory that gets the files for costs")
	draw    = flag.Int64("draw", 0, "groups, churn, slowest and onehot: another draw of the rows, and for the last two of the order, the levels and the deletes too")
)

func must[T any](v T, err error) T {
	check(err)
	return v
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// set is rows and queries of dim values. group holds for each row the group of
// near copies it is in, or -1.
type set struct {
	name          string
	dim           int
	rows, queries []float32
	metric        hnsw.Metric
	group         []int
}

func (s *set) n() int              { return len(s.rows) / s.dim }
func (s *set) nq() int             { return len(s.queries) / s.dim }
func (s *set) row(i int) []float32 { return s.rows[i*s.dim : (i+1)*s.dim] }
func (s *set) q(i int) []float32   { return s.queries[i*s.dim : (i+1)*s.dim] }

// score is the library's float32 score, so that a hit is right only if it is
// one of the k best or ties with the last of them to the bit: a near copy of a
// right row is not right.
func (s *set) score(q, r []float32) float32 {
	if s.metric == hnsw.L2 {
		return -vec.L2Sq32(q, r)
	}
	return vec.Dot32(q, r)
}

// synthetic is the set of ../copies/near.txt: 20,000 rows of 64 values around
// 50 centers, of which every 200th is there size times, each further time moved
// by noise, a share of 4.2, about the distance from a row to the next.
func synthetic(size int, noise float64) *set {
	const dim, n = 64, 20000
	r, other := rand.New(rand.NewSource(7+100**draw)), rand.New(rand.NewSource(8+100**draw))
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
	centers := make([][]float32, 50)
	for i := range centers {
		centers[i] = vector(nil, 1)
	}
	type one struct {
		v     []float32
		group int
	}
	var all []one
	for i := range n {
		v, times, g := vector(centers[i%50], .5), 1, -1
		if i%200 == 0 && size > 1 {
			times, g = size, i/200
		}
		for t := range times {
			w := v
			if t > 0 {
				w = slices.Clone(v)
				for j := range w {
					w[j] += float32(other.NormFloat64() * noise * 4.2 / math.Sqrt(dim))
				}
			}
			all = append(all, one{w, g})
		}
	}
	r.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	s := &set{name: fmt.Sprintf("%d of each, moved by %g", size, noise), dim: dim, metric: hnsw.L2}
	if size == 1 {
		s.name = "no groups"
	}
	for _, o := range all {
		s.rows = append(s.rows, o.v...)
		s.group = append(s.group, o.group)
	}
	for i := range 500 {
		s.queries = append(s.queries, vector(centers[i%50], .5)...)
	}
	return s
}

// readMatrix reads up to n rows, 0 for all, of a file that bench/py/matrix.py
// writes: a magic, the rows and columns as uint64 and the values.
func readMatrix(file string, n int) ([]float32, int) {
	f := must(os.Open(file))
	defer f.Close()
	head := make([]byte, 24)
	must(f.ReadAt(head, 0))
	if string(head[:8]) != "annf32\n\x00" {
		log.Fatalf("%s is no float32 matrix", file)
	}
	r, d := int(binary.LittleEndian.Uint64(head[8:])), int(binary.LittleEndian.Uint64(head[16:]))
	if n > 0 && n < r {
		r = n
	}
	b := make([]byte, r*d*4)
	must(f.ReadAt(b, 24))
	v := make([]float32, r*d)
	must(binary.Decode(b, binary.LittleEndian, v))
	return v, d
}

// parallel runs f for 0 to n-1 on 4 goroutines.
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

// truth returns the k-th best score of each query.
func (s *set) truth() []float32 {
	kth := make([]float32, s.nq())
	parallel(s.nq(), func(i int) {
		best := make([]float32, 0, k+1)
		for j := range s.n() {
			v := s.score(s.q(i), s.row(j))
			if len(best) < k || v > best[k-1] {
				at, _ := slices.BinarySearchFunc(best, v, func(a, b float32) int {
					if a > b {
						return -1
					}
					return 1
				})
				best = slices.Insert(best, at, v)
				best = best[:min(k, len(best))]
			}
		}
		kth[i] = best[len(best)-1]
	})
	return kth
}

// index is an Index or a Mutable whose label i is row i.
type index interface {
	Search(q []float32, k, ef int, skip func(int32) bool) []vec.Hit
	SearchFiltered(q []float32, k, ef int, allowed []int32) []vec.Hit
}

// lost counts the rows that no search through the graph returns, without the
// library's own count: a search with ef at the number of rows returns each row
// that it can reach from where it starts. It returns how many are in none of
// 20 such searches, and the most that one of them lacks.
func (s *set) lost(x index) (never, most int) {
	found := make([]atomic.Bool, s.n())
	var worst atomic.Int64
	parallel(20, func(i int) {
		hits := x.Search(s.q(i), s.n(), s.n(), nil)
		for _, h := range hits {
			found[h.ID].Store(true)
		}
		for v := int64(s.n() - len(hits)); ; {
			old := worst.Load()
			if v <= old || worst.CompareAndSwap(old, v) {
				break
			}
		}
	})
	for i := range found {
		if !found[i].Load() {
			never++
		}
	}
	return never, int(worst.Load())
}

// missed counts the rows that a search for the row itself does not return
// among its k hits, of every step-th row, and how many of those are no miss:
// k other rows score as high as the row, being equal to it.
func (s *set) missed(x index, ef, step int) (miss, tied, of int) {
	return s.searchEach(step, func(i int) []vec.Hit { return x.Search(s.row(i), k, ef, nil) })
}

func (s *set) searchEach(step int, search func(i int) []vec.Hit) (miss, tied, of int) {
	of = (s.n() + step - 1) / step
	var c, t atomic.Int64
	parallel(of, func(j int) {
		i := j * step
		hits := search(i)
		if slices.ContainsFunc(hits, func(h vec.Hit) bool { return int(h.ID) == i }) {
			return
		}
		c.Add(1)
		own := s.score(s.row(i), s.row(i))
		if len(hits) == k && !slices.ContainsFunc(hits, func(h vec.Hit) bool { return s.score(s.row(i), s.row(int(h.ID))) < own }) {
			t.Add(1)
		}
	})
	return int(c.Load()), int(t.Load()), of
}

// filtered counts the rows of groups that a search for the row itself does not
// return with a filter that takes one row of each group and half of the rows in
// none, or all of them if that is not more than SearchFiltered scores one by
// one. In each of 10 rounds the filter takes another row of each group.
func (s *set) filtered(x index, ef int) (miss, of, allow int) {
	limit := int(math.Sqrt(float64(s.n()) * float64(ef) * float64(*m)))
	groups := map[int][]int32{}
	var single []int32
	for i, g := range s.group {
		if g >= 0 {
			groups[g] = append(groups[g], int32(i))
		} else if limit >= 10000 || len(single) == 0 || i%2 == 0 {
			single = append(single, int32(i))
		}
	}
	var c atomic.Int64
	r := rand.New(rand.NewSource(3))
	for range 10 {
		allowed, picked := slices.Clone(single), []int32{}
		for g := range len(groups) {
			picked = append(picked, groups[g][r.Intn(len(groups[g]))])
		}
		allowed = append(allowed, picked...)
		slices.Sort(allowed)
		if len(allowed) <= limit {
			log.Fatalf("%d allowed rows are scored one by one", len(allowed))
		}
		allow = len(allowed)
		parallel(len(picked), func(j int) {
			i := picked[j]
			if !slices.ContainsFunc(x.SearchFiltered(s.row(int(i)), k, ef, allowed), func(h vec.Hit) bool { return h.ID == i }) {
				c.Add(1)
			}
		})
		of += len(picked)
	}
	return int(c.Load()), of, allow
}

// shared counts as missed does with a filter that takes a fifth of all rows,
// drawn at random, as where five customers store one catalog.
func (s *set) shared(x index, ef, step int) (miss, tied, of, allow int) {
	r := rand.New(rand.NewSource(4))
	owner, lists := make([]int, s.n()), make([][]int32, 5)
	for i := range owner {
		owner[i] = r.Intn(5)
		lists[owner[i]] = append(lists[owner[i]], int32(i))
	}
	if limit := math.Sqrt(float64(s.n()) * float64(ef) * float64(*m)); float64(len(lists[0])) <= limit {
		log.Fatalf("%d allowed rows are scored one by one", len(lists[0]))
	}
	miss, tied, of = s.searchEach(step, func(i int) []vec.Hit { return x.SearchFiltered(s.row(i), k, ef, lists[owner[i]]) })
	return miss, tied, of, len(lists[0])
}

// recall prints recall@k of the queries and the distances computed for one, at
// each ef. SearchFunc returns what Search does and calls dist for each.
func (s *set) recall(x *hnsw.Index, kth []float32) {
	for _, f := range strings.Split(*efs, ",") {
		ef := must(strconv.Atoi(f))
		var right, dists, none atomic.Int64
		parallel(s.nq(), func(i int) {
			q, n, r := s.q(i), 0, 0
			hits := x.SearchFunc(func(j int32) float32 { n++; return -s.score(q, s.row(int(j))) }, ef, nil)
			for _, h := range hits[:min(k, len(hits))] {
				if s.score(q, s.row(int(h.ID))) >= kth[i] {
					r++
				}
			}
			right.Add(int64(r))
			dists.Add(int64(n))
			if r == 0 {
				none.Add(1)
			}
		})
		s.print("ef %d\trecall %.4f\t%.1f distances\t%d without a right hit", ef, float64(right.Load())/float64(k*s.nq()), float64(dists.Load())/float64(s.nq()), none.Load())
	}
}

func (s *set) print(format string, a ...any) {
	fmt.Printf("%s\t%s\t%s\n", s.name, *name, fmt.Sprintf(format, a...))
}

// note appends the times that inserts took, one after the other, to -each.
func (s *set) note(when string, took []time.Duration) {
	if *each == "" {
		return
	}
	f := must(os.OpenFile(*each, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644))
	fmt.Fprintf(f, "%s%s\t%s\t", s.name, when, *name)
	for _, d := range took {
		fmt.Fprintf(f, "%d ", d.Nanoseconds())
	}
	fmt.Fprintln(f)
	check(f.Close())
}

func (s *set) build() *hnsw.Index {
	t := time.Now()
	x := must(hnsw.Build(s.rows, s.dim, hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Workers: *workers, Metric: s.metric}))
	log.Printf("%s, %s: built in %.1f s", s.name, *name, time.Since(t).Seconds())
	check(x.Check())
	return x
}

// file returns the start of the SHA-256 of the graph's file.
func file(x *hnsw.Index) string {
	h := sha256.New()
	must(x.WriteAligned(h))
	return fmt.Sprintf("%x", h.Sum(nil)[:6])
}

func (s *set) count(x *hnsw.Index) {
	never, most := s.lost(x)
	own := 0
	for _, ok := range x.Reachable() {
		if !ok {
			own++
		}
	}
	s.print("%d rows\t%d lost, by Reachable %d, the most by one search %d\tstrongly connected: %v\tgraph %s", s.n(), never, own, most, x.StronglyConnected(), file(x))
}

func groups() {
	type c struct {
		size  int
		noise float64
	}
	var sets []c
	for _, noise := range []float64{1e-6, 1e-4, 1e-3, 1e-2, 1e-1} {
		sets = append(sets, c{300, noise})
	}
	sets = append(sets, c{1, 0}, c{10, 1e-3}, c{34, 1e-3}, c{100, 1e-3}, c{1000, 1e-3})
	for _, c := range sets {
		if *only != "" && *only != fmt.Sprintf("%d-%g", c.size, c.noise) {
			continue
		}
		s := synthetic(c.size, c.noise)
		x := s.build()
		s.count(x)
		for _, ef := range []int{100, 1000} {
			miss, _, of := s.missed(x, ef, 1+s.n()/100000)
			s.print("ef %d\t%d of %d rows not found by a search for themselves", ef, miss, of)
		}
		if c.size > 1 {
			miss, of, allow := s.filtered(x, 100)
			s.print("ef 100, a filter of %d rows with one of each group\t%d of %d not found", allow, miss, of)
		}
		s.recall(x, s.truth())
	}
}

func real() {
	s := &set{name: filepath.Base(*dir), metric: metrics[*metric]}
	s.rows, s.dim = readMatrix(filepath.Join(*dir, "train.f32"), *rows)
	s.queries, _ = readMatrix(filepath.Join(*dir, "test.f32"), *nq)
	x := s.build()
	s.count(x)
	step := max(1, s.n()/50000)
	miss, tied, of := s.missed(x, 100, step)
	s.print("ef 100\t%d of %d rows not found by a search for themselves, %d of them behind ten that are equal", miss, of, tied)
	miss, tied, of, allow := s.shared(x, 100, step)
	s.print("ef 100, a filter of %d rows, a fifth\t%d of %d not found, %d of them behind ten that are equal", allow, miss, of, tied)
	s.recall(x, s.truth())
}

// churn puts a set with groups into a Mutable, and in each of 10 rounds deletes
// a tenth of its rows, which repairs the graph, and inserts them again.
func churn() {
	s := synthetic(300, 1e-3)
	x := must(hnsw.NewMutable(s.dim, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Workers: *workers, Metric: s.metric}))
	order := rand.New(rand.NewSource(5)).Perm(s.n())
	for i := range s.n() {
		check(x.Insert(int32(i), s.row(i)))
	}
	report := func(round int) {
		check(x.Check())
		never, most := s.lost(x)
		s.print("Mutable, %d rounds\t%d lost, by Unreachable %d, the most by one search %d", round, never, x.Unreachable(), most)
		if round%10 == 0 {
			own, _, all := s.missed(x, 100, 1)
			s.print("Mutable, %d rounds, ef 100\t%d of %d rows not found by a search for themselves", round, own, all)
			miss, of, allow := s.filtered(x, 100)
			s.print("Mutable, %d rounds, ef 100, a filter of %d rows with one of each group\t%d of %d not found", round, allow, miss, of)
		}
	}
	report(0)
	for round := range 10 {
		some := order[round*s.n()/10 : (round+1)*s.n()/10]
		for _, i := range some {
			check(x.Delete(int32(i)))
		}
		x.Repair()
		for _, i := range some {
			check(x.Insert(int32(i), s.row(i)))
		}
		if round%3 == 0 {
			report(round + 1)
		}
	}
}

// writers inserts a set with groups into a Mutable from 4 goroutines while 2
// search it, and counts when they are done.
func writers() {
	s := synthetic(300, 1e-3)
	x := must(hnsw.NewMutable(s.dim, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Metric: s.metric}))
	var done atomic.Bool
	var searches atomic.Int64
	var wg sync.WaitGroup
	for w := range 2 {
		wg.Go(func() {
			for i := w; !done.Load(); i++ {
				x.Search(s.q(i%s.nq()), k, 100, nil)
				searches.Add(1)
			}
		})
	}
	parallel(s.n(), func(i int) { check(x.Insert(int32(i), s.row(i))) })
	done.Store(true)
	wg.Wait()
	check(x.Check())
	never, most := s.lost(x)
	s.print("Mutable, 4 goroutines insert beside %d searches\t%d lost, by Unreachable %d, the most by one search %d", searches.Load(), never, x.Unreachable(), most)
	miss, of, allow := s.filtered(x, 100)
	s.print("Mutable, ef 100, a filter of %d rows with one of each group\t%d of %d not found", allow, miss, of)
}

// inserts times each Insert of the rows of large into a Mutable, for -each.
func inserts() {
	s := large()
	s.name += fmt.Sprintf(", M %d, efConstruction %d", *m, *efc)
	x := must(hnsw.NewMutable(s.dim, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Metric: s.metric}))
	var took []time.Duration
	for i := range s.n() {
		t := time.Now()
		check(x.Insert(int32(i), s.row(i)))
		took = append(took, time.Since(t))
	}
	s.note("", took)
}

// beside counts the searches that miss a row while another goroutine inserts others:
// 2,000 rows into a Mutable, and 3 goroutines that search with ef at all of them. A row
// counts if its insert had ended before the search began and the next search finds it,
// so that rows that the version loses for good do not count.
func beside() {
	const n, dim = 2000, 8
	for _, m := range []int{2, 3, 4, 8, 16} {
		var searches, missed atomic.Int64
		for sd := range uint64(*nq) {
			r := randv2.New(randv2.NewPCG(sd, 41))
			s := &set{name: fmt.Sprintf("%d rows of %d values, M %d", n, dim, m), dim: dim, rows: make([]float32, n*dim)}
			for i := range s.rows {
				s.rows[i] = float32(r.NormFloat64())
			}
			x := must(hnsw.NewMutable(dim, n, hnsw.Config{M: m, EfConstruction: *efc, Seed: sd, Metric: hnsw.L2}))
			var done atomic.Int64
			var wg sync.WaitGroup
			for w := range 3 {
				wg.Go(func() {
					found := func(i int) map[int32]bool {
						in := map[int32]bool{}
						for _, h := range x.Search(s.row(i%n), n, n, nil) {
							in[h.ID] = true
						}
						return in
					}
					var before []int32
					for i := w; done.Load() < n; i++ {
						there := done.Load()
						in := found(i * 7)
						searches.Add(1)
						if slices.ContainsFunc(before, func(l int32) bool { return in[l] }) {
							missed.Add(1)
						}
						before = before[:0]
						for l := range int32(there) {
							if !in[l] {
								before = append(before, l)
							}
						}
					}
				})
			}
			for i := range n {
				check(x.Insert(int32(i), s.row(i)))
				done.Add(1)
			}
			wg.Wait()
			if sd == uint64(*nq)-1 {
				s.print("%d of %d searches beside inserts miss a row that the next one finds", missed.Load(), searches.Load())
			}
		}
	}
}

// anyLength returns 20,000 rows of 64 values by inner product whose lengths span a
// factor of 10, as ../copies does: short rows are far from every other then.
func anyLength() *set {
	s := synthetic(1, 0)
	s.name, s.metric = "rows of any length", hnsw.InnerProduct
	r := rand.New(rand.NewSource(8))
	for i := range s.n() {
		a := float32(math.Exp(r.Float64()*2.3 - 1.15))
		for j := range s.row(i) {
			s.row(i)[j] *= a
		}
	}
	return s
}

func lengths() {
	s := anyLength()
	x := s.build()
	s.count(x)
	s.recall(x, s.truth())
}

// uneven measures by inner product sets on which the metric's best rows are few:
// 30,000 rows of 16, 32 and 64 values whose lengths differ, row = exp(N(0,
// 1)/2) times draws of N(0, 1), and 30,000 rows of 64 values around one row,
// each value moved by 0.15 or 0.3 times a draw where that row has a draw.
// Each is inserted into a Mutable, and in 10 rounds a tenth is deleted and
// inserted again. Queries are drawn as the rows are.
func uneven() {
	for _, c := range []struct {
		name   string
		dim    int
		spread float64 // around one row, or 0 for rows whose lengths differ
	}{{"lengths-16", 16, 0}, {"lengths-32", 32, 0}, {"lengths-64", 64, 0}, {"around-0.15", 64, .15}, {"around-0.3", 64, .3}} {
		if *only != "" && *only != c.name {
			continue
		}
		for _, f := range strings.Split(*seeds, ",") {
			sd := must(strconv.ParseUint(f, 10, 64))
			r := randv2.New(randv2.NewPCG(sd, 21))
			first := make([]float32, c.dim)
			for j := range first {
				first[j] = float32(r.NormFloat64())
			}
			draw := func(n int) (v []float32) {
				for range n {
					a := 1.0
					if c.spread == 0 {
						a = math.Exp(r.NormFloat64() / 2)
					}
					for j := range c.dim {
						if c.spread > 0 {
							v = append(v, first[j]+float32(r.NormFloat64()*c.spread))
						} else {
							v = append(v, float32(a*r.NormFloat64()))
						}
					}
				}
				return v
			}
			s := &set{name: fmt.Sprintf("%s, seed %d", c.name, sd), dim: c.dim, rows: draw(30000), queries: draw(1000)}
			kth := s.truth()
			x := must(hnsw.NewMutable(s.dim, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: sd + *levels}))
			for i := range s.n() {
				check(x.Insert(int32(i), s.row(i)))
			}
			for round := range 11 {
				if round > 0 {
					some := r.Perm(s.n())[:s.n()/10]
					for _, i := range some {
						check(x.Delete(int32(i)))
					}
					for _, i := range some {
						check(x.Insert(int32(i), s.row(i)))
					}
				}
				if round == 0 || round == 3 || round == 10 {
					check(x.Check())
					s.countedRecall(x, kth, fmt.Sprintf("%d rounds, %d lost", round, x.Unreachable()))
				}
			}
		}
	}
}

// countedRecall is recall for a Mutable.
func (s *set) countedRecall(x *hnsw.Mutable, kth []float32, when string) {
	for _, f := range strings.Split(*efs, ",") {
		ef := must(strconv.Atoi(f))
		var right, dists atomic.Int64
		parallel(s.nq(), func(i int) {
			hits, n := x.Count(s.q(i), k, ef)
			for _, h := range hits {
				if s.score(s.q(i), s.row(int(h.ID))) >= kth[i] {
					right.Add(1)
				}
			}
			dists.Add(int64(n))
		})
		s.print("%s\tef %d\trecall %.4f\t%.1f distances", when, ef, float64(right.Load())/float64(k*s.nq()), float64(dists.Load())/float64(s.nq()))
	}
}

// slowest times every Insert into a Mutable, while it fills and in 5 rounds that
// each delete a tenth and insert it again, on rows that leave the lists of an
// index full and on others. It prints the median, the 99th percentile and the
// longest, and how many rows are lost.
func slowest() {
	random := func(name string, n, dim int, m hnsw.Metric, value func(r *rand.Rand, i, j int) float32) *set {
		r := rand.New(rand.NewSource(11 + 100**draw))
		s := &set{name: name, dim: dim, metric: m, rows: make([]float32, n*dim)}
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		if *draw != 0 {
			order = rand.New(rand.NewSource(13 + 100**draw)).Perm(n)
		}
		for i, at := range order {
			for j := range dim {
				s.rows[at*dim+j] = value(r, i, j)
			}
		}
		return s
	}
	hot := func(r *rand.Rand, i, j int) float32 { return map[bool]float32{true: 1}[i == j] }
	groups := synthetic(300, 1e-3)
	first := make([]float32, 16)
	sets := []*set{
		random("one-hot, 800 rows", 800, 800, hnsw.L2, hot),
		random("one-hot, 3,000 rows", 3000, 3000, hnsw.L2, hot),
		random("0 or 1, 20,000 rows of 64 values", 20000, 64, hnsw.L2, func(r *rand.Rand, i, j int) float32 { return float32(r.Intn(2)) }),
		random("two 1s, 20,000 rows of 256 values", 20000, 256, hnsw.L2, func(r *rand.Rand, i, j int) float32 {
			return map[bool]float32{true: 1}[j == i%256 || j == (i/256*37+i*5+1)%256]
		}),
		random("20,000 around one, by inner product", 20000, 16, hnsw.InnerProduct, func(r *rand.Rand, i, j int) float32 {
			if i == 0 {
				first[j] = float32(r.NormFloat64())
				return first[j]
			}
			return first[j] + float32(r.NormFloat64()*.001)
		}),
		groups,
		random("random, 20,000 rows of 64 values", 20000, 64, hnsw.L2, func(r *rand.Rand, i, j int) float32 { return float32(r.NormFloat64()) }),
	}
	for _, s := range sets {
		x := must(hnsw.NewMutable(s.dim, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed + 100*uint64(*draw), Workers: 4, Metric: s.metric}))
		var took []time.Duration
		insert := func(i int) {
			t := time.Now()
			check(x.Insert(int32(i), s.row(i)))
			took = append(took, time.Since(t))
		}
		report := func(when string) {
			s.note(fmt.Sprintf(", M %d, efConstruction %d, %s", *m, *efc, when), took)
			slices.Sort(took)
			us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1000 }
			s.print("M %d, efConstruction %d, %s\tInsert: median %.0f µs, 99%% %.0f µs, the longest %.0f µs, %d lost", *m, *efc, when, us(took[len(took)/2]), us(took[len(took)*99/100]), us(took[len(took)-1]), x.Unreachable())
			took = took[:0]
			var y *hnsw.Index
			if *keep != "" && when == "while it fills" {
				y = must(hnsw.Build(s.rows, s.dim, hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed + 100*uint64(*draw), Metric: s.metric}))
			}
			s.save(fmt.Sprintf("%s, M %d, efConstruction %d, %s", s.name, *m, *efc, when), x, y)
		}
		for i := range s.n() {
			insert(i)
		}
		report("while it fills")
		r := rand.New(rand.NewSource(12 + 100**draw))
		for range 5 {
			p := r.Perm(s.n())[:s.n()/10]
			for _, i := range p {
				check(x.Delete(int32(i)))
			}
			x.Repair() // or an Insert that finds no free slot does it
			for _, i := range p {
				insert(i)
			}
		}
		report("in 5 rounds")
		check(x.Check())
	}
}

// apart counts the rows that a search for themselves misses where all rows are at
// one distance from each other: 3,000 one-hot rows, after a build and after 10
// rounds that each delete a tenth and insert it again.
func apart() {
	const n = 3000
	s := &set{name: "one-hot, 3,000 rows", dim: n, metric: hnsw.L2, rows: make([]float32, n*n)}
	for i := range n {
		s.rows[i*n+i] = 1
	}
	s.queries = s.rows[:20*n]
	x := must(hnsw.NewMutable(n, n, hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Metric: s.metric}))
	for i := range n {
		check(x.Insert(int32(i), s.row(i)))
	}
	r := rand.New(rand.NewSource(12))
	for round := range 11 {
		if round > 0 {
			p := r.Perm(n)[:n/10]
			for _, i := range p {
				check(x.Delete(int32(i)))
			}
			for _, i := range p {
				check(x.Insert(int32(i), s.row(i)))
			}
		}
		if round == 0 || round == 10 {
			check(x.Check())
			miss, _, of := s.missed(x, 100, 1)
			never, _ := s.lost(x)
			s.print("%d rounds, ef 100\t%d of %d rows not found by a search for themselves, %d lost", round, miss, of, never)
		}
	}
}

// oneHot inserts one-hot rows, which are all at one distance from each other,
// and in 10 rounds deletes a tenth and inserts it again, as TestFullLists does.
// It prints after which round the most rows were lost, how many, and the longest
// Insert.
func oneHot() {
	for _, c := range []struct {
		n, m, efc int
		seed      uint64
	}{{400, 8, 40, 1}, {800, 16, 200, 1}, {400, 4, 40, 2}, {*rows, *m, *efc, 1}} {
		if c.n == 0 || *rows != 0 && c.n != *rows {
			continue
		}
		s := &set{name: fmt.Sprintf("%d one-hot rows, M %d, efConstruction %d", c.n, c.m, c.efc)}
		c.seed += 100 * uint64(*draw)
		x := must(hnsw.NewMutable(c.n, c.n, hnsw.Config{M: c.m, EfConstruction: c.efc, Seed: c.seed, Metric: hnsw.L2}))
		var took []time.Duration
		insert := func(i int) {
			row := make([]float32, c.n)
			row[i] = 1
			t := time.Now()
			check(x.Insert(int32(i), row))
			took = append(took, time.Since(t))
		}
		for i := range c.n {
			insert(i)
		}
		most, at := x.Unreachable(), 0
		r := randv2.New(randv2.NewPCG(c.seed, 5))
		for round := range 10 {
			p := r.Perm(c.n)[:c.n/10]
			for _, i := range p {
				check(x.Delete(int32(i)))
			}
			for _, i := range p {
				insert(i)
			}
			if n := x.Unreachable(); n > most {
				most, at = n, round+1
			}
		}
		s.save(s.name, x, nil)
		s.print("%d lost at the most, after round %d\tthe longest Insert %.2f ms", most, at, slices.Max(took).Seconds()*1000)
		s.note("", took)
	}
}

// save writes y to -keep under the name what, and x, the Index of the same graph, if
// there is one, with the rows.
func (s *set) save(what string, y *hnsw.Mutable, x *hnsw.Index) {
	if *keep == "" {
		return
	}
	write := func(end string, to func(f *os.File) error) {
		f := must(os.Create(filepath.Join(*keep, what+end)))
		check(to(f))
		check(f.Close())
	}
	write(".mutable", func(f *os.File) error { _, err := y.WriteTo(f); return err })
	if x != nil {
		write(".index", func(f *os.File) error { _, err := x.WriteAligned(f); return err })
		write(".rows", func(f *os.File) error { return binary.Write(f, binary.LittleEndian, s.rows) })
	}
}

// costs times on each input in -keep, in the order of their names, View,
// NewMutableFrom of its Index, ReadMutable, Repair once every tenth label is deleted,
// and once one more is, once each, in ns. A time of 0 is of what the input has no file
// for.
func costs() {
	for _, f := range must(filepath.Glob(filepath.Join(*keep, *only+"*.mutable"))) {
		what := strings.TrimSuffix(f, ".mutable")
		var view, from time.Duration
		clock := func(f func()) time.Duration {
			runtime.GC()
			t := time.Now()
			f()
			return time.Since(t)
		}
		var y *hnsw.Mutable
		read := clock(func() { y = must(hnsw.ReadMutable(must(os.Open(f)), 4)) })
		n, lost := y.Len(), y.Unreachable()
		if buf, err := os.ReadFile(what + ".index"); err == nil {
			b := must(os.ReadFile(what + ".rows"))
			rows := make([]float32, len(b)/4)
			must(binary.Decode(b, binary.LittleEndian, rows))
			var x *hnsw.Index
			view = clock(func() { x = must(hnsw.View(buf, rows, y.Dim())) })
			from = clock(func() { must(x.Copy()) })
		}
		y.SetRepairShare(0)
		for i, l := range y.Labels() {
			if i%10 == 0 {
				check(y.Delete(l))
			}
		}
		repair := clock(y.Repair)
		check(y.Delete(y.Labels()[0]))
		one := clock(y.Repair)
		fmt.Printf("%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", filepath.Base(what), *name, n, lost, view, from, read, repair, one)
	}
}

// hits returns the start of a SHA-256 of what searches of x return.
func (s *set) hits(x index) string {
	h := sha256.New()
	for i := range s.nq() {
		for _, hit := range x.Search(s.q(i), k, 100, nil) {
			check(binary.Write(h, binary.LittleEndian, hit))
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:6])
}

// save writes an Index and a Mutable that was changed since to -dir, and open
// opens those that another version wrote: both print what searches return.
func save() {
	s := synthetic(100, 1e-3)
	x := s.build()
	f := must(os.Create(filepath.Join(*dir, "index")))
	must(x.WriteAligned(f))
	check(f.Close())
	s.print("wrote an Index\thits %s", s.hits(x))
	y := must(hnsw.NewMutableFrom(x, s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Metric: s.metric}))
	for i := 0; i < s.n(); i += 9 {
		check(y.Delete(int32(i)))
	}
	for i := 0; i < s.n(); i += 18 {
		check(y.Insert(int32(i), s.row(i)))
	}
	f = must(os.Create(filepath.Join(*dir, "mutable")))
	must(y.WriteTo(f))
	check(f.Close())
	s.print("wrote a Mutable\t%d lost, hits %s", y.Unreachable(), s.hits(y))
}

func open() {
	s := synthetic(100, 1e-3)
	x := must(hnsw.View(must(os.ReadFile(filepath.Join(*dir, "index"))), s.rows, s.dim))
	check(x.Check())
	s.print("opened the Index\thits %s", s.hits(x))
	y := must(hnsw.ReadMutable(must(os.Open(filepath.Join(*dir, "mutable"))), 4))
	check(y.Check())
	s.print("opened the Mutable\t%d lost, hits %s", y.Unreachable(), s.hits(y))
	y.Repair()
	check(y.Check())
	s.print("called its Repair\t%d lost", y.Unreachable())
}

// pending writes to -file a Mutable of the first rows of -dir of which a tenth
// is deleted and not repaired yet, and repairs times Repair on it, 5 times.
func pending() {
	s := &set{name: filepath.Base(*dir), metric: metrics[*metric]}
	s.rows, s.dim = readMatrix(filepath.Join(*dir, "train.f32"), *rows)
	x := must(hnsw.NewMutableFrom(s.build(), s.n(), hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Metric: s.metric}))
	x.SetRepairShare(0)
	for i := 0; i < s.n(); i += 10 {
		check(x.Delete(int32(i)))
	}
	f := must(os.Create(*at))
	must(x.WriteTo(f))
	check(f.Close())
}

func repairs() {
	var took []float64
	for range 5 {
		x := must(hnsw.ReadMutable(must(os.Open(*at)), 4))
		t := time.Now()
		x.Repair()
		took = append(took, time.Since(t).Seconds())
	}
	slices.Sort(took)
	fmt.Printf("repair of %s\t%s\tbuild\t%.3f\n", filepath.Base(*at), *name, took[2])
}

// twice counts the indexes of 200 one-hot rows that Check refuses after a round of
// deletes and inserts, and those of them whose file ReadMutable does.
func twice() {
	const n = 200
	s := &set{name: "one-hot, 200 rows", dim: n, metric: hnsw.L2, rows: make([]float32, n*n)}
	for i := range n {
		s.row(i)[i] = 1
	}
	for _, m := range []int{2, 3, 4} {
		for _, c := range []int{1, 2, 3, 4, 8, 12, 15, 16, 20} {
			bad, refused, all := 0, 0, 0
			for sd := range uint64(60) {
				for _, part := range []int{10, 3, 1} {
					x := must(hnsw.NewMutable(n, n, hnsw.Config{M: m, EfConstruction: c, Seed: sd, Metric: s.metric}))
					for i := range n {
						check(x.Insert(int32(i), s.row(i)))
					}
					some := randv2.New(randv2.NewPCG(sd, 13)).Perm(n)[:n/part]
					for _, i := range some {
						check(x.Delete(int32(i)))
					}
					for _, i := range some {
						check(x.Insert(int32(i), s.row(i)))
					}
					all++
					if x.Check() != nil {
						bad++
						var file bytes.Buffer
						must(x.WriteTo(&file))
						if _, err := hnsw.ReadMutable(&file, 1); err != nil {
							refused++
						}
					}
				}
			}
			s.print("M %d, efConstruction %d\tCheck fails for %d of %d, and ReadMutable refuses %d", m, c, bad, all, refused)
		}
	}
}

// large returns all rows of -dir, or 499,000 in 1,000 groups of 300 and 199,000
// rows beside them, moved from a few thousand as synthetic's.
func large() *set {
	if *dir != "" {
		s := &set{name: filepath.Base(*dir), metric: metrics[*metric]}
		s.rows, s.dim = readMatrix(filepath.Join(*dir, "train.f32"), *rows)
		return s
	}
	if *only != "" {
		return drawn()
	}
	base := synthetic(300, 1e-3)
	s := &set{name: "300 of each, ten times", dim: base.dim, metric: base.metric, rows: make([]float32, 0, 10*len(base.rows))}
	r := rand.New(rand.NewSource(13))
	for range 10 {
		away := make([]float32, s.dim)
		for j := range away {
			away[j] = float32(r.NormFloat64())
		}
		for i, v := range base.rows {
			s.rows = append(s.rows, v+away[i%s.dim])
		}
	}
	return s
}

// drawn returns the set that -only names, as KIND-ROWS-DIM or KIND-ROWS-DIM-P, with
// 1,000 queries drawn as the rows are:
//
//	random   by L2
//	lengths  rows that differ in length by InnerProduct as those of uneven, or
//	         exp(P/100 N(0, 1)) times as long
//	around   rows around the first by L2, or P/100 N(0, 1) from a row that is not
//	         among them
//	copies   near copies of the first by Cosine
//	unit     rows of length 1 by InnerProduct, half of them in groups of P near copies
//	tags     P ones a row by InnerProduct, at places of which few are frequent
//	onehot   by -metric
func drawn() *set {
	f := strings.Split(*only, "-")
	n, dim, p := must(strconv.Atoi(f[1])), must(strconv.Atoi(f[2])), 50
	if len(f) > 3 {
		p = must(strconv.Atoi(f[3]))
	}
	r := randv2.New(randv2.NewPCG(uint64(*draw), 31))
	s := &set{name: *only, dim: dim, metric: hnsw.L2, rows: make([]float32, (n+1000)*dim)}
	switch f[0] {
	case "lengths", "unit", "tags":
		s.metric = hnsw.InnerProduct
	case "copies":
		s.metric = hnsw.Cosine
	case "onehot":
		s.metric = metrics[*metric]
	}
	order, zipf, places := make([]int, n+1000), randv2.NewZipf(r, 1.2, 8, uint64(dim-1)), []int(nil)
	for i := range order {
		order[i] = i
	}
	groups, center := max(1, n/2/p), []float32(nil)
	if f[0] == "around" && len(f) > 3 {
		for range dim {
			center = append(center, float32(r.NormFloat64()))
		}
	}
	if f[0] == "unit" {
		copy(order, r.Perm(n))
	} else if f[0] == "tags" {
		places = r.Perm(dim)
	}
	for at, i := range order {
		row, near, a := s.row(at), []float32(nil), 1.
		switch f[0] {
		case "lengths":
			a = math.Exp(float64(p) / 100 * r.NormFloat64())
		case "around", "copies":
			if len(f) > 3 {
				near, a = center, float64(p)/100
			} else if i > 0 {
				near, a = s.row(0), .001
			}
		case "onehot":
			row[i%dim] = 1
			continue
		case "tags":
			for range p {
				row[places[zipf.Uint64()]] = 1
			}
			continue
		}
		of := 0.
		if f[0] == "unit" && i < groups*p { // a center by its number, and the row beside it
			c := randv2.New(randv2.NewPCG(uint64(i%groups), 37))
			for j := range row {
				row[j] = float32(c.NormFloat64())
			}
			near, a = row, .001
		}
		for j := range row {
			v := float32(a * r.NormFloat64())
			if near != nil {
				v += near[j]
			}
			row[j] = v
			of += float64(v) * float64(v)
		}
		if f[0] == "unit" {
			for j := range row {
				row[j] = float32(float64(row[j]) / math.Sqrt(of))
			}
		}
	}
	s.rows, s.queries = s.rows[:n*dim], s.rows[n*dim:]
	return s
}

// saved writes an Index and a Mutable of large to the files -file.index and
// -file.mutable, and the rows and then the queries to -file.rows for pair, or for
// costs to -keep.
func saved() {
	s := large()
	x := s.build()
	s.print("%d rows\t%d lost by the count of this version", s.n(), s.n()-reached(x))
	y := must(x.Copy())
	if *keep != "" {
		if *only != "" && (*m != 16 || *efc != 200) {
			s.name += fmt.Sprintf(", M %d, efConstruction %d", *m, *efc)
		}
		s.save(s.name, y, x)
		return
	}
	f := must(os.Create(*at + ".index"))
	must(x.WriteAligned(f))
	check(f.Close())
	f = must(os.Create(*at + ".mutable"))
	must(y.WriteTo(f))
	check(f.Close())
	if *dir != "" {
		s.queries, _ = readMatrix(filepath.Join(*dir, "test.f32"), *nq)
	}
	f = must(os.Create(*at + ".rows"))
	check(binary.Write(f, binary.LittleEndian, s.rows))
	check(binary.Write(f, binary.LittleEndian, s.queries))
	check(f.Close())
}

func reached(x *hnsw.Index) (n int) {
	for _, ok := range x.Reachable() {
		if ok {
			n++
		}
	}
	return n
}

// viewed prints the recall of the queries of -dir over the Index of saved, and the
// start of a SHA-256 of the hits, which is the same if they are.
func viewed() {
	s := large()
	s.queries, _ = readMatrix(filepath.Join(*dir, "test.f32"), *nq)
	x := must(hnsw.View(must(os.ReadFile(*at+".index")), s.rows, s.dim))
	s.print("%d rows\t%d lost by the count of this version\tgraph %s", s.n(), s.n()-reached(x), file(x))
	s.recall(x, s.truth())
	for _, f := range strings.Split(*efs, ",") {
		h, ef := sha256.New(), must(strconv.Atoi(f))
		for i := range s.nq() {
			for _, hit := range x.Search(s.q(i), k, ef, nil) {
				check(binary.Write(h, binary.LittleEndian, hit))
			}
		}
		s.print("ef %d\thits %x", ef, h.Sum(nil)[:6])
	}
}

// selves counts for each ef the rows of an Index of large that a search for
// themselves misses.
func selves() {
	s := large()
	x := s.build()
	for _, f := range strings.Split(*efs, ",") {
		miss, _, of := s.missed(x, must(strconv.Atoi(f)), 1)
		s.print("ef %s\t%d of %d rows not found by a search for themselves", f, miss, of)
	}
}

var metrics = map[string]hnsw.Metric{"l2": hnsw.L2, "ip": hnsw.InnerProduct, "cosine": hnsw.Cosine}

// around returns 10,000 rows of 16 values that are all near copies of the first,
// moved by about a thousandth of its length: more than any search of a build
// returns.
func around(metric string, c int) *set {
	r := rand.New(rand.NewSource(9))
	s := &set{name: fmt.Sprintf("10,000 around one, %s, efConstruction %d", metric, c), dim: 16, metric: metrics[metric], rows: make([]float32, 10000*16)}
	for i := range s.n() {
		for j := range s.row(i) {
			if i == 0 {
				s.rows[j] = float32(r.NormFloat64())
			} else {
				s.row(i)[j] = s.rows[j] + float32(r.NormFloat64()*.001)
			}
		}
	}
	s.queries = s.rows[:20*s.dim]
	return s
}

func center() {
	for name := range metrics {
		for _, c := range []int{40, 200} {
			s := around(name, c)
			*efc = c
			t := time.Now()
			x := s.build()
			s.print("%d rows\t%.1f s", s.n(), time.Since(t).Seconds())
			s.count(x)
		}
	}
}

// timed prints the seconds that a build of the set takes, on one goroutine those
// of the CPU; time.sh lets the versions take turns.
func timed() {
	s := synthetic(1, 0)
	if *dir != "" {
		s = &set{name: filepath.Base(*dir), metric: metrics[*metric]}
		s.rows, s.dim = readMatrix(filepath.Join(*dir, "train.f32"), *rows)
	} else if *only == "center" {
		s = around("ip", *efc)
	} else if *only == "lengths" {
		s = anyLength()
	} else if *only != "" {
		s = synthetic(300, 1e-3)
	}
	runtime.GC()
	start, t := cpu(), time.Now()
	must(hnsw.Build(s.rows, s.dim, hnsw.Config{M: *m, EfConstruction: *efc, Seed: *seed, Workers: *workers, Metric: s.metric}))
	took := time.Since(t)
	if *workers == 1 {
		took = cpu() - start
	}
	s.print("build\t%.3f", took.Seconds())
}

// cpu returns the time that the process has had a CPU.
func cpu() time.Duration {
	var u syscall.Rusage
	check(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func main() {
	log.SetFlags(log.Ltime)
	flag.Parse()
	f, ok := map[string]func(){"groups": groups, "real": real, "churn": churn, "writers": writers, "center": center, "slowest": slowest, "uneven": uneven, "apart": apart, "onehot": oneHot, "lengths": lengths, "save": save, "open": open, "pending": pending, "repairs": repairs, "saved": saved, "selves": selves, "viewed": viewed, "timed": timed, "twice": twice, "costs": costs, "beside": beside, "inserts": inserts}[flag.Arg(0)]
	if !ok {
		log.Fatal("no such measurement")
	}
	f()
}
