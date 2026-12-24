package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// Groups of rows that are nearly equal, as one text with many dates: 1,000
// rows of 16 values, of which every 100th is there 200 times, each further
// time moved by a thousandth of its length: twelve times as many as a list
// holds.
const (
	nearDim, nearRows, nearEach, nearSize = 16, 1000, 100, 200

	nearGroups = nearRows / nearEach
)

var nearCfg = Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1}

// nearCopies returns the rows and per row the group it is in, or -1.
func nearCopies(metric Metric) (data []float32, group []int) {
	base := hashVectors(nearRows+nearGroups*nearSize, nearDim)
	noise := base[nearRows*nearDim:]
	type one struct {
		v []float32
		g int
	}
	var all []one
	for i := range nearRows {
		v, g := base[i*nearDim:][:nearDim], -1
		if i%nearEach == 0 {
			g = i / nearEach
			for t := range nearSize - 1 {
				w := slices.Clone(v)
				for j := range w {
					w[j] += float32(.001 * noise[(g*nearSize+t)*nearDim+j])
				}
				all = append(all, one{w, g})
			}
		}
		all = append(all, one{slices.Clone(v), g})
	}
	rand.New(rand.NewPCG(5, 5)).Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	for i, o := range all {
		switch metric {
		case InnerProduct:
			vec.Normalize(o.v, nearDim)
		case Cosine:
			for j := range o.v {
				o.v[j] *= float32(1 + i%7)
			}
		}
		data, group = append(data, o.v...), append(group, o.g)
	}
	return data, group
}

// lostRows returns an error unless searches of ix, which holds row l of data
// under each label l of live, return all of them: from wherever a search
// starts one with ef at their number returns each, and with a filter that
// takes one row of each group a search for that row returns it.
func lostRows(ix searchable, data []float32, group []int, live []int32) error {
	for i := range 10 {
		q := data[i*nearDim:][:nearDim]
		if hits := ix.Search(q, len(live), len(live), nil); len(hits) != len(live) {
			return fmt.Errorf("a search for row %d with ef %d returns %d of %d rows", i, len(live), len(hits), len(live))
		}
	}
	for round := range 5 {
		taken, picked := map[int32]bool{}, []int32{}
		for g := range nearGroups {
			n := round * 31
			for _, l := range live {
				if group[l] == g {
					if n--; n < 0 {
						picked, taken[l] = append(picked, l), true
						break
					}
				}
			}
		}
		for _, l := range picked {
			hits := ix.Search(data[l*nearDim:][:nearDim], 1, 64, func(j int32) bool { return group[j] >= 0 && !taken[j] })
			if len(hits) != 1 || hits[0].ID != l {
				return fmt.Errorf("with a filter that takes one row of each group a search for row %d returns %v", l, hits)
			}
		}
	}
	return nil
}

// No way to make or change an index loses a row of a group of nearly equal
// ones (D054). Each loses some with the links pruned as up to v0.12.0.
func TestNoRowIsLost(t *testing.T) {
	ways := map[string]func(data []float32, cfg Config, mut mutation) (searchable, []int32, error){
		"Build": func(data []float32, cfg Config, mut mutation) (searchable, []int32, error) {
			x, err := build(data, nearDim, cfg, mut)
			return x, upTo(len(data) / nearDim), err
		},
		"Build on 4 goroutines": func(data []float32, cfg Config, mut mutation) (searchable, []int32, error) {
			cfg.Workers = 4
			x, err := build(data, nearDim, cfg, mut)
			return x, upTo(len(data) / nearDim), err
		},
		"inserts after a build on 4 goroutines": func(data []float32, cfg Config, mut mutation) (searchable, []int32, error) {
			cfg.Workers = 4
			n := len(data) / nearDim
			x, err := build(data[:n/2*nearDim], nearDim, cfg, mut)
			if err != nil {
				return nil, nil, err
			}
			m, err := NewMutableFrom(x, n, cfg)
			if err != nil {
				return nil, nil, err
			}
			m.x.mut = mut
			for l := n / 2; l < n; l++ {
				err = errors.Join(err, m.Insert(int32(l), data[l*nearDim:][:nearDim]))
			}
			return m, upTo(n), errors.Join(err, m.Check())
		},
		"inserts, deletes, repairs, a save and a Grow": func(data []float32, cfg Config, mut mutation) (searchable, []int32, error) {
			n := len(data) / nearDim
			m, err := NewMutable(nearDim, n, cfg)
			if err != nil {
				return nil, nil, err
			}
			m.x.mut = mut
			row := func(l int32) []float32 { return data[l*nearDim:][:nearDim] }
			for l := range int32(n - 200) {
				err = errors.Join(err, m.Insert(l, row(l)))
			}
			for round := range int32(4) {
				for l := round; l < int32(n-200); l += 8 {
					err = errors.Join(err, m.Delete(l))
				}
				for l := round; l < int32(n-200); l += 8 {
					err = errors.Join(err, m.Insert(l, row(l)))
				}
			}
			var file bytes.Buffer
			if _, e := m.WriteTo(&file); e != nil {
				return nil, nil, e
			}
			if m, e := ReadMutable(&file, 4); e != nil {
				return nil, nil, e
			} else {
				m.x.mut = mut
				err = errors.Join(err, m.Grow(n+100))
				for l := int32(n - 200); l < int32(n); l++ {
					err = errors.Join(err, m.Insert(l, row(l)))
				}
				for l := int32(0); l < int32(n); l += 9 {
					err = errors.Join(err, m.Delete(l))
				}
				m.Repair()
				return m, m.Labels(), errors.Join(err, m.Check())
			}
		},
	}
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		data, group := nearCopies(metric)
		for name, way := range ways {
			t.Run(fmt.Sprintf("%s, metric %d", name, metric), func(t *testing.T) {
				t.Parallel()
				cfg := nearCfg
				cfg.Metric = metric
				ix, live, err := way(data, cfg, mutation{})
				if err != nil {
					t.Fatal(err)
				}
				if err := lostRows(ix, data, group, live); err != nil {
					t.Error(err)
				}
				ix, live, err = way(data, cfg, mutation{lossy: true})
				if err != nil {
					t.Fatal(err)
				}
				if lostRows(ix, data, group, live) == nil {
					t.Error("no row is lost with the links pruned as up to v0.12.0")
				}
			})
		}
	}
}

// Repair links the rows that an index of v0.12.0 or earlier has lost, also
// where none is deleted, and a second Repair finds nothing to do.
func TestRepairLinksLostRows(t *testing.T) {
	data, group := nearCopies(L2)
	cfg := nearCfg
	cfg.Metric = L2
	x, err := build(data, nearDim, cfg, mutation{lossy: true})
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutableFrom(x, x.n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err != nil {
		t.Fatal(err)
	}
	if n := m.Unreachable(); n < 20 {
		t.Fatalf("precondition: %d rows are lost", n)
	}
	m.Repair()
	if err := errors.Join(m.Check(), lostRows(m, data, group, upTo(x.n))); err != nil {
		t.Fatal(err)
	}
	file := saveMutable(t, m)
	if m.Repair(); !bytes.Equal(saveMutable(t, m), file) {
		t.Error("a second Repair changes the index")
	}
}

// Where pruning as up to v0.12.0 cuts no row off, the graph is the one that it
// gives, to the byte: no node gets a link since a search did not come past it.
func TestSameGraphWhereNoRowIsCutOff(t *testing.T) {
	for _, c := range []struct{ n, dim, m, efc int }{{3000, 100, 6, 24}, {4000, 16, 6, 20}, {4000, 30, 8, 16}} {
		data := hashVectors(c.n, c.dim)
		var files [2]bytes.Buffer
		for k, lossy := range []bool{true, false} {
			x, err := build(data, c.dim, Config{M: c.m, EfConstruction: c.efc, Seed: 1}, mutation{lossy: lossy})
			if err != nil {
				t.Fatal(err)
			}
			if !x.StronglyConnected() {
				t.Fatalf("%+v, lossy %v: precondition: not every node reaches every other", c, lossy)
			}
			if _, err := x.WriteTo(&files[k]); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(files[0].Bytes(), files[1].Bytes()) {
			t.Errorf("%+v: the graph differs from that of v0.12.0", c)
		}
	}
}

// hardRows returns n rows of a kind that leaves an index many equal distances,
// full lists or few links between its parts, and of two that do not. Where
// rows are at one distance from each other Algorithm 4 rejects none, so that
// every list fills up with the same few nodes.
func hardRows(r *rand.Rand, kind, n int) (rows []float32, dim int) {
	dim = 2 + r.IntN(40)
	if kind < 3 {
		dim = n
	}
	rows = make([]float32, n*dim)
	for i := range n {
		v := rows[i*dim:][:dim]
		for j := range v {
			switch kind {
			case 3: // of two values
				v[j] = float32(r.IntN(2))
			case 4: // of three values
				v[j] = float32(r.IntN(3) - 1)
			case 5: // around one
				v[j] = 5 + r.Float32()/1000
			case 6:
				v[j] = r.Float32()
			case 10: // so large that distances overflow
				v[j] = (r.Float32() - .5) * 1e20
			case 11: // so small that they are all 0
				v[j] = (r.Float32() - .5) * 1e-25
			}
		}
		switch kind {
		case 0: // one-hot
			v[i] = 1
		case 1: // orthogonal, of two lengths
			v[i] = float32(1 + i%2)
		case 2: // one-hot, some equal
			v[r.IntN(dim)] = 1
		case 7: // two ones
			v[r.IntN(dim)], v[r.IntN(dim)] = 1, 1
		case 8: // on a line
			v[0] = float32(i)
		case 9: // few points far from each other, many equal
			v[0], v[dim-1] = float32(i%7), float32(i%5)*100
		}
		if !slices.ContainsFunc(v, func(x float32) bool { return x != 0 }) {
			v[0] = 1 // Cosine takes no zeros
		}
	}
	return rows, dim
}

const hardKinds = 12

// hardMetric returns one of the metrics that take rows of the kind.
func hardMetric(r *rand.Rand, kind int) Metric {
	if kind < 10 {
		return Metric(r.IntN(3))
	}
	return Metric(r.IntN(2)) // Cosine takes no row so long or so short
}

// Whatever is inserted, deleted, repaired, saved and grown, after each step
// every node on layer 0 reaches every other, at any M and EfConstruction, also
// where an insert cannot read enough lists to find a way or a link to spare.
func TestLayer0StaysConnected(t *testing.T) {
	for part := range uint64(4) {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			for seed := part; seed < 120; seed += 4 {
				r := rand.New(rand.NewPCG(seed, 9))
				kind, n := int(seed/4)%hardKinds, 30+r.IntN(170)
				rows, dim := hardRows(r, kind, n)
				row := func(l int) []float32 { return rows[l*dim:][:dim] }
				cfg := Config{M: 2 + r.IntN(8), EfConstruction: 1 + r.IntN(80), Seed: seed, Workers: 1 + r.IntN(3), Metric: hardMetric(r, kind)}
				m, err := NewMutable(dim, n-5, cfg)
				if err != nil {
					t.Fatal(err)
				}
				mut := mutation{short: []int{0, 0, -1, 1 + r.IntN(4*cfg.EfConstruction)}[r.IntN(4)]}
				m.x.mut = mut
				check := func(step string) {
					if err != nil {
						t.Fatal(err)
					}
					if m.Len() > 0 && !inGraphStronglyConnected(m) {
						t.Fatalf("seed %d, rows of kind %d, %+v, %+v: after %s %d of %d rows are lost, or some do not lead to the others", seed, kind, cfg, mut, step, m.Unreachable(), m.Len())
					}
				}
				for l := range n {
					if l == n-5 {
						err = m.Grow(n)
					}
					err = errors.Join(err, m.Insert(int32(l), row(l)))
					check("an insert")
				}
				for round := range 6 {
					some := r.Perm(n)[:1+r.IntN(n/3)]
					for _, l := range some {
						err = errors.Join(err, m.Delete(int32(l)))
					}
					check("deletes")
					if round == 3 {
						m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
						check("a load")
						m.x.mut = mut
					}
					for _, l := range some {
						err = errors.Join(err, m.Insert(int32(l), row(l)))
						check("an insert again")
					}
				}
				m.Repair()
				check("a repair")
				if err := m.Check(); err != nil {
					t.Fatal(err)
				}
				for cfg.Workers = range 5 {
					x, err := build(rows, dim, cfg, mut)
					if err = errors.Join(err, x.Check()); err != nil || !x.StronglyConnected() {
						t.Fatalf("seed %d, rows of kind %d, %+v, %+v: Build: %v, or some rows do not lead to the others", seed, kind, cfg, mut, err)
					}
				}
			}
		})
	}
}

// One-hot rows, all at one distance, where deletes and inserts fill every list.
// In the first version of D054 a list gave up the last way to a node here,
// and no list had room to take it over: 102, 216 and 291 rows were lost. The
// searches beside it are for the race detector.
func TestFullLists(t *testing.T) {
	for _, c := range []struct {
		n, m, efc, rounds int
		seed              uint64
	}{{400, 8, 40, 3, 1}, {800, 16, 200, 3, 1}, {400, 4, 40, 8, 2}} {
		t.Run(fmt.Sprintf("%d rows, M %d", c.n, c.m), func(t *testing.T) {
			t.Parallel()
			m, err := NewMutable(c.n, c.n, Config{M: c.m, EfConstruction: c.efc, Seed: c.seed, Metric: L2})
			if err != nil {
				t.Fatal(err)
			}
			row := func(l int) []float32 {
				v := make([]float32, c.n)
				v[l] = 1
				return v
			}
			insert := func(l int) {
				if err := m.Insert(int32(l), row(l)); err != nil {
					t.Fatal(err)
				}
			}
			for l := range c.n {
				insert(l)
			}
			var done atomic.Bool
			var searches sync.WaitGroup
			searches.Go(func() {
				for l := 0; !done.Load(); l++ {
					m.Search(row(l%c.n), 10, 64, nil)
				}
			})
			defer searches.Wait()
			defer done.Store(true)
			r := rand.New(rand.NewPCG(c.seed, 5))
			for round := range c.rounds {
				some := r.Perm(c.n)[:c.n/10]
				for _, l := range some {
					if err := m.Delete(int32(l)); err != nil {
						t.Fatal(err)
					}
				}
				for _, l := range some {
					insert(l)
				}
				if !inGraphStronglyConnected(m) {
					t.Fatalf("after round %d %d rows are lost", round+1, m.Unreachable())
				}
			}
			full := 0
			for i := range int32(c.n) {
				if !m.x.room(i) {
					full++
				}
			}
			if full < c.n*9/10 {
				t.Errorf("precondition: %d lists are full", full)
			}
		})
	}
}

// In a graph of v0.12.0 or earlier that has lost rows, inserts take no other
// out of reach, and Repair finds all.
func TestInsertsIntoAnOldGraph(t *testing.T) {
	lost := 0
	for seed := range uint64(60) {
		r := rand.New(rand.NewPCG(seed, 10))
		kind := int(seed) % hardKinds
		rows, dim := hardRows(r, kind, 160)
		m, err := NewMutable(dim, 160, Config{M: 2 + r.IntN(3), EfConstruction: 1 + r.IntN(20), Seed: seed, Metric: hardMetric(r, kind)})
		if err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		m.x.mut = mutation{lossy: true, short: []int{0, -1}[r.IntN(2)]}
		var before []int32 // the labels in reach
		for l := range int32(160) {
			if l == 120 {
				m.x.mut.lossy = false
				lost += m.Unreachable()
				tree := m.x.tree(m.x.links)
				for k := range l {
					if tree[m.slot[k]] >= 0 {
						before = append(before, k)
					}
				}
			}
			if err := m.Insert(l, rows[int(l)*dim:][:dim]); err != nil {
				t.Fatal(err)
			}
			if l >= 120 {
				tree := m.x.tree(m.x.links)
				for _, k := range before {
					if tree[m.slot[k]] < 0 {
						t.Fatalf("seed %d: the insert of row %d takes row %d out of reach", seed, l, k)
					}
				}
			}
		}
		if m.Repair(); !inGraphStronglyConnected(m) || m.Unreachable() > 0 {
			t.Fatalf("seed %d: after Repair %d rows are lost", seed, m.Unreachable())
		}
	}
	if lost < 100 {
		t.Errorf("precondition: the old graphs have lost %d rows", lost)
	}
}

// An insert into a group of nearly equal rows leaves no row without a way to it
// at any moment: before each list that it changes, the links that are there
// lead from the entry point to every row linked before.
func TestLinksMoveBeforeTheyGo(t *testing.T) {
	t.Parallel()
	const n = 1800
	data, _ := nearCopies(L2)
	cfg := nearCfg
	cfg.Metric = L2
	for _, lossy := range []bool{false, true} {
		m, err := NewMutable(nearDim, n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m.x.mut.lossy = lossy
		least, steps := n, 0
		var l int
		m.x.midWrite = func(int32, int) {
			reached := 0
			for _, from := range m.x.tree(m.x.links)[:l] {
				if from >= 0 {
					reached++
				}
			}
			least, steps = min(least, n-l+reached), steps+1
		}
		for l = range n {
			if err := m.Insert(int32(l), data[l*nearDim:][:nearDim]); err != nil {
				t.Fatal(err)
			}
		}
		if steps < 5*n || (least == n) == lossy {
			t.Errorf("lossy %v: over %d changes of a list, at the worst %d rows are out of reach", lossy, steps, n-least)
		}
	}
}

// So it is where most lists are full and give up links to spare: at any moment
// every node linked before reaches every other, and a new one that has a link
// to it keeps one.
func TestFullListsTradeOneAtATime(t *testing.T) {
	t.Parallel()
	steps := 0
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 11))
		n := 40 + r.IntN(60)
		rows, dim := hardRows(r, int(seed)%4, n)
		cfg := Config{M: 2 + r.IntN(4), EfConstruction: 1 + r.IntN(30), Seed: seed, Metric: L2}
		m, err := NewMutable(dim, n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		linked := map[int]bool{} // the rows that every other reaches
		var inserted int
		m.x.midWrite = func(int32, int) {
			steps++
			tree, home := m.x.tree(m.x.links), m.x.tree(m.x.sources())
			if i, ok := m.slot[int32(inserted)]; ok && tree[i] >= 0 {
				linked[inserted] = true
			}
			for l := range linked {
				if i := m.slot[int32(l)]; tree[i] < 0 || home[i] < 0 {
					t.Fatalf("seed %d, %+v: row %d is out of reach, or the others from it", seed, cfg, l)
				}
			}
		}
		change := func(l int) {
			inserted = l
			if err := m.Insert(int32(l), rows[l*dim:][:dim]); err != nil {
				t.Fatal(err)
			}
			linked[l] = true
		}
		for l := range n {
			change(l)
		}
		for range 4 {
			some := r.Perm(n)[:1+r.IntN(n/3)]
			for _, l := range some {
				delete(linked, l)
				if err := m.Delete(int32(l)); err != nil {
					t.Fatal(err)
				}
			}
			for _, l := range some {
				change(l)
			}
		}
	}
	if steps < 20000 {
		t.Errorf("precondition: %d changes of a list", steps)
	}
}

// Inserts from several goroutines, deletes and repairs beside searches leave no
// row lost. A search that runs meanwhile can miss a row: it can read a list
// before a link comes to it and another after the link has gone from there.
func TestNoRowIsLostBesideSearches(t *testing.T) {
	data, group := nearCopies(L2)
	cfg := nearCfg
	cfg.Metric, cfg.Workers = L2, 2
	n := len(data) / nearDim
	m, err := NewMutable(nearDim, n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	row := func(l int32) []float32 { return data[l*nearDim:][:nearDim] }
	var done atomic.Bool
	var searches, writes sync.WaitGroup
	for w := range int32(2) {
		searches.Go(func() {
			for i := w; !done.Load(); i++ {
				m.Search(row(i%int32(n)), 10, 64, nil)
			}
		})
	}
	errs := make([]error, 4)
	for w := range errs {
		writes.Go(func() {
			for round := range 2 {
				for l := int32(w); l < int32(n); l += int32(len(errs)) {
					if round > 0 {
						if l%3 > 0 {
							continue
						}
						errs[w] = errors.Join(errs[w], m.Delete(l))
					}
					errs[w] = errors.Join(errs[w], m.Insert(l, row(l)))
				}
			}
		})
	}
	writes.Wait()
	done.Store(true)
	searches.Wait()
	if err := errors.Join(append(errs, m.Check(), lostRows(m, data, group, upTo(n)))...); err != nil {
		t.Fatal(err)
	}
}
