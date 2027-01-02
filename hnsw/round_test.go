package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// amid is an index of 600 rows, and room for capacity, amid the round of a repair that
// 60 deletes began, five deletes later: label l has row l of data. The nodes on the highest
// levels are among the 60, the entry point too.
func amid(t *testing.T, p phase, capacity int, data []float32) *Mutable {
	t.Helper()
	const n, dim = 600, 8
	m, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2})
	err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim]))
	labels := upTo(n)
	slices.SortStableFunc(labels, func(a, b int32) int { return int(m.x.levels[m.slot[b]]) - int(m.x.levels[m.slot[a]]) })
	r := rand.New(rand.NewPCG(1, 21))
	r.Shuffle(n-10, func(i, j int) { labels[10+i], labels[10+j] = labels[10+j], labels[10+i] })
	for _, l := range labels[:60] {
		err = errors.Join(err, m.Delete(l))
	}
	if m.round.phase != relinking {
		t.Fatalf("60 deletes left the repair in phase %d", m.round.phase)
	}
	for _, l := range labels[60:65] {
		err = errors.Join(err, m.Delete(l))
	}
	for m.round.phase < p {
		m.part(40)
	}
	m.part(40)
	if err = errors.Join(err, m.Check()); err != nil || m.round.phase != p || m.Deleted() > 65 {
		t.Fatalf("phase %d, want %d, with %d deleted nodes: %v", m.round.phase, p, m.Deleted(), err)
	}
	return m
}

// Whatever comes while a repair is between two parts, the index stays whole, inserts link
// to no node that the repair takes out, and the nodes deleted since it began are left for
// the next one.
func TestAmidARound(t *testing.T) {
	partsOf(t, 40)
	const n, dim, capacity = 600, 8, 700
	data := hashVectors(1200, dim)
	row := func(l int32) []float32 { return data[l*dim:][:dim] }
	queries := hashVectors(1210, dim)[1200*dim:]
	end := func(t *testing.T, m *Mutable, left int) {
		t.Helper()
		for m.round.phase != resting {
			if m.part(partWork); m.Check() != nil {
				t.Fatal(m.Check())
			}
		}
		if m.Deleted() != left {
			t.Errorf("%d deleted nodes are left, want %d", m.Deleted(), left)
		}
	}
	for p := relinking; p <= placing; p++ {
		run := func(name string, f func(t *testing.T, m *Mutable) error) {
			t.Run(fmt.Sprintf("%s in phase %d", name, p), func(t *testing.T) {
				m := amid(t, p, capacity, data)
				if err := errors.Join(f(t, m), m.Check()); err != nil {
					t.Error(err)
				}
			})
		}
		run("nothing", func(t *testing.T, m *Mutable) error {
			end(t, m, 5)
			return nil
		})
		run("a save", func(t *testing.T, m *Mutable) error {
			g, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
			if err != nil {
				return err
			}
			if !slices.Equal(g.Labels(), m.Labels()) || g.Deleted() > m.Deleted() || g.Deleted() < 5 || p > relinking && g.Deleted() != 5 {
				return fmt.Errorf("loaded with %d rows and %d deleted, saved with %d and %d", g.Len(), g.Deleted(), m.Len(), m.Deleted())
			}
			err = errors.Join(liveSearchIsExact(t, m, queries), liveSearchIsExact(t, g, queries), g.Check())
			byLists(g.x, func() { // v0.12.0 has no ring
				if miss := own(g, data, dim, g.Labels()); miss > n/50 {
					err = errors.Join(err, fmt.Errorf("by the lists alone searches for themselves miss %d of %d rows", miss, g.Len()))
				}
			})
			g.Repair()
			end(t, g, 0)
			return errors.Join(err, g.Check())
		})
		run("a share of 0", func(t *testing.T, m *Mutable) error {
			m.SetRepairShare(0) // stops the round where it is
			at := m.round.at
			var err error
			for _, l := range m.Labels()[:100] {
				err = errors.Join(err, m.Delete(l))
			}
			if m.round.phase != p || m.round.at != at {
				return fmt.Errorf("%v, and the repair went on to slot %d of phase %d", err, m.round.at, m.round.phase)
			}
			m.SetRepairShare(0.1)
			for l := int32(0); m.round.phase == p && m.round.at == at; l++ {
				if _, live := m.slot[l]; live {
					err = errors.Join(err, m.Delete(l))
				}
			}
			return err
		})
		run("a save with no row left", func(t *testing.T, m *Mutable) error {
			m.SetRepairShare(0)
			var err error
			for _, l := range m.Labels() {
				err = errors.Join(err, m.Delete(l))
			}
			g, load := ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
			if err = errors.Join(err, load); err != nil {
				return err
			}
			if err = errors.Join(g.Insert(0, row(0)), g.Check()); len(must(g.Search(row(0), 10, 50, nil))) != 1 {
				err = errors.Join(err, errors.New("the only row is not found"))
			}
			return err
		})
		run("a Repair", func(t *testing.T, m *Mutable) error {
			m.Repair()
			end(t, m, 0)
			// The same deletes with a Repair where the round began.
			w := amid(t, p, capacity, data)
			once, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 1})
			err = errors.Join(err, once.InsertAll(upTo(n), data[:n*dim]))
			once.SetRepairShare(0)
			first := []int32{}
			for l := range int32(n) {
				if _, live := w.slot[l]; !live {
					first = append(first, l)
				}
			}
			last := func(l int32) bool { return slices.Contains(w.deletedSince(), l) }
			for _, l := range first {
				if !last(l) {
					err = errors.Join(err, once.Delete(l))
				}
			}
			once.Repair()
			for _, l := range first {
				if last(l) {
					err = errors.Join(err, once.Delete(l))
				}
			}
			once.Repair()
			once.SetRepairShare(0.1)
			if !bytes.Equal(saveMutable(t, m), saveMutable(t, once)) {
				return errors.New("the graph is not that of two repairs at once")
			}
			return err
		})
		run("a Grow", func(t *testing.T, m *Mutable) error {
			w := amid(t, p, capacity+300, data)
			err := m.Grow(capacity + 300)
			for _, x := range []*Mutable{m, w} {
				err = errors.Join(err, x.InsertAll(upTo(n + 200)[n:], data[n*dim:(n+200)*dim])) // into the new slots too
				for l := range int32(200) {
					if _, live := x.slot[l]; live {
						err = errors.Join(err, x.Delete(l))
					}
				}
			}
			return errors.Join(err, sameRound(m, w), w.Check())
		})
		run("an InsertAll", func(t *testing.T, m *Mutable) error {
			err := errors.Join(m.InsertAll([]int32{n}, row(n)), m.Check(), m.InsertAll(upTo(n + 90)[n+1:], data[(n+1)*dim:(n+90)*dim]), m.Check())
			end(t, m, 5)
			return errors.Join(err, liveSearchIsExact(t, m, queries))
		})
		run("no slot left", func(t *testing.T, m *Mutable) error {
			var err error
			l := int32(n)
			for ; len(m.free) > 0 || m.used() < capacity; l++ {
				err = errors.Join(err, m.Insert(l, row(l)))
			}
			before := m.Deleted()
			err = errors.Join(err, m.Check(), m.Insert(l, row(l)))
			if m.Deleted() != 0 || before == 0 {
				return fmt.Errorf("an insert into the full index left %d of %d deleted nodes", m.Deleted(), before)
			}
			return err
		})
		run("a delete of the entry point", func(t *testing.T, m *Mutable) error {
			err := errors.Join(m.Delete(m.label[m.x.entry]), m.Check(), m.Insert(n, row(n)), m.Check())
			end(t, m, 6)
			for l := int32(0); m.round.phase == resting; l++ {
				if _, live := m.slot[l]; live {
					err = errors.Join(err, m.Delete(l), m.Check())
				}
			}
			return errors.Join(err, m.Insert(n+1, row(n+1)))
		})
	}
}

// An index saved amid a round loads as one that no repair is at, also by the lists alone,
// as in v0.12.0: searches come away from the entry point, though the round takes out all
// nodes of the highest levels, and rows that were deleted twice and come again are found.
// They take the place of deleted nodes.
func TestSaveAmidARound(t *testing.T) {
	const n, dim, group = 300, 8, 40
	var saves [placing + 1]int
	taken := 0
	for seed := range uint64(6) {
		metric := Metric(seed / 2 % 3)
		if seed%2 == 1 {
			metric = L2 + Metric(seed/2%2) // by InnerProduct a longer copy comes first
		}
		m, err := NewMutable(dim, n+2*group, Config{M: 6, EfConstruction: 40, Seed: seed, Metric: metric, Workers: 2})
		labels := upTo(n)
		slices.SortStableFunc(labels, func(a, b int32) int { return int(m.x.levels[b]) - int(m.x.levels[a]) })
		data, twice := hashVectors(n, dim), labels[:group]
		if seed%2 == 1 { // they are near copies of one row
			for _, l := range twice {
				for j := range dim {
					data[int(l)*dim+j] = data[int(labels[group])*dim+j] + float32(.001*data[int(l)*dim+j])
				}
			}
		}
		insert := func(m *Mutable, labels []int32) {
			for _, l := range labels {
				err = errors.Join(err, m.Insert(l, data[l*dim:][:dim]))
			}
		}
		insert(m, upTo(n))
		m.SetRepairShare(0)
		for k := range 2 {
			if k == 1 {
				insert(m, twice)
			}
			for _, l := range twice {
				err = errors.Join(err, m.Delete(l))
			}
		}
		for m.begin(); m.round.phase != resting; m.part([]int{relinking: 512, 512, 512, 512, 8192}[m.round.phase]) {
			saves[m.round.phase]++
			g, load := ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
			if err = errors.Join(err, load); err != nil {
				t.Fatal(err)
			}
			deleted := g.Deleted()
			insert(g, twice)
			taken += deleted - g.Deleted()
			for _, l := range twice {
				if len(g.x.links(g.s, g.slot[l])) == 0 {
					t.Errorf("seed %d, phase %d: row %d has no links", seed, m.round.phase, l)
				}
			}
			miss, lists := own(g, data, dim, upTo(n)), 0
			byLists(g.x, func() { lists = own(g, data, dim, upTo(n)) })
			if err = errors.Join(err, g.Check()); err != nil || miss > 0 || lists > 2 {
				t.Errorf("seed %d, phase %d: %v, and searches miss %d rows, by the lists alone %d", seed, m.round.phase, err, miss, lists)
			}
		}
	}
	t.Logf("saves in each phase %v, %d rows took a node", saves, taken)
	if slices.Min(saves[relinking:]) == 0 || taken == 0 {
		t.Errorf("precondition: saves in each phase %v, and %d rows took a node", saves, taken)
	}
}

// deletedSince returns the labels deleted since the round began.
func (m *Mutable) deletedSince() (labels []int32) {
	for i := range int32(m.used()) {
		if m.deleted[i] == m.turn {
			labels = append(labels, m.label[i])
		}
	}
	return labels
}

// A round begins with the delete by which the share is reached, none at share 0, and ends
// before the next is due, with a small share too.
func TestRoundsBeginAtTheShare(t *testing.T) {
	const n, dim = 4000, 4
	data := hashVectors(n, dim)
	for _, share := range []float64{0, 0.01, 0.1, 0.3} {
		m, err := NewMutable(dim, n, Config{M: 4, EfConstruction: 8, Seed: 1})
		err = errors.Join(err, m.InsertAll(upTo(n), data))
		m.SetRepairShare(share)
		began := 0
		for l := range int32(n / 2) {
			rested, before := m.round.phase == resting, m.Deleted()
			err = errors.Join(err, m.Delete(l))
			nodes := m.Len() + before + 1
			due := share > 0 && float64(before+1) >= share*float64(nodes)
			if rested && (due != (m.round.phase != resting || m.Deleted() <= before) || due && float64(before) >= share*float64(nodes)) {
				t.Fatalf("share %v: with %d of %d nodes deleted a round began: %v", share, before+1, nodes, !due)
			}
			if rested && due {
				began++
			}
		}
		if err = errors.Join(err, m.Check()); err != nil {
			t.Fatal(err)
		}
		if share == 0 && (began > 0 || m.Deleted() != n/2) || share > 0 && began == 0 {
			t.Errorf("share %v: %d rounds began, and %d deleted nodes are left", share, began, m.Deleted())
		}
	}
}

// The lists of the nodes that a repair takes out are emptied only once the searches that
// can have come to one have ended.
func TestRepairWaitsForSearches(t *testing.T) {
	partsOf(t, 40)
	data := hashVectors(1200, 8)
	m := amid(t, relinking, 700, data)
	var gone int32
	for i := range int32(m.used()) {
		if m.doomed(i) && int(i) > int(m.round.at) {
			gone = i
		}
	}
	parked, release := make(chan struct{}), make(chan struct{})
	m.x.midRead = func(i int32, layer int) {
		if i == gone && layer == 0 {
			m.x.midRead = nil
			close(parked)
			<-release
		}
	}
	found := make(chan int)
	go func() { found <- len(must(m.Search(slices.Clone(m.x.vec(gone)), 10, 600, nil))) }()
	<-parked
	done := make(chan struct{})
	go func() {
		m.finish()
		close(done)
	}()
	select {
	case <-done:
		t.Error("the repair freed a slot while a search was at its node")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if n := <-found; n != 10 {
		t.Errorf("the search found %d rows", n)
	}
	<-done
	if err := m.Check(); err != nil {
		t.Error(err)
	}
}

// Rows get another place on the ring only while no search runs, which could miss them.
func TestMovesWaitForSearches(t *testing.T) {
	partsOf(t, 256)
	const n = 300
	rows := make([]float32, n*n) // one-hot: the lists lead to few
	for i := range n {
		rows[i*n+i] = 1
	}
	m, err := NewMutable(n, n, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: L2})
	err = errors.Join(err, m.InsertAll(upTo(n), rows))
	for l := int32(0); m.round.phase != placing; l++ {
		err = errors.Join(err, m.Delete(l))
	}
	m.mu.RLock() // as a search does
	done := make(chan struct{})
	go func() {
		for m.round.phase != resting {
			m.part(partWork)
		}
		close(done)
	}()
	select {
	case <-done:
		t.Error("rows moved while a search ran, or none did")
	case <-time.After(100 * time.Millisecond):
	}
	m.mu.RUnlock()
	<-done
	if err = errors.Join(err, m.Check()); err != nil {
		t.Error(err)
	}
}

// A search that comes to a node while a repair changes its list waits, and reads the new one.
func TestSearchWaitsForANewList(t *testing.T) {
	partsOf(t, 40)
	m := amid(t, relinking, 700, hashVectors(1200, 8))
	m.workers = 1
	node, on, read := int32(-1), 0, make(chan []int32, 1)
	m.x.midWrite = func(i int32, layer int) {
		if node >= 0 {
			return
		}
		node, on = i, layer
		go func() {
			nb, _ := m.x.neighbors(m.x.newSearcher(), i, layer)
			read <- nb
		}()
		select {
		case nb := <-read:
			t.Errorf("a search read %v amid the change", nb)
			read <- nb
		case <-time.After(100 * time.Millisecond):
		}
	}
	m.finish()
	if l := m.x.list(node, on); !slices.Equal(<-read, l[1:1+l[0]]) {
		t.Error("a search did not read the new list")
	}
}

// A search does not return a label that is deleted before its skip function takes it. By
// this package store hides a label until Delete returned.
func TestSearchAsksSkipFirst(t *testing.T) {
	data := hashVectors(300, 8)
	m, err := NewMutable(8, 300, Config{M: 6, EfConstruction: 32, Seed: 1})
	if err = errors.Join(err, m.InsertAll(upTo(300), data)); err != nil {
		t.Fatal(err)
	}
	hits := must(m.Search(data[:8], 10, 50, func(l int32) bool {
		if _, live := m.slot[l]; l == 0 && live {
			err = m.Delete(0)
		}
		return false
	}))
	if err != nil || len(hits) != 10 || m.Len() != 299 || hits[0].ID == 0 {
		t.Errorf("%v, and a search returned %v", err, hits)
	}
}

// Searches that run beside the parts of repairs find the rows that nobody touches, go
// through no slot while it is given to another row, and return no label twice.
func TestSearchesBesideRounds(t *testing.T) {
	const kept, others, dim = 1000, 1000, 8
	data := hashVectors(kept+others, dim)
	m, err := NewMutable(dim, 2400, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2})
	if err = errors.Join(err, m.InsertAll(upTo(kept+others), data)); err != nil {
		t.Fatal(err)
	}
	var done atomic.Bool
	var searches, missed atomic.Int64
	var wg sync.WaitGroup
	for g := range uint64(3) {
		wg.Go(func() {
			for r := rand.New(rand.NewPCG(g, 22)); !done.Load(); {
				l := r.Int32N(kept)
				hits := must(m.Search(data[l*dim:][:dim], 2, 2400, nil))
				searches.Add(1)
				if len(hits) != 2 || hits[0].ID == hits[1].ID {
					t.Errorf("a search for row %d returns %v", l, hits)
				} else if hits[0].ID != l && hits[1].ID != l {
					missed.Add(1)
				}
			}
		})
	}
	rounds, r := 0, rand.New(rand.NewPCG(3, 22))
	for start := time.Now(); time.Since(start) < 2*time.Second || rounds < 3; {
		l, before := kept+r.Int32N(others), m.round.phase
		err = errors.Join(err, m.Delete(l), m.Insert(l, data[l*dim:][:dim]))
		if before != resting && m.round.phase == resting {
			rounds++
		}
	}
	done.Store(true)
	wg.Wait()
	if err = errors.Join(err, m.Check()); err != nil || missed.Load() > searches.Load()/1000 {
		t.Errorf("%v; beside %d rounds %d of %d searches missed a row that was there throughout", err, rounds, missed.Load(), searches.Load())
	}
	t.Logf("%d rounds, %d searches, %d missed", rounds, searches.Load(), missed.Load())
}

// Once a round has ended searches go by the lists alone if these suffice, also where rows
// came and went during the walk that tells it.
func TestListsAloneAfterARound(t *testing.T) {
	partsOf(t, 512)
	const n, dim = 1000, 8
	data := hashVectors(n, dim)
	m, err := NewMutable(dim, 3*n, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 2})
	if err = errors.Join(err, m.InsertAll(upTo(n), data)); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(4, 23))
	rounds, amid, alone := 0, 0, 0
	for rounds < 12 {
		l, before := r.Int32N(n), m.round.phase
		err = errors.Join(err, m.Delete(l), m.Insert(l, data[l*dim:][:dim]))
		if before >= walking {
			amid++
		}
		if before != resting && m.round.phase == resting {
			rounds++
			if !m.x.cut.Load() {
				alone++
			} else if listsLead(m) {
				t.Logf("round %d: the lists suffice, and searches go along the ring", rounds)
			}
		}
	}
	if err = errors.Join(err, m.Check()); err != nil || alone < 11 || amid < 50 {
		t.Errorf("%v; after %d of %d rounds searches go by the lists alone, with %d inserts during the walks", err, alone, rounds, amid)
	}
}

// After a round searches go by the lists alone only if these suffice, also where an insert
// dropped a link that the walk had gone along.
func TestLinksDroppedDuringTheWalk(t *testing.T) {
	partsOf(t, 16)
	const n, dim, seeds = 300, 8, 150
	alone := 0
	for seed := range uint64(seeds) {
		r, data := rand.New(rand.NewPCG(seed, 25)), make([]float32, 3*n/2*dim)
		for i := range data {
			data[i] = r.Float32()
		}
		m, err := NewMutable(dim, 2*n, Config{M: 4, EfConstruction: 10, Seed: seed, Metric: L2})
		err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim]))
		for l := int32(0); m.round.phase != walking; l++ {
			err = errors.Join(err, m.Delete(l))
		}
		m.part(n)
		err = errors.Join(err, insertRows(m, data, n, 3*n/2))
		for m.round.phase != resting {
			m.part(partWork)
		}
		if err = errors.Join(err, m.Check()); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
		if !m.x.cut.Load() {
			alone++
		}
	}
	if alone < 50 {
		t.Errorf("precondition: the lists suffice after %d of %d rounds", alone, seeds)
	}
}

// Rows whose descent ends in a group of near copies that the repair takes out, from which
// no list leads away, are in reach, one by one and in one call. In one call most link to
// each other alone, as they do once the group is gone.
func TestInsertAmidDoomedGroup(t *testing.T) {
	partsOf(t, 1)
	const n, dim = 300, 8
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 24))
		rows := make([]float32, (n+20)*dim)
		for i := range rows { // every tenth row is of the group, and all of the last 20
			if l := i / dim; l%10 == 0 || l >= n {
				rows[i] = 10 + r.Float32()/1000
			} else {
				rows[i] = r.Float32()
			}
		}
		m, err := NewMutable(dim, 2*n, Config{M: 3, EfConstruction: 10, Seed: seed, Metric: L2})
		err = errors.Join(err, m.InsertAll(upTo(n), rows[:n*dim]))
		m.SetRepairShare(0)
		err = errors.Join(err, deleteEach(m, 0, n, 10))
		m.SetRepairShare(0.1)
		if err = errors.Join(err, m.Delete(1)); m.round.phase != relinking {
			t.Fatalf("a repair is in phase %d", m.round.phase)
		}
		if seed%2 == 0 {
			err = m.InsertAll(upTo(n + 20)[n:], rows[n*dim:])
		}
		for l := int32(n); l < n+20; l++ {
			if seed%2 == 1 {
				err = m.Insert(l, rows[l*dim:][:dim])
			}
			if err = errors.Join(err, m.Check()); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			if hits := must(m.Search(rows[l*dim:][:dim], 1, 2*n, nil)); hits[0].ID != l {
				t.Errorf("seed %d: a search for the row returns %v", seed, hits)
			}
		}
	}
}

// The rows of a call amid a repair get no place behind a node that it takes out, also where
// only the ring leads to that node: once the ring goes past the node it would go past
// them too.
func TestPlacesAmidARound(t *testing.T) {
	partsOf(t, 64)
	const n, dim = 1000, 32
	data := aroundOne(n+128, dim)
	m, err := NewMutable(dim, n+128, Config{M: 3, EfConstruction: 20, Seed: 1, Workers: 2, Metric: L2})
	if err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim])); !m.x.cut.Load() {
		t.Fatal("precondition: the lists lead to every row")
	}
	for l := int32(n - 1); m.round.phase != relinking || int(m.round.at) < n/2; l-- {
		err = errors.Join(err, m.Delete(l))
	}
	if err = errors.Join(err, m.InsertAll(upTo(n + 128)[n:], data[n*dim:]), m.Check()); err != nil {
		t.Fatal(err)
	}
	for m.round.phase != resting {
		if m.part(partWork); m.Check() != nil {
			t.Fatal(m.Check())
		}
	}
}

// Calls of many long rows by Cosine come amid each phase of a repair: their rows find
// places on the ring (D121) while lists get new links and keep old ones (D115). The index
// stays whole, and a search for each row finds it.
func TestCallsAmidARepairByCosine(t *testing.T) {
	const n, more, dim = 1500, 150, 192
	data := hashVectors(n+more, dim)
	for i := n / 2 * dim; i < len(data); i++ { // half of the rows are in 15 groups of near copies
		data[i] = data[i/dim%15*dim+i%dim] + .01*data[i]
	}
	for p := relinking; p <= placing; p++ {
		t.Run(fmt.Sprintf("phase %d", p), func(t *testing.T) {
			t.Parallel()
			m, err := NewMutable(dim, n+more, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 2, Metric: Cosine})
			if err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim])); !m.x.cut.Load() {
				t.Fatal("precondition: the lists lead to every row")
			}
			var again []int32
			var rows []float32
			for k := int32(0); m.round.phase == resting; k += 7 {
				l := n/2 + k%(n/2) // of the groups, as the rows of the call
				err = errors.Join(err, m.Delete(l))
				again, rows = append(again, l), append(rows, data[l*dim:][:dim]...)
			}
			for m.round.phase < p || p == relinking && m.round.at < n/2 {
				m.part(40)
			}
			m.part(40)
			if m.round.phase != p {
				t.Fatalf("precondition: the repair is in phase %d", m.round.phase)
			}
			err = errors.Join(err, m.InsertAll(upTo(n + more)[n:], data[n*dim:]), m.Check())
			if m.round.phase != p {
				t.Errorf("precondition: the call ended the phase")
			}
			for m.round.phase != resting {
				m.part(partWork)
				err = errors.Join(err, m.Check())
			}
			if err = errors.Join(err, m.InsertAll(again, rows), m.Check(), allLead(m.x, slices.Collect(maps.Values(m.slot)))); err != nil {
				t.Fatal(err)
			}
			for l := range int32(n + more) {
				if hits := must(m.Search(data[l*dim:][:dim], 1, 1000, nil)); hits[0].ID != l {
					t.Errorf("a search for row %d finds %v", l, hits)
				}
			}
		})
	}
}
