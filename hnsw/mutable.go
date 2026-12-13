package hnsw

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/sHyanorn/vecindex/vec"
)

// Mutable is an HNSW graph that takes inserts and deletes after it is made
// (docs/DECISIONS.md D019). It copies each inserted row into the next of a
// fixed number of slots, allocated at once, and maps the caller's labels to
// slots. A delete marks the node as deleted: the node stays in the graph,
// where searches and inserts still go through it, searches do not return
// it, and its slot is not used again.
//
// Inserts and deletes run one at a time and wait for running searches;
// searches run concurrently.
type Mutable struct {
	mu      sync.RWMutex
	x       *Index          // n is the capacity; data is the mutable's own copy
	used    int             // slots 0 to used-1 hold rows
	label   []int32         // per slot, the label its row was inserted with
	slot    map[int32]int32 // per live label, its slot
	deleted []bool          // per slot
	ndel    int             // deleted slots
	s       *searcher       // the writers' scratch space
	keepDel bool            // breaks Search on purpose, for the test that must catch it: deleted nodes are returned
}

// NewMutable returns an empty index of capacity slots for rows of dim
// values. Each slot's level is drawn here, as Build draws node i's, so
// rows inserted in order 0, 1, ... into an index whose capacity is their
// count give Build's graph over them. cfg.Workers is not used: inserts run
// one at a time.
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
		s:       x.newSearcher(),
	}, nil
}

// Insert copies v into the next unused slot under label and links it into
// the graph by Build's algorithm and parameters. It refuses a label that is
// live; a deleted label can be inserted again, into a new slot. It returns
// an error once every slot has been used, deleted ones included.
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
	if m.used == x.n {
		return fmt.Errorf("hnsw: all %d slots are used", x.n)
	}
	i := int32(m.used)
	copy(x.vec(i), v)
	if i == 0 {
		x.entry, x.top = 0, int(x.levels[0]) // as Build starts
	} else {
		x.insert(m.s, i)
	}
	m.used++
	m.label[i] = label
	m.slot[label] = i
	return nil
}

// Delete removes label from the index. Its node stays in the graph, where
// searches and inserts still go through it, and its slot stays used.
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
	return nil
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

// Check verifies the graph over the used slots as Index.Check verifies a
// built graph, so that no link reaches an unused slot; that the unused
// slots hold no links and the slot layout covers them; and that the live
// labels map one to one to the used slots not deleted.
func (m *Mutable) Check() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x := m.x
	if m.used < 0 || m.used > x.n || len(x.data) != x.n*x.dim || len(m.label) != x.n || len(m.deleted) != x.n ||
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
	if err := m.usedGraph().Check(); err != nil {
		return err
	}
	for i := int32(m.used); int(i) < x.n; i++ {
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			if x.list(i, layer)[0] != 0 {
				return fmt.Errorf("hnsw: unused slot %d holds links on layer %d", i, layer)
			}
		}
		if m.deleted[i] {
			return fmt.Errorf("hnsw: unused slot %d is marked deleted", i)
		}
	}
	live, ndel := 0, 0
	for i := range int32(m.used) {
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
