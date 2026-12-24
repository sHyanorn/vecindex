package hnsw

import "slices"

// A row that no link leads to is lost to every search. Pruning drops a link
// from e to j since e keeps a node closer to j, or 2M nodes closer to e, and
// asks for no other link to j. So a list on layer 0 gives up a link only if
// the node can still be reached from there, and otherwise a node nearby links
// to it (D054). Each insert keeps layer 0 strongly connected this way: no node
// leaves the reach of another. A build on several goroutines and a repair do
// not look out for it, and join mends what they leave.

// links returns node i's links on layer 0.
func (x *Index) links(i int32) []int32 {
	l := x.list(i, 0)
	return l[1 : 1+l[0]]
}

// detour is called before e's list on layer 0 changes from nb to s.ovSel. It
// makes sure that e still reaches each node that this drops. Most often a kept
// neighbor links to it, or back finds a way from one or from what one links to.
// hold sees to the others. The lists are asked for before they are read, which
// halves the time.
func (x *Index) detour(s *searcher, e int32, nb []int32) {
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
		x.hold(s, j, s.from, e, x.efc)
	}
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
	for h := 0; h < len(s.next) && h < x.m0; h++ {
		for _, i := range x.links(s.next[h]) {
			prefetch(x.list(i, 0))
		}
		for _, i := range x.links(s.next[h]) {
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
// than those of node without, if that is not -1. Unless seek comes past j, the
// nearest node that it finds whose list has room links to j. If all of them are
// full, as among more nearly equal rows than it finds, the first with room that
// their links lead to does, and if there is none one of them gives up a link
// that it can do without. hold returns the node that links to j now, or -1.
func (x *Index) hold(s *searcher, j int32, from []int32, without int32, ef int) int32 {
	// The search can end short of j though there is a way.
	if x.seek(s, j, from, without, ef) || x.back(s, j, without) {
		return -1
	}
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
	for h := 0; h < len(s.next); h++ {
		r := s.next[h]
		if l := x.list(r, 0); int(l[0]) < x.m0-1 || int(l[0]) < x.m0 && l[x.m0] != hasCopies {
			x.connect(s, r, 0, []int32{j})
			return r
		}
		nb, _ := x.neighbors(s, r, 0)
		for _, i := range nb {
			if i == j {
				return -1
			}
			if s.visited[i] != s.epoch {
				s.visited[i] = s.epoch
				s.next = append(s.next, i)
			}
		}
	}
	// No list has room. A node that links to two of which one links to the other
	// reaches both by the link to that one.
	for _, r := range s.next {
		nb, _ := x.neighbors(s, r, 0)
		for k := len(nb) - 1; k >= 0; k-- {
			if slices.ContainsFunc(nb, func(i int32) bool { return i != without && slices.Contains(x.links(i), nb[k]) }) {
				x.open(r, 0)
				x.set(nb, k, j)
				x.shut(r)
				return r
			}
		}
	}
	return -1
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
		for k, dot := range x.dots(s, q, s.next) {
			if it := (item{-dot, s.next[k]}); len(s.res) < ef || it.d < s.res[0].d {
				s.cand = pushNear(s.cand, it)
				if s.res = pushFar(s.res, it); len(s.res) > ef {
					s.res = popFar(s.res)
				}
			}
		}
		if len(s.cand) == 0 || s.cand[0].d > s.res[0].d {
			return false
		}
		nb, _ = x.neighbors(s, s.cand[0].id, 0)
		s.cand = popNear(s.cand)
	}
}

// join makes layer 0 strongly connected over the nodes that in names: it links
// each that the entry point does not reach, and then gives each that does not
// reach the entry point a way there. The walks tell which these are, so a short
// search for a node with room will do, from neighbors of the node if it can.
func (x *Index) join(s *searcher, in func(int32) bool) {
	seen := make([]bool, x.n)
	walk(seen, x.entry, x.links)
	for i := range int32(x.n) {
		if seen[i] || !in(i) || x.mark(i) == isCopy {
			continue
		}
		s.from = s.from[:0]
		nb, _ := x.neighbors(s, i, 0)
		for _, r := range nb {
			if seen[r] {
				s.from = append(s.from, r)
			}
		}
		if len(s.from) == 0 {
			s.from = append(s.from, x.entry)
		}
		if x.hold(s, i, s.from, -1, x.m0) >= 0 {
			walk(seen, i, x.links)
		}
	}
	clear(seen)
	sources := x.sources()
	walk(seen, x.entry, sources)
	for i := range int32(x.n) {
		if !seen[i] && in(i) && x.mark(i) != isCopy {
			if r := x.hold(s, x.entry, []int32{i}, -1, x.m0); r >= 0 {
				walk(seen, r, sources)
			}
		}
	}
}

// walk marks in seen node i and the nodes that next leads to from it, but for
// those marked already and what only they lead to.
func walk(seen []bool, i int32, next func(int32) []int32) {
	if seen[i] {
		return
	}
	seen[i] = true
	for queue := []int32{i}; len(queue) > 0; {
		n := len(queue) - 1
		i, queue = queue[n], queue[:n]
		for _, j := range next(i) {
			if !seen[j] {
				seen[j] = true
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
