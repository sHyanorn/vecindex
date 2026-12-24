package hnsw

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// inGraphStronglyConnected reports whether every used slot not freed reaches
// every other on layer 0, deleted slots included.
func inGraphStronglyConnected(m *Mutable) bool {
	x := m.x
	var nodes []int32
	for i := range int32(m.used()) {
		if !m.freed[i] {
			nodes = append(nodes, i)
		}
	}
	if len(nodes) == 0 {
		return true
	}
	back := make(map[int32][]int32)
	for _, i := range nodes {
		l := x.list(i, 0)
		for _, j := range l[1 : 1+l[0]] {
			back[j] = append(back[j], i)
		}
	}
	reach := func(next func(int32) []int32) int {
		seen := map[int32]bool{nodes[0]: true}
		stack := []int32{nodes[0]}
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, j := range next(i) {
				if !seen[j] {
					seen[j] = true
					stack = append(stack, j)
				}
			}
		}
		return len(seen)
	}
	fwd := func(i int32) []int32 { l := x.list(i, 0); return l[1 : 1+l[0]] }
	return reach(fwd) == len(nodes) && reach(func(i int32) []int32 { return back[i] }) == len(nodes)
}

// sameState returns an error naming the first part in which a and b differ:
// rows, links, levels, labels, marks, free list, entry point or label map.
func sameState(a, b *Mutable) error {
	x, y := a.x, b.x
	switch {
	case a.used() != b.used() || a.ndel != b.ndel:
		return fmt.Errorf("used %d and %d, deleted %d and %d", a.used(), b.used(), a.ndel, b.ndel)
	case x.metric != y.metric:
		return fmt.Errorf("metrics %d and %d", x.metric, y.metric)
	case !slices.Equal(x.data, y.data):
		return fmt.Errorf("rows differ")
	case !slices.Equal(x.inv, y.inv):
		return fmt.Errorf("inverse lengths differ")
	case !slices.Equal(x.links0, y.links0) || !slices.Equal(x.upper, y.upper):
		return fmt.Errorf("links differ")
	case !slices.Equal(x.levels, y.levels) || !slices.Equal(x.upperOff, y.upperOff):
		return fmt.Errorf("levels differ")
	case !slices.Equal(a.label, b.label) || !slices.Equal(a.deleted, b.deleted) || !slices.Equal(a.freed, b.freed):
		return fmt.Errorf("labels or marks differ")
	case !slices.Equal(a.free, b.free):
		return fmt.Errorf("free lists %v and %v", a.free, b.free)
	case x.entry != y.entry || x.top != y.top:
		return fmt.Errorf("entry points %d and %d at levels %d and %d", x.entry, y.entry, x.top, y.top)
	case !maps.Equal(a.slot, b.slot):
		return fmt.Errorf("label maps differ")
	}
	return nil
}

// After a repair no list on any layer holds a deleted node, the deleted
// slots are freed, a deleted entry point has given way to the lowest live
// slot of the highest live level, and the next insert takes the lowest
// freed slot with the level drawn for it.
func TestRepairRemovesDeleted(t *testing.T) {
	const capacity, n, dim = 1000, 800, 8
	rows := hashVectors(capacity, dim)
	m, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 3})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	for i := range n {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	levels := slices.Clone(m.x.levels)
	entry := m.x.entry
	dead := map[int32]bool{entry: true}
	r := rand.New(rand.NewPCG(2, 2))
	for len(dead) < n*3/10 {
		dead[int32(r.IntN(n))] = true
	}
	for i := range dead {
		if err := m.Delete(m.label[i]); err != nil {
			t.Fatal(err)
		}
	}
	// The expected entry point: the lowest live slot of the highest live level.
	want := int32(-1)
	for i := range int32(n) {
		if !dead[i] && (want < 0 || m.x.levels[i] > m.x.levels[want]) {
			want = i
		}
	}
	m.Repair()
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if m.Deleted() != 0 || m.Len() != n-len(dead) || len(m.free) != len(dead) {
		t.Fatalf("Deleted %d, Len %d, %d freed; want 0, %d, %d", m.Deleted(), m.Len(), len(m.free), n-len(dead), len(dead))
	}
	for i := range int32(n) {
		if dead[i] {
			if !m.freed[i] {
				t.Fatalf("deleted slot %d is not freed", i)
			}
			continue
		}
		for layer := 0; layer <= int(m.x.levels[i]); layer++ {
			l := m.x.list(i, layer)
			if j := slices.IndexFunc(l[1:1+l[0]], func(j int32) bool { return dead[j] }); j >= 0 {
				t.Fatalf("slot %d still links to deleted slot %d on layer %d", i, l[1+j], layer)
			}
		}
	}
	if m.x.entry != want || m.x.top != int(m.x.levels[want]) {
		t.Fatalf("entry point %d at level %d, want %d at level %d (deleted entry point %d)", m.x.entry, m.x.top, want, m.x.levels[want], entry)
	}
	lowest := slices.Min(slices.Collect(maps.Keys(dead)))
	if err := m.Insert(5000, rows[n*dim:(n+1)*dim]); err != nil {
		t.Fatal(err)
	}
	if s := m.slot[5000]; s != lowest || m.freed[s] || !slices.Equal(m.x.levels, levels) {
		t.Fatalf("insert took slot %d, want the lowest freed slot %d with its level kept", s, lowest)
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

// An insert into a freed slot whose level is above the top level becomes the
// entry point and selects up to 2M neighbors on layer 0, as any insert into
// a freed slot does (D021).
func TestInsertIntoFreedEntrySlot(t *testing.T) {
	const n, dim, M = 300, 16, 4
	rows := hashVectors(n+1, dim)
	m, err := NewMutable(dim, n, Config{M: M, EfConstruction: 64, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	// With every node of the top level deleted, each freed slot is above the
	// new top level.
	for top := m.x.top; m.x.top == top; m.Repair() {
		if err := m.Delete(m.label[m.x.entry]); err != nil {
			t.Fatal(err)
		}
	}
	i := m.free[len(m.free)-1] // the slot the insert takes
	if err := m.Insert(n, rows[n*dim:]); err != nil {
		t.Fatal(err)
	}
	if links := m.x.list(i, 0)[0]; m.x.entry != i || links <= M {
		t.Errorf("entry point %d, want slot %d; it holds %d links on layer 0, want more than M, %d", m.x.entry, i, links, M)
	}
	if err := m.Check(); err != nil {
		t.Error(err)
	}
}

// Finite rows can have inner products that overflow float32: a sum of
// +Inf and -Inf products is NaN, and a NaN distance is unequal to itself.
// A repair must still write each node once into a list, so that the saved
// index loads (D027).
func TestRepairWithNaNDistances(t *testing.T) {
	const n, dim = 40, 4
	r := rand.New(rand.NewPCG(1, 1))
	m, err := NewMutable(dim, n, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	for i := range n {
		row := make([]float32, dim)
		for j := range row {
			row[j] = 1e20 * float32(2*r.IntN(2)-1) // each product overflows to +Inf or -Inf
		}
		if err := m.Insert(int32(i), row); err != nil {
			t.Fatal(err)
		}
	}
	if d := vec.Dot32(m.x.vec(0), m.x.vec(1)); d == d {
		t.Fatalf("rows 0 and 1 have the inner product %v, want NaN", d)
	}
	for i := range 10 {
		if err := m.Delete(int32(3 * i)); err != nil {
			t.Fatal(err)
		}
	}
	m.Repair()
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err != nil {
		t.Fatal(err)
	}
}

// Deleting every label and repairing leaves an empty index that takes
// inserts again, the first of them as the entry point.
func TestRepairAllDeleted(t *testing.T) {
	const n, dim = 40, 8
	rows := hashVectors(n+1, dim)
	m, err := NewMutable(dim, n, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	for i := range n {
		if err := m.Delete(int32(i)); err != nil {
			t.Fatal(err)
		}
	}
	m.Repair()
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if m.Len() != 0 || m.Deleted() != 0 || len(m.free) != n || m.Search(rows[:dim], 1, 10, nil) != nil {
		t.Fatalf("Len %d, Deleted %d, %d freed after deleting all", m.Len(), m.Deleted(), len(m.free))
	}
	if err := m.Insert(7, rows[n*dim:]); err != nil {
		t.Fatal(err)
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if m.x.entry != 0 || m.x.top != int(m.x.levels[0]) {
		t.Fatalf("entry point %d at level %d, want slot 0", m.x.entry, m.x.top)
	}
	if h := m.Search(rows[n*dim:], 1, 10, nil); len(h) != 1 || h[0].ID != 7 {
		t.Fatalf("Search returned %v", h)
	}
}

// A PCG stream of inserts, deletes and inserts of deleted labels, a third
// of the steps deletes for 1,500 steps and two thirds for the next, runs on
// two indexes, with one and with four repair workers, at the repair share
// 0.1 and with an explicit Repair now and then. After every operation both
// pass Check and are equal byte for byte; the used slots never exceed the
// most labels live at once over 0.9, plus 1, and no insert is refused.
func TestRepairStreamWorkers(t *testing.T) {
	const maxLive, dim, ops = 400, 8, 6000
	capacity := maxLive + maxLive/4
	rows := hashVectors(ops, dim) // a row per label
	var ms [2]*Mutable
	for k, w := range []int{1, 4} {
		m, err := NewMutable(dim, capacity, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: w})
		if err != nil {
			t.Fatal(err)
		}
		ms[k] = m
	}
	r := rand.New(rand.NewPCG(3, 3))
	var live, dead []int32
	fresh, repairs, reused, peak := int32(0), 0, 0, 0
	for op := range ops {
		before := ms[0].Deleted()
		var desc string
		switch {
		case op%500 == 499:
			desc = "Repair"
			for _, m := range ms {
				m.Repair()
			}
		case len(live) > 0 && (len(live) == maxLive || r.IntN(3) < 1+op/1500%2):
			j := r.IntN(len(live))
			l := live[j]
			live = slices.Delete(live, j, j+1)
			dead = append(dead, l)
			desc = fmt.Sprintf("Delete(%d)", l)
			for _, m := range ms {
				if err := m.Delete(l); err != nil {
					t.Fatalf("op %d: %s: %v", op, desc, err)
				}
			}
		default:
			var l int32
			if len(dead) > 0 && r.IntN(5) == 0 {
				j := r.IntN(len(dead))
				l = dead[j]
				dead = slices.Delete(dead, j, j+1)
			} else {
				l, fresh = fresh, fresh+1
			}
			live = append(live, l)
			desc = fmt.Sprintf("Insert(%d)", l)
			if len(ms[0].free) > 0 {
				reused++
			}
			for _, m := range ms {
				if err := m.Insert(l, rows[int(l)*dim:(int(l)+1)*dim]); err != nil {
					t.Fatalf("op %d: %s: %v", op, desc, err)
				}
			}
		}
		if ms[0].Deleted() < before || (desc == "Repair" && before > 0) {
			repairs++
		}
		peak = max(peak, len(live))
		for k, m := range ms {
			if err := m.Check(); err != nil {
				t.Fatalf("op %d: %s: index %d: %v", op, desc, k, err)
			}
			if m.Len() != len(live) || float64(m.used()) > float64(peak)/0.9+1 {
				t.Fatalf("op %d: %s: Len %d with %d live; %d slots used with at most %d live", op, desc, m.Len(), len(live), m.used(), peak)
			}
		}
		if err := sameState(ms[0], ms[1]); err != nil {
			t.Fatalf("op %d: %s: one worker and four differ: %v", op, desc, err)
		}
	}
	if repairs < 50 || reused < 1000 {
		t.Fatalf("%d repairs and %d inserts into freed slots: the stream does not test repair", repairs, reused)
	}
	t.Logf("%d repairs, %d inserts into freed slots, %d slots used, at most %d live", repairs, reused, ms[0].used(), peak)
}

// D019's test of exact search over the live labels, with repair on: a PCG
// stream of inserts, deletes (a third of the steps) and inserts of deleted
// labels (a fifth of the inserts), checked every 250 inserts, takes freed
// slots again; searches at ef equal to the capacity return the exact top
// k of the live labels and no deleted or freed one.
func TestMutableSearchIsExactWithRepair(t *testing.T) {
	const capacity, inserts, dim, nq = 2000, 3000, 8, 30
	all := hashVectors(inserts+nq, dim)
	rows, queries := all[:inserts*dim], all[inserts*dim:]
	m, err := NewMutable(dim, capacity, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(5, 5))
	var live, dead []int32
	fresh, reused := int32(3), 0
	for next := 0; next < inserts; {
		if len(live) > 0 && r.IntN(3) == 0 {
			j := r.IntN(len(live))
			if err := m.Delete(live[j]); err != nil {
				t.Fatal(err)
			}
			dead = append(dead, live[j])
			live = slices.Delete(live, j, j+1)
			continue
		}
		var l int32
		if len(dead) > 0 && r.IntN(5) == 0 {
			j := r.IntN(len(dead))
			l = dead[j]
			dead = slices.Delete(dead, j, j+1)
		} else {
			l, fresh = fresh, fresh+7
		}
		if len(m.free) > 0 {
			reused++
		}
		if err := m.Insert(l, rows[next*dim:(next+1)*dim]); err != nil {
			t.Fatal(err)
		}
		next++
		live = append(live, l)
		if next%250 == 0 {
			if err := m.Check(); err != nil {
				t.Fatal(err)
			}
			if m.Len() != len(live) {
				t.Fatalf("Len %d; %d live", m.Len(), len(live))
			}
			if err := liveSearchIsExact(t, m, queries); err != nil {
				t.Fatal(err)
			}
		}
	}
	if reused < inserts/4 {
		t.Fatalf("%d of %d inserts took a freed slot", reused, inserts)
	}
	t.Logf("%d of %d inserts took a freed slot; %d slots used", reused, inserts, m.used())
}

// A repair parked between computing its new lists and swapping them in holds
// neither searches nor saves: Search, SearchFiltered and WriteTo return what
// they returned before the repair began, and the repair ends once let go.
// A repair that holds the lock throughout fails this after 10 s.
func TestRepairComputesWhileSearchesRun(t *testing.T) {
	const n, dim = 600, 8
	all := hashVectors(n+1, dim)
	q := all[n*dim:]
	m, err := NewMutable(dim, n, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	var allowed []int32
	for i := range int32(n) {
		if err := m.Insert(i, all[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			allowed = append(allowed, i)
		}
	}
	for i := int32(0); i < n; i += 3 {
		if err := m.Delete(i); err != nil {
			t.Fatal(err)
		}
	}
	hits, filtered, saved := m.Search(q, 10, 40, nil), m.SearchFiltered(q, 10, 40, allowed), saveMutable(t, m)
	parked, release, repaired := make(chan struct{}), make(chan struct{}), make(chan struct{})
	m.beforeWrite = func() {
		close(parked)
		<-release
	}
	go func() {
		m.Repair()
		close(repaired)
	}()
	<-parked
	calls := []struct {
		name string
		run  func() error
	}{
		{"Search", func() error {
			if got := m.Search(q, 10, 40, nil); !sameBits(got, hits) {
				return fmt.Errorf("%v, before the repair %v", got, hits)
			}
			return nil
		}},
		{"SearchFiltered", func() error {
			if got := m.SearchFiltered(q, 10, 40, allowed); !sameBits(got, filtered) {
				return fmt.Errorf("%v, before the repair %v", got, filtered)
			}
			return nil
		}},
		{"WriteTo", func() error {
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				return err
			}
			if !bytes.Equal(file.Bytes(), saved) {
				return errors.New("the file differs from the one saved before the repair")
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
				t.Errorf("%s during the repair: %v", c.name, err)
			}
		case <-time.After(time.Until(deadline)):
			t.Errorf("%s has not returned after 10 s with a repair parked before swapping in its lists", c.name)
		}
	}
	close(release)
	<-repaired
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if m.Deleted() != 0 {
		t.Fatalf("%d deleted nodes after the repair", m.Deleted())
	}
}

// A repair holds the write lock, which searches and saves wait for, only to
// swap in the arrays it wrote beside the graph: of three repairs on 200,000
// slots at M 8, each freeing 40,000, the shortest holds it under 1 ms.
// A repair that writes its lists under the lock holds it for milliseconds.
func TestRepairHoldsLockBriefly(t *testing.T) {
	const n, dim, rounds = 200000, 8, 3
	rows := hashVectors(n, dim)
	m, err := NewMutable(dim, n, Config{M: 8, EfConstruction: 8, Seed: 1, Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	live := make([]int32, n)
	for i := range int32(n) {
		if err := m.Insert(i, rows[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
		live[i] = i
	}
	var start time.Time
	m.beforeWrite = func() { start = time.Now() }
	r := rand.New(rand.NewPCG(7, 7))
	var holds []time.Duration
	for range rounds {
		r.Shuffle(len(live), func(i, j int) { live[i], live[j] = live[j], live[i] })
		for _, l := range live[:n/5] {
			if err := m.Delete(l); err != nil {
				t.Fatal(err)
			}
		}
		live = live[n/5:]
		m.Repair()
		holds = append(holds, time.Since(start))
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if slices.Min(holds) >= time.Millisecond {
		t.Fatalf("repairs of %d slots held the write lock %v; want the shortest under 1ms", n, holds)
	}
	t.Logf("repairs of %d slots held the write lock %v", n, holds)
}

// A repair that computes while searches run writes the graph that one
// holding the lock throughout wrote: a PCG stream of 6,000 inserts, deletes
// and repairs, at the repair share 0.1 and with a Repair every 500 steps,
// gives after every repair the WriteTo file of the code of ccdf77e (D026)
// with D021's amendment of 2026-12-20: a repair fills a list up to the
// length it had, and a row in a freed slot links to up to 2M nodes on
// layer 0. The hash is the SHA-256 of those files in order, taken with that
// code.
func TestRepairStreamFiles(t *testing.T) {
	const maxLive, dim, ops = 400, 8, 6000
	s := &stream{r: rand.New(rand.NewPCG(11, 11)), rows: hashVectors(ops, dim), dim: dim, maxLive: maxLive}
	m, err := NewMutable(dim, maxLive+maxLive/4, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.New()
	repairs := 0
	for range ops {
		before := m.Deleted()
		s.run(t, 1, []*Mutable{m}, nil)
		if m.Deleted() < before {
			repairs++
			h.Write(saveMutable(t, m))
		}
	}
	const want = "65282545e58677f4b299a1de6a790ee4c96cd854d751764481d9844ce29da804"
	if got := hex.EncodeToString(h.Sum(nil)); repairs != 95 || got != want {
		t.Fatalf("%d repairs, their files' sha256 %s; want 95 repairs, %s", repairs, got, want)
	}
}
