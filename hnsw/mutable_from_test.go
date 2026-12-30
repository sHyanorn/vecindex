package hnsw

import (
	"bytes"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// sameHitsFrom fails unless m, made from ix, returns ix's hits to the bit
// for every query of TestFirstVersionHashes in each case it pins, the skip
// functions applied to labels, which are the row numbers.
func sameHitsFrom(t *testing.T, ix *Index, m *Mutable, queries []float32) {
	t.Helper()
	for _, c := range []struct {
		ef   int
		skip func(int32) bool
	}{{10, nil}, {50, nil}, {100, nil}, {400, nil}, {100, oddIDs}, {10, func(id int32) bool { return id%100 != 0 }}} {
		for i := range hashQueries {
			q := queries[i*hashDim : (i+1)*hashDim]
			if a, b := must(ix.Search(q, c.ef, c.ef, c.skip)), must(m.Search(q, c.ef, c.ef, c.skip)); !sameBits(a, b) {
				t.Fatalf("ef %d, query %d: Mutable %v, Index %v", c.ef, i, b, a)
			}
		}
	}
}

// sameGraphFrom fails unless m holds ix's graph link for link and its rows
// in its first slots, row i under label i, with the index's parameters.
func sameGraphFrom(t *testing.T, ix *Index, m *Mutable) {
	t.Helper()
	x, n := m.x, ix.n
	switch {
	case m.used() != n || m.Len() != n || m.Deleted() != 0 || len(m.free) != 0:
		t.Fatalf("%d slots used, %d live, %d deleted, %d free; the index has %d rows", m.used(), m.Len(), m.Deleted(), len(m.free), n)
	case x.dim != ix.dim || x.m != ix.m || x.m0 != ix.m0 || x.efc != ix.efc || x.metric != ix.metric:
		t.Fatalf("dim, M, Mmax0, efConstruction and metric %d %d %d %d %d; the index's %d %d %d %d %d",
			x.dim, x.m, x.m0, x.efc, x.metric, ix.dim, ix.m, ix.m0, ix.efc, ix.metric)
	case !slices.Equal(x.data[:n*x.dim], ix.data):
		t.Fatal("rows differ")
	case !slices.Equal(x.levels[:n], ix.levels) || !slices.Equal(x.upperOff[:n], ix.upperOff):
		t.Fatal("levels differ")
	case !slices.Equal(x.links0[:len(ix.links0)], ix.links0) || !slices.Equal(x.upper[:len(ix.upper)], ix.upper):
		t.Fatal("links differ")
	case x.entry != ix.entry || x.top != ix.top:
		t.Fatalf("entry point %d at level %d; the index's %d at %d", x.entry, x.top, ix.entry, ix.top)
	}
	for i := range int32(n) {
		if s, ok := m.slot[i]; m.label[i] != i || !ok || s != i {
			t.Fatalf("slot %d holds label %d, label %d maps to slot %d (%v)", i, m.label[i], i, s, ok)
		}
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

// A Mutable made from an index holds its graph link for link and its rows,
// row i under label i, with free slots after them, and answers the queries
// of TestFirstVersionHashes and TestL2Hashes in their six settings with the
// index's hits. That holds for a one-goroutine build, whose hits those
// tests pin, and for a build on four goroutines, whose graph the rows
// inserted in order would not give.
func TestMutableFromIndex(t *testing.T) {
	for _, c := range []struct {
		name   string
		all    []float32
		metric Metric
		bytes  bool
	}{{"inner product", hashVectors(hashRows+hashQueries, hashDim), InnerProduct, false}, {"L2", l2HashRows(), L2, false}} {
		data, queries := c.all[:hashRows*hashDim], c.all[hashRows*hashDim:]
		for _, workers := range []int{1, 4} {
			cfg := Config{M: 16, EfConstruction: 200, Seed: 1, Workers: workers, Metric: c.metric, Bytes: c.bytes}
			ix, err := Build(data, hashDim, cfg)
			if err != nil {
				t.Fatal(err)
			}
			m, err := NewMutableFrom(ix, hashRows+hashRows/10, cfg)
			if err != nil {
				t.Fatalf("%s, %d workers: %v", c.name, workers, err)
			}
			if m.Cap() != hashRows+hashRows/10 {
				t.Fatalf("%s, %d workers: capacity %d", c.name, workers, m.Cap())
			}
			sameGraphFrom(t, ix, m)
			sameHitsFrom(t, ix, m, queries)
		}
	}
}

// With the configuration of a one-goroutine build, a Mutable made from the
// index equals one that NewMutable made with that configuration and that
// took the index's rows one at a time in order, labelled by their row
// numbers, in every slot, the free slots' levels too, and saves the same
// bytes. Both then take the same stream of inserts, deletes and repairs and
// give the same hits to the bit after each step and the same state at the
// end; the made one saves and loads back equal. None of it changes the
// index or its rows.
func TestMutableFromEqualsInserts(t *testing.T) {
	const n, capacity, dim, ops, nq = 600, 800, 8, 1500, 40
	for _, c := range []struct {
		name   string
		all    []float32
		metric Metric
		bytes  bool
	}{{"inner product", hashVectors(n+ops+nq, dim), InnerProduct, false}, {"L2", spread(11, n+ops+nq, dim, 0.1, 10), L2, false}, {"cosine", spread(11, n+ops+nq, dim, 0.01, 100), Cosine, false}, {"bytes", spread(11, n+ops+nq, dim, 0.01, 100), Cosine, true}} {
		rows, queries := c.all[:(n+ops)*dim], c.all[(n+ops)*dim:]
		data := slices.Clone(rows[:n*dim])
		cfg := Config{M: 6, EfConstruction: 32, Seed: 5, Workers: 1, Metric: c.metric, Bytes: c.bytes}
		ix, err := Build(data, dim, cfg)
		if err != nil {
			t.Fatal(err)
		}
		var before bytes.Buffer
		if _, err := ix.WriteAligned(&before); err != nil {
			t.Fatal(err)
		}
		cfg.Workers = 3 // the repairs'
		m, err := NewMutableFrom(ix, capacity, cfg)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		ins, err := NewMutable(dim, capacity, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i := range n {
			if err := ins.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
				t.Fatal(err)
			}
		}
		if err := sameState(m, ins); err != nil {
			t.Fatalf("%s: made from the index and inserted: %v", c.name, err)
		}
		if !bytes.Equal(saveMutable(t, m), saveMutable(t, ins)) {
			t.Fatalf("%s: the index made from the index saves other bytes than the inserted one", c.name)
		}
		s := &stream{r: rand.New(rand.NewPCG(9, 9)), rows: rows, dim: dim, maxLive: capacity - capacity/10, fresh: n}
		for i := range int32(n) {
			s.live = append(s.live, i)
		}
		s.run(t, ops, []*Mutable{m, ins}, queries)
		if err := sameState(m, ins); err != nil {
			t.Fatalf("%s: after %d steps: %v", c.name, ops, err)
		}
		saved := saveMutable(t, m)
		loaded, err := ReadMutable(bytes.NewReader(saved), 2)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if err := sameState(m, loaded); err != nil {
			t.Fatalf("%s: loaded: %v", c.name, err)
		}
		if !bytes.Equal(saveMutable(t, loaded), saved) {
			t.Fatalf("%s: the loaded index saves other bytes", c.name)
		}
		var after bytes.Buffer
		if _, err := ix.WriteAligned(&after); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(after.Bytes(), before.Bytes()) || !slices.Equal(data, rows[:n*dim]) {
			t.Fatalf("%s: the index or its rows changed", c.name)
		}
	}
}

// NewMutableFrom refuses a capacity below the index's rows, a configuration
// whose M, EfConstruction or Metric is not the index's, and an index read
// back over rows with a NaN. A capacity of the index's rows gives a full
// Mutable, and an empty index a Mutable that takes inserts as a new one.
func TestMutableFromRefuses(t *testing.T) {
	const n, dim = 100, 4
	rows := hashVectors(n+10, dim)
	cfg := Config{M: 4, EfConstruction: 16, Seed: 2}
	ix, err := Build(rows[:n*dim], dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	if _, err := ix.WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	bad := slices.Clone(rows[:n*dim])
	bad[37*dim+2] = float32(math.NaN())
	nan, err := Read(bytes.NewReader(file.Bytes()), bad, dim)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		ix       *Index
		capacity int
		cfg      Config
		want     string
	}{
		{"capacity below the rows", ix, n - 1, cfg, "capacity 99 is below the index's 100 rows"},
		{"capacity 0", ix, 0, cfg, "capacity 0 is below the index's 100 rows"},
		{"other M", ix, n, Config{M: 5, EfConstruction: 16}, "M 5"},
		{"other EfConstruction", ix, n, Config{M: 4, EfConstruction: 17}, "efConstruction 17"},
		{"other metric", ix, n, Config{M: 4, EfConstruction: 16, Metric: L2}, "metric 1"},
		{"NaN row", nan, n, cfg, "row 37, dimension 2 is NaN"},
	} {
		if _, err := NewMutableFrom(c.ix, c.capacity, c.cfg); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", c.name, err, c.want)
		}
	}

	full, err := NewMutableFrom(ix, n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if full.Cap() != n || full.Len() != n {
		t.Fatalf("Cap %d, Len %d; want %d, %d", full.Cap(), full.Len(), n, n)
	}
	if err := full.Insert(n, rows[n*dim:(n+1)*dim]); err == nil {
		t.Fatal("every slot used: no error")
	}
	if err := full.Delete(5); err != nil {
		t.Fatal(err)
	}
	if err := full.Insert(n, rows[n*dim:(n+1)*dim]); err != nil {
		t.Fatalf("every slot used, one deleted: %v", err)
	}
	if err := full.Check(); err != nil {
		t.Fatal(err)
	}

	empty, err := Build(nil, dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutableFrom(empty, 10, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ins, err := NewMutable(dim, 10, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*Mutable{m, ins} {
		for i := range 10 {
			if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := sameState(m, ins); err != nil {
		t.Fatalf("made from an empty index and new: %v", err)
	}
}
