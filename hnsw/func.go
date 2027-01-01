package hnsw

import "github.com/sHyanorn/vecindex/vec"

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
// returns what Search(q, ef, ef, skip) returns. For an index with
// Config.Bytes no dist over float32 does: Search scores there what the bytes of the row
// and of the query stand for.
func (x *Index) SearchFunc(dist func(int32) float32, ef int, skip func(int32) bool) []vec.Hit {
	if x.n == 0 || ef <= 0 {
		return nil
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	s.dist = dist
	defer func() { s.dist = nil }()
	return x.search(s, nil, ef, ef, skip)
}

// StronglyConnected reports whether a layer-0 search from any node can reach
// every node, by the lists alone or along the ring as well (D056). It is true for
// every index that this version builds or reads. Reachable does not say this: a
// node it marks may be found from some of the nodes where a descent can end and
// not from the others.
func (x *Index) StronglyConnected() bool {
	return x.n == 0 || x.checkRing(func(int32) bool { return true }, func(int32) bool { return false }) == nil
}
