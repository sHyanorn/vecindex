package hnsw

import (
	"math"

	"github.com/sHyanorn/vecindex/vec"
)

// SearchFunc searches the graph with dist in place of the index's Metric:
// dist(i) is the distance from the query to node i, smaller is closer,
// computed by the caller, for example from codes of the rows. It returns
// the up to ef nodes of the layer-0 result list, nearest first, ties to
// the lower ID, each with Score -dist. Nodes for which skip returns true
// are traversed but not returned; skip may be nil. Copies of a row (D036) are
// reached where the node that stands for them is, and each is returned by its
// own dist. dist must not return NaN, which would break the order of the
// search's heaps.
//
// With ef at least the node count the result list never fills before the
// search ends, so every node reachable on layer 0 from where the layer-0
// search starts is returned, whatever dist is (NaN aside). That start is
// the node the greedy descent through the upper layers ends at, not the
// entry point; StronglyConnected tells when every start reaches every node.
//
// The search is Search's, with dist for the Metric's distance: with
// dist(i) = -vec.Dot32(q, row i) for an InnerProduct index,
// dist(i) = vec.L2Sq32(q, row i) for an L2 index and
// dist(i) = -vec.Dot32(u, row i) * inv[i] for a Cosine index, u being q after
// vec.Normalize and inv what vec.Matrix.InvNorms returns for the rows, it
// returns what Search(q, ef, ef, skip) returns. The float32 path keeps its own copy so
// that its code, and with it the hashes of D006, stay as they are.
func (x *Index) SearchFunc(dist func(int32) float32, ef int, skip func(int32) bool) []vec.Hit {
	if x.n == 0 || ef <= 0 {
		return nil
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	cur := x.greedyFunc(s, dist, item{dist(x.entry), x.entry}, x.top, 0)
	x.searchLayerFunc(s, dist, append(s.eps[:0], cur), ef, 0, skip)
	if x.chained.Load() {
		x.addCopies(s, dist, ef, ef, skip)
	}
	s.w = sortedNear(s.w, s.res)
	out := make([]vec.Hit, len(s.w))
	for j, it := range s.w {
		out[j] = vec.Hit{ID: it.id, Score: float64(-it.d)}
	}
	return out
}

// greedyFunc is greedy with dist for x.dist(q, ·).
func (x *Index) greedyFunc(s *searcher, dist func(int32) float32, cur item, from, above int) item {
	for layer := from; layer > above; layer-- {
		for changed := true; changed; {
			changed = false
			nb, _ := x.neighbors(s, cur.id, layer)
			for _, j := range nb {
				if d := dist(j); d < cur.d {
					cur, changed = item{d, j}, true
				}
			}
		}
	}
	return cur
}

// searchLayerFunc is searchLayer with dist for x.dist(q, ·).
func (x *Index) searchLayerFunc(s *searcher, dist func(int32) float32, eps []item, ef, layer int, skip func(int32) bool) {
	s.nextEpoch()
	s.cand, s.res = s.cand[:0], s.res[:0]
	keep := func(it item) {
		if skip != nil && skip(it.id) {
			if !x.chained.Load() {
				return
			}
			if it.id = x.after(s, it.id, skip); it.id < 0 {
				return
			}
			it.d = dist(it.id)
		}
		s.res = pushFar(s.res, it)
		if len(s.res) > ef {
			s.res = popFar(s.res)
		}
	}
	for _, e := range eps {
		if s.visited[e.id] != s.epoch {
			s.visited[e.id] = s.epoch
			s.cand = pushNear(s.cand, e)
			keep(e)
		}
	}
	bound := float32(math.Inf(1)) // distance of the farthest result
	if len(s.res) > 0 {
		bound = s.res[0].d
	}
	for len(s.cand) > 0 {
		c := s.cand[0]
		if c.d > bound && (len(s.res) == ef || skip == nil) {
			break
		}
		s.cand = popNear(s.cand)
		nb, _ := x.neighbors(s, c.id, layer)
		for _, j := range nb {
			if s.visited[j] == s.epoch {
				continue
			}
			s.visited[j] = s.epoch
			if d := dist(j); len(s.res) < ef || d < bound {
				it := item{d, j}
				s.cand = pushNear(s.cand, it)
				keep(it)
				if len(s.res) > 0 {
					bound = s.res[0].d
				}
			}
		}
	}
}

// StronglyConnected reports whether every node reaches every other node on
// layer 0: the entry point reaches every node, and every node reaches the
// entry point. Then a layer-0 search from any start can reach every node.
// Reachable does not say this: a node it marks may be found from some of the
// nodes where a descent can end and not from the others.
func (x *Index) StronglyConnected() bool {
	if x.n == 0 {
		return true
	}
	for _, ok := range x.reach(0) {
		if !ok {
			return false
		}
	}
	// The links reversed, as offsets into one array of sources.
	start := make([]int, x.n+1)
	for i := range int32(x.n) {
		l := x.list(i, 0)
		for _, j := range l[1 : 1+l[0]] {
			start[j+1]++
		}
	}
	for i := range x.n {
		start[i+1] += start[i]
	}
	from := make([]int32, start[x.n])
	fill := append([]int(nil), start[:x.n]...)
	for i := range int32(x.n) {
		l := x.list(i, 0)
		for _, j := range l[1 : 1+l[0]] {
			from[fill[j]] = i
			fill[j]++
		}
	}
	seen := make([]bool, x.n)
	seen[x.entry] = true
	queue := []int32{x.entry}
	for h := 0; h < len(queue); h++ {
		j := queue[h]
		for _, i := range from[start[j]:start[j+1]] {
			if !seen[i] {
				seen[i] = true
				queue = append(queue, i)
			}
		}
	}
	return len(queue) == x.n
}
