package hnsw

import (
	"errors"
	"math"
	"math/bits"
	"slices"
)

// Rows that are equal to the metric would link only to each other: none is
// closer to another than 0, so Algorithm 4 keeps them all, and no link leads
// out (D036). So one of them stands in the graph for all, and the others,
// its copies, are strung to it on layer 0: its first link goes to a copy,
// and a copy links to the node it copies and to the next copy. No other list
// holds a copy. The last slot of the list of either says so; a list without
// a mark holds a node or 0 there, or anything 0 or above.
const (
	hasCopies = -1 // the first link goes to a copy
	isCopy    = -2 // the links go to the node it copies and, unless it is the last, to the next copy
)

// mark returns the last slot of node i's list on layer 0.
func (x *Index) mark(i int32) int32 { return x.list(i, 0)[x.m0] }

// seeCopies sets x.chained for the graph of a file.
func (x *Index) seeCopies() {
	for i := range int32(x.n) {
		if x.mark(i) == hasCopies {
			x.chained.Store(true)
			return
		}
	}
}

// equal reports whether rows i and j are equal to the metric: in every value,
// 0 and -0 alike, or for Cosine in the values scaled to unit length, but for
// their rounding.
func (x *Index) equal(i, j int32) bool {
	if x.bytes {
		return x.byteEqual(i, j)
	}
	a, b := x.vec(i), x.vec(j)
	if x.metric != Cosine {
		return slices.Equal(a, b)
	}
	for k := range a {
		u, v := float64(a[k])*float64(x.inv[i]), float64(b[k])*float64(x.inv[j])
		if !(math.Abs(u-v) <= 5e-7*math.Abs(u)) {
			return false
		}
	}
	return true
}

// table finds nodes by their rows: per bucket of hashes its first node, and
// per node the next one of its bucket, each plus 1, so that 0 is none, and the
// hash, so that a larger table is made without the rows (D079).
type table struct {
	first, next []int32
	hash        []uint32
}

// bucket returns the bucket of node i by its hash: the top bits.
func (t *table) bucket(i int32) *int32 {
	return &t.first[t.hash[i]>>(32-bits.TrailingZeros(uint(len(t.first))))]
}

// newTable makes the table that find reads, empty.
func (x *Index) newTable() {
	x.rows = &table{make([]int32, 1<<bits.Len(uint(x.n))), make([]int32, x.n), make([]uint32, x.n)}
}

// bucket returns the bucket of row i, the same for equal rows, by the top half of
// a hash, which each value reaches by the multiplications. For Cosine it
// takes the values scaled to unit length in steps of 1/4096: rows that differ
// in length rarely lie on two sides of a step, and are then not found equal.
func (x *Index) bucket(i int32) *int32 {
	var h uint64
	row := x.vec(i)
	if x.bytes {
		h, row = byteHash(row, x.metric), nil // and no value is left for the loop
	}
	for _, v := range row {
		b := math.Float32bits(v + 0) // makes 0 of -0
		if x.metric == Cosine {
			b = uint32(int32(v * x.inv[i] * 4096))
		}
		h = (h ^ uint64(b)) * 0x9e3779b97f4a7c15
	}
	x.rows.hash[i] = uint32(h >> 32)
	return x.rows.bucket(i)
}

// add enters node i in its bucket.
func (x *Index) add(bucket *int32, i int32) {
	x.rows.next[i], *bucket = *bucket, i+1
}

// remove takes node i out.
func (x *Index) remove(i int32) {
	p := x.rows.bucket(i)
	for *p != i+1 {
		p = &x.rows.next[*p-1]
	}
	*p = x.rows.next[i]
}

// find looks in the bucket of i for nodes with its row. i is not there. node is
// one that i can be a copy of: it is not marked in deleted, lives on as many
// layers as i or more, and on the most of these. gone is one of two or more
// marked in deleted, and lives on more layers than each node that is not. Nodes that
// a repair is taking out do not count.
// Either is -1 if there is none. Equal numbers of layers go to the lower
// node, so that the graph alone decides.
func (x *Index) find(bucket *int32, i int32, deleted []int32) (node, gone int32) {
	node, gone = -1, -1
	if x.mut.unchained {
		return node, gone
	}
	n := 0
	for j := *bucket - 1; j >= 0; j = x.rows.next[j] - 1 {
		if x.out != nil && x.out(j) || !x.equal(i, j) {
			continue
		}
		best := &node
		if deleted != nil && deleted[j] != 0 {
			best = &gone
			n++
		}
		if *best < 0 || x.levels[j] > x.levels[*best] || x.levels[j] == x.levels[*best] && j < *best {
			*best = j
		}
	}
	if n < 2 || node >= 0 && x.levels[gone] <= x.levels[node] {
		gone = -1
	}
	if node >= 0 && x.levels[node] < x.levels[i] {
		node = -1
	}
	return node, gone
}

// chain makes i, a node without links that is equal to r, the first copy of
// r. If r's list is full it selects again, for the copy and the mark take two
// of its slots.
func (x *Index) chain(s *searcher, r, i int32) {
	if x.locks != nil {
		x.locks[r].Lock()
		defer x.locks[r].Unlock()
	}
	if x.vers != nil {
		x.vers[r].Add(1)
		defer x.vers[r].Add(1)
	}
	x.chained.Store(true) // before a search can read the mark
	l, c := x.list(r, 0), x.list(i, 0)
	x.set(c, 0, 1)
	x.set(c, 1, r)
	x.set(c, x.m0, isCopy)
	if l[x.m0] == hasCopies {
		x.set(c, 0, 2)
		x.set(c, 2, l[1])
	} else {
		if int(l[0]) > x.m0-2 {
			s.whole, s.gone = x.tracks(), s.gone[:0]
			x.relink(s, r, 0, nil, x.m0-2)
			x.settle(s, true)
		}
		for k := int(l[0]); k > 0; k-- {
			x.set(l, 1+k, l[k])
		}
		x.set(l, 0, l[0]+1)
		x.set(l, x.m0, hasCopies)
	}
	if x.midWrite != nil {
		x.midWrite(r, 0)
	}
	x.set(l, 1, i)
}

// unchain takes the first copy out of r's chain and returns it, or returns -1
// if r has none. No search may run.
func (x *Index) unchain(r int32) int32 {
	l := x.list(r, 0)
	if l[x.m0] != hasCopies {
		return -1
	}
	i := l[1]
	if c := x.list(i, 0); c[0] == 2 {
		l[1] = c[2]
	} else {
		copy(l[1:l[0]], l[2:1+l[0]])
		l[0]--
		l[x.m0] = 0
	}
	clear(x.list(i, 0))
	return i
}

// after returns the first row after node i in its chain that skip does not
// leave out, or -1. A search never goes through copies itself: however many
// there are, it finds the other nodes as without them.
func (x *Index) after(s *searcher, i int32, skip func(int32) bool) int32 {
	for {
		if _, i = x.neighbors(s, i, 0); i < 0 || skip == nil || !skip(i) {
			return i
		}
	}
}

// addCopies leaves in s.res, the results of a search of layer 0, the k
// nearest of them and of the rows after each in its chain. Up to ef of these
// count, so that ties go to the lower ID among as many.
func (x *Index) addCopies(s *searcher, dist func(int32) float32, k, ef int, skip func(int32) bool) {
	s.w = append(s.w[:0], s.res...)
	for len(s.res) > k {
		s.res = popFar(s.res)
	}
	// Beside the k, the nodes as near as the last of them: a copy can have a lower ID than it
	s.w = slices.DeleteFunc(s.w, func(it item) bool { return it.d > s.res[0].d })
	slices.SortFunc(s.w, cmpItems)
	for _, it := range s.w {
		for n := 0; n < ef && (len(s.res) < k || it.d <= s.res[0].d); n++ {
			if it.id = x.after(s, it.id, skip); it.id < 0 {
				break
			}
			it.d = dist(it.id)
			if s.res = pushFar(s.res, it); len(s.res) > k {
				s.res = popFar(s.res)
			}
		}
	}
}

// errCopies is Check's error for marks that no version from v0.10.0 on leaves.
var errCopies = errors.New("hnsw: the copies of equal rows are not in chains")

// checkCopies verifies that each copy is in one chain, whose nodes are marked
// as copies of the node it starts from, holds no other links, is linked to
// from nowhere else, and is not the entry point.
func (x *Index) checkCopies() error {
	if x.n > 0 && x.mark(x.entry) == isCopy {
		return errCopies
	}
	copies, chains, seen := 0, 0, make([]bool, x.n)
	for i := range int32(x.n) {
		k := x.mark(i)
		for layer := 1; layer <= int(x.levels[i]); layer++ {
			if l := x.list(i, layer); l[x.m] < 0 || k == isCopy && l[0] != 0 {
				return errCopies
			}
		}
		switch {
		case k == isCopy:
			copies++
		case k == hasCopies:
			chains++
			if n := x.list(i, 0)[0]; n < 1 || int(n) >= x.m0 {
				return errCopies
			}
			for j := x.list(i, 0)[1]; ; {
				c := x.list(j, 0)
				if c[x.m0] != isCopy || seen[j] || c[0] < 1 || c[0] > 2 || c[1] != i || x.levels[j] > x.levels[i] {
					return errCopies
				}
				seen[j] = true
				copies--
				if c[0] == 1 {
					break
				}
				j = c[2]
			}
		case k < 0:
			return errCopies
		}
	}
	if copies != 0 {
		return errCopies
	}
	if chains == 0 {
		return nil
	}
	for i := range int32(x.n) {
		for layer := 0; layer <= int(x.levels[i]) && !seen[i]; layer++ {
			l := x.list(i, layer)
			for k, j := range l[1 : 1+l[0]] {
				if seen[j] && !(layer == 0 && k == 0 && l[x.m0] == hasCopies) {
					return errCopies
				}
			}
		}
	}
	return nil
}
