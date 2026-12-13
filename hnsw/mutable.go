package hnsw

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/sHyanorn/vecindex/vec"
)

// Mutable is an HNSW graph that takes inserts and deletes after it is made
// (docs/DECISIONS.md D019). It copies each inserted row into the next of a
// fixed number of slots, allocated at once, and maps the caller's labels to
// slots. A delete marks the node as deleted: the node stays in the graph,
// where searches and inserts still go through it, and searches do not
// return it. Once deleted nodes reach a set share of the graph's nodes, a
// repair relinks their live neighbors and frees their slots, which later
// inserts take (D021).
//
// Inserts, deletes and repairs run one at a time and wait for running
// searches; searches run concurrently.
type Mutable struct {
	mu      sync.RWMutex
	x       *Index          // n is the capacity; data is the mutable's own copy
	used    int             // slots 0 to used-1 hold rows
	label   []int32         // per slot, the label its row was inserted with
	slot    map[int32]int32 // per live label, its slot
	deleted []bool          // per slot
	ndel    int             // deleted slots
	freed   []bool          // per slot: freed by a repair and not used since
	free    []int32         // the freed slots, highest first: Insert takes the last
	share   float64         // Delete repairs once ndel reaches this share of the nodes in the graph; 0 never
	exclude bool            // measurement switch: deleted nodes are kept out of a new node's neighbors
	fill    bool            // measurement switch: a repaired list is filled up to its capacity
	workers int             // goroutines of a repair
	s       *searcher       // the writers' scratch space
	keepDel bool            // breaks Search on purpose, for the test that must catch it: deleted nodes are returned
}

// NewMutable returns an empty index of capacity slots for rows of dim
// values. Each slot's level is drawn here, as Build draws node i's, so
// rows inserted in order 0, 1, ... into an index whose capacity is their
// count give Build's graph over them. Inserts run one at a time; a repair
// runs on cfg.Workers goroutines, with the same result for any number. The
// repair share is 0.1 (SetRepairShare).
func NewMutable(dim, capacity int, cfg Config) (*Mutable, error) {
	if dim <= 0 || capacity <= 0 {
		return nil, fmt.Errorf("hnsw: dimension %d and capacity %d must be positive", dim, capacity)
	}
	if cfg.M < 2 || cfg.EfConstruction < 1 {
		return nil, errors.New("hnsw: M must be at least 2 and EfConstruction at least 1")
	}
	if capacity > math.MaxInt32 || capacity > math.MaxInt/dim {
		return nil, fmt.Errorf("hnsw: %d slots of %d values exceed int32 IDs or int", capacity, dim)
	}
	x := &Index{dim: dim, n: capacity, data: make([]float32, capacity*dim), m: cfg.M, m0: 2 * cfg.M, efc: max(cfg.EfConstruction, cfg.M)}
	x.levels = drawLevels(capacity, cfg.M, cfg.Seed)
	if err := x.allocate(); err != nil {
		return nil, err
	}
	x.pool.New = func() any { return x.newSearcher() }
	return &Mutable{
		x:       x,
		label:   make([]int32, capacity),
		slot:    make(map[int32]int32),
		deleted: make([]bool, capacity),
		freed:   make([]bool, capacity),
		share:   0.1,
		workers: max(1, cfg.Workers),
		s:       x.newSearcher(),
	}, nil
}

// SetRepairShare sets the share of deleted nodes among the nodes in the
// graph, live and deleted, at which Delete repairs the graph; 0 turns
// that off, leaving repairs to Repair and to an Insert that finds no slot.
func (m *Mutable) SetRepairShare(share float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.share = max(0, share)
}

// SetRepairFill is a measurement switch: when on, a repair fills each list
// it selects up to its capacity with the nearest candidates the selection
// left out (HNSW's keepPrunedConnections).
func (m *Mutable) SetRepairFill(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fill = on
}

// SetExcludeDeleted is a measurement switch: when on, an insert keeps
// deleted nodes out of the new node's neighbors, as hnswlib does
// (hnswalg.h lines 235 and 291 at d9b3608), and still goes through them.
func (m *Mutable) SetExcludeDeleted(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.exclude = on
}

// Insert copies v under label into the lowest freed slot, or else the next
// unused one, and links it into the graph by Build's algorithm and
// parameters; the slot keeps the level drawn for it. It refuses a label
// that is live; a deleted label can be inserted again, into another slot.
// With no slot left it repairs the graph if any node is deleted, and
// returns an error if none is.
func (m *Mutable) Insert(label int32, v []float32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	x := m.x
	if len(v) != x.dim {
		return fmt.Errorf("hnsw: row of %d values, index of %d", len(v), x.dim)
	}
	if _, ok := m.slot[label]; ok {
		return fmt.Errorf("hnsw: label %d is already in the index", label)
	}
	if len(m.free) == 0 && m.used == x.n {
		if m.ndel == 0 {
			return fmt.Errorf("hnsw: all %d slots are used", x.n)
		}
		m.repair()
	}
	var i int32
	if n := len(m.free); n > 0 {
		i, m.free = m.free[n-1], m.free[:n-1]
		m.freed[i] = false
	} else {
		i = int32(m.used)
		m.used++
	}
	copy(x.vec(i), v)
	switch {
	case len(m.slot)+m.ndel == 0:
		x.entry, x.top = i, int(x.levels[i]) // as Build starts
	case m.exclude && m.ndel > 0:
		x.insertSkip(m.s, i, func(j int32) bool { return m.deleted[j] })
	default:
		x.insert(m.s, i)
	}
	m.label[i] = label
	m.slot[label] = i
	return nil
}

// Delete removes label from the index. Its node stays in the graph, where
// searches and inserts still go through it, until a repair: Delete runs one
// once deleted nodes reach the repair share of the nodes in the graph.
func (m *Mutable) Delete(label int32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i, ok := m.slot[label]
	if !ok {
		return fmt.Errorf("hnsw: label %d is not in the index", label)
	}
	delete(m.slot, label)
	m.deleted[i] = true
	m.ndel++
	if m.share > 0 && float64(m.ndel) >= m.share*float64(len(m.slot)+m.ndel) {
		m.repair()
	}
	return nil
}

// Repair removes the deleted nodes from the graph now (D021).
func (m *Mutable) Repair() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.repair()
}

// repair is FreshDiskANN's delete consolidation (Singh et al. 2021,
// arXiv:2105.09613, Algorithm 4) on every layer, pruned by Algorithm 4 of
// HNSW: each live node with a deleted neighbor on a layer selects its new
// list there from its live neighbors and its deleted neighbors' live
// neighbors. Every new list is computed from the graph as it stands, then
// all are written, so the result does not depend on the workers. The
// deleted nodes' slots are then freed, and a deleted entry point gives way
// to the lowest live slot of the highest level.
func (m *Mutable) repair() {
	if m.ndel == 0 {
		return
	}
	x := m.x
	type list struct {
		i      int32
		layer  int
		off, n int
	}
	type result struct {
		lists []list
		ids   []int32
	}
	res := make([]result, m.workers)
	var wg sync.WaitGroup
	for w := range res {
		wg.Go(func() {
			r := &res[w]
			var ids []int32
			var cand, sel []item
			for i := int32(w); int(i) < m.used; i += int32(len(res)) {
				if m.deleted[i] || m.freed[i] {
					continue
				}
				for layer := 0; layer <= int(x.levels[i]); layer++ {
					l := x.list(i, layer)
					nb := l[1 : 1+l[0]]
					if !slices.ContainsFunc(nb, func(j int32) bool { return m.deleted[j] }) {
						continue
					}
					ids = ids[:0]
					for _, j := range nb {
						if !m.deleted[j] {
							ids = append(ids, j)
							continue
						}
						dl := x.list(j, layer)
						for _, k := range dl[1 : 1+dl[0]] {
							if k != i && !m.deleted[k] {
								ids = append(ids, k)
							}
						}
					}
					slices.Sort(ids)
					ids = slices.Compact(ids)
					iv := x.vec(i)
					cand = cand[:0]
					for _, j := range ids {
						cand = append(cand, item{-vec.Dot32(iv, x.vec(j)), j})
					}
					slices.SortFunc(cand, cmpItems)
					sel = x.selectNeighbors(cand, x.capacity(layer), sel)
					for _, c := range cand {
						if !m.fill || len(sel) == x.capacity(layer) {
							break
						}
						if !slices.Contains(sel, c) {
							sel = append(sel, c)
						}
					}
					r.lists = append(r.lists, list{i, layer, len(r.ids), len(sel)})
					for _, it := range sel {
						r.ids = append(r.ids, it.id)
					}
				}
			}
		})
	}
	wg.Wait()
	for _, r := range res {
		for _, l := range r.lists {
			dst := x.list(l.i, l.layer)
			dst[0] = int32(l.n)
			copy(dst[1:], r.ids[l.off:l.off+l.n])
			clear(dst[1+l.n:])
		}
	}
	for i := range int32(m.used) {
		if !m.deleted[i] {
			continue
		}
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			clear(x.list(i, layer))
		}
		m.deleted[i], m.freed[i] = false, true
		m.free = append(m.free, i)
	}
	m.ndel = 0
	slices.SortFunc(m.free, func(a, b int32) int { return int(b) - int(a) })
	if m.freed[x.entry] {
		x.entry, x.top = 0, -1
		for i := range int32(m.used) {
			if !m.freed[i] && int(x.levels[i]) > x.top {
				x.entry, x.top = i, int(x.levels[i])
			}
		}
		x.top = max(x.top, 0)
	}
}

// insertSkip is insert, one at a time, with the nodes for which skip
// returns true gone through but kept out of node i's neighbors.
func (x *Index) insertSkip(s *searcher, i int32, skip func(int32) bool) {
	q := x.vec(i)
	level := int(x.levels[i])
	cur := x.greedy(s, q, item{x.dist(q, x.entry), x.entry}, x.top, level)
	s.eps = append(s.eps[:0], cur)
	for layer := min(level, x.top); layer >= 0; layer-- {
		x.searchLayer(s, q, s.eps, x.efc, layer, skip)
		s.w = sortedNear(s.w, s.res)
		s.sel = x.selectNeighbors(s.w, x.m, s.sel)
		s.ids = s.ids[:0]
		for _, e := range s.sel {
			s.ids = append(s.ids, e.id)
		}
		x.connect(s, i, layer, s.ids)
		for _, e := range s.sel {
			x.connect(s, e.id, layer, []int32{i})
		}
		if len(s.w) > 0 {
			s.eps = append(s.eps[:0], s.w...)
		}
	}
	if level > x.top {
		x.entry, x.top = i, level
	}
}

// Search returns the k live labels whose rows have the highest inner
// product with q, best first, ties to the earlier insert. It is
// Index.Search on the graph with the deleted nodes and the nodes whose
// labels skip returns true for merged into one skip function; skip may be
// nil. With no deleted node and a nil skip it passes Index.Search no skip
// function, so on the same graph it searches as Index.Search does. It
// returns nil when no label is live or k <= 0; otherwise it panics if q
// does not have the index's dimension.
func (m *Mutable) Search(q []float32, k, ef int, skip func(label int32) bool) []vec.Hit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.slot) == 0 || k <= 0 {
		return nil
	}
	var drop func(int32) bool
	switch del := m.ndel > 0 && !m.keepDel; {
	case del && skip != nil:
		drop = func(i int32) bool { return m.deleted[i] || skip(m.label[i]) }
	case del:
		drop = func(i int32) bool { return m.deleted[i] }
	case skip != nil:
		drop = func(i int32) bool { return skip(m.label[i]) }
	}
	hits := m.x.Search(q, k, ef, drop)
	for j := range hits {
		hits[j].ID = m.label[hits[j].ID]
	}
	return hits
}

// Len returns the number of live labels.
func (m *Mutable) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.slot)
}

// Deleted returns the number of deleted nodes, which keep their slots.
func (m *Mutable) Deleted() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ndel
}

// Cap returns the number of slots.
func (m *Mutable) Cap() int { return m.x.n }

// Unreachable returns the number of live nodes that a search cannot
// return: those not reached on layer 0 from the entry point, through
// deleted nodes too, which searches go through.
func (m *Mutable) Unreachable() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.slot) == 0 {
		return 0
	}
	n := 0
	for i, ok := range m.usedGraph().Reachable() {
		if !ok && !m.deleted[i] && !m.freed[i] {
			n++
		}
	}
	return n
}

// Check verifies the graph over the used slots as Index.Check verifies a
// built graph, so that no link reaches an unused slot; that unused and
// freed slots hold no links, that no link reaches a freed slot, and that
// the slot layout covers them all; that the entry point is a node of the
// graph's top level; that the free list holds the freed slots; and that
// the live labels map one to one to the used slots neither deleted nor
// freed.
func (m *Mutable) Check() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x := m.x
	if m.used < 0 || m.used > x.n || len(x.data) != x.n*x.dim || len(m.label) != x.n || len(m.deleted) != x.n || len(m.freed) != x.n ||
		len(x.levels) != x.n || len(x.links0) != x.n*(1+x.m0) || len(x.upperOff) != x.n {
		return errors.New("hnsw: array sizes do not match the capacity")
	}
	off := 0
	for i, l := range x.levels {
		want := int32(-1)
		if l > 0 {
			want = int32(off)
			off += int(l) * (1 + x.m)
		}
		if l > maxLevel || x.upperOff[i] != want {
			return fmt.Errorf("hnsw: slot %d: level %d or upper offset %d is wrong", i, l, x.upperOff[i])
		}
	}
	if len(x.upper) != off {
		return errors.New("hnsw: upper layer array size does not match the levels")
	}
	// Index.Check wants the entry point on the highest level of the used
	// slots, which a freed slot can hold alone: it checks a view whose entry
	// point is such a slot, and m's entry point is checked below.
	g := m.usedGraph()
	if m.used > 0 {
		g.top = int(slices.Max(g.levels))
		g.entry = int32(slices.Index(g.levels, uint8(g.top)))
	}
	if err := g.Check(); err != nil {
		return err
	}
	for i := int32(m.used); int(i) < x.n; i++ {
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			if x.list(i, layer)[0] != 0 {
				return fmt.Errorf("hnsw: unused slot %d holds links on layer %d", i, layer)
			}
		}
		if m.deleted[i] || m.freed[i] {
			return fmt.Errorf("hnsw: unused slot %d is marked deleted or freed", i)
		}
	}
	live, ndel, nfreed, top := 0, 0, 0, -1
	for i := range int32(m.used) {
		if m.freed[i] {
			nfreed++
			if m.deleted[i] {
				return fmt.Errorf("hnsw: freed slot %d is marked deleted", i)
			}
			for layer := 0; layer <= int(x.levels[i]); layer++ {
				if x.list(i, layer)[0] != 0 {
					return fmt.Errorf("hnsw: freed slot %d holds links on layer %d", i, layer)
				}
			}
			continue
		}
		top = max(top, int(x.levels[i]))
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			l := x.list(i, layer)
			if j := slices.IndexFunc(l[1:1+l[0]], func(j int32) bool { return m.freed[j] }); j >= 0 {
				return fmt.Errorf("hnsw: slot %d links to freed slot %d on layer %d", i, l[1+j], layer)
			}
		}
		if m.deleted[i] {
			ndel++
			continue
		}
		live++
		if s, ok := m.slot[m.label[i]]; !ok || s != i {
			return fmt.Errorf("hnsw: live slot %d has label %d, which maps to slot %d (%v)", i, m.label[i], s, ok)
		}
	}
	if live != len(m.slot) || ndel != m.ndel {
		return fmt.Errorf("hnsw: %d live and %d deleted slots, %d labels and %d deletes recorded", live, ndel, len(m.slot), m.ndel)
	}
	if live+ndel > 0 && (int(x.entry) >= m.used || m.freed[x.entry] || int(x.levels[x.entry]) != top || x.top != top) {
		return fmt.Errorf("hnsw: entry point %d at level %d is not a node of the graph's top level %d", x.entry, x.top, top)
	}
	if nfreed != len(m.free) || !slices.IsSortedFunc(m.free, func(a, b int32) int { return int(b) - int(a) }) {
		return errors.New("hnsw: the free list does not hold the freed slots, highest first")
	}
	for k, i := range m.free {
		if i < 0 || int(i) >= m.used || !m.freed[i] || (k > 0 && m.free[k-1] == i) {
			return fmt.Errorf("hnsw: free list entry %d is not a freed slot", i)
		}
	}
	return nil
}

// usedGraph returns the graph over the used slots as an Index sharing m's
// arrays, for Index.Check, Reachable and StronglyConnected. Slots are laid
// out in order, so the used slots' upper lists end where the first unused
// slot with any begins.
func (m *Mutable) usedGraph() *Index {
	x := m.x
	end := len(x.upper)
	for _, o := range x.upperOff[m.used:] {
		if o >= 0 {
			end = int(o)
			break
		}
	}
	return &Index{
		dim: x.dim, n: m.used, data: x.data[:m.used*x.dim], m: x.m, m0: x.m0, efc: x.efc,
		levels: x.levels[:m.used], links0: x.links0[:m.used*(1+x.m0)], upperOff: x.upperOff[:m.used], upper: x.upper[:end],
		entry: x.entry, top: x.top,
	}
}
