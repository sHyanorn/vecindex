package hnsw

import (
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

const filterRows, filterQueries, filterDim = 16000, 100, 32

// filterBuild is the graph of the filtered search's tests: unit rows the
// same on every platform (hashVectors), built on one goroutine with the
// configuration of the hash test, so that every count below is the same
// on every runner.
var filterBuild = sync.OnceValues(func() (*Index, error) {
	all := hashVectors(filterRows+filterQueries, filterDim)
	return Build(all[:filterRows*filterDim], filterDim, Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
})

func filterGraph(t testing.TB) (ix *Index, queries []float32) {
	t.Helper()
	ix = shared(t, filterBuild)
	return ix, hashVectors(filterRows+filterQueries, filterDim)[filterRows*filterDim:]
}

// skipCost returns the mean number of inner products that Search computes,
// over the queries, with a skip function keeping a random set of a nodes,
// drawn afresh for each query. SearchFunc with Search's distance traverses
// as Search does (D011), so a distance that counts its calls counts them.
func skipCost(ix *Index, queries []float32, a, ef int) float64 {
	r := rand.New(rand.NewPCG(uint64(a), uint64(ef)))
	ids := make([]int32, ix.n)
	for i := range ids {
		ids[i] = int32(i)
	}
	kept := make([]bool, ix.n)
	skip := func(i int32) bool { return !kept[i] }
	nq := len(queries) / ix.dim
	count := 0
	for i := range nq {
		for j := range a { // the first a of a partial Fisher-Yates shuffle
			l := j + r.IntN(ix.n-j)
			ids[j], ids[l] = ids[l], ids[j]
			kept[ids[j]] = true
		}
		q := queries[i*ix.dim : (i+1)*ix.dim]
		ix.SearchFunc(func(i int32) float32 { count++; return -vec.Dot32(q, ix.vec(i)) }, ef, skip)
		for _, id := range ids[:a] {
			kept[id] = false
		}
	}
	return float64(count) / float64(nq)
}

// crossover returns the allowed count at which a search with a skip
// function computes as many inner products as a scan of the allowed nodes
// does: the least a, found by bisection over 1 to n, with skipCost(a) <= a,
// or n if skipCost(n) > n.
func crossover(ix *Index, queries []float32, ef int) int {
	lo, hi := 0, ix.n
	if skipCost(ix, queries, hi, ef) > float64(hi) {
		return hi
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if skipCost(ix, queries, mid, ef) <= float64(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}

// The limit of D024 is sqrt(n·ef·M), rounded down, and lies where a search
// that skips the nodes not allowed computes as many inner products as a
// scan of the allowed nodes, within a factor of 2: below half of it the
// search computes more, above twice it fewer. The crossovers this test logs
// are D024's for 16,000 rows of 32 values.
func TestFilterLimit(t *testing.T) {
	for _, c := range []struct{ n, ef, m, want int }{
		{16000, 10, 16, 1600}, {16000, 40, 16, 3200}, {16000, 160, 16, 6400},
		{400000, 40, 16, 16000}, {1000000, 100, 16, 40000}, {2000, 10, 8, 400}, {3, 10, 4, 10},
	} {
		if got := filterLimit(c.n, c.ef, c.m); got != c.want {
			t.Errorf("filterLimit(%d, %d, %d) = %d, want %d", c.n, c.ef, c.m, got, c.want)
		}
	}
	ix, queries := filterGraph(t)
	for _, ef := range []int{10, 40, 160} {
		limit := filterLimit(ix.n, ef, ix.m)
		a := crossover(ix, queries, ef)
		t.Logf("ef %d: crossover %d, limit %d, ratio %.3f", ef, a, limit, float64(a)/float64(limit))
		if a <= limit/2 || a > 2*limit {
			t.Errorf("ef %d: a search computes as many inner products as a scan at %d allowed nodes, outside half to twice the limit %d", ef, a, limit)
		}
	}
}

// TestFilterCalibration logs the crossovers D024 gives, as ratios to
// sqrt(n·ef·M), when FILTER_CALIBRATION is set; it takes minutes:
//
//	FILTER_CALIBRATION=1 go test -run TestFilterCalibration -v ./hnsw
//
// uniform: the 33 settings that fix the limit's factor, unit rows of
// hashVectors built with efConstruction 200, seed 1 and one goroutine,
// queried with the 100 rows that follow them. 256000: the same at 256,000
// rows. clustered: the loose and tight sets as the other tests build them,
// queried with their own queries.
func TestFilterCalibration(t *testing.T) {
	if os.Getenv("FILTER_CALIBRATION") == "" {
		t.Skip("set FILTER_CALIBRATION to run")
	}
	efs := []int{10, 40, 160}
	type setting struct{ n, dim, m int }
	hashCrossovers := func(t *testing.T, ss []setting) []float64 {
		cross := make([][]int, len(ss))
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.GOMAXPROCS(0))
		for i, s := range ss {
			wg.Go(func() {
				sem <- struct{}{}
				defer func() { <-sem }()
				all := hashVectors(s.n+filterQueries, s.dim)
				ix, err := Build(all[:s.n*s.dim], s.dim, Config{M: s.m, EfConstruction: 200, Seed: 1, Workers: 1})
				if err != nil {
					t.Error(err)
					return
				}
				for _, ef := range efs {
					cross[i] = append(cross[i], crossover(ix, all[s.n*s.dim:], ef))
				}
			})
		}
		wg.Wait()
		var ratios []float64
		for i, s := range ss {
			for j, ef := range efs {
				r := float64(cross[i][j]) / math.Sqrt(float64(s.n*ef*s.m))
				ratios = append(ratios, r)
				t.Logf("%d rows of %d values, M %d, ef %d: crossover %d, ratio %.3f", s.n, s.dim, s.m, ef, cross[i][j], r)
			}
		}
		return ratios
	}
	t.Run("uniform", func(t *testing.T) {
		var ss []setting
		for _, dim := range []int{16, 32, 64} {
			for _, n := range []int{4000, 16000, 64000} {
				ss = append(ss, setting{n, dim, 16})
			}
		}
		ratios := hashCrossovers(t, append(ss, setting{16000, 32, 8}, setting{16000, 32, 32}))
		slices.Sort(ratios)
		t.Logf("%d settings: ratio %.3f to %.3f, median %.3f", len(ratios), ratios[0], ratios[len(ratios)-1], ratios[len(ratios)/2])
	})
	t.Run("256000", func(t *testing.T) { hashCrossovers(t, []setting{{256000, 32, 16}}) })
	t.Run("clustered", func(t *testing.T) {
		for _, c := range []struct {
			name string
			ix   *Index
			d    dataset
			cfg  Config
		}{{"loose", looseIx(t), loose, looseCfg}, {"tight", tightIx(t), tight, tightCfg}} {
			for _, ef := range efs {
				a := crossover(c.ix, c.d.queries, ef)
				t.Logf("%s, %d rows of %d values, M %d, efConstruction %d, %d queries, ef %d: crossover %d, ratio %.3f",
					c.name, c.ix.n, c.d.dim, c.cfg.M, c.cfg.EfConstruction, len(c.d.queries)/c.d.dim, ef, a, float64(a)/math.Sqrt(float64(c.ix.n*ef*c.cfg.M)))
			}
		}
	})
}

// sameBits reports whether a and b hold the same IDs with the same score
// bits, in the same order.
func sameBits(a, b []vec.Hit) bool {
	return slices.EqualFunc(a, b, func(x, y vec.Hit) bool {
		return x.ID == y.ID && math.Float64bits(x.Score) == math.Float64bits(y.Score)
	})
}

// randomIDs returns a of the IDs 0 to n-1 at random, in increasing order.
func randomIDs(r *rand.Rand, n, a int) []int32 {
	ids := make([]int32, n)
	for i := range ids {
		ids[i] = int32(i)
	}
	for j := range a {
		l := j + r.IntN(n-j)
		ids[j], ids[l] = ids[l], ids[j]
	}
	ids = ids[:a]
	slices.Sort(ids)
	return ids
}

// notIn returns the skip function that keeps the IDs of allowed.
func notIn(allowed []int32) func(int32) bool {
	return func(i int32) bool {
		_, ok := slices.BinarySearch(allowed, i)
		return !ok
	}
}

// Up to the limit, SearchFiltered scores every allowed node: its hits equal
// the exact top k among them to the bit, whatever ef, up to the limit
// itself. The search with a skip function in place of the scan fails the
// same check at the limit for k 10 and 100, so the check tells the two
// apart.
func TestSearchFilteredBelowLimitIsExact(t *testing.T) {
	ix, queries := filterGraph(t)
	r := rand.New(rand.NewPCG(7, 7))
	s := ix.newSearcher()
	for _, ef := range []int{10, 40} {
		for _, k := range []int{1, 10, 100} {
			limit := filterLimit(ix.n, max(ef, k), ix.m)
			for _, a := range []int{0, 1, 10, 100, limit} {
				missed := 0
				for i := range filterQueries {
					q := queries[i*filterDim : (i+1)*filterDim]
					allowed := randomIDs(r, ix.n, a)
					want := exactAmong(ix, q, allowed, k)
					if got := ix.SearchFiltered(q, k, ef, allowed); !sameBits(got, want) {
						t.Fatalf("ef %d, k %d, %d allowed, query %d: got %v, want %v", ef, k, a, i, got, want)
					}
					if a == limit && !sameBits(ix.searchFiltered(s, q, k, ef, allowed, -1), want) {
						missed++
					}
				}
				if a == limit && k > 1 && missed == 0 {
					t.Errorf("ef %d, k %d, %d allowed: the search with a skip function returned the exact top k for every query", ef, k, a)
				}
			}
		}
	}
}

// Above the limit, SearchFiltered returns what Search returns with the
// nodes not allowed skipped, to the bit, from the limit plus one up, on all
// queries at the limit plus one and on 30 above. The scan in place of the
// search fails the same check at the limit plus one, so the check tells
// the two apart.
func TestSearchFilteredAboveLimitIsSearch(t *testing.T) {
	ix, queries := filterGraph(t)
	r := rand.New(rand.NewPCG(8, 8))
	s := ix.newSearcher()
	for _, ef := range []int{10, 40} {
		for _, k := range []int{10, 100} {
			limit := filterLimit(ix.n, max(ef, k), ix.m)
			for _, a := range []int{limit + 1, 2 * limit, ix.n} {
				differ, nq := 0, filterQueries
				if a > limit+1 {
					nq = 30
				}
				for i := range nq {
					q := queries[i*filterDim : (i+1)*filterDim]
					allowed := randomIDs(r, ix.n, a)
					want := ix.Search(q, k, ef, notIn(allowed))
					if got := ix.SearchFiltered(q, k, ef, allowed); !sameBits(got, want) {
						t.Fatalf("ef %d, k %d, %d allowed, query %d: got %v, want %v", ef, k, a, i, got, want)
					}
					if a == limit+1 && !sameBits(ix.searchFiltered(s, q, k, ef, allowed, ix.n), want) {
						differ++
					}
				}
				if a == limit+1 && differ == 0 {
					t.Errorf("ef %d, k %d, %d allowed: the scan returned the search's hits for every query", ef, k, a)
				}
			}
		}
	}
}

// marked returns the number of nodes s marked visited in its last search:
// a layer search marks each node whose inner product with the query it
// computes (and the node it starts from, whose product the descent
// computed), the scan each node it scores.
func marked(s *searcher) int {
	n := 0
	for _, v := range s.visited {
		if v == s.epoch {
			n++
		}
	}
	return n
}

// Up to the limit, SearchFiltered computes one inner product per allowed
// node on layer 0 and none above it: with no node allowed it computes none
// and returns no hit. The search with a skip function, run for the first
// ten queries, computes far more at these counts, and with no node allowed
// one for every node, since every node is reachable on this graph.
func TestSearchFilteredCounts(t *testing.T) {
	ix, queries := filterGraph(t)
	if !ix.StronglyConnected() {
		t.Fatal("precondition: the graph is not strongly connected on layer 0")
	}
	r := rand.New(rand.NewPCG(9, 9))
	s := ix.newSearcher()
	const k, ef, searched = 10, 10, 10
	limit := filterLimit(ix.n, ef, ix.m)
	for _, a := range []int{0, 1, 10, 100, limit} {
		search := 0
		for i := range filterQueries {
			q := queries[i*filterDim : (i+1)*filterDim]
			allowed := randomIDs(r, ix.n, a)
			hits := ix.searchFiltered(s, q, k, ef, allowed, limit)
			if c := marked(s); c != a || len(hits) != min(k, a) {
				t.Fatalf("%d allowed, query %d: %d inner products and %d hits, want %d and %d", a, i, c, len(hits), a, min(k, a))
			}
			if i < searched {
				ix.searchFiltered(s, q, k, ef, allowed, -1)
				search += marked(s)
			}
		}
		t.Logf("%d allowed: the scan computes %d inner products on layer 0, the search with a skip function %.0f", a, a, float64(search)/searched)
		if a == 0 && search != searched*ix.n {
			t.Errorf("no node allowed: the search with a skip function computed %d inner products over %d queries, want one per node", search, searched)
		}
		if a > 0 && a < limit && search <= 2*a*searched {
			t.Errorf("%d allowed: the search with a skip function computed %d inner products over %d queries, no more than twice the scan", a, search, searched)
		}
	}
	if got := ix.SearchFiltered(queries[:filterDim], k, ef, nil); got == nil || len(got) != 0 {
		t.Fatalf("no node allowed: got %v, want no hit", got)
	}
}

// A Mutable's SearchFiltered takes labels: after inserts, deletes, repairs
// and inserts into freed slots, its hits up to the limit, over the nodes in
// the graph, equal the exact top k among the live allowed labels to the
// bit, labels deleted or never inserted left out, with one inner product
// per live allowed label; above the limit they equal Mutable.Search's with
// the labels not allowed skipped. At the limit and one above it, the other
// path fails the check, so the check tells the two apart.
func TestMutableSearchFiltered(t *testing.T) {
	const capacity, inserts, nq = 2000, 3000, 30
	all := hashVectors(inserts+nq, filterDim)
	rows, queries := all[:inserts*filterDim], all[inserts*filterDim:]
	m, err := NewMutable(filterDim, capacity, Config{M: 8, EfConstruction: 64, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(10, 11))
	var live, dead []int32
	fresh, reused := int32(3), 0
	for next := 0; next < inserts; {
		if len(live) > 0 && r.IntN(3) == 0 {
			j := r.IntN(len(live))
			if err := m.Delete(live[j]); err != nil {
				t.Fatal(err)
			}
			dead = append(dead, live[j])
			live = slices.Delete(live, j, j+1)
			continue
		}
		var l int32
		if len(dead) > 0 && r.IntN(5) == 0 {
			j := r.IntN(len(dead))
			l = dead[j]
			dead = slices.Delete(dead, j, j+1)
		} else {
			l, fresh = fresh, fresh+7
		}
		if len(m.free) > 0 {
			reused++
		}
		if err := m.Insert(l, rows[next*filterDim:(next+1)*filterDim]); err != nil {
			t.Fatal(err)
		}
		next++
		live = append(live, l)
	}
	for m.round.phase != resting {
		m.part(partWork) // so that no search goes along the ring
	}
	if m.Deleted() == 0 || reused < inserts/4 {
		t.Fatalf("precondition: %d deleted nodes in the graph, %d of %d inserts into freed slots", m.Deleted(), reused, inserts)
	}
	pool := append(append(live, dead...), -5, 1, 2, math.MaxInt32) // and labels never inserted
	slices.Sort(pool)
	s := m.x.newSearcher()
	const k = 10
	for _, ef := range []int{10, 40} {
		limit := filterLimit(m.Len()+m.Deleted(), ef, m.x.m)
		for _, a := range []int{0, 5, 50, limit, limit + 1, 2 * limit, len(pool)} {
			if a > len(pool) {
				t.Fatalf("precondition: %d labels to draw %d from", len(pool), a)
			}
			other := 0
			for i := range nq {
				q := queries[i*filterDim : (i+1)*filterDim]
				allowed := randomIDs(r, len(pool), a)
				for j, p := range allowed {
					allowed[j] = pool[p]
				}
				exact, search := exactLive(m, q, k, notIn(allowed)), m.Search(q, k, ef, notIn(allowed))
				want := search
				if a <= limit {
					want = exact
					m.searchFiltered(s, q, k, ef, allowed, limit)
					n := 0
					for _, l := range allowed {
						if _, ok := m.slot[l]; ok {
							n++
						}
					}
					if c := marked(s); c != n {
						t.Fatalf("ef %d, %d allowed, query %d: %d inner products, want %d", ef, a, i, c, n)
					}
				}
				if got := m.SearchFiltered(q, k, ef, allowed); !sameBits(got, want) {
					t.Fatalf("ef %d, %d allowed, query %d: got %v, want %v", ef, a, i, got, want)
				}
				if !sameBits(exact, search) {
					other++
				}
			}
			if (a == limit || a == limit+1) && other == 0 {
				t.Errorf("ef %d, %d allowed: the search with a skip function returned the exact top k for every query", ef, a)
			}
		}
	}
	// With k above ef the limit is k's: a list longer than ef's limit and
	// no longer than k's is scanned, where the search with a skip function
	// misses some of the exact top k.
	const kAbove, ef = 20, 10
	n := m.Len() + m.Deleted()
	a := filterLimit(n, ef, m.x.m) + 1
	if a > filterLimit(n, kAbove, m.x.m) || a > len(pool) {
		t.Fatalf("precondition: %d allowed of %d labels, limits %d and %d", a, len(pool), filterLimit(n, ef, m.x.m), filterLimit(n, kAbove, m.x.m))
	}
	other := 0
	for i := range nq {
		q := queries[i*filterDim : (i+1)*filterDim]
		allowed := randomIDs(r, len(pool), a)
		for j, p := range allowed {
			allowed[j] = pool[p]
		}
		exact := exactLive(m, q, kAbove, notIn(allowed))
		if got := m.SearchFiltered(q, kAbove, ef, allowed); !sameBits(got, exact) {
			t.Fatalf("k %d, ef %d, %d allowed, query %d: got %v, want %v", kAbove, ef, a, i, got, exact)
		}
		if !sameBits(exact, m.Search(q, kAbove, ef, notIn(allowed))) {
			other++
		}
	}
	if other == 0 {
		t.Errorf("k %d, ef %d, %d allowed: the search with a skip function returned the exact top k for every query", kAbove, ef, a)
	}
}

// The scan breaks ties as Search does, to the lower ID or slot, also when
// it scores slots out of order: on rows with components in {-1, 0, 1},
// whose inner products tie often, and a Mutable whose labels fall as its
// slots rise, so that increasing labels reach its slots in decreasing
// order.
func TestSearchFilteredTies(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 11))
	const n, dim, nq = 2000, 16, 30
	data := make([]float32, (n+nq)*dim)
	for i := range data {
		data[i] = float32(r.IntN(3) - 1)
	}
	cfg := Config{M: 8, EfConstruction: 64, Seed: 1}
	ix, err := Build(data[:n*dim], dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutable(dim, n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := m.Insert(int32(n-i), data[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	const k, ef = 10, 10
	limit := filterLimit(n, ef, cfg.M)
	for i := range nq {
		q := data[(n+i)*dim : (n+i+1)*dim]
		ids := randomIDs(r, n, limit)
		if got, want := ix.SearchFiltered(q, k, ef, ids), exactAmong(ix, q, ids, k); !sameBits(got, want) {
			t.Fatalf("Index, query %d: got %v, want %v", i, got, want)
		}
		labels := make([]int32, len(ids))
		for j, id := range ids {
			labels[j] = id + 1
		}
		if got, want := m.SearchFiltered(q, k, ef, labels), exactLive(m, q, k, notIn(labels)); !sameBits(got, want) {
			t.Fatalf("Mutable, query %d: got %v, want %v", i, got, want)
		}
	}
}

// SearchFiltered refuses what Search refuses and an allowed list that is
// not increasing node IDs, which its binary search would misread.
func TestSearchFilteredRejects(t *testing.T) {
	ix, queries := filterGraph(t)
	q := queries[:filterDim]
	m, err := NewMutable(filterDim, 4, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.SearchFiltered(q, 1, 10, []int32{1}); got != nil {
		t.Fatalf("Mutable with no live label: %v", got)
	}
	for i := range int32(3) {
		if err := m.Insert(-i, queries[int(i)*filterDim:int(i+1)*filterDim]); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.SearchFiltered(q, 3, 10, []int32{-2, 0, 5}); len(got) != 2 || got[0].ID != 0 || got[1].ID != -2 {
		t.Fatalf("Mutable, labels -2, 0 and 5 allowed: %v", got)
	}
	empty, err := Build(nil, filterDim, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := empty.SearchFiltered(q, 1, 10, []int32{0}); got != nil {
		t.Fatalf("empty index: %v", got)
	}
	if got := ix.SearchFiltered(q, 0, 10, []int32{0}); got != nil {
		t.Fatalf("k 0: %v", got)
	}
	// A list above the limit, which the search answers without reaching
	// its last ID.
	long := make([]int32, filterLimit(ix.n, 10, ix.m)+1)
	for i := range long {
		long[i] = int32(i)
	}
	long[len(long)-1] = filterRows
	for _, c := range []struct {
		q       []float32
		allowed []int32
		mutable bool
	}{
		{q[:filterDim-1], []int32{1}, false},
		{q, []int32{3, 2}, false},
		{q, []int32{2, 2}, false},
		{q, []int32{-1, 2}, false},
		{q, []int32{2, filterRows}, false},
		{q, long, false},
		{q[:filterDim-1], []int32{0}, true},
		{q, []int32{0, -1}, true},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("query of %d values, allowed %v, mutable %v: no panic", len(c.q), c.allowed, c.mutable)
				}
			}()
			if c.mutable {
				m.SearchFiltered(c.q, 1, 10, c.allowed)
			} else {
				ix.SearchFiltered(c.q, 1, 10, c.allowed)
			}
		}()
	}
}
