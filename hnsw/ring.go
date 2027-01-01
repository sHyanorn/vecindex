package hnsw

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/vec"
)

// Pruning can remove the last link to a node, and then the lists of layer 0 do
// not lead to it. So all nodes of layer 0 are also on a ring, each with the one
// after it in next, and a search that expands a node can go on to that one
// (D056). It does so only while cut is set, that is while the lists alone may not
// lead from each node to every other. An insert goes by the lists alone, so that
// they are those of v0.12.0, whatever is on the ring.
//
// An entry of next below 0 is the complement of the node after, and marks the
// step to it: all searches that come past the one before take it. Mostly a search
// for the node after has chosen its place. The other steps they take only while
// they have fewer than ef results. So a large enough ef, or a filter, leads to
// every row, and rows that few queries want cost next to nothing.

// placeEf is the result list size of the search that finds a node its place. A
// larger one finds places that only searches with a large ef come past.
const placeEf = 64

// effort bounds what a load or a repair spends on the ring for each row of the index,
// but for a walk, in values of rows that it reads for a distance: about 3 µs.
// searchEffort is what a search takes besides its distances.
const effort, searchEffort = 1 << 14, 1200 * placeEf

// follower returns the node after i on the ring. One that is not on it is its own.
func (x *Index) follower(i int32) int32 {
	v := atomic.LoadInt32(&x.next[i])
	return max(v, ^v)
}

// step returns the node after last on the ring if a search takes the step to it, or
// -1. From each node that it expands it takes one, if that is marked or it has fewer
// than ef results, and from there on up to ef in all while last, at distance d, ties
// with the farthest result and is not that itself: where many rows are at one
// distance, one at a time would not find them. An insert that looks for a place takes
// only placeEf of these in all, or it would come past most of such rows.
func (x *Index) step(s *searcher, last int32, d float32, ef int) int32 {
	full := len(s.res) == ef
	if s.steps > 0 {
		if s.steps == ef || s.ties == 0 || !full || d != s.res[0].d || last == s.res[0].id {
			return -1
		}
		s.ties--
	}
	s.steps++
	v := atomic.LoadInt32(&x.next[last])
	if last = max(v, ^v); v >= 0 && full || s.visited[last] == s.epoch {
		return -1
	}
	return last
}

// links returns node i's links on layer 0, but for those of a chain.
func (x *Index) links(s *searcher, i int32) []int32 {
	nb, _ := x.neighbors(s, i, 0)
	return nb
}

// onRing reports whether node i is on the ring.
func (x *Index) onRing(i int32) bool { return x.next[i] != i || i == x.entry }

// wanted reports whether searches that come past the node before i should look at i.
// By InnerProduct they should unless i links to a row that scores higher for i than
// i does itself: such a row, short or among longer ones, is the best of few searches.
// It looks at i's first 8 links, mostly the nearest, since nearly all rows that are not
// wanted have such a one there. It computes n distances, at most most.
func (x *Index) wanted(s *searcher, i int32, most int) (ok bool, n int) {
	nb := x.links(s, i)
	if nb = nb[:max(0, min(len(nb), 8, most-1))]; x.metric != InnerProduct || len(nb) == 0 {
		return true, 0
	}
	own := x.between(i, i)
	k := slices.IndexFunc(nb, func(r int32) bool { return x.between(i, r) < own })
	if k < 0 {
		return true, len(nb) + 1
	}
	return false, k + 2
}

// place puts node i on the ring where a search for its row, q, from node ep along
// the lists and the ring comes past: behind the node that is the nearest, where
// for one from which a marked step leads the distance to the node after it counts
// too, since i takes that one's place. An insert takes for ep the end of its descent,
// as searches do: from the nearest node it finds places that they do not come past.
// By InnerProduct distances on the ring are Euclidean, since a long row is the
// nearest to most and every search comes past it. The step to i is marked if it is
// wanted. It returns the node before i.
func (x *Index) place(s *searcher, i int32, q []float32, ep int32) (e int32) {
	e = x.spot(s, i, q, ep, x.out)
	ok, _ := x.wanted(s, i, math.MaxInt)
	x.enter(i, e, ok)
	return e
}

// spot returns the node behind which place puts i, none that skip names.
func (x *Index) spot(s *searcher, i int32, q []float32, ep int32, skip func(int32) bool) (e int32) {
	if s.ring = true; s.scored == nil { // for an insert
		s.ties = placeEf
	}
	x.searchLayer(s, q, append(s.eps[:0], item{x.dist(q, ep), ep}), placeEf, 0, skip)
	s.ring, s.ties = false, -1
	return x.behind(i, x.behindEach(i, s.res))
}

// spot is a node behind which another can go on the ring: the node by its distance in
// the search that found it, the step from it, and how far the place is.
type spot struct {
	item
	next int32
	way  float32
}

// spotOf returns the spot behind near for node i.
func (x *Index) spotOf(i int32, near item) spot {
	way, n := near.d, x.next[near.id]
	if x.metric != L2 {
		way = x.far(i, near.id)
	}
	if n < 0 {
		way += x.far(i, ^n)
	}
	return spot{near, n, way}
}

// behindEach returns the spots behind the nodes in res for node i.
func (x *Index) behindEach(i int32, res []item) []spot {
	spots := make([]spot, len(res))
	for h, near := range res {
		spots[h] = x.spotOf(i, near)
	}
	return spots
}

// behind returns the node of the nearest of spots, for node i.
func (x *Index) behind(i int32, spots []spot) (e int32) {
	e, least := x.entry, float32(math.Inf(1))
	for h := range spots {
		// Where all rows are at one distance i spreads them over the ring.
		if p := spots[(int(i)+h)%len(spots)]; p.way < least && x.onRing(p.id) {
			e, least = p.id, p.way
		}
	}
	return e
}

// ahead returns for node i of a round, after seek, the spots that spot would choose from.
// It goes on from the nearest nodes that seek found to where the ring leads from them,
// and so computes few distances (D121). It returns none if all are at one distance: which
// of these a search comes past depends on the rows before i.
func (x *Index) ahead(s *searcher, i int32) []spot {
	from := s.eps[:min(len(s.eps), placeEf)]
	for _, e := range from {
		s.visited[e.id] = 0 // which is no epoch
	}
	s.epoch-- // searchLayer takes it back, and with it the marks that seek left
	s.ring, s.ties = true, placeEf
	x.searchLayer(s, x.unitRow(s, i), from, placeEf, 0, x.out)
	s.ring, s.ties = false, -1
	if s.res[0].d == from[0].d {
		return nil
	}
	return x.behindEach(i, s.res)
}

// amid is behind for a node of a round, once those in near, the ones before it in the
// round, have their places. Where one of them is behind a spot now, it is a spot too if a
// search for i would keep it.
func (x *Index) amid(i int32, spots []spot, near []item) int32 {
	full, far := len(spots) == placeEf, spots[0].d // the farthest comes first
	for h := 0; h < len(spots); h++ {
		p := spots[h]
		if x.next[p.id] == p.next {
			continue
		}
		spots[h] = x.spotOf(i, p.item)
		k := slices.IndexFunc(near, func(it item) bool { return it.id == ^spots[h].next })
		if k >= 0 && (!full || near[k].d < far) {
			spots = append(spots, spot{item: near[k], next: near[k].id}) // no step, so its turn comes
		}
	}
	return x.behind(i, spots)
}

// far returns the distance of nodes i and j on the ring.
func (x *Index) far(i, j int32) float32 {
	switch x.metric {
	case InnerProduct:
		if x.bytes {
			return x.byteBetween(i, j, L2)
		}
		return vec.L2Sq32(x.vec(i), x.vec(j))
	case Cosine:
		return 1 + float32(x.between(i, j)) // not fused with its product (D004)
	}
	return x.between(i, j)
}

// enter puts node i on the ring behind node e.
func (x *Index) enter(i, e int32, mark bool) {
	atomic.StoreInt32(&x.next[i], x.next[e]) // before a search can come to i
	if mark {
		i = ^i
	}
	atomic.StoreInt32(&x.next[e], i)
}

// thread makes the ring over the nodes that in names, and sets cut. walk puts those
// that the lists lead to behind a near one. Of the others those keep their place that
// a search chose, on the ring old, if there is one: the marked. Of the rest the wanted
// get places, and the others go behind one of their neighbors.
func (x *Index) thread(s *searcher, old []int32, in func(int32) bool) {
	x.next = make([]int32, x.n)
	for i := range x.next {
		x.next[i] = int32(i)
	}
	if !in(x.entry) {
		x.cut.Store(false)
		return
	}
	low, whole := x.walk(s, true)
	for i := x.entry; old != nil; {
		e, v := i, old[i]
		if i = max(v, ^v); i == x.entry {
			break
		}
		if v < 0 && low[i] < 0 && in(i) && x.onRing(e) {
			x.enter(i, e, true)
		}
	}
	var lost []int32
	left := 0. // what is left of the effort
	for i := range int32(x.n) {
		if !in(i) || x.mark(i) == isCopy {
			continue
		}
		left += effort
		if whole = whole && low[i] >= 0; low[i] < 0 && !x.onRing(i) {
			lost = append(lost, i)
		}
	}
	if len(lost) > 0 {
		left = x.placeAll(s, lost, low, left)
	}
	if old == nil && !whole {
		x.markBeside(s, low, left)
	}
	x.cut.Store(!whole)
}

// beside returns the first of node i's neighbors on the ring, mostly the nearest, or
// the entry point if there is none.
func (x *Index) beside(s *searcher, i int32) int32 {
	nb := x.links(s, i)
	if k := slices.IndexFunc(nb, x.onRing); k >= 0 {
		return nb[k]
	}
	return x.entry
}

// placeAll puts the nodes that lost names on the ring, those that are not wanted
// behind one of their neighbors. Where many are lost a search for each of the others
// would take most of a load. So where all, the effort for them, is too little for that,
// a node takes one of the places that the last search came past and that are free, if it
// is near enough: as near as the 32nd that the search found, and up to four times as far
// if both are measured by the distance of the node to its own neighbor, or it could
// end up beside a group of near copies. If there is none it gets a search of its own
// while there is effort left, and goes behind its neighbor then, as do nodes with rows
// so long that the effort is too little even for looks at places. It returns what is
// left.
func (x *Index) placeAll(s *searcher, lost, low []int32, all float64) (left float64) {
	row := float64(x.dim + 24) // for a distance
	each := all / float64(len(lost))
	lost = slices.DeleteFunc(lost, func(i int32) bool {
		left += each / 2
		ok, n := x.wanted(s, i, int(left/row))
		left, all = left-float64(n)*row, all-float64(n)*row
		if !ok {
			x.enter(i, x.beside(s, i), false)
		}
		return !ok
	})
	if len(lost) == 0 {
		return all
	}
	pos, last, on := make([]int32, x.n), x.entry, int32(1)
	for i := x.follower(last); i != x.entry; i, on = x.follower(i), on+1 {
		if pos[i] = on; low[i] < 0 {
			low[i] = ^last // the node before, for one that only the ring leads to
		}
		last = i
	}
	for _, i := range lost {
		pos[i] = pos[x.beside(s, i)]
	}
	// Nodes with near neighbors come one after the other.
	slices.SortFunc(lost, func(a, b int32) int { return cmp.Or(cmp.Compare(pos[a], pos[b]), cmp.Compare(a, b)) })
	each, left = all/float64(len(lost)), 0
	took, first, near := searchEffort+1024*row, float32(0), float32(0) // of the last search, at first a guess
	looks := 0.                                                        // what is left for looks at places
	var free []int32
	s.scored = []int32{}
	for _, i := range lost {
		e := x.beside(s, i)
		all -= each
		if left += each; each < took {
			at, long, n := -1, false, 0
			if looks += each; looks >= 0 {
				limit := near
				if first > 0 {
					limit = min(near, 4*near*x.far(i, e)/first)
				}
				at, long, n = x.nearestFree(i, free, low, limit, int(each/2/row))
				left, looks = left-float64(n+1)*row, looks-float64(n+1)*row
			}
			if at >= 0 && !long || left < 0 || left+all < took {
				if at >= 0 {
					e, free[at] = free[at], i
				}
				x.enter(i, e, true)
				low[i] = ^e
				continue
			}
		}
		s.scored = s.scored[:0]
		low[i] = ^x.place(s, i, x.unitRow(s, i), e)
		took = searchEffort + float64(len(s.scored)+placeEf+2)*row
		left -= took
		s.w = sortedNear(s.w, s.res)
		first, near = x.far(i, e), x.far(i, s.w[min(32, len(s.w))-1].id)
		free = append(slices.DeleteFunc(append(free[:0], s.scored...), func(p int32) bool { return !x.onRing(p) || x.next[p] < 0 }), i)
	}
	s.scored = nil
	return left
}

// nearestFree returns which of the places behind the nodes in free is the nearest to
// node i and at most limit away, or -1, by n distances, up to most or a few more.
// Behind nodes that only the ring leads to the farthest of the last five counts,
// since a search has to come past them. If there are more of them the place is long,
// and taken only if there is no other: one node that a search misses hides all after.
func (x *Index) nearestFree(i int32, free, low []int32, limit float32, most int) (at int, long bool, n int) {
	at = -1
	for h := 0; h < len(free) && n <= most; h++ {
		k, way := (int(i)+h)%len(free), float32(0)
		p := free[k]
		for chain := 1; ; chain++ {
			n++
			if way = max(way, x.far(i, p)); !(way <= limit) || low[p] >= 0 || chain == 5 {
				break
			}
			p = ^low[p]
		}
		switch {
		case !(way <= limit):
		case low[p] >= 0:
			at, long, limit = k, false, way
		case at < 0:
			at, long = k, true
		}
	}
	return at, long, n
}

// markBeside marks steps to nodes that the lists lead to where they hardly lead to
// others: where of the nodes with the same nearest neighbor two or more, and a
// sixteenth, have at most one link to them. Searches miss many of these too if the
// node before does not link to them. Marks at each repair would be in the way of the
// places chosen later.
func (x *Index) markBeside(s *searcher, low []int32, left float64) {
	in, few, all := make([]uint8, x.n), make([]int32, x.n), make([]int32, x.n)
	for i := range int32(x.n) {
		if low[i] >= 0 {
			for _, j := range x.links(s, i) {
				in[j] = min(in[j]+1, 2)
			}
		}
	}
	for i := range int32(x.n) {
		if nb := x.links(s, i); len(nb) > 0 {
			all[nb[0]]++
			if in[i] < 2 {
				few[nb[0]]++
			}
		}
	}
	for i := range int32(x.n) {
		j := x.next[i]
		if j < 0 || j == i {
			continue
		}
		if nb := x.links(s, j); len(nb) > 0 && few[nb[0]] > max(1, all[nb[0]]/16) && !slices.Contains(x.links(s, i), j) {
			ok, n := x.wanted(s, j, int(left/float64(x.dim+24)))
			if left -= float64(n * (x.dim + 24)); ok {
				x.next[i] = ^j
			}
		}
	}
}

// threadAll is thread for an Index, which keeps no ring if its lists suffice.
func (x *Index) threadAll() {
	x.thread(x.newSearcher(), nil, func(i int32) bool { return int(i) < x.n })
	if !x.cut.Load() {
		x.next = nil
	}
}

// walk follows the lists of layer 0 in depth from the entry point. It returns -1
// for each node that they do not lead to, and whether they lead from all others
// back to the entry point. For the others low is the place in the walk of a node
// that they are known to lead to, the first after all their links were followed:
// if from each but the entry point that is one before its own, all lead back
// (Tarjan 1972). With ring it puts each node that it comes to on the ring behind
// the first of its links that is there already, mostly the nearest.
func (x *Index) walk(s *searcher, ring bool) (low []int32, back bool) {
	w := walker{low: slices.Repeat([]int32{-1}, x.n)}
	w.start(x.entry)
	w.follow(x, s, ring, math.MaxInt)
	return w.low, w.back
}

// walker is a walk that can stop between two steps. If the lists change meanwhile, what it
// found still holds as long as each node still leads to all that it led to.
type walker struct {
	low, stack []int32
	n          int32
	back       bool
}

func (w *walker) start(entry int32) {
	w.low[entry] = 0
	w.stack, w.n, w.back = []int32{entry}, 1, true
}

// follow goes on for up to steps steps and returns how many are left. The walk is over
// once the stack is empty.
func (w *walker) follow(x *Index, s *searcher, ring bool, steps int) int {
	low, stack, n, back := w.low, w.stack, w.n, w.back
	for ; len(stack) > 0 && steps > 0; steps-- {
		i := stack[len(stack)-1]
		nb := x.links(s, i)
		if k := slices.IndexFunc(nb, func(j int32) bool { return low[j] < 0 }); k >= 0 {
			j, e := nb[k], i
			if nb = x.links(s, j); ring {
				if k := slices.IndexFunc(nb, func(r int32) bool { return low[r] >= 0 }); k >= 0 {
					e = nb[k]
				}
				x.next[j], x.next[e] = x.next[e], j
			}
			low[j] = n
			stack, n = append(stack, j), n+1
			continue
		}
		first := low[i]
		for _, j := range nb {
			first = min(first, low[j])
		}
		back = back && (first < low[i] || low[i] == 0)
		low[i] = first
		stack = stack[:len(stack)-1]
	}
	w.stack, w.n, w.back = stack, n, back
	return steps
}

// checkRing verifies that the nodes that in names are on the ring and no others but
// those that may names, and that cut is set unless the lists alone lead from each to
// every other.
func (x *Index) checkRing(in, may func(int32) bool) error {
	if !in(x.entry) {
		return nil
	}
	var low []int32
	whole, n := true, 0
	if !x.cut.Load() {
		s := x.newSearcher()
		s.writer = true
		low, whole = x.walk(s, false)
	}
	for i := range int32(x.n) {
		if in(i) && x.mark(i) != isCopy {
			n++
			whole = whole && (low == nil || low[i] >= 0)
		}
	}
	if !whole {
		return errors.New("hnsw: the lists do not lead from each node to every other, and searches do not go along the ring")
	}
	if x.next == nil { // of an Index whose lists suffice
		return nil
	}
	i := x.entry
	for others := 0; n > 0; n-- {
		for i = x.follower(i); may(i) && others < x.n; i = x.follower(i) {
			others++
		}
		if !in(i) || x.mark(i) == isCopy || (i == x.entry) != (n == 1) {
			return errors.New("hnsw: the ring does not hold each node once")
		}
	}
	return nil
}

// drops is called before e's list on layer 0 changes from nb to s.ovSel, while
// the lists lead from each node to every other. It notes in s.gone each node that
// they may not lead to from e any more, and sets cut. Most often a kept neighbor
// links to it, or back finds a way from there. The lists are asked for before
// they are read, which halves the time.
func (x *Index) drops(s *searcher, e int32, nb []int32) {
	s.nextEpoch()
	for _, r := range s.ovSel {
		s.visited[r.id] = s.epoch
		prefetch(x.list(r.id, 0))
	}
	for _, r := range s.ovSel {
		for _, j := range x.links(s, r.id) {
			s.visited[j] = s.epoch
		}
	}
	for _, j := range nb {
		if s.visited[j] != s.epoch && !x.back(s, j, e) {
			s.gone = append(s.gone, link{e, j})
			x.cut.Store(true)
		}
	}
}

// back reports whether a node marked visited leads to j on layer 0 by links
// other than those of node without. It goes from j to those of its neighbors
// that link back to it, and on in the same way, and gives up after 16 nodes: a
// search costs less than more of them.
func (x *Index) back(s *searcher, j, without int32) bool {
	s.next = append(s.next[:0], j)
	for h := 0; h < len(s.next) && h < 16; h++ {
		nb := x.links(s, s.next[h])
		for _, i := range nb {
			prefetch(x.list(i, 0))
		}
		for _, i := range nb {
			if i == without || slices.Contains(s.next, i) || !slices.Contains(x.links(s, i), s.next[h]) {
				continue
			}
			if s.visited[i] == s.epoch {
				return true
			}
			s.next = append(s.next, i)
		}
	}
	return false
}

// settle ends a change of the lists that began while they led from each node to
// every other: they still do if a search finds a way for each link in s.gone, as
// it does for nearly all, and linked says that one leads to the new node. A search
// ends once it comes past its goal, mostly early on.
func (x *Index) settle(s *searcher, linked bool) {
	if !s.whole || linked && len(s.gone) == 0 {
		return
	}
	for _, g := range s.gone {
		if !linked {
			break
		}
		q := x.unitRow(s, g.to)
		s.goal = ^g.to
		x.searchLayer(s, q, append(s.eps[:0], item{x.dist(q, g.from), g.from}), 2*x.efc, 0, nil)
		s.goal = 0
		linked = s.visited[g.to] == s.epoch
	}
	if x.proving {
		x.proving = linked
	} else {
		x.cut.Store(!linked)
	}
}

// tracks reports whether a change of the lists has to find a way round for each link that
// it drops: while the lists lead from each node to every other, or a repair finds out
// whether they do.
func (x *Index) tracks() bool { return x.vers != nil && (x.proving || !x.cut.Load()) }

// link is a link on layer 0.
type link struct{ from, to int32 }
