package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// Rows inserted one at a time in order, labelled by their row numbers, into
// a mutable index of their count give Build's graph, whose file and hits
// TestFirstVersionHashes pins, and its hits in the six settings.
func TestMutableInsertsEqualBuild(t *testing.T) {
	ix, data, queries := hashGraph(t)
	m := mustInsert(data, hashDim, hashRows, Config{M: 16, EfConstruction: 200, Seed: 1})
	sameGraphFrom(t, ix, m)
	sameHits(t, ix, m, queries)
}

// exactLive returns the top k of m's live labels that skip keeps, by the
// score of their rows for q by m's metric, ties to the lower slot.
func exactLive(m *Mutable, q []float32, k int, skip func(int32) bool) []vec.Hit {
	var all []vec.Hit
	score := scores(m.x, q)
	for i := range int32(m.used()) {
		if !m.gone(i) && !m.freed[i] && (skip == nil || !skip(m.label[i])) {
			all = append(all, vec.Hit{ID: i, Score: score(i)})
		}
	}
	slices.SortFunc(all, func(a, b vec.Hit) int {
		if vec.Better(a, b) {
			return -1
		}
		return 1
	})
	all = all[:min(k, len(all))]
	for j := range all {
		all[j].ID = m.label[all[j].ID]
	}
	return all
}

// liveSearchIsExact compares m's searches at ef equal to the capacity with
// exactLive, for k 10 and every live label, with no skip and with odd
// labels skipped. It requires the graph over the used slots not freed to be
// strongly connected on layer 0: then the search reaches every such slot,
// deleted or not, from wherever it starts (D011), since freed slots have
// no links and the entry point is not one. Searches that go along the ring,
// as while a repair is under way, need no more.
func liveSearchIsExact(t *testing.T, m *Mutable, queries []float32) error {
	lead, alone := listsLead(m), !m.x.cut.Load()
	if alone && len(m.free) == 0 && lead != m.usedGraph().StronglyConnected() {
		t.Fatalf("listsLead %v, StronglyConnected %v, with no freed slot", lead, !lead)
	}
	if alone && !lead {
		t.Fatalf("precondition: the graph over %d used slots, %d freed, is not strongly connected on layer 0", m.used(), len(m.free))
	}
	dim := m.x.dim
	for i := range len(queries) / dim {
		q := queries[i*dim : (i+1)*dim]
		for _, skip := range []func(int32) bool{nil, oddIDs} {
			for _, k := range []int{10, m.Len()} {
				got := must(m.Search(q, k, m.Cap(), skip))
				for j, h := range got {
					if _, ok := m.slot[h.ID]; !ok {
						return fmt.Errorf("query %d, k %d: label %d, deleted, returned", i, k, h.ID)
					}
					if slices.ContainsFunc(got[:j], func(g vec.Hit) bool { return g.ID == h.ID }) {
						return fmt.Errorf("query %d, k %d: label %d returned twice", i, k, h.ID)
					}
				}
				if want := exactLive(m, q, k, skip); !slices.Equal(got, want) {
					return fmt.Errorf("query %d, k %d, %d used, %d deleted: got %v, want %v", i, k, m.used(), m.Deleted(), got, want)
				}
			}
		}
	}
	return nil
}

// After random inserts, deletes and inserts again of deleted labels, a
// search with ef at least the capacity returns the exact top k among the
// live labels, and never a deleted one. The same run with deleted nodes
// not skipped must fail the check.
func TestMutableSearchIsExactOverLive(t *testing.T) {
	const capacity, dim, nq = 2000, 8, 30
	// hashVectors gives the same rows on every platform, so the graph, and
	// with it the precondition, does not depend on the runner.
	all := hashVectors(capacity+nq, dim)
	rows, queries := all[:capacity*dim], all[capacity*dim:]
	run := func(keepDel bool) error {
		m := must(NewMutable(dim, capacity, Config{M: 8, EfConstruction: 64, Seed: 1}))
		m.keepDel = keepDel
		m.SetRepairShare(0)
		r := rand.New(rand.NewPCG(5, 5))
		var live, dead []int32
		fresh := int32(3)
		for m.used() < capacity {
			if len(live) > 0 && r.IntN(3) == 0 {
				j := r.IntN(len(live))
				if err := m.Delete(live[j]); err != nil {
					t.Fatal(err)
				}
				dead = append(dead, live[j])
				live = slices.Delete(live, j, j+1)
				continue
			}
			// Labels unlike slots; a fifth of the inserts reuse a deleted label.
			var l int32
			if len(dead) > 0 && r.IntN(5) == 0 {
				j := r.IntN(len(dead))
				l = dead[j]
				dead = slices.Delete(dead, j, j+1)
			} else {
				l, fresh = fresh, fresh+7
			}
			if err := m.Insert(l, rows[m.used()*dim:(m.used()+1)*dim]); err != nil {
				t.Fatal(err)
			}
			live = append(live, l)
			if m.used()%250 == 0 {
				if err := m.Check(); err != nil {
					t.Fatal(err)
				}
				if m.Len() != len(live) || m.Deleted() != m.used()-len(live) {
					t.Fatalf("Len %d, Deleted %d; %d live of %d used", m.Len(), m.Deleted(), len(live), m.used())
				}
				if err := liveSearchIsExact(t, m, queries); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if err := run(true); err == nil {
		t.Fatal("with deleted nodes not skipped the check passed: it cannot catch a search that returns them")
	} else {
		t.Logf("deleted nodes not skipped: %v", err)
	}
}

func TestMutableRefuses(t *testing.T) {
	good := Config{M: 2, EfConstruction: 4, Seed: 1}
	for _, c := range []struct {
		dim, capacity int
		cfg           Config
	}{{0, 1, good}, {2, 0, good}, {2, 1, Config{M: 1, EfConstruction: 4}}, {2, 1, Config{M: 2}}} {
		if _, err := NewMutable(c.dim, c.capacity, c.cfg); err == nil {
			t.Errorf("NewMutable(%d, %d, %+v): no error", c.dim, c.capacity, c.cfg)
		}
	}
	m := must(NewMutable(2, 3, good))
	q := []float32{1, 0}
	if got := must(m.Search(q, 1, 10, nil)); got != nil {
		t.Fatalf("empty index: %v", got)
	}
	mustFail := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: no error", what)
		}
	}
	mustFail("row of another dimension", m.Insert(1, []float32{1}))
	if err := m.Insert(1, []float32{1, 0}); err != nil {
		t.Fatal(err)
	}
	mustFail("live label inserted again", m.Insert(1, []float32{0, 1}))
	mustFail("unknown label deleted", m.Delete(2))
	if err := m.Delete(1); err != nil {
		t.Fatal(err)
	}
	mustFail("label deleted twice", m.Delete(1))
	if got := must(m.Search(q, 1, 10, nil)); got != nil {
		t.Fatalf("no live label: %v", got)
	}
	if err := m.Insert(1, []float32{0, 1}); err != nil {
		t.Fatalf("deleted label inserted again: %v", err)
	}
	if err := m.Insert(2, []float32{-1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := m.Insert(3, []float32{1, 1}); err != nil {
		t.Fatalf("every slot used, one deleted: %v", err)
	}
	mustFail("every slot used", m.Insert(4, []float32{1, -1}))
	if m.Len() != 3 || m.Deleted() != 0 || m.Cap() != 3 {
		t.Fatalf("Len %d, Deleted %d, Cap %d; want 3, 0, 3", m.Len(), m.Deleted(), m.Cap())
	}
	if got, want := must(m.Search(q, 3, 10, nil)), []vec.Hit{{ID: 3, Score: 1}, {ID: 1, Score: 0}, {ID: 2, Score: -1}}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := must(m.Search(q, 0, 10, nil)); got != nil {
		t.Fatalf("k 0: %v", got)
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

// Check must catch a broken graph or label map.
func TestMutableCheckCatches(t *testing.T) {
	rows := hashVectors(60, 8)
	fresh := func() *Mutable {
		m := must(NewMutable(8, 60, Config{M: 4, EfConstruction: 16, Seed: 1}))
		for i := range 50 {
			if err := m.Insert(int32(100+i), rows[i*8:(i+1)*8]); err != nil {
				t.Fatal(err)
			}
		}
		// At the repair share 0.1 the fifth and the tenth delete repair:
		// 10 slots end freed and 2 deleted.
		for i := range 12 {
			if err := m.Delete(int32(100 + 3*i)); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
		if len(m.free) != 10 || m.Deleted() != 2 {
			t.Fatalf("%d freed and %d deleted slots, want 10 and 2", len(m.free), m.Deleted())
		}
		return m
	}
	for name, corrupt := range map[string]func(m *Mutable){
		"link to an unused slot":            func(m *Mutable) { m.x.list(1, 0)[1] = int32(m.used()) },
		"links in an unused slot":           func(m *Mutable) { l := m.x.list(int32(m.used()), 0); l[0], l[1] = 1, 0 },
		"deleted label still mapped":        func(m *Mutable) { m.slot[100] = 0 },
		"live label not mapped":             func(m *Mutable) { delete(m.slot, 101) },
		"live label mapped to another slot": func(m *Mutable) { m.slot[101] = 0 },
		"unused slot deleted":               func(m *Mutable) { m.deleted[m.used()] = m.turn },
		"entry point below top":             func(m *Mutable) { m.x.top++ },
		"links in a freed slot":             func(m *Mutable) { l := m.x.list(m.free[0], 0); l[0], l[1] = 1, m.slot[101] },
		"link to a freed slot":              func(m *Mutable) { m.x.list(m.slot[101], 0)[1] = m.free[0] },
		"freed slot deleted":                func(m *Mutable) { m.deleted[m.free[0]] = m.turn },
		"freed slot not marked":             func(m *Mutable) { m.freed[m.free[0]] = false },
		"free list misses a slot":           func(m *Mutable) { m.free = m.free[1:] },
		"free list repeats a slot":          func(m *Mutable) { m.free[1] = m.free[0] },
		"free list out of order":            func(m *Mutable) { m.free[0], m.free[1] = m.free[1], m.free[0] },
		"entry point on a freed slot":       func(m *Mutable) { m.x.entry = m.free[0] },
		"odd version":                       func(m *Mutable) { m.x.vers[m.slot[101]].Add(1) },
	} {
		m := fresh()
		corrupt(m)
		if err := m.Check(); err == nil {
			t.Errorf("%s: Check found nothing", name)
		}
	}
	// What is wrong with the levels of slots that no row has taken.
	for name, c := range map[string]struct {
		corrupt func(x *Index, unused []int32) // those with lists above layer 0
		want    string
	}{
		"two slots with one list": {func(x *Index, unused []int32) { x.upperOff[unused[1]] = x.upperOff[unused[0]] }, "hnsw: slot "},
		"a list of no slot":       {func(x *Index, _ []int32) { x.upper = append(x.upper, 0) }, "upper layer array size"},
		"a level above the highest": {func(x *Index, _ []int32) {
			last := len(x.levels) - 1
			rest := len(x.upper) - int(x.levels[last])*(1+x.m)
			x.levels[last], x.upperOff[last] = maxLevel+1, int32(rest)
			x.upper = append(x.upper[:rest:rest], make([]int32, (maxLevel+1)*(1+x.m))...)
		}, "hnsw: slot 59: level 31"},
	} {
		m := fresh()
		var unused []int32
		for i := int32(m.used()); int(i) < m.x.n; i++ {
			if m.x.levels[i] > 0 {
				unused = append(unused, i)
			}
		}
		if len(unused) < 2 {
			t.Fatalf("precondition: %d unused slots have lists above layer 0", len(unused))
		}
		c.corrupt(m.x, unused)
		if err := m.Check(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", name, err, c.want)
		}
	}
}

// Searches and saves run while inserts, deletes and repairs do; with -race
// this checks that they share no unguarded state. No search returns a label
// deleted before it began, and each saved file loads.
func TestMutableConcurrent(t *testing.T) {
	const capacity, dim = 600, 8
	rows := hashVectors(capacity, dim)
	m := mustInsert(rows[:100*dim], dim, capacity, Config{M: 8, EfConstruction: 32, Seed: 1, Workers: 2})
	evens := make([]int32, 200) // above the filtered search's limit at first, below it at the end
	for i := range evens {
		evens[i] = int32(2 * i)
	}
	// Labels are not inserted again. Once Delete(l) returns, gone[l] and then
	// deletes are set to the count of deletes done, so a search that loads
	// deletes at gone[l] or above began after l was deleted.
	var deletes atomic.Int64
	gone := make([]atomic.Int64, capacity)
	returnsDeleted := func(name string, before int64, hits []vec.Hit) error {
		for _, h := range hits {
			if d := gone[h.ID].Load(); d > 0 && d <= before {
				return fmt.Errorf("%s returned label %d, deleted before it began", name, h.ID)
			}
		}
		return nil
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	searchErrs := make([]error, 4)
	for g := range searchErrs {
		wg.Go(func() {
			for i := g; ; i++ {
				select {
				case <-done:
					return
				default:
				}
				q := rows[(i%capacity)*dim : (i%capacity+1)*dim]
				before := deletes.Load()
				if err := returnsDeleted("Search", before, must(m.Search(q, 5, 20, oddIDs))); err != nil {
					searchErrs[g] = err
					return
				}
				before = deletes.Load()
				if err := returnsDeleted("SearchFiltered", before, must(m.SearchFiltered(q, 5, 20, evens))); err != nil {
					searchErrs[g] = err
					return
				}
			}
		})
	}
	var saveErr error
	wg.Go(func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				saveErr = err
				return
			}
			if _, err := ReadMutable(&file, 1); err != nil {
				saveErr = err
				return
			}
		}
	})
	var errs []error
	repairs := 0
	for i := 100; i < capacity; i++ {
		errs = append(errs, m.Insert(int32(i), rows[i*dim:(i+1)*dim]))
		if i%3 == 0 {
			l, before := int32(i-50), m.Deleted()
			errs = append(errs, m.Delete(l))
			n := deletes.Load() + 1
			gone[l].Store(n)
			deletes.Store(n)
			if m.Deleted() <= before {
				repairs++
			}
		}
		if i%25 == 0 && m.Deleted() > 0 {
			m.Repair()
			repairs++
		}
	}
	close(done)
	wg.Wait()
	if err := errors.Join(append(append(errs, searchErrs...), m.Check(), saveErr)...); err != nil {
		t.Fatal(err)
	}
	if repairs < 15 {
		t.Fatalf("%d repairs: too few to test searches beside them", repairs)
	}
}

// After a stream of inserts, deletes, inserts of deleted labels into other
// slots and repairs that free slots for other labels, Vector returns a copy
// of each live label's row, the row it was last inserted with, Labels
// returns the live labels in increasing order, and a deleted or unknown
// label is the error Delete gives; the same holds for the index saved and
// loaded back.
func TestMutableVectorAndLabels(t *testing.T) {
	const capacity, dim, ops = 400, 8, 3000
	rows := hashVectors(ops, dim)
	m := must(NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 4}))
	if got := m.Labels(); len(got) != 0 {
		t.Fatalf("empty index: Labels %v", got)
	}
	s := &stream{r: rand.New(rand.NewPCG(4, 4)), rows: rows, dim: dim, maxLive: capacity - capacity/10}
	s.run(t, ops, []*Mutable{m}, nil)
	if s.fresh <= capacity {
		t.Fatalf("%d labels inserted: no slot held two labels", s.fresh)
	}
	loaded := must(ReadMutable(bytes.NewReader(saveMutable(t, m)), 1))
	live := slices.Sorted(slices.Values(s.live))
	for _, x := range []*Mutable{m, loaded} {
		if got := x.Labels(); !slices.Equal(got, live) {
			t.Fatalf("Labels returned %d labels, not the %d live ones in increasing order", len(got), len(live))
		}
		for _, l := range live {
			v, err := x.Vector(l)
			if err != nil || !slices.Equal(v, rows[int(l)*dim:(int(l)+1)*dim]) {
				t.Fatalf("Vector(%d): %v, %v; want its row", l, v, err)
			}
			v[0]++ // a copy: the index keeps its row
		}
		for _, l := range append(slices.Clone(s.dead[:min(len(s.dead), 50)]), s.fresh, -1) {
			want := fmt.Sprintf("hnsw: label %d is not in the index", l)
			if v, err := x.Vector(l); v != nil || err == nil || err.Error() != want {
				t.Fatalf("Vector(%d) of a deleted or unknown label: %v, %v; want %q", l, v, err, want)
			}
		}
	}
	if v, _ := m.Vector(live[0]); !slices.Equal(v, rows[int(live[0])*dim:(int(live[0])+1)*dim]) {
		t.Fatal("a change to the returned row changed the index")
	}
}
