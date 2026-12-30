package hnsw

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// dot32Dist is the distance Search uses, given to SearchFunc.
func dot32Dist(ix *Index, q []float32) func(int32) float32 {
	return func(i int32) float32 { return -vec.Dot32(q, ix.vec(i)) }
}

// SearchFunc keeps its own copy of the search; with Search's distance it
// must return what Search returns in every case TestFirstVersionHashes
// pins, and on a graph whose inner products tie often, as the integer
// distances of codes do, where a copy that compared with <= instead of <
// would differ.
func TestSearchFuncEqualsSearch(t *testing.T) {
	ix, _, queries := hashGraph(t)
	for _, c := range []struct {
		ef   int
		skip func(int32) bool
	}{{10, nil}, {50, nil}, {100, nil}, {400, nil}, {100, oddIDs}, {10, func(id int32) bool { return id%100 != 0 }}} {
		for i := range hashQueries {
			q := queries[i*hashDim : (i+1)*hashDim]
			if got, want := ix.SearchFunc(dot32Dist(ix, q), c.ef, c.skip), must(ix.Search(q, c.ef, c.ef, c.skip)); !slices.Equal(got, want) {
				t.Fatalf("ef %d, query %d: SearchFunc %v, Search %v", c.ef, i, got, want)
			}
		}
	}
	// Components in {-1, 0, 1}: inner products are small integers and tie.
	r := rand.New(rand.NewPCG(12, 12))
	const n, dim = 2000, 16
	data := make([]float32, (n+50)*dim)
	for i := range data {
		data[i] = float32(r.IntN(3) - 1)
	}
	g, err := Build(data[:n*dim], dim, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 50 {
		q := data[(n+i)*dim : (n+i+1)*dim]
		for _, ef := range []int{10, 40, 200} {
			if got, want := g.SearchFunc(dot32Dist(g, q), ef, nil), must(g.Search(q, ef, ef, nil)); !slices.Equal(got, want) {
				t.Fatalf("ties, ef %d, query %d: SearchFunc %v, Search %v", ef, i, got, want)
			}
		}
	}
}

// The distance that makes SearchFunc return what Search returns is the
// index's Metric's: -vec.Dot32 for an inner-product index, vec.L2Sq32 for an
// L2 index and minus the cosine for a Cosine index. -vec.Dot32 on the other
// two must not pass, or the test could not tell them apart.
func TestSearchFuncEqualsSearchByMetric(t *testing.T) {
	r := rand.New(rand.NewPCG(13, 13))
	const n, dim, nq, ef = 2000, 16, 50, 40
	data := make([]float32, (n+nq)*dim)
	for i := range data {
		data[i] = float32(r.NormFloat64())
	}
	dot := func(ix *Index, q []float32) func(int32) float32 {
		return func(i int32) float32 { return -vec.Dot32(q, ix.vec(i)) }
	}
	l2 := func(ix *Index, q []float32) func(int32) float32 {
		return func(i int32) float32 { return vec.L2Sq32(q, ix.vec(i)) }
	}
	cosine := func(ix *Index, q []float32) func(int32) float32 {
		inv := vec.Matrix{Dim: dim, Data: ix.data}.InvNorms()
		u := slices.Clone(q)
		if err := vec.Normalize(u, dim); err != nil {
			t.Fatal(err)
		}
		return func(i int32) float32 { return -vec.Dot32(u, ix.vec(i)) * inv[i] }
	}
	for _, c := range []struct {
		name   string
		metric Metric
		dist   func(*Index, []float32) func(int32) float32
		equal  bool
	}{
		{"inner product, -vec.Dot32", InnerProduct, dot, true},
		{"L2, vec.L2Sq32", L2, l2, true}, {"L2, -vec.Dot32", L2, dot, false},
		{"cosine", Cosine, cosine, true}, {"cosine, -vec.Dot32", Cosine, dot, false},
	} {
		ix, err := Build(data[:n*dim], dim, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1, Metric: c.metric})
		if err != nil {
			t.Fatal(err)
		}
		differ := 0
		for i := range nq {
			q := data[(n+i)*dim : (n+i+1)*dim]
			if !slices.Equal(ix.SearchFunc(c.dist(ix, q), ef, nil), must(ix.Search(q, ef, ef, nil))) {
				differ++
			}
		}
		if c.equal && differ != 0 {
			t.Errorf("%s: SearchFunc differs from Search in %d of %d queries", c.name, differ, nq)
		}
		if !c.equal && differ == 0 {
			t.Errorf("%s: SearchFunc equals Search in all %d queries", c.name, nq)
		}
	}
}

// With ef at least the node count, a strongly connected graph returns every
// node not skipped, ordered by dist, whatever dist is: here one unrelated
// to the vectors the graph was built over.
func TestSearchFuncReturnsAllAtEfN(t *testing.T) {
	// hashVectors gives the same rows on every platform, so the precondition
	// does not depend on the runner.
	ix, err := Build(hashVectors(2000, 8), 8, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !ix.StronglyConnected() {
		t.Fatal("precondition: the graph is not strongly connected on layer 0")
	}
	scrambled := func(i int32) float32 { return float32((int(i) * 7919) % ix.n) }
	for name, skip := range map[string]func(int32) bool{"none skipped": nil, "odd IDs skipped": oddIDs} {
		var want []vec.Hit
		for i := range int32(ix.n) {
			if skip == nil || !skip(i) {
				want = append(want, vec.Hit{ID: i, Score: float64(-scrambled(i))})
			}
		}
		slices.SortFunc(want, func(a, b vec.Hit) int {
			if vec.Better(a, b) {
				return -1
			}
			return 1
		})
		for _, ef := range []int{ix.n, ix.n + 5} {
			if got := ix.SearchFunc(scrambled, ef, skip); !slices.Equal(got, want) {
				t.Fatalf("%s, ef %d: %d hits, want all %d in order", name, ef, len(got), len(want))
			}
		}
		if got := ix.SearchFunc(scrambled, ix.n/2, skip); len(got) != min(ix.n/2, len(want)) {
			t.Fatalf("%s, ef %d: %d hits", name, ix.n/2, len(got))
		}
	}
}

// handGraph is a graph of four nodes in which the entry point 0 reaches
// every node on layer 0, but node 1, where a descent can end, reaches only
// itself and node 3. It has no ring.
func handGraph(t *testing.T) *Index {
	t.Helper()
	x := &Index{dim: 1, n: 4, data: []float32{0, 1, 2, 3}, m: 2, m0: 4, efc: 2, levels: []uint8{1, 1, 0, 0}}
	if err := x.allocate(); err != nil {
		t.Fatal(err)
	}
	x.pool.New = func() any { return x.newSearcher() }
	set := func(i int32, layer int, links ...int32) {
		l := x.list(i, layer)
		l[0] = int32(copy(l[1:], links))
	}
	set(0, 1, 1)
	set(1, 1, 0)
	set(0, 0, 1, 2, 3)
	set(1, 0, 3)
	set(2, 0, 0)
	set(3, 0, 1)
	x.entry, x.top = 0, 1
	if err := x.check(); err != nil {
		t.Fatal(err)
	}
	return x
}

func TestStronglyConnected(t *testing.T) {
	x := handGraph(t)
	if n := reachable(x); n != x.n {
		t.Fatalf("hand graph: %d of %d nodes reachable", n, x.n)
	}
	if x.StronglyConnected() {
		t.Fatal("hand graph: strongly connected, but node 1 does not reach node 0")
	}
	// The descent moves from the entry point to node 1, the nearer on layer
	// 1, so even ef = n misses nodes 0 and 2.
	nearOne := func(i int32) float32 { return []float32{10, 0, 10, 1}[i] }
	if got := x.SearchFunc(nearOne, x.n, nil); len(got) != 2 || got[0].ID != 1 || got[1].ID != 3 {
		t.Fatalf("hand graph at ef = n: %v, want nodes 1 and 3", got)
	}
	if x.Check() == nil {
		t.Error("hand graph: Check finds nothing")
	}
	x.threadAll()
	if err := x.Check(); err != nil || !x.cut.Load() || !x.StronglyConnected() {
		t.Fatalf("hand graph with a ring: %v", err)
	}
	if got := x.SearchFunc(nearOne, x.n, nil); len(got) != x.n {
		t.Fatalf("hand graph with a ring at ef = n: %v, want all 4 nodes", got)
	}
	set := func(i int32, links ...int32) { l := x.list(i, 0); l[0] = int32(copy(l[1:], links)) }
	set(1, 3, 0)
	if x.threadAll(); x.next != nil {
		t.Error("hand graph with 1 -> 0: its lists suffice, and it has a ring")
	}
	if !x.StronglyConnected() {
		t.Fatal("hand graph with 1 -> 0: not strongly connected")
	}
	if got := x.SearchFunc(nearOne, x.n, nil); len(got) != x.n {
		t.Fatalf("hand graph with 1 -> 0 at ef = n: %v, want all 4 nodes", got)
	}
	tight := mustBuild(t, tight, tightCfg, mutation{})
	if reachable(tight) != tight.n || !tight.StronglyConnected() {
		t.Fatal("tight: some nodes are unreachable")
	}
	byLists(tight, func() {
		if reachable(tight) == tight.n || tight.StronglyConnected() {
			t.Fatal("precondition: the lists alone lead to every node of tight")
		}
	})
	empty, err := Build(nil, 3, Config{M: 4, EfConstruction: 8})
	if err != nil || !empty.StronglyConnected() || empty.SearchFunc(func(int32) float32 { return 0 }, 5, nil) != nil {
		t.Fatalf("empty graph: %v", err)
	}
}

// Reachable marks the nodes that searches return and no others, also where
// the entry point has no link on layer 0 and a descent leaves it above: the
// searches for each node of such a graph return, together, what it marks.
func TestReachableIsWhatSearchesReturn(t *testing.T) {
	x := handGraph(t)
	x.list(0, 0)[0] = 0 // nothing links to node 2 now, and node 0 only to node 1 on layer 1
	found := make([]bool, x.n)
	for to := range int32(x.n) {
		dist := func(i int32) float32 { return float32((i - to) * (i - to)) }
		for _, h := range x.SearchFunc(dist, x.n, nil) {
			found[h.ID] = true
		}
	}
	if got, want := x.Reachable(), []bool{true, true, false, true}; !slices.Equal(got, want) || !slices.Equal(found, want) {
		t.Fatalf("Reachable marks %v and searches return %v, want %v", got, found, want)
	}
}
