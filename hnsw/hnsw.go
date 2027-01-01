// Package hnsw is a hierarchical navigable small world graph (Malkov and
// Yashunin, arXiv:1603.09320) over float32 vectors, linked and searched by
// the Metric its Config names. It comes from github.com/sHyanorn/recserve at
// commit 35a47a2; docs/DECISIONS.md records the design.
//
// Node i is row i of the vector array the index is built over. Neighbor
// lists live in flat int32 arrays, so the garbage collector has no pointers
// to scan.
package hnsw

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/vec"
)

// Config sets the build parameters.
type Config struct {
	M              int    // links per node on layers 1 and up; 2M on layer 0
	EfConstruction int    // result list size of the searches that insert a node
	Seed           uint64 // seed of the level draw
	Workers        int    // goroutines of Build, reproducible with 1 or less, and of a Mutable's InsertAll and repair, whose results are the same for any number
	Metric         Metric // what the graph links and searches by; the zero value is InnerProduct
	Bytes          bool   // keep each row in one byte a value and no float32, and link and search by these; some vectors lose much, so measure on yours first (D075)
}

// Metric is the score an index ranks rows by, higher is better.
type Metric uint8

const (
	// InnerProduct scores a row by its float32 inner product with the
	// query, vec.Dot32: the only metric up to v0.8.0. A graph by it can miss
	// most of the best rows without an error, so compare its hits with a scan
	// on queries of your own (D081).
	InnerProduct Metric = iota
	// L2 scores a row by minus its squared Euclidean distance from the
	// query, vec.L2Sq32, so the nearest row scores highest (D029).
	L2
	// Cosine scores a row by its cosine with the query, whatever their
	// lengths: vec.Dot32 of the row and of the query scaled to unit length,
	// times the inverse of the row's length, which the index keeps in 4
	// bytes a row beside the rows as they were given (D035). A row shorter
	// than 1e-18 or longer than 1e18, such as a row of zeros, is an error,
	// and so is such a query.
	Cosine
)

// check checks M, EfConstruction and Metric, and whether Bytes takes rows of dim
// values.
func (cfg Config) check(dim int) error {
	if cfg.M < 2 || cfg.EfConstruction < 1 {
		return errors.New("hnsw: M must be at least 2 and EfConstruction at least 1")
	}
	if cfg.Metric > Cosine {
		return fmt.Errorf("hnsw: metric %d is no Metric", cfg.Metric)
	}
	if cfg.Bytes && dim > maxBytesDim {
		return fmt.Errorf("hnsw: rows of %d values, Bytes takes at most %d", dim, maxBytesDim)
	}
	return nil
}

// maxLevel caps a node's level; with M >= 2 a level above 30 has
// probability below 2^-30 per node.
const maxLevel = 30

// Index is an HNSW graph. It is safe for concurrent searches once built.
type Index struct {
	dim, n   int
	data     []float32 // n rows of dim values, the caller's, or with bytes of width words, its own
	m, m0    int       // most links per node on layers 1 and up, and on layer 0
	efc      int
	levels   []uint8
	links0   []int32 // per node 1+m0 slots: the count, then the links
	upperOff []int32 // per node the offset in upper of its layer-1 list, -1 below layer 1
	upper    []int32 // per node and layer 1..level, 1+m slots: the count, then the links
	entry    int32
	top      int // level of the entry point

	metric Metric
	bytes  bool      // the rows are in one byte a value
	inv    []float32 // for Cosine without bytes, per row the inverse of its length

	next []int32     // per node on layer 0 the one after it on the ring, by follower; nil where an Index needs none
	cut  atomic.Bool // whether searches go along the ring: the lists alone may not lead from each node to every other

	out     func(int32) bool // while a Mutable's repair takes nodes out, which: an insert links to none of them and goes behind none on the ring
	spare   bool             // while such a repair runs and the lists led to all nodes before it: an insert searches no place on the ring, since the repair ends with those that need one
	proving bool             // while a repair finds out whether the lists lead from each node to every other, whether each change since has kept that so

	locks   []sync.Mutex // per node, during a parallel build only
	global  sync.Mutex   // during a parallel build: guards entry and top
	rows    *table       // finds equal rows, for Build and for a Mutable's inserts, which make it when they need it
	chained atomic.Bool  // whether a node can have copies: until one has, nobody reads the marks, a cache line per list
	// vers holds, per node of a Mutable's index, a version that connect
	// increments before and after it changes the node's list, so a search
	// that reads the same even version before and after copying a list has
	// copied a list that no insert changed meanwhile. This holds with one
	// writer at a time, which the Mutable's wmu ensures: two writers of a
	// node could leave its version even while both change the list.
	vers []atomic.Uint32
	// used is how many slots of a Mutable's index hold or held a row, the
	// first ones. Insert raises it before it links the row, or publishes its
	// slot, so that a search that has the row's slot finds it counted.
	used atomic.Int64
	pool sync.Pool // *searcher
	mut  mutation

	midWrite func(e int32, layer int) // called by connect between its first increment of e's version and its writes and by chain amid its writes, for the tests that park an insert there
	midRead  func(i int32, layer int) // called by a search between reading i's version and copying its list, for the test that parks one there
	linked   func(e int32, layer int) // called by insert after it links node e to the new node on layer, for the test that parks an insert there
}

// mutation breaks the algorithm on purpose, for tests that must catch it.
type mutation struct {
	simpleSelect bool // keep the nearest candidates instead of Algorithm 4
	layer0M      bool // cap layer 0 at M links instead of 2M
	frozenEntry  bool // never move the entry point
	unchained    bool // link equal rows to each other, as up to v0.9.0
	innerProduct bool // link an L2 or Cosine graph by inner product: connect, selectNeighbors and repair
}

// item is a node and its distance to the current base point, smaller is
// closer: minus the inner product or the cosine, or the squared distance.
type item struct {
	d  float32
	id int32
}

func closer(a, b item) bool { return a.d < b.d || (a.d == b.d && a.id < b.id) }

func cmpItems(a, b item) int {
	if closer(a, b) {
		return -1
	}
	if closer(b, a) {
		return 1
	}
	return 0
}

// Build indexes the rows of data, dim values each. A NaN or infinite value
// is an error, and so is a row whose length Cosine does not take.
func Build(data []float32, dim int, cfg Config) (*Index, error) {
	return build(data, dim, cfg, mutation{})
}

func build(data []float32, dim int, cfg Config, mut mutation) (*Index, error) {
	if dim <= 0 || len(data)%dim != 0 {
		return nil, fmt.Errorf("hnsw: %d values do not form rows of %d", len(data), dim)
	}
	if err := cfg.check(dim); err != nil {
		return nil, err
	}
	n := len(data) / dim
	if n > math.MaxInt32 {
		return nil, fmt.Errorf("hnsw: %d rows exceed int32 IDs", n)
	}
	if err := checkRows(data, dim); err != nil {
		return nil, err
	}
	x := &Index{dim: dim, n: n, data: data, m: cfg.M, m0: 2 * cfg.M, efc: max(cfg.EfConstruction, cfg.M), metric: cfg.Metric, bytes: cfg.Bytes, mut: mut}
	if x.bytes {
		if err := x.encodeAll(data); err != nil {
			return nil, err
		}
	} else if err := x.invert(n); err != nil {
		return nil, err
	}
	if mut.layer0M {
		x.m0 = x.m
	}
	x.levels = drawLevels(n, cfg.M, cfg.Seed)
	if err := x.allocate(); err != nil {
		return nil, err
	}
	x.pool.New = func() any { return x.newSearcher() }
	if n == 0 {
		return x, nil
	}
	x.entry, x.top = 0, int(x.levels[0])
	x.newTable()
	x.add(x.bucket(0), 0)
	workers := max(1, cfg.Workers)
	if workers > 1 {
		x.locks = make([]sync.Mutex, n)
	}
	var next atomic.Int64
	next.Store(1)
	var rows sync.Mutex // guards x.rows, so that of equal rows inserted at the same time one finds the other
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			s := x.newSearcher()
			for i := next.Add(1) - 1; i < int64(n); i = next.Add(1) - 1 {
				bucket := x.bucket(int32(i))
				rows.Lock()
				node, _ := x.find(bucket, int32(i), nil)
				if node < 0 {
					x.add(bucket, int32(i))
				}
				rows.Unlock()
				if node >= 0 {
					x.chain(s, node, int32(i))
				} else {
					x.insert(s, int32(i))
				}
			}
		})
	}
	wg.Wait()
	x.locks, x.rows = nil, nil
	x.threadAll()
	return x, nil
}

// nonFinite returns the index of the first value of v that is NaN or
// infinite, or -1 if there is none.
func nonFinite(v []float32) int {
	for i, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return i
		}
	}
	return -1
}

// checkRows returns an error naming the first NaN or infinite value of
// data, rows of dim values: its inner products are NaN or infinite, which
// no search can order (D027). It finds the row by the row's inner product
// with zeros, 0 if every value is finite and NaN if not, as 0 times NaN or
// an infinity is NaN: one call of the kernel per row.
func checkRows(data []float32, dim int) error {
	zero := make([]float32, dim)
	for r := 0; r < len(data); r += dim {
		if row := data[r : r+dim]; vec.Dot32(row, zero) != 0 {
			j := nonFinite(row)
			return fmt.Errorf("hnsw: row %d, dimension %d is %v", r/dim, j, row[j])
		}
	}
	return nil
}

// inverseLength returns the inverse of row's Euclidean length for Cosine. A
// length outside 1e-18 to 1e18 is an error: the inner product of two such
// rows can leave float32's range.
func inverseLength(row []float32) (float32, error) {
	n := math.Sqrt(vec.Dot(row, row))
	if !(n >= 1e-18 && n <= 1e18) {
		return 0, fmt.Errorf("has length %v, Cosine takes 1e-18 to 1e18", n)
	}
	return float32(1 / n), nil
}

// invert sets a Cosine index's inverse lengths of its first rows rows. Coded rows
// have theirs in their heads.
func (x *Index) invert(rows int) (err error) {
	if x.metric != Cosine || x.bytes {
		return nil
	}
	x.inv = make([]float32, x.n)
	for i := range int32(rows) {
		if x.inv[i], err = inverseLength(x.vec(i)); err != nil {
			return fmt.Errorf("hnsw: row %d %w", i, err)
		}
	}
	return nil
}

// drawLevels draws each node's level as floor(-ln U / ln M), U uniform on (0, 1].
func drawLevels(n, m int, seed uint64) []uint8 {
	r := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))
	mult := 1 / math.Log(float64(m))
	out := make([]uint8, n)
	for i := range out {
		out[i] = uint8(min(math.Floor(-math.Log(1-r.Float64())*mult), maxLevel))
	}
	return out
}

// allocate sizes the link arrays from the levels.
func (x *Index) allocate() error {
	x.links0 = make([]int32, x.n*(1+x.m0))
	x.upperOff = make([]int32, x.n)
	total := 0
	for i, l := range x.levels {
		if l == 0 {
			x.upperOff[i] = -1
			continue
		}
		if total > math.MaxInt32 {
			return errors.New("hnsw: upper layers exceed int32 offsets")
		}
		x.upperOff[i] = int32(total)
		total += int(l) * (1 + x.m)
	}
	x.upper = make([]int32, total)
	return nil
}

// Len returns the number of nodes.
func (x *Index) Len() int { return x.n }

// Params returns M and the efConstruction the graph was built with.
func (x *Index) Params() (m, efConstruction int) { return x.m, x.efc }

// Dim returns the number of values in a row, which a query must have.
func (x *Index) Dim() int { return x.dim }

// Metric returns what the graph links and searches by.
func (x *Index) Metric() Metric { return x.metric }

// vec returns row i as the index keeps it.
func (x *Index) vec(i int32) []float32 {
	w := x.width()
	return x.data[int(i)*w : (int(i)+1)*w]
}

// usedRows returns the rows without a Mutable's slots that no row has taken
// yet: vec goes by the size of what it is given to choose how far ahead it
// asks for rows, and free slots are in no search's way (D046). A search beside
// an insert calls it after it has read the slots it wants, never before, or a
// row inserted since would lie outside.
func (x *Index) usedRows() []float32 {
	if x.vers == nil {
		return x.data
	}
	return x.data[:int(x.used.Load())*x.width()]
}

// unit returns q as dist takes it: for Cosine a copy on s, scaled to unit
// length. With bytes it is coded as the rows are.
func (x *Index) unit(s *searcher, q []float32) []float32 {
	if x.metric == Cosine {
		s.q = append(s.q[:0], q...)
		vec.Normalize(s.q, x.dim) // no error: checkQuery passed q, or q is a row
		q = s.q
	}
	if x.bytes {
		return x.asQuery(s, x.kept(s, q))
	}
	return q
}

// unitRow is unit of row i.
func (x *Index) unitRow(s *searcher, i int32) []float32 {
	if x.bytes {
		return x.asQuery(s, x.vec(i))
	}
	return x.unit(s, x.vec(i))
}

// dist is the distance from q, which unit returned, to node i, or the one that
// SearchFunc was given.
func (x *Index) dist(s *searcher, q []float32, i int32) float32 {
	if s.dist != nil {
		return s.dist(i)
	}
	if x.bytes {
		return x.byteDist(q, i)
	}
	switch x.metric {
	case L2:
		return vec.L2Sq32(q, x.vec(i))
	case Cosine:
		return -vec.Dot32(q, x.vec(i)) * x.inv[i]
	}
	return -vec.Dot32(q, x.vec(i))
}

// dots returns the scores of the rows ids for q, their inner products or
// cosines or minus their squared distances, in one call to vec.Dot32Rows or
// vec.L2Sq32Rows, which prefetch the rows of the next ids (D046): -dots[k] is
// x.dist(s, q, ids[k]) to the bit.
func (x *Index) dots(s *searcher, q []float32, ids []int32) []float32 {
	s.dots = slices.Grow(s.dots[:0], len(ids))[:len(ids)]
	if dist, out := s.dist, s.dots; dist != nil {
		for k, id := range ids {
			out[k] = -dist(id)
		}
		return out
	}
	if x.bytes {
		s.sums = slices.Grow(s.sums[:0], len(ids))[:len(ids)]
		x.byteDots(q, ids, s.sums, s.dots)
		return s.dots
	}
	rows := x.usedRows()
	if x.metric == L2 {
		vec.L2Sq32Rows(q, rows, ids, s.dots)
		for k, d := range s.dots {
			s.dots[k] = -d
		}
		return s.dots
	}
	vec.Dot32Rows(q, rows, ids, s.dots)
	if x.metric == Cosine {
		for k, id := range ids {
			s.dots[k] *= x.inv[id]
		}
	}
	return s.dots
}

// between is the distance between rows i and j by the index's metric, for
// the links a build or a repair chooses; the mutation innerProduct links by
// inner product whatever the metric.
func (x *Index) between(i, j int32) float32 {
	if x.bytes {
		return x.byteBetween(i, j, x.metric)
	}
	switch a, b := x.vec(i), x.vec(j); {
	case x.metric == InnerProduct || x.mut.innerProduct:
		return -vec.Dot32(a, b)
	case x.metric == L2:
		return vec.L2Sq32(a, b)
	default:
		return -vec.Dot32(a, b) * (x.inv[i] * x.inv[j])
	}
}

func (x *Index) capacity(layer int) int {
	if layer == 0 {
		return x.m0
	}
	return x.m
}

// list returns node i's slots on layer: the count, then capacity(layer) links.
func (x *Index) list(i int32, layer int) []int32 {
	if layer == 0 {
		s := int(i) * (1 + x.m0)
		return x.links0[s : s+1+x.m0]
	}
	s := int(x.upperOff[i]) + (layer-1)*(1+x.m)
	return x.upper[s : s+1+x.m]
}

// neighbors returns node i's links on layer, but for those of a chain, and
// the next copy in that, -1 if there is none. During a parallel build it
// copies them under the node's lock into s.nb. A search of a Mutable's
// index copies them into s.nb until it reads the node's version even and
// unchanged around the copy; the Mutable's insert, their only writer, reads
// them in place.
func (x *Index) neighbors(s *searcher, i int32, layer int) (nb []int32, first int32) {
	if x.vers != nil && !s.writer {
		for {
			v := x.vers[i].Load()
			if x.midRead != nil {
				x.midRead(i, layer)
			}
			l := x.list(i, layer)
			nb = s.nb[:0]
			for k := range min(int(atomic.LoadInt32(&l[0])), len(l)-1) {
				nb = append(nb, atomic.LoadInt32(&l[1+k]))
			}
			s.nb = nb
			var mark int32
			if x.chained.Load() {
				mark = atomic.LoadInt32(&l[len(l)-1])
			}
			if v&1 == 0 && x.vers[i].Load() == v {
				return apart(nb, mark)
			}
			runtime.Gosched()
		}
	}
	if x.locks == nil {
		l := x.list(i, layer)
		if !x.chained.Load() {
			return l[1 : 1+l[0]], -1
		}
		return apart(l[1:1+l[0]], l[len(l)-1])
	}
	x.locks[i].Lock()
	l := x.list(i, layer)
	s.nb = append(s.nb[:0], l[1:1+l[0]]...)
	mark := l[len(l)-1]
	x.locks[i].Unlock()
	return apart(s.nb, mark)
}

// apart returns the links nb of a list without those of a chain, and the next
// copy in that, -1 if there is none.
func apart(nb []int32, mark int32) ([]int32, int32) {
	switch {
	case mark == hasCopies:
		return nb[1:], nb[0]
	case mark == isCopy && len(nb) == 2:
		return nil, nb[1]
	case mark == isCopy:
		return nil, -1
	}
	return nb, -1
}

// searcher holds one goroutine's scratch space.
type searcher struct {
	visited []uint16 // visited[i] == epoch: node i was visited in this search
	epoch   uint16
	cand    []item // min-heap: nearest unexpanded candidate on top
	res     []item // max-heap: farthest result on top
	nb      []int32
	eps     []item // entry points of the next layer search
	w       []item // results of a layer search, nearest first
	sel     []item
	ov      []item // overflow candidates of a neighbor's list
	ovSel   []item
	ids     []int32
	ids2    []int32
	next    []int32             // the unvisited neighbors of the node being expanded, in list order
	dots    []float32           // the query's scores of rows, from vec.Dot32Rows or vec.L2Sq32Rows
	back    []int32             // what seek leaves for join
	near    []item              // the nodes before an insert's own in its round, by their distances
	q       []float32           // for Cosine, the query scaled by unit, and with bytes the coded one
	row     []float32           // with bytes, the row that it is made of
	sums    []int32             // and the products of codes that byteDots asks for
	writer  bool                // a Mutable's insert, which reads the lists in place
	ring    bool                // whether the search goes along the ring
	whole   bool                // whether the lists led from each node to every other when the insert began
	gone    []link              // the links it dropped with no way round found yet
	scored  []int32             // the rows scored, if not nil
	dist    func(int32) float32 // what SearchFunc was given, otherwise nil
	steps   int                 // the steps along the ring from the node expanded
	ties    int                 // how many more of them along ties the search takes in all, below 0 any number
	goal    int32               // the complement of the node that ends a search once it comes past it, or 0
}

func (x *Index) newSearcher() *searcher { return &searcher{visited: make([]uint16, x.n), ties: -1} }

func (s *searcher) nextEpoch() {
	s.epoch++
	if s.epoch == 0 {
		clear(s.visited)
		s.epoch = 1
	}
}

// searchLayer is Algorithm 2: it leaves in s.res the up to ef nodes nearest
// to q on layer found from the entry points eps. Nodes for which skip
// returns true are traversed but not kept. It stops when the nearest
// unexpanded candidate is farther than the farthest result and the results
// are full (hnswlib's rule; without skip the results cannot be short then).
// An expanded node's unvisited neighbors get their distances in one call
// and are then admitted in list order, as one at a time would be. For a node
// that skip leaves out stands the first of its copies that it does not (D036).
// With s.ring nodes on the ring follow them (step).
func (x *Index) searchLayer(s *searcher, q []float32, eps []item, ef, layer int, skip func(int32) bool) {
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
			it.d = x.dist(s, q, it.id)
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
		if c.d > bound && (len(s.res) == ef || skip == nil) || s.goal < 0 && s.visited[^s.goal] == s.epoch {
			break
		}
		if s.ring {
			prefetch(x.next[c.id:][:1])
		}
		s.cand = popNear(s.cand)
		// Every neighbor is marked and written to s.next, and n counts only
		// the unvisited ones: no branch per neighbor to mispredict, so the
		// loads of a list's marks can all be in flight at once (D017).
		nb, _ := x.neighbors(s, c.id, layer)
		next := slices.Grow(s.next[:0], len(nb)+1)[:len(nb)+1]
		visited, epoch, n := s.visited, s.epoch, 0
		for _, j := range nb {
			unseen := 0
			if visited[j] != epoch {
				unseen = 1
			}
			visited[j] = epoch
			next[n] = j
			n += unseen
		}
		// The node after c on the ring gets its distance last in the same call, if it is
		// clear already that the search takes the step to it (step).
		last, first := int32(-1), s.ring
		if first {
			v := atomic.LoadInt32(&x.next[c.id])
			if first = v >= 0 && len(s.res)+n >= ef; !first && visited[max(v, ^v)] != epoch {
				last, s.steps = max(v, ^v), 1
				visited[last] = epoch
				next[n] = last
				n++
			}
		}
		s.next = next[:n]
		// The nearest candidate left is the likely next expansion: its list
		// loads while the distances below are computed (hnswlib's search).
		if len(s.cand) > 0 {
			prefetch(x.list(s.cand[0].id, layer))
			if s.ring {
				prefetch(x.next[s.cand[0].id:][:1])
			}
		}
		for {
			for k, dot := range x.dots(s, q, s.next) {
				if d := -dot; len(s.res) < ef || d < bound {
					it := item{d, s.next[k]}
					s.cand = pushNear(s.cand, it)
					keep(it)
					if len(s.res) > 0 {
						bound = s.res[0].d
					}
				}
			}
			if s.scored != nil {
				s.scored = append(s.scored, s.next...)
			}
			if last < 0 && (!first || len(s.res) == ef) {
				break
			}
			if first {
				last, s.steps, first = c.id, 0, false
			}
			d := float32(0)
			if s.steps > 0 {
				d = -s.dots[len(s.next)-1]
			}
			if last = x.step(s, last, d, ef); last < 0 {
				break
			}
			visited[last] = epoch
			s.next = append(s.next[:0], last)
		}
	}
}

// greedy walks from cur to the nearest neighbor of q on each layer from
// down to above, ef = 1 in Algorithm 2's terms (hnswlib's descent). A
// node's neighbors get their distances in one call and are then compared
// in list order.
func (x *Index) greedy(s *searcher, q []float32, cur item, from, above int) item {
	for layer := from; layer > above; layer-- {
		for changed := true; changed; {
			changed = false
			nb, _ := x.neighbors(s, cur.id, layer)
			for k, dot := range x.dots(s, q, nb) {
				if d := -dot; d < cur.d {
					cur, changed = item{d, nb[k]}, true
				}
			}
		}
	}
	return cur
}

// selectNeighbors is Algorithm 4 without its two options: going through
// cands nearest first (distances to the base point), it keeps a candidate
// unless a kept one is strictly closer to it than the base point is, until
// limit are kept.
func (x *Index) selectNeighbors(cands []item, limit int, out []item) []item {
	out = out[:0]
	for _, c := range cands {
		if len(out) == limit {
			break
		}
		good := true
		if !x.mut.simpleSelect {
			for _, r := range out {
				if x.between(c.id, r.id) < c.d {
					good = false
					break
				}
			}
		}
		if good {
			out = append(out, c)
		}
	}
	return out
}

// insert is Algorithm 1 for node i, as Build runs it: seek, and then join.
func (x *Index) insert(s *searcher, i int32) {
	level := int(x.levels[i])
	held := false
	if x.locks != nil {
		x.global.Lock()
		held = true
	}
	entry, top := x.entry, x.top
	if held && level <= top {
		x.global.Unlock()
		held = false
	}
	// A node above the top level keeps the global lock until it is the entry point (hnswlib).
	x.seek(s, i, x.m, entry, top, nil)
	x.join(s, i, top, s.back)
	if held {
		x.global.Unlock()
	}
}

// seek finds the neighbors of node i in the graph with this entry point and top
// level, and changes no list. It selects up to sel0 on layer 0 and up to M above.
// sel0 is M, except for a row that a Mutable inserts into a freed slot, where it is
// 2M (D021). The nodes in before, which no list links to yet, count as well (D067).
// It leaves in s.back per layer, top first, the count of the nodes selected and the
// nodes, and at the end the node where the search of layer 0 began and the nearest.
func (x *Index) seek(s *searcher, i int32, sel0 int, entry int32, top int, before []int32) {
	q := x.unitRow(s, i)
	s.near = s.near[:0]
	for k, dot := range x.dots(s, q, before) {
		s.near = append(s.near, item{-dot, before[k]})
	}
	level := int(x.levels[i])
	cur := x.greedy(s, q, item{x.dist(s, q, entry), entry}, top, level)
	s.eps = append(s.eps[:0], cur)
	s.back = s.back[:0]
	var ep int32
	for layer := min(level, top); layer >= 0; layer-- {
		ep = s.eps[0].id
		x.searchLayer(s, q, s.eps, x.efc, layer, x.out)
		if len(s.res) == 0 { // only nodes that a repair takes out are there
			x.searchLayer(s, q, append(s.eps[:0], item{x.dist(s, q, entry), entry}), x.efc, layer, x.out)
		}
		s.w = sortedNear(s.w, s.res)
		// In a parallel build a node inserted at the same time may already
		// link to i, so i can find itself (faiss skips it the same way).
		s.w = slices.DeleteFunc(s.w, func(it item) bool { return it.id == i })
		// The next search begins at the nodes of the graph alone: no list leads
		// out of those in before, which join the results of each layer once (D069).
		s.eps = append(s.eps[:0], s.w...) // ep ← W
		for _, it := range s.near {
			if k, _ := slices.BinarySearchFunc(s.w, it, cmpItems); k < x.efc && int(x.levels[it.id]) >= layer {
				s.w = slices.Insert(s.w[:min(len(s.w), x.efc-1)], k, it)
			}
		}
		limit := x.m
		if layer == 0 {
			limit = sel0
		}
		s.sel = x.selectNeighbors(s.w, limit, s.sel)
		s.back = append(s.back, int32(len(s.sel)))
		for _, e := range s.sel {
			s.back = append(s.back, e.id)
		}
	}
	s.back = append(s.back, ep, s.w[0].id)
}

// join links node i to the nodes that seek left in back, and these to i. In a
// Mutable it also puts i on the ring and keeps cut up to date. A node above the top
// level becomes the entry point.
func (x *Index) join(s *searcher, i int32, top int, back []int32) {
	s.whole, s.gone = x.tracks(), s.gone[:0]
	from, k := min(int(x.levels[i]), top), 0
	for layer := from; layer >= 0; layer-- {
		sel := back[k+1 : k+1+int(back[k])]
		k += 1 + len(sel)
		x.connect(s, i, layer, sel)
	}
	if x.next != nil {
		if ep, nearest := back[k], back[k+1]; x.cut.Load() && !x.spare {
			x.place(s, i, x.unitRow(s, i), ep)
		} else {
			x.enter(i, nearest, false)
		}
	}
	// The selected nodes link to i only once i's lists on every layer are
	// linked, so that a search that reaches i, beside an insert into a
	// Mutable, goes on from it on the layers below. A layer's search reads
	// only that layer's lists, so the graph is the one that linking them
	// layer by layer gives.
	linked := false
	k = 0
	for layer := from; layer >= 0; layer-- {
		sel := back[k+1 : k+1+int(back[k])]
		k += 1 + len(sel)
		for _, e := range sel {
			x.connect(s, e, layer, []int32{i})
			if x.linked != nil {
				x.linked(e, layer)
			}
			linked = linked || s.whole && layer == 0 && slices.Contains(x.links(s, e), i)
		}
	}
	x.settle(s, linked)
	if level := int(x.levels[i]); level > top && !x.mut.frozenEntry {
		x.entry, x.top = i, level
	}
}

// connect adds links from e to the nodes in add on layer, skipping those
// already linked. A list that would overflow selects again from its links
// and the new ones with Algorithm 4. In a serial build a new node's list is
// empty when it is connected; in a parallel build other nodes may have
// linked to it already, and two nodes may select each other.
func (x *Index) connect(s *searcher, e int32, layer int, add []int32) {
	if x.locks != nil {
		x.locks[e].Lock()
		defer x.locks[e].Unlock()
	}
	if x.vers != nil {
		x.vers[e].Add(1)
		defer x.vers[e].Add(1)
		if x.midWrite != nil {
			x.midWrite(e, layer)
		}
	}
	l := x.list(e, layer)
	limit, copies := x.capacity(layer), 0
	if x.chained.Load() && l[limit] == hasCopies {
		limit, copies = limit-1, 1
	}
	s.ids2 = s.ids2[:0]
	for _, j := range add {
		if j != e && !slices.Contains(l[1:1+l[0]], j) {
			if int(l[0]) < limit {
				x.set(l, 1+int(l[0]), j)
				x.set(l, 0, l[0]+1)
			} else {
				s.ids2 = append(s.ids2, j)
			}
		}
	}
	if len(s.ids2) > 0 {
		x.relink(s, e, layer, s.ids2, limit-copies)
	}
}

// relink makes e's list on layer hold up to limit nodes that Algorithm 4
// selects from its links and those in more. A link to a copy stays before
// them and does not count.
func (x *Index) relink(s *searcher, e int32, layer int, more []int32, limit int) {
	l := x.list(e, layer)
	nb, first := apart(l[1:1+l[0]], l[len(l)-1])
	s.ov = s.ov[:0]
	for _, j := range append(more, nb...) {
		s.ov = append(s.ov, item{x.between(e, j), j})
	}
	slices.SortFunc(s.ov, cmpItems)
	s.ovSel = x.selectNeighbors(s.ov, limit, s.ovSel)
	if s.whole && layer == 0 {
		x.drops(s, e, nb)
	}
	k := 1
	if first >= 0 {
		k = 2
	}
	x.set(l, 0, int32(k-1+len(s.ovSel)))
	for _, it := range s.ovSel {
		x.set(l, k, it.id)
		k++
	}
}

// set writes v at l[k], atomically in a Mutable's index, whose searches
// copy the lists while an insert changes them.
func (x *Index) set(l []int32, k int, v int32) {
	if x.vers != nil {
		atomic.StoreInt32(&l[k], v)
	} else {
		l[k] = v
	}
}

// sortedNear copies h into dst, nearest first.
func sortedNear(dst, h []item) []item {
	dst = append(dst[:0], h...)
	slices.SortFunc(dst, cmpItems)
	return dst
}

// Search returns the k nodes with the highest score for q, best first, ties
// to the lower ID, searching layer 0 with max(ef, k) results. The score is
// the inner product, for L2 minus the squared distance, by which the nearest
// node comes first and an identical row scores 0, or for Cosine the cosine.
// Nodes for which skip returns true are not returned; skip may be nil.
// It returns no hits for an empty index or k <= 0.
//
// It returns an error, also then, if q does not have the index's dimension, has a
// NaN or an infinite value or is longer than 1e18, and for Cosine if it is shorter
// than 1e-18, as a query of zeros is. There is no other error: each is the fault of
// who made the query.
//
// Rows longer than 1e18, which InnerProduct and L2 take, can still score infinite or
// NaN.
func (x *Index) Search(q []float32, k, ef int, skip func(int32) bool) ([]vec.Hit, error) {
	if err := x.checkQuery(q); err != nil || x.n == 0 || k <= 0 {
		return nil, err
	}
	s := x.pool.Get().(*searcher)
	defer x.pool.Put(s)
	return x.search(s, x.unit(s, q), k, ef, skip), nil
}

// checkQuery returns an error for a query that Search refuses (D087). Its product
// runs on the registers that the search takes, or the search after it is slower:
// Dot32 can take AVX-512, as a search of float32 does, and Dot as one of bytes does
// not. Dot has the last word, since a float64 holds the sum of the squares of any
// finite values.
func (x *Index) checkQuery(q []float32) error {
	if len(q) != x.dim {
		return fmt.Errorf("hnsw: query of %d values, the index takes %d", len(q), x.dim)
	}
	if !x.bytes {
		if n := vec.Dot32(q, q); n > 1e-30 && n < 1e30 {
			return nil
		}
	}
	switch n := math.Sqrt(vec.Dot(q, q)); {
	case n-n != 0:
		i := nonFinite(q)
		return fmt.Errorf("hnsw: query with %v as value %d, the index takes finite ones", q[i], i)
	case n > 1e18:
		return fmt.Errorf("hnsw: query of Euclidean length %.10g, the index takes at most 1e18", n)
	case x.metric == Cosine && n < 1e-18:
		return fmt.Errorf("hnsw: query of Euclidean length %.10g, Cosine takes 1e-18 to 1e18", n)
	}
	return nil
}

// Check verifies the graph's invariants: list sizes and offsets, links to
// existing nodes on layers they live on, no self or repeated links, the
// entry point on the top layer, and that a node marked as a copy of an equal
// row is in that row's chain and linked to from nowhere else (D036). It also
// verifies that searches can come from each node to every other (D056).
func (x *Index) Check() error {
	if err := x.check(); err != nil || x.n == 0 {
		return err
	}
	return x.checkRing(func(int32) bool { return true }, func(int32) bool { return false })
}

// check is Check without the ring, which a graph just read does not have yet.
func (x *Index) check() error {
	if len(x.levels) != x.n || len(x.links0) != x.n*(1+x.m0) || len(x.upperOff) != x.n {
		return errors.New("hnsw: array sizes do not match the node count")
	}
	if err := x.checkLevels(); err != nil || x.n == 0 {
		return err
	}
	if x.entry < 0 || int(x.entry) >= x.n || int(x.levels[x.entry]) != x.top || x.top != int(slices.Max(x.levels)) {
		return fmt.Errorf("hnsw: entry point %d at level %d is not on the top layer", x.entry, x.top)
	}
	stamp := make([]int, x.n)
	round := 0
	for i := range int32(x.n) {
		for layer := 0; layer <= int(x.levels[i]); layer++ {
			round++
			l := x.list(i, layer)
			if l[0] < 0 || int(l[0]) > x.capacity(layer) {
				return fmt.Errorf("hnsw: node %d layer %d holds %d links", i, layer, l[0])
			}
			for _, j := range l[1 : 1+l[0]] {
				switch {
				case j < 0 || int(j) >= x.n:
					return fmt.Errorf("hnsw: node %d layer %d links to %d", i, layer, j)
				case j == i || stamp[j] == round:
					return fmt.Errorf("hnsw: node %d layer %d repeats or links to itself", i, layer)
				case int(x.levels[j]) < layer:
					return fmt.Errorf("hnsw: node %d layer %d links to %d, which is not on that layer", i, layer, j)
				}
				stamp[j] = round
			}
		}
	}
	return x.checkCopies()
}

// checkLevels verifies that the lists above layer 0 lie as allocate puts them.
func (x *Index) checkLevels() error {
	off := 0
	for i, l := range x.levels {
		want := int32(-1)
		if l > 0 {
			want = int32(off)
			off += int(l) * (1 + x.m)
		}
		if l > maxLevel || x.upperOff[i] != want {
			return fmt.Errorf("hnsw: node %d: level %d or upper offset %d is wrong", i, l, x.upperOff[i])
		}
	}
	if len(x.upper) != off {
		return errors.New("hnsw: upper layer array size does not match the levels")
	}
	return nil
}

// Reachable marks the nodes that some search can return: those that searches
// come to from the entry point down through the layers, as a descent goes. No
// query and no ef finds a node that is not marked, so the unmarked nodes are the
// rows the index has lost. There are none (D056). In v0.12.0 and earlier, as in
// hnswlib and faiss, pruning can remove every link to a node. Reachable does not
// say how well a search finds them: that is the recall on your own queries.
//
// Deprecated: since v0.13.0 every node is marked, whatever version built the index.
// Use [Index.Check], which verifies it.
func (x *Index) Reachable() []bool {
	seen := make([]bool, x.n)
	if x.n == 0 {
		return seen
	}
	queue := []int32{x.entry}
	seen[x.entry] = true
	for layer := x.top; layer >= 0; layer-- {
		for h := 0; h < len(queue); h++ {
			l := x.list(queue[h], layer)
			nb := l[1 : 1+l[0]]
			if layer == 0 && x.cut.Load() {
				nb = append(slices.Clone(nb), x.follower(queue[h]))
			}
			for _, j := range nb {
				if !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
	}
	return seen
}

// pushNear and popNear keep a heap with the nearest item on top, and pushFar and popFar
// one with the farthest. They differ in the order alone. They are written out, since a
// search spends much of its time here, and an order taken as a function costs a call for
// each comparison.
func pushNear(h []item, it item) []item {
	h = append(h, it)
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if !closer(h[i], h[p]) {
			break
		}
		h[i], h[p] = h[p], h[i]
		i = p
	}
	return h
}

func popNear(h []item) []item {
	n := len(h) - 1
	h[0] = h[n]
	h = h[:n]
	for i := 0; ; {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && closer(h[c+1], h[c]) {
			c++
		}
		if !closer(h[c], h[i]) {
			break
		}
		h[i], h[c] = h[c], h[i]
		i = c
	}
	return h
}

func pushFar(h []item, it item) []item {
	h = append(h, it)
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if !closer(h[p], h[i]) {
			break
		}
		h[i], h[p] = h[p], h[i]
		i = p
	}
	return h
}

func popFar(h []item) []item {
	n := len(h) - 1
	h[0] = h[n]
	h = h[:n]
	for i := 0; ; {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && closer(h[c], h[c+1]) {
			c++
		}
		if !closer(h[i], h[c]) {
			break
		}
		h[i], h[c] = h[c], h[i]
		i = c
	}
	return h
}
