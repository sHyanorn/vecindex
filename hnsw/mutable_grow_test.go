package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A full Mutable grown to more slots equals one made with that many slots
// from the start and given the same inserts, deletes and repairs, in every
// slot, the new slots' levels too, and saves the same bytes. Both then take
// the same stream of inserts, deletes and repairs and give the same hits to
// the bit after each step and the same state and file at the end. A loaded
// index, whose file does not hold the seed, draws the new slots' levels as
// with Seed 0.
func TestMutableGrowEqualsLarger(t *testing.T) {
	const small, large, refill, dim, ops, nq = 300, 700, 30, 8, 1500, 40
	const n = small + refill + ops
	for _, c := range []struct {
		name   string
		all    []float32
		metric Metric
		bytes  bool
	}{{"inner product", hashVectors(n+nq, dim), InnerProduct, false}, {"L2", spread(13, n+nq, dim, 0.1, 10), L2, false}, {"cosine", spread(13, n+nq, dim, 0.01, 100), Cosine, false}, {"bytes", spread(13, n+nq, dim, 0.01, 100), Cosine, true}} {
		rows, queries := c.all[:n*dim], c.all[n*dim:]
		cfg := Config{M: 6, EfConstruction: 32, Seed: 7, Workers: 2, Metric: c.metric, Bytes: c.bytes}
		m, err := NewMutable(dim, small, cfg)
		if err != nil {
			t.Fatal(err)
		}
		big, err := NewMutable(dim, large, cfg)
		if err != nil {
			t.Fatal(err)
		}
		// Fill every slot, free a tenth and fill them again: m is full with
		// no deleted node, so an insert is an error.
		for _, x := range []*Mutable{m, big} {
			for i := range small {
				err = errors.Join(err, x.Insert(int32(i), rows[i*dim:(i+1)*dim]))
			}
			for l := range int32(refill) {
				err = errors.Join(err, x.Delete(10*l))
			}
			x.Repair()
			for i := small; i < small+refill; i++ {
				err = errors.Join(err, x.Insert(int32(i), rows[i*dim:(i+1)*dim]))
			}
		}
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if err := m.Insert(small+refill, rows[(small+refill)*dim:(small+refill+1)*dim]); err == nil || !strings.Contains(err.Error(), "all 300 slots are used") {
			t.Fatalf("%s: insert into the full index: %v", c.name, err)
		}
		loaded, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Grow(large); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if m.Cap() != large || m.Len() != small {
			t.Fatalf("%s: grown: Cap %d, Len %d", c.name, m.Cap(), m.Len())
		}
		if err := sameState(m, big); err != nil {
			t.Fatalf("%s: grown and made with %d slots: %v", c.name, large, err)
		}
		if !bytes.Equal(saveMutable(t, m), saveMutable(t, big)) {
			t.Fatalf("%s: the grown index saves other bytes", c.name)
		}
		if err := loaded.Grow(large); err != nil {
			t.Fatal(err)
		}
		if want := drawLevels(large, cfg.M, 0); !slices.Equal(loaded.x.levels[:small], m.x.levels[:small]) || !slices.Equal(loaded.x.levels[small:], want[small:]) {
			t.Fatalf("%s: the loaded index grew other levels", c.name)
		}
		if err := loaded.Check(); err != nil {
			t.Fatal(err)
		}

		s := &stream{r: rand.New(rand.NewPCG(9, 9)), rows: rows, dim: dim, maxLive: large - large/10, fresh: small + refill}
		for l := range int32(small + refill) {
			if l >= 10*refill || l%10 != 0 {
				s.live = append(s.live, l)
			}
		}
		s.run(t, ops, []*Mutable{m, big}, queries)
		if err := sameState(m, big); err != nil {
			t.Fatalf("%s: after %d steps: %v", c.name, ops, err)
		}
		if !bytes.Equal(saveMutable(t, m), saveMutable(t, big)) {
			t.Fatalf("%s: after %d steps the grown index saves other bytes", c.name, ops)
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
	}
}

// Grow keeps the marks of deleted nodes that wait for a repair and of freed
// slots that wait for inserts: grown with both, an index equals the one made
// with the larger capacity in every slot and file byte, and both give the
// same hits over a stream of inserts, deletes and repairs.
func TestMutableGrowWithMarks(t *testing.T) {
	const small, large, refill, dim, ops, nq = 200, 500, 10, 8, 1200, 40
	const n = small + refill + ops
	for _, c := range []struct {
		name   string
		all    []float32
		metric Metric
		bytes  bool
	}{{"inner product", hashVectors(n+nq, dim), InnerProduct, false}, {"L2", spread(13, n+nq, dim, 0.1, 10), L2, false}, {"cosine", spread(13, n+nq, dim, 0.01, 100), Cosine, false}, {"bytes", spread(13, n+nq, dim, 0.01, 100), Cosine, true}} {
		rows, queries := c.all[:n*dim], c.all[n*dim:]
		cfg := Config{M: 6, EfConstruction: 32, Seed: 5, Workers: 2, Metric: c.metric, Bytes: c.bytes}
		m, err := NewMutable(dim, small, cfg)
		if err != nil {
			t.Fatal(err)
		}
		big, err := NewMutable(dim, large, cfg)
		if err != nil {
			t.Fatal(err)
		}
		// Free 20 slots, delete 20 more labels and fill half the freed slots.
		for _, x := range []*Mutable{m, big} {
			x.SetRepairShare(0)
			for i := range small {
				err = errors.Join(err, x.Insert(int32(i), rows[i*dim:(i+1)*dim]))
			}
			for l := range int32(20) {
				err = errors.Join(err, x.Delete(l))
			}
			x.Repair()
			for l := int32(20); l < 40; l++ {
				err = errors.Join(err, x.Delete(l))
			}
			for i := small; i < small+refill; i++ {
				err = errors.Join(err, x.Insert(int32(i), rows[i*dim:(i+1)*dim]))
			}
			x.SetRepairShare(0.1)
		}
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if m.Deleted() != 20 || len(m.free) != 10 || m.used() != small {
			t.Fatalf("%s: %d deleted, %d freed, %d used", c.name, m.Deleted(), len(m.free), m.used())
		}
		if err := m.Grow(large); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if err := m.Check(); err != nil {
			t.Fatalf("%s: grown: %v", c.name, err)
		}
		if err := sameState(m, big); err != nil {
			t.Fatalf("%s: grown and made with %d slots: %v", c.name, large, err)
		}
		if !bytes.Equal(saveMutable(t, m), saveMutable(t, big)) {
			t.Fatalf("%s: the grown index saves other bytes", c.name)
		}
		s := &stream{r: rand.New(rand.NewPCG(3, 3)), rows: rows, dim: dim, maxLive: large - large/10, fresh: small + refill}
		for l := int32(40); l < small+refill; l++ {
			s.live = append(s.live, l)
		}
		for l := range int32(40) {
			s.dead = append(s.dead, l)
		}
		s.run(t, ops, []*Mutable{m, big}, queries)
		if err := sameState(m, big); err != nil {
			t.Fatalf("%s: after %d steps: %v", c.name, ops, err)
		}
		if !bytes.Equal(saveMutable(t, m), saveMutable(t, big)) {
			t.Fatalf("%s: after %d steps the grown index saves other bytes", c.name, ops)
		}
	}
}

// An insert into a full index that holds a deleted node repairs it first,
// which the index made with more slots does not do for the same insert: the
// grown index equals the larger one that ran that repair too.
func TestMutableGrowAfterFullInsertRepair(t *testing.T) {
	const small, large, dim = 100, 200, 8
	rows := hashVectors(small+1, dim)
	cfg := Config{M: 5, EfConstruction: 24, Seed: 2}
	m, err := NewMutable(dim, small, cfg)
	if err != nil {
		t.Fatal(err)
	}
	big, err := NewMutable(dim, large, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []*Mutable{m, big} {
		for i := range small {
			err = errors.Join(err, x.Insert(int32(i), rows[i*dim:(i+1)*dim]))
		}
		err = errors.Join(err, x.Delete(7)) // below the repair share
		if x == big {
			x.Repair() // the repair the insert runs in m, which is full
		}
		err = errors.Join(err, x.Insert(small, rows[small*dim:]))
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Grow(large); err != nil {
		t.Fatal(err)
	}
	if err := sameState(m, big); err != nil {
		t.Fatalf("grown and made with %d slots: %v", large, err)
	}
	if !bytes.Equal(saveMutable(t, m), saveMutable(t, big)) {
		t.Fatal("the grown index saves other bytes")
	}
}

// Grow refuses a capacity that is not above the index's or that exceeds
// int32 IDs, and leaves the index as it was.
func TestMutableGrowRefuses(t *testing.T) {
	const capacity, dim = 50, 4
	rows := hashVectors(capacity, dim)
	m, err := NewMutable(dim, capacity, Config{M: 4, EfConstruction: 16, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	before := saveMutable(t, m)
	type refusal struct {
		capacity int
		want     string
	}
	cases := []refusal{
		{capacity, "capacity 50 is not above the index's 50 slots"},
		{capacity - 1, "capacity 49 is not above the index's 50 slots"},
		{0, "capacity 0 is not above the index's 50 slots"},
	}
	if strconv.IntSize > 32 { // an int of 32 bits cannot hold the capacity
		over := int64(math.MaxInt32) + 1
		cases = append(cases, refusal{int(over), "exceed int32 IDs"})
	}
	for _, c := range cases {
		if err := m.Grow(c.capacity); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Grow(%d): error %v, want one that says %q", c.capacity, err, c.want)
		}
	}
	if m.Cap() != capacity || !bytes.Equal(saveMutable(t, m), before) {
		t.Fatal("a refused Grow changed the index")
	}
}

// Searches, saves and the read-only methods run while one goroutine
// inserts, deletes and repairs and another grows the index whenever it is
// nearly full; with -race this checks that Grow shares no unguarded state
// with the writers or the readers. Each search returns even labels only,
// Vector returns a label's own row, Labels is increasing, and each saved
// file loads.
func TestMutableGrowConcurrent(t *testing.T) {
	const start, step, end, dim = 40, 37, 1000, 8
	rows := hashVectors(end, dim)
	m, err := NewMutable(dim, start, Config{M: 6, EfConstruction: 24, Seed: 1, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	evens := make([]int32, end/2)
	for i := range evens {
		evens[i] = int32(2 * i)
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
	var wg sync.WaitGroup
	var grows atomic.Int32
	var full atomic.Bool // set by the writer when an insert finds no slot
	errs := make([]error, 6)
	wg.Go(func() {
		for !stopped() {
			if c := m.Cap(); full.Swap(false) || m.Len()+m.Deleted() >= c-5 {
				if err := m.Grow(c + step); err != nil {
					errs[0] = err
					return
				}
				grows.Add(1)
			}
			runtime.Gosched()
		}
	})
	for g := 1; g <= 4; g++ {
		wg.Go(func() {
			for i := g; !stopped(); i++ {
				q := rows[(i%end)*dim : (i%end+1)*dim]
				for _, h := range slices.Concat(must(m.Search(q, 5, 20, oddIDs)), must(m.SearchFiltered(q, 5, 20, evens))) {
					if h.ID < 0 || h.ID >= end || h.ID%2 != 0 {
						errs[g] = fmt.Errorf("label %d returned", h.ID)
						return
					}
				}
				labels := m.Labels()
				if !slices.IsSorted(labels) {
					errs[g] = errors.New("Labels is not increasing")
					return
				}
				if len(labels) > 0 {
					l := labels[i%len(labels)]
					if v, err := m.Vector(l); err == nil && !slices.Equal(v, rows[int(l)*dim:(int(l)+1)*dim]) {
						errs[g] = fmt.Errorf("Vector(%d) is not its row", l)
						return
					}
				}
				if m.Cap() < start || m.Dim() != dim || m.Metric() != InnerProduct {
					errs[g] = fmt.Errorf("Cap %d, Dim %d, Metric %d", m.Cap(), m.Dim(), m.Metric())
					return
				}
			}
		})
	}
	wg.Go(func() {
		for !stopped() {
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				errs[5] = err
				return
			}
			if _, err := ReadMutable(&file, 1); err != nil {
				errs[5] = err
				return
			}
		}
	})
	// The writer: an insert into a full index waits for the next Grow.
	var werr error
	live := 0
	for i := 0; i < end && werr == nil; i++ {
		for wait := time.Now(); ; {
			err := m.Insert(int32(i), rows[i*dim:(i+1)*dim])
			if err == nil || !strings.Contains(err.Error(), "slots are used") {
				werr = err
				break
			}
			if time.Since(wait) > 20*time.Second {
				werr = fmt.Errorf("label %d: no Grow made room in 20 s", i)
				break
			}
			full.Store(true)
			runtime.Gosched()
		}
		live++
		if i >= 30 && i%3 == 0 {
			werr = errors.Join(werr, m.Delete(int32(i-30)))
			live--
		}
		if i%100 == 99 {
			m.Repair()
		}
	}
	close(done)
	wg.Wait()
	if err := errors.Join(append(errs, werr, m.Check())...); err != nil {
		t.Fatal(err)
	}
	if m.Len() != live || grows.Load() == 0 {
		t.Fatalf("Len %d, want %d; %d grows to %d slots", m.Len(), live, grows.Load(), m.Cap())
	}
}

// Grow keeps the table that finds equal rows, for all rows inserted before it, between
// others, after deletes and amid a repair: it is the one made anew from the rows.
func TestGrowKeepsTable(t *testing.T) {
	partsOf(t, 512)
	const n, dim = 400, 4
	data := hashVectors(n, dim)
	for kind := range Metric(6) {
		metric := kind % 3
		m, err := NewMutable(dim, 50, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: metric, Bytes: kind >= 3})
		phases := map[phase]bool{}
		for l := int32(0); l < n; l++ {
			row := data[l*dim:][:dim]
			if l%5 == 4 { // equal to an earlier one
				row = data[(l-3)*dim:][:dim]
			}
			err = errors.Join(err, m.Insert(l, row))
			if l%3 == 2 {
				err = errors.Join(err, m.Delete(l-1))
			}
			if len(m.free) > 0 || m.used() < m.x.n && l%10 > 0 {
				continue
			}
			phases[m.round.phase] = true
			if err = errors.Join(err, m.Grow(m.x.n+m.x.n/4)); err != nil {
				t.Fatal(err)
			}
			got := m.x.rows
			m.x.rows = nil
			m.makeTable()
			if want := m.x.rows; got == nil || !slices.Equal(got.first, want.first) || !slices.Equal(got.next, want.next) {
				t.Fatalf("metric %d, bytes %v: after %d rows and Grow to %d slots amid phase %d the table is not that of the rows", metric, kind >= 3, l+1, m.x.n, m.round.phase)
			}
			m.x.rows = got
		}
		if err = errors.Join(err, m.Check()); err != nil || len(phases) < 2 {
			t.Errorf("metric %d, bytes %v: %v; Grow ran in phases %v", metric, kind >= 3, err, phases)
		}
	}
}
