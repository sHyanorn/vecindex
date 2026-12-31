package hnsw

import (
	"fmt"
	"math"
	"slices"

	"github.com/sHyanorn/vecindex/vec"
)

// filterLimit returns the most allowed nodes that a filtered search scores
// one by one, in a graph of n nodes with m links per node above layer 0
// searched with a layer-0 result list of ef: sqrt(n·ef·m), rounded down
// (D024). A search that skips the nodes not allowed computes more inner
// products the fewer nodes are allowed, and a scan computes one per allowed
// node; on D024's synthetic rows the two counts meet between 0.67 and 1.21
// times this limit.
func filterLimit(n, ef, m int) int {
	return int(math.Sqrt(float64(n) * float64(ef) * float64(m)))
}

// SearchFiltered returns the k nodes of allowed with the highest score for
// q, as Search scores them, best first, ties to the lower ID. allowed lists
// node IDs in increasing order. When it holds at most sqrt(n·max(ef, k)·M)
// IDs, n the node count and M the graph's, SearchFiltered scores q against
// each allowed row and returns their exact top k, and ef has no effect;
// otherwise it returns what Search(q, k, ef, skip) returns, skip true for
// the nodes not in allowed (D024). It returns no hits for an empty index or
// k <= 0.
//
// It returns an error, also then, for a query that Search refuses, and if allowed
// is not increasing or has an ID that is no node. Rows longer than 1e18 score as in
// Search.
func (x *Index) SearchFiltered(q []float32, k, ef int, allowed []int32) ([]vec.Hit, error) {
	if err := x.checkQuery(q); err != nil {
		return nil, err
	}
	if err := checkIncreasing(allowed); err != nil {
		return nil, err
	}
	if len(allowed) > 0 && (allowed[0] < 0 || int(allowed[len(allowed)-1]) >= x.n) {
		return nil, fmt.Errorf("hnsw: allowed IDs from %d to %d, the index has %d nodes", allowed[0], allowed[len(allowed)-1], x.n)
	}
	if x.n == 0 || k <= 0 {
		return nil, nil
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	return x.searchFiltered(s, x.unit(s, q), k, ef, allowed, filterLimit(x.n, max(ef, k), x.m)), nil
}

// searchFiltered is SearchFiltered on s for a q that unit returned, scanning
// up to limit allowed nodes.
func (x *Index) searchFiltered(s *searcher, q []float32, k, ef int, allowed []int32, limit int) []vec.Hit {
	if len(allowed) <= limit {
		return x.scan(s, q, k, allowed)
	}
	return x.search(s, q, k, ef, func(i int32) bool {
		_, ok := slices.BinarySearch(allowed, i)
		return !ok
	})
}

// checkIncreasing returns an error unless ids are increasing.
func checkIncreasing(ids []int32) error {
	for j := 1; j < len(ids); j++ {
		if ids[j] <= ids[j-1] {
			return fmt.Errorf("hnsw: allowed IDs %d and %d at %d and %d are not increasing", ids[j-1], ids[j], j-1, j)
		}
	}
	return nil
}

// scan returns the k of ids with the highest score for q, best first, ties
// to the lower ID, computing the scores in one call to dots. It marks each
// of ids visited on s, as searchLayer marks the nodes it scores, so that
// tests count both alike.
func (x *Index) scan(s *searcher, q []float32, k int, ids []int32) []vec.Hit {
	s.nextEpoch()
	s.res = s.res[:0]
	for j, dot := range x.dots(s, q, ids) {
		it := item{-dot, ids[j]}
		s.visited[it.id] = s.epoch
		if len(s.res) < k || closer(it, s.res[0]) {
			s.res = pushFar(s.res, it)
			if len(s.res) > k {
				s.res = popFar(s.res)
			}
		}
	}
	return best(s, k)
}

// search is Search on s.
func (x *Index) search(s *searcher, q []float32, k, ef int, skip func(int32) bool) []vec.Hit {
	cur := x.greedy(s, q, item{x.dist(q, x.entry), x.entry}, x.top, 0)
	ef = max(ef, k)
	for s.ring = x.cut.Load(); ; s.ring = true { // again if an insert cuts a row off meanwhile
		x.searchLayer(s, q, append(s.eps[:0], cur), ef, 0, skip)
		if s.ring || !x.cut.Load() {
			break
		}
	}
	if x.chained.Load() {
		x.addCopies(s, func(i int32) float32 { return x.dist(q, i) }, k, ef, skip)
	}
	return best(s, k)
}

// best returns the k nearest of s.res as hits, best first.
func best(s *searcher, k int) []vec.Hit {
	s.w = sortedNear(s.w, s.res)
	out := make([]vec.Hit, min(k, len(s.w)))
	for j := range out {
		out[j] = vec.Hit{ID: s.w[j].id, Score: float64(-s.w[j].d)}
	}
	return out
}

// SearchFiltered returns the k live labels of allowed whose rows have the
// highest score for q, as Index.Search scores them, best first, ties to the
// lower slot. allowed lists labels in increasing order; labels not live are
// left out but count toward the limit. Index.SearchFiltered's rule applies
// with n the nodes in the graph, live and deleted: up to the limit it
// scores the rows of the live labels of allowed, otherwise it returns what
// Search(q, k, ef, skip) returns, skip true for the labels not in allowed
// (D024). It returns no hits when no label is live or k <= 0.
//
// It returns an error, also then, for a query that Search refuses, and if allowed
// is not increasing.
func (m *Mutable) SearchFiltered(q []float32, k, ef int, allowed []int32) ([]vec.Hit, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x := m.x
	if err := x.checkQuery(q); err != nil {
		return nil, err
	}
	if err := checkIncreasing(allowed); err != nil {
		return nil, err
	}
	live := m.live()
	if live == 0 || k <= 0 {
		return nil, nil
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	return m.searchFiltered(s, x.unit(s, q), k, ef, allowed, filterLimit(live+int(m.ndel.Load()), max(ef, k), x.m)), nil
}

// searchFiltered is SearchFiltered on s for a q that unit returned, scanning
// up to limit allowed labels.
func (m *Mutable) searchFiltered(s *searcher, q []float32, k, ef int, allowed []int32, limit int) []vec.Hit {
	var hits []vec.Hit
	if len(allowed) <= limit {
		s.ids = s.ids[:0]
		m.smu.RLock()
		for _, l := range allowed {
			if i, ok := m.slot[l]; ok {
				s.ids = append(s.ids, i)
			}
		}
		m.smu.RUnlock()
		hits = m.x.scan(s, q, k, s.ids)
	} else {
		hits = m.x.search(s, q, k, ef, func(i int32) bool {
			if m.gone(i) {
				return true
			}
			_, ok := slices.BinarySearch(allowed, m.label[i])
			return !ok
		})
	}
	for j := range hits {
		hits[j].ID = m.label[hits[j].ID]
	}
	return hits
}
