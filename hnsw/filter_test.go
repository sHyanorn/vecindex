package hnsw

import (
	"math/rand/v2"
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

// The limit of D024 lies where a search that skips the nodes not allowed
// computes as many inner products as a scan of the allowed nodes, within a
// factor of 2: below half of it the search computes more, above twice it
// fewer. The crossovers this test logs are D024's for 32 values and 16,000
// rows.
func TestFilterLimit(t *testing.T) {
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
