package hnsw

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/vec"
)

// Mutable is an HNSW graph that takes inserts and deletes after it is made
// (docs/DECISIONS.md D019). It copies each inserted row into the next of
// its slots, allocated at once and raised by Grow (D032), and maps the
// caller's labels to slots. A delete marks the node as deleted: the node
// stays in the graph, where searches and inserts still go through it, and
// searches do not return it. Once deleted nodes reach a set share of the
// graph's nodes, a repair relinks their live neighbors and frees their
// slots, which later inserts take (D021).
//
// Inserts, deletes, repairs and Grow run one at a time. Searches, saves and
// the methods that read the index run concurrently with each other, and
// with a Grow until it swaps in its new arrays. All of them but a save, Check
// and Unreachable also run with an insert, a delete and a part of a repair,
// which those three wait for. That swap, an insert whose row becomes the entry
// point, a delete of a row that has copies and, a few times, a repair wait for
// running readers and hold new ones. An insert or a repair changes a
// node's lists between two increments of the node's version, and a search
// copies a list again until it reads the same even version before and
// after the copy.
type Mutable struct {
	// wmu is held by the writers: Insert, which is InsertAll for one row,
	// InsertAll, Delete, Repair, SetRepairShare and Grow. Keeping them to one at a time makes the versions of the
	// graph's lists sound.
	wmu sync.Mutex
	// lmu is held by Insert, Delete and the parts of a repair, and read-held by
	// WriteTo's copy, Check and Unreachable, which read the whole graph. It is
	// taken after wmu and before mu.
	lmu sync.RWMutex
	// mu is held by a writer to change the fields below, and read-held by
	// Search, SearchFiltered, WriteTo's copy, Vector, Labels, Len,
	// Deleted, Cap, Dim, Metric, Unreachable and Check. Insert holds it
	// only for a row that becomes the entry point: otherwise it changes
	// used, free, freed, its slot's row and label and the graph's lists
	// holding lmu, and slot holding smu. Delete and the parts of a repair do
	// without it in the same way, where they can.
	mu sync.RWMutex
	// smu is held by Insert and Delete to change slot, and read-held by
	// the methods that read slot without lmu. It is taken after mu.
	smu sync.RWMutex
	// rmu is held to change a row, and by WriteTo to read rows once it has
	// released the locks above, and guards saves. It is taken last.
	rmu   sync.Mutex
	saves []*rowSave

	x       *Index          // n is the capacity; data is the mutable's own copy; its slots 0 to used-1 hold rows
	label   []int32         // per slot, the label its row was inserted with
	slot    map[int32]int32 // per live label, its slot
	deleted []int32         // per slot: 0, or turn when its row was deleted
	turn    int32           // 1 or 2, the other one from each round of the repair on, which takes out the nodes with the one before (doomed)
	ndel    atomic.Int64    // deleted slots
	freed   []bool          // per slot: freed by a repair and not used since
	free    []int32         // the freed slots, highest first: Insert takes the last
	share   float64         // Delete begins a repair once ndel reaches this share of the nodes in the graph; 0 never
	round   round           // of the repair
	workers int             // goroutines of InsertAll and of a repair
	seed    uint64          // Config.Seed, from which Grow draws the new slots' levels; 0 for ReadMutable's
	s       *searcher       // the writers' scratch space
	keepDel bool            // breaks Search on purpose, for the test that must catch it: deleted nodes are returned

	beforeWrite func() // called by Repair between making the new ring and swapping it in, for the tests that park one there and time the swap
	beforeLink  func() // called by an insert between making its label live and linking its row, for the test that parks one there
}

// NewMutable returns an empty index of capacity slots for rows of dim
// values. Each slot's level is drawn here, as Build draws node i's, so
// rows inserted in order 0, 1, ... by Insert into an index whose capacity is
// their count give Build's graph over them. InsertAll and a repair run on
// cfg.Workers goroutines, with the same result for any number. The repair
// share is 0.1 (SetRepairShare).
func NewMutable(dim, capacity int, cfg Config) (*Mutable, error) {
	if err := checkSlots(int64(dim), int64(capacity)); err != nil {
		return nil, err
	}
	if err := cfg.check(dim); err != nil {
		return nil, err
	}
	return newMutable(dim, drawLevels(capacity, cfg.M, cfg.Seed), cfg)
}

// newMutable returns an empty index of a slot per level.
func newMutable(dim int, levels []uint8, cfg Config) (*Mutable, error) {
	capacity := len(levels)
	x := &Index{dim: dim, n: capacity, m: cfg.M, m0: 2 * cfg.M, efc: max(cfg.EfConstruction, cfg.M), levels: levels, metric: cfg.Metric, bytes: cfg.Bytes}
	x.data = make([]float32, capacity*x.width())
	if err := x.allocate(); err != nil {
		return nil, err
	}
	if err := x.invert(0); err != nil {
		return nil, err
	}
	x.pool.New = func() any { return x.newSearcher() }
	x.vers = make([]atomic.Uint32, capacity)
	x.next = make([]int32, capacity)
	for i := range x.next {
		x.next[i] = int32(i)
	}
	s := x.newSearcher()
	s.writer = true
	return &Mutable{
		x:       x,
		label:   make([]int32, capacity),
		slot:    make(map[int32]int32),
		deleted: make([]int32, capacity),
		turn:    1,
		freed:   make([]bool, capacity),
		share:   0.1,
		workers: max(1, cfg.Workers),
		seed:    cfg.Seed,
		s:       s,
	}, nil
}

// NewMutableFrom returns an index of capacity slots that holds x's graph
// and a copy of its rows, row i under label i, so that a built index takes
// inserts and deletes without inserting its rows again (D031). cfg is the
// Config x was built with: its M, EfConstruction, Metric and Bytes must be x's.
// The slots from x.Len() on get the levels NewMutable draws for them from
// cfg.Seed, and InsertAll and a repair run on cfg.Workers goroutines, so for an index
// built on one goroutine the result is NewMutable(x.Dim(), capacity, cfg)
// after inserting x's rows in order. The Mutable owns its memory: x stays
// valid, and may be a View of a mapped file. A capacity below x.Len() is an
// error, and so is a row with a NaN or infinite value, which Read and View
// accept.
func NewMutableFrom(x *Index, capacity int, cfg Config) (*Mutable, error) {
	if capacity < x.n {
		return nil, fmt.Errorf("hnsw: capacity %d is below the index's %d rows", capacity, x.n)
	}
	if err := checkSlots(int64(x.dim), int64(capacity)); err != nil {
		return nil, err
	}
	if cfg.M != x.m || x.m0 != 2*cfg.M || max(cfg.EfConstruction, cfg.M) != x.efc || cfg.Metric != x.metric {
		return nil, fmt.Errorf("hnsw: config of M %d, efConstruction %d and metric %d; the index has M %d, Mmax0 %d, efConstruction %d and metric %d",
			cfg.M, max(cfg.EfConstruction, cfg.M), cfg.Metric, x.m, x.m0, x.efc, x.metric)
	}
	if cfg.Bytes != x.bytes {
		return nil, fmt.Errorf("hnsw: config with Bytes %v, for an index built with %v", cfg.Bytes, x.bytes)
	}
	if !x.bytes { // Build and View have checked coded rows
		if err := checkRows(x.data, x.dim); err != nil {
			return nil, err
		}
	}
	levels := drawLevels(capacity, cfg.M, cfg.Seed)
	copy(levels, x.levels)
	m, err := newMutable(x.dim, levels, cfg)
	if err != nil {
		return nil, err
	}
	y := m.x
	y.take(x)
	y.used.Store(int64(x.n))
	m.slot = make(map[int32]int32, x.n)
	for i := range int32(x.n) {
		m.label[i] = i
		m.slot[i] = i
	}
	if x.next != nil {
		return m, nil
	}
	for i, last := int32(0), x.entry; int(i) < x.n; i++ { // in any order, since the lists suffice
		if i != x.entry && x.mark(i) != isCopy {
			y.enter(i, last, false)
			last = i
		}
	}
	return m, nil
}

// take copies the rows, the lists and the ring of x into the first nodes of y, which
// has x's levels for them. allocate lays out the upper lists in the order of the
// nodes, so x's are a prefix.
func (y *Index) take(x *Index) {
	copy(y.data, x.data)
	copy(y.inv, x.inv)
	copy(y.links0, x.links0)
	copy(y.upper, x.upper)
	copy(y.next, x.next)
	y.entry, y.top = x.entry, x.top
	y.chained.Store(x.chained.Load())
	y.cut.Store(x.cut.Load())
}

// checkSlots checks a Mutable's dimension and capacity.
func checkSlots(dim, capacity int64) error {
	if dim <= 0 || capacity <= 0 {
		return fmt.Errorf("hnsw: dimension %d and capacity %d must be positive", dim, capacity)
	}
	if capacity > math.MaxInt32 || capacity > math.MaxInt/dim {
		return fmt.Errorf("hnsw: %d slots of %d values exceed int32 IDs or int", capacity, dim)
	}
	return nil
}

// Grow moves the index to capacity slots, keeping every slot's row, links,
// label and state. Each new slot gets the level NewMutable draws for it
// with capacity slots from cfg.Seed, so the index grown equals the one
// NewMutable(dim, capacity, cfg) gives that ran the same inserts, deletes
// and repairs, including a repair that an insert into the full index ran
// (D032). An index from ReadMutable, whose file does not record the seed,
// draws them as with Seed 0. Grow copies the index into larger arrays while
// searches and saves run and inserts, deletes and repairs wait, and takes
// the write lock only to swap them in. A capacity that is not above Cap(),
// or whose slots exceed int32 IDs or int, is an error.
func (m *Mutable) Grow(capacity int) error {
	m.wmu.Lock()
	defer m.wmu.Unlock()
	x := m.x
	if capacity <= x.n {
		return fmt.Errorf("hnsw: capacity %d is not above the index's %d slots", capacity, x.n)
	}
	if err := checkSlots(int64(x.dim), int64(capacity)); err != nil {
		return err
	}
	levels := drawLevels(capacity, x.m, m.seed)
	copy(levels, x.levels)
	g, err := newMutable(x.dim, levels, Config{M: x.m, EfConstruction: x.efc, Metric: x.metric, Bytes: x.bytes})
	if err != nil {
		return err
	}
	y := g.x
	y.take(x)
	y.used.Store(x.used.Load())
	y.mut, y.out, y.spare, y.proving = x.mut, x.out, x.spare, x.proving
	copy(g.label, m.label)
	copy(g.deleted, m.deleted)
	copy(g.freed, m.freed)
	if x.rows != nil {
		y.newTable()
		copy(y.rows.hash, x.rows.hash)
		for i := range int32(m.used()) {
			if !m.freed[i] && y.mark(i) != isCopy {
				y.add(y.rows.bucket(i), i)
			}
		}
	}
	if w := m.round.walk; w != nil {
		w.low = append(w.low, make([]int32, capacity-x.n)...)
	}
	m.mu.Lock()
	m.x, m.s, m.label, m.deleted, m.freed = y, g.s, g.label, g.deleted, g.freed
	m.mu.Unlock()
	return nil
}

// SetRepairShare sets the share of deleted nodes among the nodes in the
// graph, live and deleted, at which Delete begins a repair, which the deletes
// after it go on with; 0 turns that off, leaving repairs to Repair and to an
// Insert that finds no slot.
func (m *Mutable) SetRepairShare(share float64) {
	m.wmu.Lock()
	defer m.wmu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.share = max(0, share)
}

// Insert copies v under label into the lowest freed slot, or else the next
// unused one, and links it into the graph by Build's algorithm and
// parameters; the slot keeps the level drawn for it. A row in a freed slot
// selects up to 2M neighbors on layer 0, where Build selects M (D021). It
// refuses a row with a NaN or infinite value or, under Cosine, of a length
// the metric does not take, and a label that is live, and changes nothing
// then; a deleted label can be inserted again, into another slot. A row equal
// to one in the graph becomes a copy of it, which takes a slot but no search,
// unless the slot's level is higher (D036).
// With no slot left it repairs the graph if any node is deleted, and
// returns an error if none is.
// Searches and the methods that read labels and rows run while Insert
// takes the slot and links the row: they find the label once its row is
// copied, and may or may not reach its node through the graph until Insert
// returns, each list as it was before or after the insert changed it. The
// first row and a row whose level is above the graph's top level become
// the entry point, and searches wait while Insert links them. A save,
// Check and Unreachable wait for the whole insert.
func (m *Mutable) Insert(label int32, v []float32) error {
	return m.InsertAll([]int32{label}, v)
}

// roundRows is how many rows at most InsertAll finds neighbors for at once. It
// decides the graph and the places on the ring, so it does not depend on the machine.
const roundRows = 128

// InsertAll inserts the rows of rows, one per label and Dim values each, as
// Insert does one after the other, on the goroutines that Config.Workers or
// ReadMutable was given. The graph is the same for any number of them, and
// about as good as Insert's, but not the same (D067).
//
// If Insert would refuse one of the rows, for itself, for its label or because
// no slot is left for it, InsertAll returns the error of the first such row
// before it has changed anything: none of the rows is in the index then.
//
// It takes the rows in rounds of up to 128: those of a round look for neighbors
// while the graph stays as it is, and are then linked one after the other. Searches
// run all the while, as beside Insert, and find a row once it is linked. A save,
// Check and Unreachable wait for a round, and see the rows of the rounds before.
func (m *Mutable) InsertAll(labels []int32, rows []float32) error {
	m.wmu.Lock()
	defer m.wmu.Unlock()
	dim := m.x.dim
	if len(rows) != len(labels)*dim {
		return fmt.Errorf("hnsw: %d values for %d rows of %d", len(rows), len(labels), dim)
	}
	seen := make(map[int32]bool, len(labels))
	for k, label := range labels {
		v := rows[k*dim:][:dim]
		if j := nonFinite(v); j >= 0 {
			return fmt.Errorf("hnsw: label %d, dimension %d is %v", label, j, v[j])
		}
		if m.x.metric == Cosine {
			if _, err := inverseLength(v); err != nil {
				return fmt.Errorf("hnsw: label %d %w", label, err)
			}
		}
		if _, ok := m.slot[label]; ok || seen[label] {
			return fmt.Errorf("hnsw: label %d is already in the index", label)
		}
		// Each row takes a slot or the node of a deleted row, whose slot a repair would free.
		if k == len(m.free)+m.x.n-m.used()+int(m.ndel.Load()) {
			return fmt.Errorf("hnsw: all %d slots are used", m.x.n)
		}
		seen[label] = true
	}
	for len(labels) > 0 {
		if len(m.free) == 0 && m.used() == m.x.n {
			m.repair()
		}
		n := m.insertRound(labels[:min(roundRows, len(labels))], rows)
		labels, rows = labels[n:], rows[n*dim:]
	}
	return nil
}

// joining is a row of a round: its slot, the node that it becomes a copy of or -1,
// what seek takes for it, before being the nodes of the rows before it in the
// round, what that leaves, the spots on the ring to choose from, and the nodes of before
// with their distances.
type joining struct {
	slot, node int32
	sel0       int
	before     []int32
	back       []int32
	spots      []spot
	near       []item
}

// insertRound inserts the first rows of rows under labels and returns how many: up
// to one that finds no slot or that becomes the entry point. The caller holds wmu
// and has checked the rows.
func (m *Mutable) insertRound(labels []int32, rows []float32) (n int) {
	m.lmu.Lock()
	defer m.lmu.Unlock()
	x := m.x
	m.makeTable()
	first, entry := m.live()+int(m.ndel.Load()) == 0, false
	var round []joining
	var nodes []int32
	for ; n < len(labels) && !entry; n++ {
		r := joining{slot: int32(m.used()), sel0: x.m, before: nodes}
		if k := len(m.free); k > 0 {
			r.slot = m.free[k-1]
		} else if m.used() == x.n {
			break
		}
		i := r.slot
		entry = first || int(x.levels[i]) > x.top
		// No list links to slot i yet: a search reads its row and label after
		// reading a link to it, or its slot under smu.
		m.setRow(i, x.kept(m.s, rows[n*x.dim:][:x.dim]))
		if x.inv != nil {
			x.inv[i], _ = inverseLength(x.vec(i))
		}
		m.label[i] = labels[n]
		bucket := x.bucket(i)
		node, gone := x.find(bucket, i, m.deleted)
		// Deleted nodes with one row, as inserting and deleting it again and again
		// leaves behind, would link only to each other: the row takes the node of
		// one of them instead of a slot. It does so from the second on. The
		// recall published for rows deleted and inserted again (D021) is that of a
		// row linked beside its one deleted node.
		if node < 0 && gone >= 0 {
			m.mu.Lock()
			m.move(i, gone)
			m.deleted[gone] = 0
			m.ndel.Add(-1)
			m.mu.Unlock()
			entry = false
			continue
		}
		k := len(m.free)
		if k > 0 {
			m.free = m.free[:k-1]
			m.freed[i] = false
		} else {
			x.used.Add(1)
		}
		if k > 0 || x.out != nil {
			// The row takes the place of deleted ones, whose in-links the repair
			// gave to their neighbors, or is about to: it links to as many nodes as
			// layer 0 holds, or rows inserted in place of deleted ones would end with
			// fewer in-links each round (D021).
			r.sel0 = x.m0
		}
		if r.node = node; node < 0 {
			x.add(bucket, i)
			nodes = append(nodes, i)
			if w := m.round.walk; w != nil {
				w.low[i] = newNode
			}
		}
		round = append(round, r)
	}
	if !first {
		m.seekAll(round)
		if m.round.phase == relinking {
			m.relinkAhead(round)
		}
	}
	for k, r := range round {
		last := k == len(round)-1
		if entry && last {
			// Searches read the entry point and the top level under mu.
			m.mu.Lock()
			defer m.mu.Unlock()
		}
		m.smu.Lock()
		m.slot[m.label[r.slot]] = r.slot
		m.smu.Unlock()
		if m.beforeLink != nil && !(entry && last) {
			m.beforeLink()
		}
		switch {
		case first:
			x.entry, x.top = r.slot, int(x.levels[r.slot]) // as Build starts
		case r.node >= 0:
			x.chain(m.s, r.node, r.slot)
		default:
			x.join(m.s, r.slot, x.top, r.back, r.spots, r.near)
			if m.round.phase == relinking {
				m.skipDoomed(r.slot)
			}
		}
	}
	return n
}

// seekAll runs seek for the rows of a round, but for copies, and ahead if each needs a
// place of its own on the ring. A row alone searches its place as it joins, as Insert
// always did. No list and no step of the ring changes meanwhile, so what each finds does
// not depend on the goroutines.
func (m *Mutable) seekAll(round []joining) {
	x := m.x
	places := len(round) > 1 && x.cut.Load() && !x.spare
	var next atomic.Int64
	work := func(s *searcher) {
		for k := next.Add(1) - 1; int(k) < len(round); k = next.Add(1) - 1 {
			if r := &round[k]; r.node < 0 {
				x.seek(s, r.slot, r.sel0, x.entry, x.top, r.before)
				if r.back = slices.Clone(s.back); places {
					r.spots, r.near = x.ahead(s, r.slot), slices.Clone(s.near)
				}
			}
		}
	}
	var wg sync.WaitGroup
	for range min(m.workers, len(round)) - 1 {
		wg.Go(func() {
			s := x.pool.Get().(*searcher)
			s.writer, s.ring = true, false // a search leaves ring as it was
			work(s)
			s.writer = false
			x.pool.Put(s)
		})
	}
	work(m.s)
	wg.Wait()
}

// makeTable enters the graph's nodes, live and deleted but no copies, into
// x.rows, if there is no table.
func (m *Mutable) makeTable() {
	if x := m.x; x.rows == nil {
		x.newTable()
		for i := range int32(m.used()) {
			if !m.freed[i] && x.mark(i) != isCopy {
				x.add(x.bucket(i), i)
			}
		}
	}
}

// move puts the row and the label of slot i into slot j, which holds an equal
// row. The caller holds mu.
func (m *Mutable) move(i, j int32) {
	x := m.x
	node := x.rows != nil && x.mark(j) != isCopy
	if node {
		x.remove(j)
	}
	m.setRow(j, x.vec(i))
	if x.inv != nil {
		x.inv[j] = x.inv[i]
	}
	if node {
		x.add(x.bucket(j), j)
	}
	m.label[j] = m.label[i]
	m.smu.Lock()
	m.slot[m.label[j]] = j
	m.smu.Unlock()
}

// Delete removes label from the index. Its node stays in the graph, where
// searches and inserts still go through it, until a repair takes it out: Delete
// begins one once deleted nodes reach the repair share of the nodes in the graph.
// The repair takes out the nodes deleted by then, a part of the work in every eighth
// Delete, while other writes and searches run between the parts (D077). Of
// equal rows only one is a node that others link to: while there are more,
// a copy takes the place of the row deleted and leaves its own slot, at once.
// Searches wait for Delete only then. One that runs meanwhile may still return
// the label.
func (m *Mutable) Delete(label int32) error {
	m.wmu.Lock()
	defer m.wmu.Unlock()
	i, ok := m.slot[label]
	if !ok {
		return fmt.Errorf("hnsw: label %d is not in the index", label)
	}
	m.lmu.Lock()
	defer m.lmu.Unlock()
	k := m.x.mark(i)
	if k < 0 { // a copy, or a node with copies
		m.mu.Lock()
		defer m.mu.Unlock()
	}
	m.smu.Lock()
	delete(m.slot, label)
	m.smu.Unlock()
	if k >= 0 {
		atomic.StoreInt32(&m.deleted[i], m.turn)
		m.ndel.Add(1)
		m.owe()
		return nil
	}
	r := i
	if k == isCopy {
		r = m.x.list(i, 0)[1]
	}
	c := m.x.unchain(r)
	if c != i {
		m.move(c, i)
	}
	m.freed[c] = true
	m.addFree(c)
	return nil
}

// Repair removes the deleted nodes from the graph now, all of them (D021). In an index
// that v0.9.0 or earlier built, where equal rows link to each other and can
// hide others, it instead inserts every row into a new graph (D036): searches
// run on the old one meanwhile, writes wait, and it takes the memory of the
// index a second time.
func (m *Mutable) Repair() {
	m.wmu.Lock()
	defer m.wmu.Unlock()
	if !m.tangled() {
		m.repair()
		return
	}
	x := m.x
	g, err := newMutable(x.dim, x.levels, Config{M: x.m, EfConstruction: x.efc, Metric: x.metric})
	for i := int32(0); err == nil && int(i) < m.used(); i++ {
		if m.deleted[i] == 0 && !m.freed[i] {
			err = g.Insert(m.label[i], x.vec(i))
		}
	}
	if err != nil {
		panic(err) // of rows and a layout that m holds already
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.x, m.s, m.label, m.slot = g.x, g.s, g.label, g.slot
	m.deleted, m.freed, m.free = g.deleted, g.freed, nil
	m.turn, m.round = 1, round{}
	m.ndel.Store(0)
}

// tangled reports whether two live nodes on the same top layer have one row.
// From v0.10.0 on a row gets a second node only if that lives on more layers, and
// before there were no coded rows.
func (m *Mutable) tangled() bool {
	x := m.x
	if x.bytes {
		return false
	}
	m.makeTable()
	for i := range int32(m.used()) {
		if m.deleted[i] != 0 || m.freed[i] || x.mark(i) == isCopy {
			continue
		}
		for j := x.rows.next[i] - 1; j >= 0; j = x.rows.next[j] - 1 {
			if x.levels[j] == x.levels[i] && m.deleted[j] == 0 && x.equal(i, j) {
				return true
			}
		}
	}
	return false
}

// Search returns the k live labels whose rows have the highest score for q,
// as Index.Search scores them, best first, ties to the lower slot, which after a
// repair frees slots can hold the later insert. It is
// Index.Search on the graph with the deleted nodes and the nodes whose
// labels skip returns true for merged into one skip function; skip may be
// nil. With no deleted node and a nil skip it passes Index.Search no skip
// function, so on the same graph it searches as Index.Search does. It
// returns no hits when no label is live or k <= 0, and an error, also then, for a
// query that Index.Search refuses. skip must not call a method of m, which can
// wait for ever.
func (m *Mutable) Search(q []float32, k, ef int, skip func(label int32) bool) ([]vec.Hit, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	x := m.x
	if err := x.checkQuery(q); err != nil || m.live() == 0 || k <= 0 {
		return nil, err
	}
	var drop func(int32) bool
	switch {
	case skip != nil && !m.keepDel:
		// skip goes first: package store stops skipping a label once Delete returned.
		drop = func(i int32) bool { return skip(m.label[i]) || m.gone(i) }
	case skip != nil:
		drop = func(i int32) bool { return skip(m.label[i]) }
	case m.ndel.Load() > 0 && !m.keepDel:
		drop = m.gone
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	hits := x.search(s, x.unit(s, q), k, ef, drop)
	for j := range hits {
		hits[j].ID = m.label[hits[j].ID]
	}
	return hits, nil
}

// Len returns the number of live labels.
func (m *Mutable) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.live()
}

// inGraph reports whether slot i holds a node, live or deleted, or a copy.
func (m *Mutable) inGraph(i int32) bool { return int(i) < m.used() && !m.freed[i] }

// used returns the number of slots that hold or held a row; the caller holds
// wmu or lmu.
func (m *Mutable) used() int { return int(m.x.used.Load()) }

// live returns the number of live labels; the caller holds mu or lmu.
func (m *Mutable) live() int {
	m.smu.RLock()
	defer m.smu.RUnlock()
	return len(m.slot)
}

// Deleted returns the number of deleted nodes not yet removed by a repair.
func (m *Mutable) Deleted() int {
	return int(m.ndel.Load())
}

// Vector returns a copy of the row of label, as it was inserted, or with
// Config.Bytes the values that its bytes stand for. A label that is deleted or was never inserted is an error, as in Delete.
func (m *Mutable) Vector(label int32) ([]float32, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.smu.RLock()
	i, ok := m.slot[label]
	m.smu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("hnsw: label %d is not in the index", label)
	}
	if m.x.bytes {
		return m.x.decode(m.x.vec(i)), nil
	}
	return slices.Clone(m.x.vec(i)), nil
}

// Labels returns the live labels in increasing order, as SearchFiltered
// takes its allowed labels.
func (m *Mutable) Labels() []int32 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.smu.RLock()
	defer m.smu.RUnlock()
	return slices.Sorted(maps.Keys(m.slot))
}

// Cap returns the number of slots.
func (m *Mutable) Cap() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.x.n
}

// Dim returns the number of values in a row, which a query must have.
func (m *Mutable) Dim() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.x.dim
}

// Metric returns what the index links and searches by.
func (m *Mutable) Metric() Metric {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.x.metric
}

// Unreachable returns the number of live labels that no search through the
// graph can return, whatever the query and ef: those Index.Reachable would
// not mark. There are none (D056). It waits for an insert.
//
// Deprecated: since v0.13.0 it is 0, whatever version built the index. Use
// [Mutable.Check], which verifies it.
func (m *Mutable) Unreachable() int {
	m.lmu.RLock()
	defer m.lmu.RUnlock()
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.slot) == 0 {
		return 0
	}
	n := 0
	for i, ok := range m.usedGraph().Reachable() {
		if !ok && m.deleted[i] == 0 && !m.freed[i] {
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
// freed; and that no deleted node has copies or is one (D036). It waits for
// an insert, a delete and a part of a repair, and verifies that no node's version
// is left odd, that searches can come from each node to every other (D056), and
// that no list that the repair has been at, nor one of a node inserted meanwhile,
// links to a node that it takes out.
func (m *Mutable) Check() error {
	m.lmu.RLock()
	defer m.lmu.RUnlock()
	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.check(); err != nil {
		return err
	}
	doomed := func(i int32) bool { return m.round.phase == relinking && m.doomed(i) }
	return m.x.checkRing(func(i int32) bool { return m.inGraph(i) && !m.doomed(i) }, doomed)
}

// check is Check without the ring, which an index just read does not have yet.
// The caller holds lmu and mu, or alone has m.
func (m *Mutable) check() error {
	x := m.x
	if m.used() < 0 || m.used() > x.n || len(x.data) != x.n*x.width() || len(m.label) != x.n || len(m.deleted) != x.n || len(m.freed) != x.n ||
		len(x.levels) != x.n || len(x.links0) != x.n*(1+x.m0) || len(x.upperOff) != x.n || len(x.vers) != x.n {
		return errors.New("hnsw: array sizes do not match the capacity")
	}
	for i := range x.vers {
		if v := x.vers[i].Load(); v&1 != 0 {
			return fmt.Errorf("hnsw: node %d has odd version %d with no insert running", i, v)
		}
	}
	if err := x.checkLevels("slot"); err != nil {
		return err
	}
	// Index.Check wants the entry point on the highest level of the used
	// slots, which a freed slot can hold alone: it checks a view whose entry
	// point is such a slot, no copy, and m's entry point is checked below.
	g := m.usedGraph()
	if m.used() > 0 {
		g.top = int(slices.Max(g.levels))
		for g.entry = 0; int(g.entry) < m.used()-1 && (int(g.levels[g.entry]) != g.top || g.mark(g.entry) == isCopy); {
			g.entry++
		}
	}
	if err := g.check(); err != nil {
		return err
	}
	for i := int32(m.used()); int(i) < x.n; i++ {
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			if x.list(i, layer)[0] != 0 {
				return fmt.Errorf("hnsw: unused slot %d holds links on layer %d", i, layer)
			}
		}
		if x.mark(i) < 0 {
			return errCopies
		}
		if m.deleted[i] != 0 || m.freed[i] {
			return fmt.Errorf("hnsw: unused slot %d is marked deleted or freed", i)
		}
	}
	live, ndel, nfreed, top := 0, 0, 0, -1
	for i := range int32(m.used()) {
		if (m.freed[i] || m.deleted[i] != 0) && x.mark(i) < 0 {
			return errCopies
		}
		if m.freed[i] {
			nfreed++
			if m.deleted[i] != 0 {
				return fmt.Errorf("hnsw: freed slot %d is marked deleted", i)
			}
			for layer := 0; layer <= int(x.levels[i]); layer++ {
				if x.list(i, layer)[0] != 0 {
					return fmt.Errorf("hnsw: freed slot %d holds links on layer %d", i, layer)
				}
			}
			continue
		}
		clean := m.round.phase > relinking || m.round.phase == relinking && i < m.round.at
		if m.doomed(i) {
			clean = false
		} else {
			top = max(top, int(x.levels[i]))
		}
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			l := x.list(i, layer)
			if j := slices.IndexFunc(l[1:1+l[0]], func(j int32) bool { return m.freed[j] }); j >= 0 {
				return fmt.Errorf("hnsw: slot %d links to freed slot %d on layer %d", i, l[1+j], layer)
			}
			if clean && slices.ContainsFunc(l[1:1+l[0]], m.doomed) {
				return fmt.Errorf("hnsw: slot %d links on layer %d to a node that the repair takes out", i, layer)
			}
		}
		if clean && m.doomed(x.follower(i)) {
			return fmt.Errorf("hnsw: the ring goes from slot %d to a node that the repair takes out", i)
		}
		if m.deleted[i] != 0 {
			ndel++
			continue
		}
		live++
		if s, ok := m.slot[m.label[i]]; !ok || s != i {
			return fmt.Errorf("hnsw: live slot %d has label %d, which maps to slot %d (%v)", i, m.label[i], s, ok)
		}
	}
	if live != len(m.slot) || ndel != int(m.ndel.Load()) {
		return fmt.Errorf("hnsw: %d live and %d deleted slots, %d labels and %d deletes recorded", live, ndel, len(m.slot), m.ndel.Load())
	}
	if live+ndel > 0 && (int(x.entry) >= m.used() || m.freed[x.entry] || m.doomed(x.entry) || int(x.levels[x.entry]) != top || x.top != top || x.mark(x.entry) == isCopy) {
		return fmt.Errorf("hnsw: entry point %d at level %d is not a node of the graph's top level %d", x.entry, x.top, top)
	}
	if nfreed != len(m.free) || !slices.IsSortedFunc(m.free, func(a, b int32) int { return int(b) - int(a) }) {
		return errors.New("hnsw: the free list does not hold the freed slots, highest first")
	}
	for k, i := range m.free {
		if i < 0 || int(i) >= m.used() || !m.freed[i] || (k > 0 && m.free[k-1] == i) {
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
	for _, o := range x.upperOff[m.used():] {
		if o >= 0 {
			end = int(o)
			break
		}
	}
	g := &Index{
		dim: x.dim, n: m.used(), data: x.data[:m.used()*x.width()], bytes: x.bytes, m: x.m, m0: x.m0, efc: x.efc,
		levels: x.levels[:m.used()], links0: x.links0[:m.used()*(1+x.m0)], upperOff: x.upperOff[:m.used()], upper: x.upper[:end],
		entry: x.entry, top: x.top, next: x.next,
	}
	g.cut.Store(x.cut.Load())
	return g
}
