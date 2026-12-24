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

// Whatever is inserted, deleted, repaired, saved and grown, every node on layer
// 0 reaches every other, on rows at random, equal, nearly equal and around one,
// also where the lists are short and most of them full.
func TestLayer0StaysConnected(t *testing.T) {
	cut := 0
	for seed := range uint64(80) {
		r := rand.New(rand.NewPCG(seed, 1))
		dim, n, lossy := 1+r.IntN(6), 20+r.IntN(200), seed >= 60
		cfg := Config{M: 2 + r.IntN(4), EfConstruction: 1 + r.IntN(40), Seed: seed, Workers: 1 + r.IntN(3), Metric: Metric(r.IntN(3))}
		if seed%4 == 1 {
			cfg.M++ // a node with copies has 2M-2 links, too few at M 2 (D054)
		}
		row := func() []float32 {
			v := make([]float32, dim)
			for j := range v {
				v[j] = []float32{
					2 * r.Float32(),
					1 + float32(r.IntN(3))/1000,
					float32(1+r.IntN(4)) + r.Float32()/10000,
					5 + r.Float32()/1000,
				}[seed%4]
			}
			return v
		}
		m, err := NewMutable(dim, n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m.x.mut.lossy = lossy
		var live []int32
		for step := range int32(3 * n) {
			switch p := r.IntN(100); {
			case p < 65 || len(live) == 0:
				if len(live) == m.Cap() {
					err = m.Grow(m.Cap() + 10)
				}
				err = errors.Join(err, m.Insert(step, row()))
				live = append(live, step)
			case p < 97:
				i := r.IntN(len(live))
				err = m.Delete(live[i])
				live = slices.Delete(live, i, i+1)
			case p < 99:
				m.Repair()
			default:
				m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
				m.x.mut.lossy = lossy
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(live) > 0 && step%5 == 0 && !inGraphStronglyConnected(m) {
				if !lossy {
					t.Fatalf("seed %d, step %d, %+v: %d of %d rows are lost, or some do not lead to the others", seed, step, cfg, m.Unreachable(), len(live))
				}
				cut++
			}
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
	}
	if cut == 0 {
		t.Error("precondition: with the links pruned as up to v0.12.0 every node reaches every other as well")
	}
}

// An insert into a group of nearly equal rows leaves no row without a way to it
// at any moment: before each list that it changes, the links that are there
// lead from the entry point to every row linked before.
func TestLinksMoveBeforeTheyGo(t *testing.T) {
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
			seen := make([]bool, n)
			walk(seen, m.x.entry, m.x.links)
			reached := 0
			for _, ok := range seen[:l] {
				if ok {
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
