package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// An Insert parked after it has taken its slot, copied its row and made its
// label live, and before it links the row: searches and the methods that
// read labels and rows return meanwhile, searches through the graph return
// what they returned before the insert, the exact scan of SearchFiltered
// finds the new row, and a save, Check and Unreachable wait for the insert.
func TestInsertLinksWhileSearchesRun(t *testing.T) {
	const n, dim = 600, 8
	all := hashVectors(n+1, dim)
	q := all[n*dim:] // the row inserted while the others search, and their query
	m, err := NewMutable(dim, n+1, Config{M: 6, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	every := make([]int32, n+1) // above the filtered search's limit: it searches the graph
	for i := range int32(n) {
		if err := m.Insert(i, all[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
		every[i] = i
	}
	every[n] = n
	few := []int32{1, 2, 3, n} // below the limit: it scores each row
	if lv, top := int(m.x.levels[n]), m.x.top; lv > top {
		t.Fatalf("slot %d has level %d, above the top level %d", n, lv, top)
	}
	hits, graph, scan := must(m.Search(q, 10, 40, nil)), must(m.SearchFiltered(q, 10, 40, every)), must(m.SearchFiltered(q, 10, 40, few))
	parked, release, inserted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	m.beforeLink = func() {
		close(parked)
		<-release
	}
	go func() { inserted <- m.Insert(n, q) }()
	<-parked
	wantScan := append([]vec.Hit{{ID: n, Score: float64(vec.Dot32(q, q))}}, scan...)
	calls := []struct {
		name string
		run  func() error
	}{
		{"Search", func() error {
			if got := must(m.Search(q, 10, 40, nil)); !sameBits(got, hits) {
				return fmt.Errorf("%v, before the insert %v", got, hits)
			}
			return nil
		}},
		{"SearchFiltered through the graph", func() error {
			if got := must(m.SearchFiltered(q, 10, 40, every)); !sameBits(got, graph) {
				return fmt.Errorf("%v, before the insert %v", got, graph)
			}
			return nil
		}},
		{"SearchFiltered by scoring each row", func() error {
			if got := must(m.SearchFiltered(q, 10, 40, few)); !sameBits(got, wantScan) {
				return fmt.Errorf("%v, want %v", got, wantScan)
			}
			return nil
		}},
		{"Len", func() error {
			if got := m.Len(); got != n+1 {
				return fmt.Errorf("%d, want %d", got, n+1)
			}
			return nil
		}},
		{"Labels", func() error {
			if got := m.Labels(); !slices.Equal(got, every) {
				return fmt.Errorf("%d labels ending %v", len(got), got[max(0, len(got)-3):])
			}
			return nil
		}},
		{"Vector", func() error {
			if got, err := m.Vector(n); err != nil || !slices.Equal(got, q) {
				return fmt.Errorf("%v, %v; want %v", got, err, q)
			}
			return nil
		}},
	}
	done := make([]chan error, len(calls))
	for j, c := range calls {
		done[j] = make(chan error, 1)
		go func() { done[j] <- c.run() }()
	}
	deadline := time.Now().Add(10 * time.Second)
	for j, c := range calls {
		select {
		case err := <-done[j]:
			if err != nil {
				t.Errorf("%s during the insert: %v", c.name, err)
			}
		case <-time.After(time.Until(deadline)):
			t.Errorf("%s has not returned after 10 s with an Insert parked before it links its row", c.name)
		}
	}
	// A save, Check and Unreachable read the whole graph, so they wait for
	// the insert.
	var file bytes.Buffer
	var unreachable int
	waits := []struct {
		name string
		run  func() error
	}{
		{"WriteTo", func() error { _, err := m.WriteTo(&file); return err }},
		{"Check", m.Check},
		{"Unreachable", func() error { unreachable = m.Unreachable(); return nil }},
	}
	waited := make([]chan error, len(waits))
	for j, w := range waits {
		waited[j] = make(chan error, 1)
		go func() { waited[j] <- w.run() }()
	}
	time.Sleep(100 * time.Millisecond)
	for j, w := range waits {
		select {
		case <-waited[j]:
			t.Errorf("%s returned while an Insert was linking its row", w.name)
			waited[j] <- nil
		default:
		}
	}
	close(release)
	if err := <-inserted; err != nil {
		t.Fatal(err)
	}
	var errs []error
	for j := range waits {
		errs = append(errs, <-waited[j])
	}
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file.Bytes(), saveMutable(t, m)) {
		t.Error("the file saved during the insert differs from the one saved after it")
	}
	if want := m.Unreachable(); unreachable != want {
		t.Errorf("Unreachable during the insert gave %d, after it %d", unreachable, want)
	}
}

// Two goroutines insert, one deletes and repairs and one grows the index
// beside goroutines that search, read labels and rows, save and load, and
// check the graph, from 32 slots at M 3, so that inserts raise the top
// level while searches run: run it with -race. Each hit's label was
// inserted before the search returned and not deleted before it began, and
// its score is its row's to the bit, under Cosine too, where each search
// scales its own query.
func TestMutableInsertConcurrent(t *testing.T) {
	const labels, dim = 400, 8
	t.Run("inner product", func(t *testing.T) { insertConcurrent(t, hashVectors(labels+1, dim), labels, dim, InnerProduct, false) })
	t.Run("cosine", func(t *testing.T) {
		insertConcurrent(t, spread(14, labels+1, dim, 0.01, 100), labels, dim, Cosine, false)
	})
	t.Run("L2 of bytes", func(t *testing.T) { insertConcurrent(t, spread(14, labels+1, dim, 0.1, 10), labels, dim, L2, true) })
}

func insertConcurrent(t *testing.T, rows []float32, labels int32, dim int, metric Metric, inBytes bool) {
	const start, step = 32, 37 // label l's row is row l; 0 is never inserted
	row := func(l int32) []float32 { return rows[int(l)*dim : (int(l)+1)*dim] }
	scoreOf := func(q []float32, l int32) float64 {
		if inBytes { // that of an index over the row alone
			x, _ := Build(row(l), dim, Config{M: 3, EfConstruction: 1, Metric: metric, Bytes: true})
			return must(x.Search(q, 1, 1, nil))[0].Score
		}
		return score(metric, q, row(l))
	}
	kept := func(l int32) []float32 { // what Vector returns
		if inBytes {
			x := &Index{dim: dim, metric: metric, bytes: true}
			return x.decode(x.kept(&searcher{}, row(l)))
		}
		return row(l)
	}
	m, err := NewMutable(dim, start, Config{M: 3, EfConstruction: 16, Seed: 1, Workers: 2, Metric: metric, Bytes: inBytes})
	if err != nil {
		t.Fatal(err)
	}
	// ops orders the events: inserted[l] is taken before Insert(l) is
	// called, deleted[l] after Delete(l) returns, and a search's bounds
	// before it begins and after it returns.
	var ops atomic.Int64
	inserted, deleted := make([]atomic.Int64, labels+1), make([]atomic.Int64, labels+1)
	few := make([]int32, 0, 30) // below the filtered search's limit: it scores each row
	for l := int32(50); l <= labels; l += 50 {
		few = append(few, l)
	}
	evens := make([]int32, 0, labels/2) // above it: it searches the graph
	for l := int32(2); l <= labels; l += 2 {
		evens = append(evens, l)
	}
	done := make(chan struct{})
	stopped := func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}
	errs := make([]error, 12)
	var writers, deleter, readers sync.WaitGroup
	var full atomic.Bool // set by an inserter that finds no slot
	added := make(chan int32, labels)
	for g := range 2 {
		writers.Go(func() {
			for l := int32(1 + g); l <= labels; l += 2 {
				inserted[l].Store(ops.Add(1))
				for wait := time.Now(); ; {
					err := m.Insert(l, row(l))
					if err == nil {
						break
					}
					if !strings.Contains(err.Error(), "slots are used") || time.Since(wait) > 20*time.Second {
						errs[g] = fmt.Errorf("label %d: %w", l, err)
						return
					}
					full.Store(true)
					runtime.Gosched()
				}
				added <- l
			}
		})
	}
	live := 0
	deleter.Go(func() { // deletes every third label inserted, and repairs
		n := 0
		for l := range added {
			n++
			live++
			if n%3 == 0 {
				if err := m.Delete(l); err != nil {
					errs[2] = err
					return
				}
				deleted[l].Store(ops.Add(1))
				live--
			}
			if n%100 == 0 {
				m.Repair()
			}
		}
	})
	readers.Go(func() {
		for !stopped() {
			if c := m.Cap(); full.Swap(false) || m.Len()+m.Deleted() >= c-5 {
				if err := m.Grow(c + step); err != nil {
					errs[3] = err
					return
				}
			}
			runtime.Gosched()
		}
	})
	check := func(name string, q []float32, hits []vec.Hit, before, after int64, allowed func(int32) bool) error {
		seen := map[int32]bool{}
		for _, h := range hits {
			l := h.ID
			switch {
			case l < 1 || l > labels || seen[l]:
				return fmt.Errorf("%s returned label %d, of hits %v", name, l, hits)
			case inserted[l].Load() == 0 || inserted[l].Load() > after:
				return fmt.Errorf("%s returned label %d, not inserted before it returned", name, l)
			case deleted[l].Load() != 0 && deleted[l].Load() <= before:
				return fmt.Errorf("%s returned label %d, deleted before it began", name, l)
			case !allowed(l):
				return fmt.Errorf("%s returned label %d, which it skips", name, l)
			case h.Score != scoreOf(q, l):
				return fmt.Errorf("%s scored label %d %v, its row %v", name, l, h.Score, scoreOf(q, l))
			}
			seen[l] = true
		}
		return nil
	}
	all := func(int32) bool { return true }
	for g := 4; g < 8; g++ {
		readers.Go(func() {
			for i := g; !stopped(); i++ {
				q := row(int32(i) % labels)
				before := ops.Load()
				hits := must(m.Search(q, 5, 20, nil))
				skipped := must(m.Search(q, 5, 20, oddIDs))
				scanned := must(m.SearchFiltered(q, 5, 20, few))
				searched := must(m.SearchFiltered(q, 5, 20, evens))
				after := ops.Load()
				if err := errors.Join(
					check("Search", q, hits, before, after, all),
					check("Search skipping odd labels", q, skipped, before, after, func(l int32) bool { return l%2 == 0 }),
					check("SearchFiltered by scoring each row", q, scanned, before, after, func(l int32) bool { return l%50 == 0 }),
					check("SearchFiltered through the graph", q, searched, before, after, func(l int32) bool { return l%2 == 0 }),
				); err != nil {
					errs[g] = err
					return
				}
			}
		})
	}
	readers.Go(func() {
		for i := 0; !stopped(); i++ {
			ls := m.Labels()
			if !slices.IsSorted(ls) {
				errs[8] = errors.New("Labels is not increasing")
				return
			}
			if len(ls) > 0 {
				l := ls[i%len(ls)]
				if v, err := m.Vector(l); err == nil && !slices.Equal(v, kept(l)) {
					errs[8] = fmt.Errorf("Vector(%d) is not its row", l)
					return
				}
			}
			if m.Len() > int(labels) || m.Cap() < start || m.Dim() != dim {
				errs[8] = fmt.Errorf("Len %d, Cap %d, Dim %d", m.Len(), m.Cap(), m.Dim())
				return
			}
		}
	})
	readers.Go(func() {
		for !stopped() {
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				errs[9] = err
				return
			}
			if _, err := ReadMutable(&file, 1); err != nil {
				errs[9] = err
				return
			}
		}
	})
	readers.Go(func() {
		for !stopped() {
			if err := m.Check(); err != nil {
				errs[10] = err
				return
			}
			if u := m.Unreachable(); u < 0 || u > m.Len() {
				errs[10] = fmt.Errorf("Unreachable %d of %d", u, m.Len())
				return
			}
		}
	})
	writers.Wait()
	close(added)
	deleter.Wait()
	close(done)
	readers.Wait()
	if err := errors.Join(append(errs, m.Check())...); err != nil {
		t.Fatal(err)
	}
	if m.Len() != live {
		t.Fatalf("Len %d, want %d", m.Len(), live)
	}
}

// The same inserts, deletes, repairs and grows give the same index with
// four goroutines searching beside them as with none.
func TestMutableWritesBesideSearches(t *testing.T) {
	const steps, dim = 1200, 8
	rows := hashVectors(steps, dim)
	run := func(searchers int) []byte {
		m, err := NewMutable(dim, 300, Config{M: 6, EfConstruction: 24, Seed: 1, Workers: 2})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		var wg sync.WaitGroup
		for g := range searchers {
			wg.Go(func() {
				for i := g; ; i++ {
					select {
					case <-done:
						return
					default:
					}
					q := rows[(i%steps)*dim : (i%steps+1)*dim]
					must(m.Search(q, 5, 20, oddIDs))
					must(m.SearchFiltered(q, 5, 20, []int32{3, 30, 300}))
				}
			})
		}
		r := rand.New(rand.NewPCG(3, 3))
		var live []int32
		for i := range int32(steps) {
			if m.Len()+m.Deleted() >= m.Cap()-5 {
				if err := m.Grow(m.Cap() + 150); err != nil {
					t.Fatal(err)
				}
			}
			if err := m.Insert(i, rows[int(i)*dim:(int(i)+1)*dim]); err != nil {
				t.Fatal(err)
			}
			live = append(live, i)
			if i%3 == 2 {
				k := r.IntN(len(live))
				if err := m.Delete(live[k]); err != nil {
					t.Fatal(err)
				}
				live = slices.Delete(live, k, k+1)
			}
			if i%100 == 99 {
				m.Repair()
			}
		}
		close(done)
		wg.Wait()
		return saveMutable(t, m)
	}
	if alone, beside := run(0), run(4); !bytes.Equal(alone, beside) {
		t.Fatal("the index written beside searches differs from the one written alone")
	}
}

// An insert parked between its two increments of a node's version, while it
// changes the node's list: a search that read the version before the change
// and one that starts during it return only once the insert has changed the
// list, with the list it left, and Check finds no version left odd.
func TestSearchCopiesAgainAListAnInsertChanges(t *testing.T) {
	const n, dim = 300, 8
	all := hashVectors(n+1, dim)
	q := all[n*dim:]
	m, err := NewMutable(dim, n+1, Config{M: 6, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range int32(n) {
		if err := m.Insert(i, all[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	if lv, top := int(m.x.levels[n]), m.x.top; lv > top {
		t.Fatalf("slot %d has level %d, above the top level %d", n, lv, top)
	}
	// The first list of another node that the insert changes, found by the
	// same insert into a copy.
	c, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
	if err != nil {
		t.Fatal(err)
	}
	e, layer := int32(-1), 0
	c.x.midWrite = func(j int32, l int) {
		if e < 0 && j != n {
			e, layer = j, l
		}
	}
	if err := c.Insert(n, q); err != nil {
		t.Fatal(err)
	}
	if e < 0 {
		t.Fatal("the insert changed no other node's list")
	}
	x := m.x
	// wait fails the test if c is not closed within 5 s, so that a hook that
	// no longer fires fails it in seconds.
	wait := func(c <-chan struct{}, what string) {
		t.Helper()
		select {
		case <-c:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s after 5 s", what)
		}
	}
	read, copyList := make(chan struct{}), make(chan struct{})
	var once atomic.Bool
	x.midRead = func(j int32, l int) {
		if j == e && l == layer && once.CompareAndSwap(false, true) {
			close(read)
			<-copyList
		}
	}
	type reader struct {
		name string
		list chan []int32
	}
	search := func(name string) reader {
		r := reader{name, make(chan []int32, 1)}
		go func() {
			s := x.pool.Get().(*searcher)
			defer x.pool.Put(s)
			nb, _ := x.neighbors(s, e, layer)
			r.list <- slices.Clone(nb)
		}()
		return r
	}
	readers := []reader{search("read the version before the change")}
	wait(read, fmt.Sprintf("no search has read node %d's version on layer %d", e, layer))
	parked, release, inserted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	var parks atomic.Bool
	x.midWrite = func(j int32, l int) {
		if j == e && l == layer && parks.CompareAndSwap(false, true) {
			close(parked)
			<-release
		}
	}
	go func() { inserted <- m.Insert(n, q) }()
	wait(parked, fmt.Sprintf("the insert has not begun to change node %d's list on layer %d", e, layer))
	close(copyList)
	readers = append(readers, search("started during the change"))
	time.Sleep(100 * time.Millisecond)
	waiting := readers[:0]
	for _, r := range readers {
		select {
		case got := <-r.list:
			t.Errorf("a search that %s returned node %d's list on layer %d, %v, while the insert was changing it", r.name, e, layer, got)
		default:
			waiting = append(waiting, r)
		}
	}
	close(release)
	select {
	case err := <-inserted:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the insert has not returned 5 s after its release")
	}
	l := x.list(e, layer)
	want := l[1 : 1+l[0]]
	deadline := time.Now().Add(10 * time.Second)
	for _, r := range waiting {
		select {
		case got := <-r.list:
			if !slices.Equal(got, want) {
				t.Errorf("a search that %s returned %v, the list after the insert %v", r.name, got, want)
			}
		case <-time.After(time.Until(deadline)):
			t.Errorf("a search that %s has not returned 10 s after the insert", r.name)
		}
	}
	if err := m.Check(); err != nil {
		t.Error(err)
	}
}

// A search gives vec the rows of the slots in use, whatever the capacity,
// since vec chooses by their size how far ahead it asks for rows (D046). It
// counts them after it has read its links: an insert that runs between a
// search's start and its first list puts a row behind those in use before,
// and the search finds that row.
func TestSearchReadsOnlySlotsInUse(t *testing.T) {
	const n, dim = 600, 8
	cfg := Config{M: 6, EfConstruction: 32, Seed: 1}
	all := hashVectors(n+1, dim)
	q := all[n*dim:]
	inUse := func(name string, m *Mutable, want int) {
		t.Helper()
		if got := len(m.x.usedRows()); got != want*dim {
			t.Errorf("%s: a search gives vec %d values, %d slots of %d are in use", name, got, want, dim)
		}
	}
	m, err := NewMutable(dim, 10*n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	inUse("empty", m, 0)
	for i := range int32(n) {
		if err := m.Insert(i, all[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	inUse("after the inserts", m, n)
	if lv, top := int(m.x.levels[n]), m.x.top; lv > top {
		t.Fatalf("slot %d has level %d, above the top level %d", n, lv, top)
	}
	inserted := false
	m.x.midRead = func(int32, int) {
		if !inserted {
			inserted = true
			err = m.Insert(n, q)
		}
	}
	hits := must(m.Search(q, 10, 40, nil))
	m.x.midRead = nil
	if err != nil {
		t.Fatal(err)
	}
	if !inserted || hits[0].ID != n {
		t.Errorf("a search with an insert of its query amid it returned %v, want label %d first", hits, n)
	}
	inUse("after one more", m, n+1)
	if err := m.Delete(7); err != nil {
		t.Fatal(err)
	}
	m.Repair()
	inUse("with a freed slot", m, n+1)
	if err := m.Insert(7, all[7*dim:8*dim]); err != nil {
		t.Fatal(err)
	}
	inUse("after an insert into it", m, n+1)
	if err := m.Grow(20 * n); err != nil {
		t.Fatal(err)
	}
	inUse("grown", m, n+1)
	loaded, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
	if err != nil {
		t.Fatal(err)
	}
	inUse("loaded", loaded, n+1)
	x, err := Build(all, dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(x.usedRows()); got != len(all) {
		t.Errorf("Build: a search gives vec %d values of %d", got, len(all))
	}
	from, err := NewMutableFrom(x, 10*n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	inUse("from an Index", from, n+1)
}

// Inserts of a row of level 1 and of one of level 2 or more, each parked on
// every layer above 0 once it has linked to the row every node that links
// to it on that layer: a search for the row, its label skipped, returns k
// hits at each park, since the row's lists on the layers below were linked
// before any node linked to it.
func TestInsertLinksItsListsBeforeOthersLinkToIt(t *testing.T) {
	const dim, capacity, k, ef = 8, 1000, 10, 40
	all := hashVectors(capacity, dim)
	row := func(i int) []float32 { return all[i*dim : (i+1)*dim] }
	m, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	// From 300 on, the first slot of level 1 or more and the first after it
	// of level 2 or more whose levels are not above the levels of the slots
	// before them, so the inserts take no write lock.
	var slots []int
	top := 0
	for i, lv := range m.x.levels {
		if i >= 300 && int(lv) > len(slots) && int(lv) <= top {
			if slots = append(slots, i); len(slots) == 2 {
				break
			}
		}
		top = max(top, int(lv))
	}
	if len(slots) < 2 {
		t.Fatalf("slots %v: no slot of level 2 or more below the top level after them", slots)
	}
	next := 0 // the next label and slot to insert
	for _, n := range slots {
		for ; next < n; next++ {
			if err := m.Insert(int32(next), row(next)); err != nil {
				t.Fatal(err)
			}
		}
		next++ // n, inserted below
		level := int(m.x.levels[n])
		// The nodes the insert links to the row on each layer, counted in the
		// same insert into a copy.
		c, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
		if err != nil {
			t.Fatal(err)
		}
		links := make([]int, level+1)
		c.x.linked = func(_ int32, layer int) { links[layer]++ }
		if err := c.Insert(int32(n), row(n)); err != nil {
			t.Fatal(err)
		}
		if i := slices.Index(links, 0); i >= 0 {
			t.Fatalf("the insert of slot %d linked no node to it on layer %d", n, i)
		}
		parked, release, inserted := make(chan int), make(chan struct{}), make(chan error, 1)
		seen := make([]int, level+1)
		m.x.linked = func(_ int32, layer int) {
			if seen[layer]++; layer > 0 && seen[layer] == links[layer] {
				parked <- layer
				<-release
			}
		}
		go func() { inserted <- m.Insert(int32(n), row(n)) }()
		for range level {
			var layer int
			select {
			case layer = <-parked:
			case <-time.After(10 * time.Second):
				t.Fatalf("the insert of slot %d, level %d, has not parked on every layer above 0 after 10 s", n, level)
			}
			hits := must(m.Search(row(n), k, ef, func(l int32) bool { return l == int32(n) }))
			release <- struct{}{}
			if len(hits) != k {
				t.Errorf("a search for the row of slot %d, level %d, with its label skipped, returned %d hits once %d nodes linked to it on layer %d, %v; want %d", n, level, len(hits), links[layer], layer, hits, k)
			}
		}
		select {
		case err := <-inserted:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the insert has not returned 10 s after its release")
		}
		m.x.linked = nil
	}
}
