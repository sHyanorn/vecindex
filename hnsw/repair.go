package hnsw

import (
	"math"
	"slices"
	"sync"
	"sync/atomic"
)

// A repair goes over the graph in rounds of small parts, one for every partEvery
// deletes, and other writes and searches run between the parts (D077). What a part
// does follows from the calls alone, so the graph is the same on any machine. A
// round takes out the nodes that were deleted when it began, the doomed:
//
//   - relinking: each other node with a doomed neighbor gets a new list, and the ring
//     goes past the doomed. Inserts take no doomed node for a neighbor meanwhile, so
//     at the end nothing leads to one
//   - clearing: once the searches that could have come to one before have ended, the
//     lists of the doomed are emptied
//   - freeing: inserts may take their slots
//   - walking: a walk over the lists tells which nodes they lead to
//   - placing: each other node goes where a search for it comes past on the ring
//
// Searches go along the ring from the start of a round to its end, and after it too
// if the lists do not lead from each node to every other.
type phase int

const (
	resting phase = iota
	relinking
	clearing
	freeing
	walking
	placing
)

// A part has partWork units, which take up to 1 µs each. A slot takes relinkWork while it
// is relinked, a node placeWork if it gets a new place, and else a slot or a step of the
// walk takes one. With the default share a round of n slots ends after n/28 deletes.
const (
	partEvery  = 8
	relinkWork = 32
	placeWork  = 256
)

var partWork = 8192 // fewer in tests

// newNode stands in walker.low for a node inserted since the walk was set up. The lists
// lead to it if they lead to the nodes before it.
const newNode = -2

// round is the repair under way.
type round struct {
	phase phase
	at    int32   // the next slot to look at
	owed  int     // deletes since the last part
	high  []int32 // the doomed above the top level, which are cleared only when they are freed
	walk  *walker
	lost  bool           // whether the walk left out a node
	stray map[int32]bool // the nodes whose marked place was behind a doomed one
}

// gone reports whether slot i holds a deleted node.
func (m *Mutable) gone(i int32) bool { return atomic.LoadInt32(&m.deleted[i]) != 0 }

// doomed reports whether the round under way takes node i out. The caller holds wmu or lmu.
func (m *Mutable) doomed(i int32) bool { return m.deleted[i] == 3-m.turn }

// begin starts a round over the nodes deleted so far. If the entry point is one, the
// lowest other slot of the highest level takes its place. If no other node is left it
// takes them out at once. The caller holds wmu and lmu, as for all below.
func (m *Mutable) begin() {
	x := m.x
	m.turn = 3 - m.turn
	m.round = round{phase: relinking, stray: map[int32]bool{}}
	x.cut.Store(true)
	x.out, x.proving = m.doomed, false
	if !m.doomed(x.entry) {
		return
	}
	entry, top := int32(0), -1
	for i := range int32(m.used()) {
		if int(x.levels[i]) > top && m.inGraph(i) && !m.doomed(i) && x.mark(i) != isCopy {
			entry, top = i, int(x.levels[i])
		}
	}
	m.mu.Lock() // searches read the entry point under it
	x.entry, x.top = entry, max(top, 0)
	m.mu.Unlock()
	if top < 0 {
		for m.ndel.Load() > 0 {
			m.part(partWork)
		}
		m.rest(true)
	}
}

// rest ends a round. whole says that the lists lead from each node to every other.
func (m *Mutable) rest(whole bool) {
	m.round, m.x.out, m.x.proving = round{}, nil, false
	m.x.cut.Store(!whole)
}

// owe counts a delete, and begins a round or does a part of the one under way when it
// is time to. With a smaller share the parts are larger, so that a round ends before
// the next is due.
func (m *Mutable) owe() {
	if m.share <= 0 {
		return
	}
	r := &m.round
	if r.phase == resting {
		if n := float64(m.ndel.Load()); n < m.share*(float64(len(m.slot))+n) {
			return
		}
		m.begin()
	} else if r.owed++; r.owed < partEvery {
		return
	}
	r.owed = 0
	if r.phase != resting {
		m.part(max(partWork, int(min(0.1*float64(partWork)/m.share, math.MaxInt32))))
	}
}

// part does the next work units of the round.
func (m *Mutable) part(work int) {
	x, r := m.x, &m.round
	for work > 0 && r.phase != resting {
		used := int32(m.used())
		switch r.phase {
		case relinking:
			to := int32(min(int(used), int(r.at)+(work+relinkWork-1)/relinkWork))
			m.relinkAll(r.at, to)
			work -= int(to-r.at) * relinkWork
			for i := r.at; i < to; i++ {
				if m.inGraph(i) && !m.doomed(i) {
					m.skipDoomed(i)
				}
			}
			if r.at = to; to == used {
				m.mu.Lock() // a search under way may have a doomed node at hand
				m.mu.Unlock()
				r.phase, r.at = clearing, 0
			}
		case clearing:
			for ; r.at < used && work > 0; r.at, work = r.at+1, work-1 {
				switch i := r.at; {
				case !m.doomed(i):
				case int(x.levels[i]) > x.top:
					r.high = append(r.high, i) // a file has one for its entry point
				default:
					m.clear(i)
				}
			}
			if r.at == used {
				for _, i := range r.high {
					m.clear(i)
				}
				slices.Reverse(r.high)
				m.release(r.high)
				r.phase, r.at, r.walk, x.proving = freeing, used, &walker{low: make([]int32, x.n)}, true
			}
		case freeing:
			var free []int32
			for ; r.at > 0 && work > 0; work-- {
				r.at--
				r.walk.low[r.at] = -1
				if m.doomed(r.at) {
					free = append(free, r.at)
				}
			}
			m.release(free)
			if r.at == 0 {
				x.out = nil
				r.phase = walking
				r.walk.start(x.entry)
			}
		case walking:
			if work = r.walk.follow(x, m.s, false, work); len(r.walk.stack) == 0 {
				r.phase = placing
			}
		case placing:
			work = m.placeLost(work)
			if r.at == int32(m.used()) {
				m.rest(!r.lost && r.walk.back && x.proving)
			}
		}
	}
}

// clear empties the lists of node i.
func (m *Mutable) clear(i int32) {
	for layer := 0; layer <= int(m.x.levels[i]); layer++ {
		clear(m.x.list(i, layer))
	}
}

// release frees the slots of the doomed nodes in ids, highest first, to which nothing
// leads any more.
func (m *Mutable) release(ids []int32) {
	x := m.x
	for _, i := range ids {
		if x.rows != nil {
			x.remove(i)
		}
		x.next[i] = i
		m.freed[i], m.deleted[i] = true, 0
		m.ndel.Add(-1)
	}
	m.addFree(ids)
}

// addFree puts the slots ids, highest first, into the free list.
func (m *Mutable) addFree(ids []int32) {
	if len(ids) == 0 {
		return
	}
	k, _ := slices.BinarySearchFunc(m.free, ids[0], func(a, b int32) int { return int(b) - int(a) })
	lower := slices.Clone(m.free[k:])
	m.free = m.free[:k]
	for len(ids)+len(lower) > 0 {
		if len(lower) == 0 || len(ids) > 0 && ids[0] > lower[0] {
			m.free, ids = append(m.free, ids[0]), ids[1:]
		} else {
			m.free, lower = append(m.free, lower[0]), lower[1:]
		}
	}
}

// relinkAll is FreshDiskANN's delete consolidation (Singh et al. 2021,
// arXiv:2105.09613, Algorithm 4) on every layer, pruned by Algorithm 4 of HNSW, for
// the slots from from up to to: each node with a doomed neighbor on a layer selects its
// new list there from its other neighbors and those of its doomed neighbors, then fills
// the list up to the length it had with the nearest candidates the selection left out.
// It reads no list but the node's own and those of the doomed, which do not change
// meanwhile, so the result does not depend on the order or on the goroutines.
func (m *Mutable) relinkAll(from, to int32) {
	workers := min(int32(m.workers), to-from)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			var ids []int32
			var cand, sel []item
			for i := from + w; i < to; i += workers {
				if m.freed[i] || m.doomed(i) {
					continue
				}
				for layer := 0; layer <= int(m.x.levels[i]); layer++ {
					ids, cand, sel = m.relinkPast(i, layer, ids, cand, sel)
				}
			}
		})
	}
	wg.Wait()
}

// skipDoomed makes the ring go from node i to the next node that is not doomed.
func (m *Mutable) skipDoomed(i int32) {
	x := m.x
	v := x.next[i]
	if !m.doomed(max(v, ^v)) {
		return
	}
	for m.doomed(max(v, ^v)) {
		v = x.next[max(v, ^v)]
	}
	if v == ^i {
		v = i // the only one left
	}
	if v < 0 {
		m.round.stray[^v] = true
	}
	atomic.StoreInt32(&x.next[i], v)
}

// relinkPast gives node i a new list on layer if a doomed node is in the one it has. The
// slices are scratch space.
func (m *Mutable) relinkPast(i int32, layer int, ids []int32, cand, sel []item) ([]int32, []item, []item) {
	x := m.x
	// A copy stays first: only the other links are selected again.
	l := x.list(i, layer)
	nb, first := apart(l[1:1+l[0]], l[len(l)-1])
	k0, limit := 1, x.capacity(layer)
	if first >= 0 {
		k0, limit = 2, limit-2
	}
	if !slices.ContainsFunc(nb, m.doomed) {
		return ids, cand, sel
	}
	ids = ids[:0]
	for _, j := range nb {
		if !m.doomed(j) {
			ids = append(ids, j)
			continue
		}
		dl := x.list(j, layer)
		for _, k := range dl[1 : 1+dl[0]] {
			if k != i && !m.doomed(k) {
				ids = append(ids, k)
			}
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	cand = cand[:0]
	for _, j := range ids {
		cand = append(cand, item{x.between(i, j), j})
	}
	slices.SortFunc(cand, cmpItems)
	sel = x.selectNeighbors(cand, limit, sel)
	// Fill the list up to the length it had with the nearest candidates the selection
	// left out (HNSW's keepPrunedConnections). A list filled to its capacity would make
	// the next insert that links to i select again without filling, which drops links
	// (D021).
	for _, c := range cand {
		if len(sel) >= len(nb) {
			break
		}
		// By node: a NaN distance is unequal to itself.
		if !slices.ContainsFunc(sel, func(e item) bool { return e.id == c.id }) {
			sel = append(sel, c)
		}
	}
	x.vers[i].Add(1)
	defer x.vers[i].Add(1)
	if x.midWrite != nil {
		x.midWrite(i, layer)
	}
	x.set(l, 0, int32(k0-1+len(sel)))
	for k := k0; k < k0+limit; k++ {
		if k-k0 < len(sel) {
			x.set(l, k, sel[k-k0].id)
		} else {
			x.set(l, k, 0)
		}
	}
	return ids, cand, sel
}

// placeLost looks at the nodes from the round's slot on and the steps from them along
// the ring, and returns the work left. A step to a node that the lists lead to loses its
// mark. A node that they do not lead to gets a place of its own if searches want it,
// unless it has one still: it has not if the node before it went.
func (m *Mutable) placeLost(work int) int {
	x, r := m.x, &m.round
	type move struct{ from, i, to int32 }
	var moves []move
	behind := map[int32]int32{} // the nodes in moves by those that they go behind, the last of each
	for ; int(r.at) < m.used() && work > 0; r.at, work = r.at+1, work-1 {
		for p := r.at; ; {
			v := x.next[p]
			i := max(v, ^v)
			low := r.walk.low[i]
			if i == r.at || low == newNode {
				break
			}
			if low >= 0 {
				atomic.StoreInt32(&x.next[p], i)
				break
			}
			r.lost = true
			if v < 0 && p == r.at && !r.stray[i] {
				break
			}
			if ok, _ := x.wanted(m.s, i, math.MaxInt); !ok {
				break
			}
			to := x.spot(m.s, i, x.unit(m.s, x.vec(i)), x.beside(m.s, i), func(j int32) bool { return j == i }, behind)
			moves, behind[to] = append(moves, move{r.at, i, to}), i
			work -= placeWork
			p = i
		}
	}
	if len(moves) == 0 {
		return work
	}
	// A search beside it could miss a node that moves along the ring.
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range moves {
		if x.follower(v.from) != v.i {
			continue // another one is between them now
		}
		delete(r.stray, v.i)
		if v.to != v.from {
			x.next[v.from] = x.next[v.i]
			x.enter(v.i, v.to, true)
		} else {
			x.next[v.from] = ^v.i
		}
	}
	return work
}

// repair takes all deleted nodes out at once, and makes the ring anew over the nodes
// left. The caller holds wmu. Searches and saves run between its parts and beside the
// making of the ring.
func (m *Mutable) repair() {
	if m.ndel.Load() == 0 && m.round.phase == resting {
		return
	}
	m.finish()
	if m.ndel.Load() > 0 {
		m.lmu.Lock()
		m.begin()
		m.lmu.Unlock()
		m.finish()
	}
	x := m.x
	g := &Index{dim: x.dim, n: x.n, data: x.data, m: x.m, m0: x.m0, levels: x.levels, upperOff: x.upperOff,
		links0: x.links0, upper: x.upper, metric: x.metric, inv: x.inv, entry: x.entry, top: x.top}
	g.chained.Store(x.chained.Load())
	old := slices.Clone(x.next)
	for i, v := range old {
		if v < 0 && m.round.stray[^v] {
			old[i] = ^v
		}
	}
	g.thread(m.s, old, m.inGraph)
	if m.beforeWrite != nil {
		m.beforeWrite()
	}
	m.lmu.Lock()
	defer m.lmu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	x.next = g.next
	m.rest(!g.cut.Load())
}

// finish does all of a round until its slots are free.
func (m *Mutable) finish() {
	for p := m.round.phase; p != resting && p < walking; p = m.round.phase {
		m.lmu.Lock()
		m.part(partWork)
		m.lmu.Unlock()
	}
}
