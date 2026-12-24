package hnsw

import (
	"math"
	"slices"
)

// A row that no link leads to is lost to every search. Pruning drops a link
// from e to j since e keeps a node closer to j, or 2M nodes closer to e, and
// asks for no other link to j. So a list on layer 0 gives up a link only if
// the node can still be reached from there, and otherwise a node nearby links
// to it (D054). Each insert keeps layer 0 strongly connected this way: no node
// leaves the reach of another. A build on several goroutines and a repair do
// not look out for it, and join mends what they leave.

// work returns how many lists an insert may read to keep nodes in reach. What it
// cannot see to with these it leaves as it was, so that its time is bounded
// where most lists are full (D054).
func (x *Index) work() int {
	if x.mut.short != 0 {
		return max(x.mut.short, 0)
	}
	return 256 * x.efc
}

// links returns node i's links on layer 0.
func (x *Index) links(i int32) []int32 {
	l := x.list(i, 0)
	return l[1 : 1+l[0]]
}

// room reports whether node r's list on layer 0 can take another link.
func (x *Index) room(r int32) bool {
	l := x.list(r, 0)
	return int(l[0]) < x.m0-1 || int(l[0]) < x.m0 && l[x.m0] != hasCopies
}

// trade puts a link to j in place of r's link to k on layer 0.
func (x *Index) trade(r, k, j int32) {
	l := x.list(r, 0)
	x.open(r, 0)
	x.set(l, 1+slices.Index(x.links(r), k), j)
	x.shut(r)
}

// detour is called before e's list on layer 0 changes from nb to s.ovSel. It
// makes sure that e still reaches each node that this drops, and returns false
// if it cannot: then the list must stay as it is. Most often a kept neighbor
// links to the node, or back finds a way from one or from what one links to.
// hold sees to the others. The lists are asked for before they are read, which
// halves the time.
func (x *Index) detour(s *searcher, e int32, nb []int32) bool {
	s.nextEpoch()
	s.from = s.from[:0]
	for _, r := range s.ovSel {
		s.visited[r.id] = s.epoch
		s.from = append(s.from, r.id)
	}
	for _, r := range s.from {
		prefetch(x.list(r, 0))
	}
	for _, r := range s.from {
		for _, j := range x.links(r) {
			s.visited[j] = s.epoch
		}
	}
	s.gone = s.gone[:0]
	for _, j := range nb {
		if s.visited[j] != s.epoch && !x.back(s, j, e) {
			s.gone = append(s.gone, j)
		}
	}
	for _, j := range s.gone {
		if !x.hold(s, j, s.from, e) {
			return false
		}
	}
	return true
}

// back reports whether a node marked visited leads to j on layer 0 by links
// other than those of node without. It goes from j to those of its neighbors
// that link back to it, and on in the same way, and gives up after the first few.
func (x *Index) back(s *searcher, j int32, without int32) bool {
	// after tells whether a marked node links to i, from which there is a way to j.
	after := func(i int32) bool {
		for _, r := range x.links(i) {
			if s.visited[r] == s.epoch && r != without && slices.Contains(x.links(r), i) {
				return true
			}
		}
		return false
	}
	if after(j) {
		return true
	}
	s.next = append(s.next[:0], j)
	for h := 0; h < len(s.next) && h < x.m0 && s.left > 0; h++ {
		nb := x.links(s.next[h])
		s.left -= len(nb)
		for _, i := range nb {
			prefetch(x.list(i, 0))
		}
		for _, i := range nb {
			if i != without && slices.Contains(x.links(i), s.next[h]) && !slices.Contains(s.next, i) {
				if after(i) {
					return true
				}
				s.next = append(s.next, i)
			}
		}
	}
	return false
}

// hold makes sure that the nodes from reach node j on layer 0 by links other
// than those of node without, if that is not -1, and returns false if it cannot
// with the lists that s.left lets it read. Unless there is a way already, the
// nearest node that seek finds whose list has room links to j. If all of them
// are full, as among more nearly equal rows than it finds, the first with room
// that their links lead to does, and if there is none one of them that has a
// link to spare.
func (x *Index) hold(s *searcher, j int32, from []int32, without int32) bool {
	// The search can end short of j though there is a way.
	if x.seek(s, j, from, without, x.efc) || x.back(s, j, without) {
		return true
	}
	x.nearest(s, without)
	for h := 0; h < min(len(s.next), 4*x.efc) && s.left > 0; h++ {
		r := s.next[h]
		s.left--
		if x.room(r) {
			x.connect(s, r, 0, []int32{j})
			return true
		}
		if x.widen(s, r, j) {
			return true
		}
	}
	// Another node each time, and another place in its list: where many rows are
	// at one distance, the first nodes are those that all others lead to, and the
	// last link of a list can be the only one to its node.
	for h := 0; h < 64 && s.left > 0; h++ {
		r := s.next[h%len(s.next)]
		nb, _ := x.neighbors(s, r, 0)
		if x.room(r) { // beyond those looked at above
			x.connect(s, r, 0, []int32{j})
			return true
		}
		if k := nb[len(nb)-1-h%len(nb)]; x.spare(s, r, k, without) {
			x.trade(r, k, j)
			return true
		}
	}
	s.left = 0 // here most lists are full and few links to spare: this insert tries no more
	return false
}

// nearest leaves in s.next the nodes that seek found, nearest first, and marks
// them and node without visited.
func (x *Index) nearest(s *searcher, without int32) {
	s.w = sortedNear(s.w, s.res)
	s.nextEpoch()
	if without >= 0 {
		s.visited[without] = s.epoch
	}
	s.next = s.next[:0]
	for _, it := range s.w {
		s.visited[it.id] = s.epoch
		s.next = append(s.next, it.id)
	}
}

// widen adds to s.next the neighbors of r that are not marked, and marks them.
// It returns true if j is a neighbor of r.
func (x *Index) widen(s *searcher, r, j int32) bool {
	nb, _ := x.neighbors(s, r, 0)
	for _, i := range nb {
		if i == j {
			return true
		}
		if s.visited[i] != s.epoch {
			s.visited[i] = s.epoch
			s.next = append(s.next, i)
		}
	}
	return false
}

// spare reports whether r reaches its neighbor k without its link to it, as far
// as a few lists tell. Of node without it takes the links that this is to keep,
// those to the nodes in s.from. No way leads through the node that is being
// inserted, nor is a link to it to spare: without can come to keep its list as
// it is, and then does not link to it.
func (x *Index) spare(s *searcher, r, k, without int32) bool {
	if k == s.fresh {
		return false
	}
	s.nextEpoch()
	s.visited[r] = s.epoch
	if s.fresh >= 0 {
		s.visited[s.fresh] = s.epoch
	}
	s.queue = s.queue[:0]
	nb := x.links(r)
	for h := -1; ; {
		for _, i := range nb {
			if i == k {
				if h >= 0 {
					return true
				}
			} else if s.visited[i] != s.epoch {
				s.visited[i] = s.epoch
				s.queue = append(s.queue, i)
			}
		}
		h++
		if h == len(s.queue) || h == 4*x.efc || s.left <= 0 {
			return false
		}
		s.left--
		if nb = x.links(s.queue[h]); s.queue[h] == without {
			nb = s.from
		}
	}
}

// splice links the new node i, which no node links to yet, from r, whose list
// is full: r's last link goes to i, and i links to where it went. So whoever
// reached a node by that link still does.
func (x *Index) splice(s *searcher, r, i int32) {
	nb, _ := x.neighbors(s, r, 0)
	y := nb[len(nb)-1]
	x.lead(s, i, y)
	x.trade(r, y, i)
}

// lead makes the new node i link to j, in place of its last link if it has no
// room: one is enough for it to reach all.
func (x *Index) lead(s *searcher, i, j int32) {
	switch nb := x.links(i); {
	case slices.Contains(nb, j):
	case x.room(i):
		x.connect(s, i, 0, []int32{j})
	default:
		x.trade(i, nb[len(nb)-1], j)
	}
}

// seek searches layer 0 for j's row from the nodes from, as searchLayer does,
// but never through node without, and ends as soon as a node links to j: then
// it returns true. Otherwise it leaves in s.res the up to ef nearest nodes.
func (x *Index) seek(s *searcher, j int32, from []int32, without int32, ef int) bool {
	q := x.unit(s, x.vec(j))
	s.nextEpoch()
	if without >= 0 {
		s.visited[without] = s.epoch
	}
	s.cand, s.res = s.cand[:0], s.res[:0]
	for nb := from; ; {
		s.next = s.next[:0]
		for _, i := range nb {
			if i == j {
				return true
			}
			if s.visited[i] != s.epoch {
				s.visited[i] = s.epoch
				s.next = append(s.next, i)
			}
		}
		s.left -= len(s.next) // about as much work as so many lists
		for k, dot := range x.dots(s, q, s.next) {
			if it := (item{-dot, s.next[k]}); len(s.res) < ef || it.d < s.res[0].d {
				s.cand = pushNear(s.cand, it)
				if s.res = pushFar(s.res, it); len(s.res) > ef {
					s.res = popFar(s.res)
				}
			}
		}
		if len(s.cand) == 0 || s.cand[0].d > s.res[0].d || s.left <= 0 {
			return false
		}
		nb, _ = x.neighbors(s, s.cand[0].id, 0)
		s.cand = popNear(s.cand)
	}
}

// join makes layer 0 strongly connected over the nodes that in names: it links
// each that the entry point does not reach, and then gives each that does not
// reach the entry point a way there. The walks tell which these are, so a short
// search for a node to link from will do, from neighbors of the node if it can.
func (x *Index) join(s *searcher, in func(int32) bool) {
	s.left = math.MaxInt
	tree := x.tree(x.links)
	for i := range int32(x.n) {
		if tree[i] >= 0 || !in(i) || x.mark(i) == isCopy {
			continue
		}
		s.from = s.from[:0]
		nb, _ := x.neighbors(s, i, 0)
		for _, r := range nb {
			if tree[r] >= 0 {
				s.from = append(s.from, r)
			}
		}
		if len(s.from) == 0 {
			s.from = append(s.from, x.entry)
		}
		walk(tree, x.attach(s, i, s.from, tree), i, x.links)
	}
	sources := x.sources()
	home := x.tree(sources)
	for i := range int32(x.n) {
		if home[i] < 0 && in(i) && x.mark(i) != isCopy {
			walk(home, x.entry, x.attach(s, x.entry, []int32{i}, tree), sources)
		}
	}
}

// attach links to j from a node that the nodes from reach, which do not reach
// j, and returns that node: the nearest one of a few with room, or else the
// first with room or with a link that is not in tree, whose links lead from the
// entry point to every node reached. Full lists hold more links than a tree has,
// so there is one.
func (x *Index) attach(s *searcher, j int32, from []int32, tree []int32) int32 {
	x.seek(s, j, from, -1, x.m0)
	x.nearest(s, -1)
	for _, r := range s.next {
		if x.room(r) {
			x.connect(s, r, 0, []int32{j})
			return r
		}
	}
	for h := 0; ; h++ {
		r := s.next[h]
		if x.room(r) {
			x.connect(s, r, 0, []int32{j})
			return r
		}
		nb, _ := x.neighbors(s, r, 0)
		for k := len(nb) - 1; k >= 0; k-- {
			if tree[nb[k]] != r {
				x.trade(r, nb[k], j)
				return r
			}
		}
		x.widen(s, r, j)
	}
}

// tree returns, for each node that next leads to from the entry point, the node
// that it was come to from, and -1 for the others.
func (x *Index) tree(next func(int32) []int32) []int32 {
	tree := make([]int32, x.n)
	for i := range tree {
		tree[i] = -1
	}
	walk(tree, x.entry, x.entry, next)
	return tree
}

// walk enters in tree, for node i and the nodes that next leads to from it, the
// node that each was come to from, i from from. It leaves those that are there
// already, of which i is none, and what only they lead to.
func walk(tree []int32, from, i int32, next func(int32) []int32) {
	tree[i] = from
	for queue := []int32{i}; len(queue) > 0; {
		n := len(queue) - 1
		i, queue = queue[n], queue[:n]
		for _, j := range next(i) {
			if tree[j] < 0 {
				tree[j] = i
				queue = append(queue, j)
			}
		}
	}
}

// sources returns a function that returns the nodes that link to a node on
// layer 0 now.
func (x *Index) sources() func(int32) []int32 {
	start := make([]int, x.n+1)
	for i := range int32(x.n) {
		for _, j := range x.links(i) {
			start[j+1]++
		}
	}
	for i := range x.n {
		start[i+1] += start[i]
	}
	from, fill := make([]int32, start[x.n]), slices.Clone(start[:x.n])
	for i := range int32(x.n) {
		for _, j := range x.links(i) {
			from[fill[j]] = i
			fill[j]++
		}
	}
	return func(j int32) []int32 { return from[start[j]:start[j+1]] }
}
