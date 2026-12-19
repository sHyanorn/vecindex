package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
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
	}{{"inner product", hashVectors(n+nq, dim), InnerProduct}, {"L2", spread(13, n+nq, dim, 0.1, 10), L2}} {
		rows, queries := c.all[:n*dim], c.all[n*dim:]
		cfg := Config{M: 6, EfConstruction: 32, Seed: 7, Workers: 2, Metric: c.metric}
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
	for _, c := range []struct {
		capacity int
		want     string
	}{
		{capacity, "capacity 50 is not above the index's 50 slots"},
		{capacity - 1, "capacity 49 is not above the index's 50 slots"},
		{0, "capacity 0 is not above the index's 50 slots"},
		{math.MaxInt32 + 1, "exceed int32 IDs"},
	} {
		if err := m.Grow(c.capacity); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Grow(%d): error %v, want one that says %q", c.capacity, err, c.want)
		}
	}
	if m.Cap() != capacity || !bytes.Equal(saveMutable(t, m), before) {
		t.Fatal("a refused Grow changed the index")
	}
}

// Searches and saves run while the index grows; with -race this checks
// that they share no unguarded state with Grow. Each search returns live
// labels only, and each saved file loads.
func TestMutableGrowConcurrent(t *testing.T) {
	const start, step, end, dim = 50, 50, 600, 8
	rows := hashVectors(end, dim)
	m, err := NewMutable(dim, start, Config{M: 8, EfConstruction: 32, Seed: 1, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 10 {
		if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	evens := make([]int32, end/2)
	for i := range evens {
		evens[i] = int32(2 * i)
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for g := range 4 {
		wg.Go(func() {
			for i := g; ; i++ {
				select {
				case <-done:
					return
				default:
				}
				q := rows[(i%end)*dim : (i%end+1)*dim]
				for _, h := range slices.Concat(m.Search(q, 5, 20, oddIDs), m.SearchFiltered(q, 5, 20, evens)) {
					if h.ID < 0 || h.ID >= end || h.ID%2 != 0 {
						errs[g] = fmt.Errorf("label %d returned", h.ID)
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
		for {
			select {
			case <-done:
				return
			default:
			}
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				errs[4] = err
				return
			}
			if _, err := ReadMutable(&file, 1); err != nil {
				errs[4] = err
				return
			}
		}
	})
	var werr error
	grows := 0
	for i := 10; i < end; i++ {
		if i == m.Cap() {
			werr = errors.Join(werr, m.Grow(i+step))
			grows++
		}
		werr = errors.Join(werr, m.Insert(int32(i), rows[i*dim:(i+1)*dim]))
	}
	close(done)
	wg.Wait()
	if err := errors.Join(append(errs, werr, m.Check())...); err != nil {
		t.Fatal(err)
	}
	if m.Cap() != end || m.Len() != end || grows != (end-start)/step {
		t.Fatalf("Cap %d, Len %d after %d grows", m.Cap(), m.Len(), grows)
	}
}
