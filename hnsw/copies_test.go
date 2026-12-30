package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// Rows with copies: 2,000 rows of 16 values around 20 centers, of which every
// 100th has 60 further copies spread among them, more than a list of
// copiesCfg holds, for the inner product scaled to unit length. For Cosine the copies have lengths of their own, and for
// the others a 0 of theirs may be -0.
const (
	copyDim, copyRows, copyEach, copyMore = 16, 2000, 100, 60

	copyGroups = copyRows / copyEach
)

var copiesCfg = Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1}

// rowsWithCopies returns the rows, and per row the group of equal rows it is
// in, or -1.
func rowsWithCopies(metric Metric) (data []float32, group []int) {
	r := rand.New(rand.NewPCG(3, 3))
	centers, noise := hashVectors(20, copyDim), hashVectors(copyRows, copyDim)
	row := func(i int) []float32 {
		v := make([]float32, copyDim)
		for j := range v {
			v[j] = centers[i%20*copyDim+j] + float32(.5*noise[i*copyDim+j])
		}
		if i%copyEach == 0 {
			v[i/copyEach%copyDim] = 0
		}
		return v
	}
	var order []int
	for i := range copyRows {
		order = append(order, i)
		if i%copyEach == 0 {
			for range copyMore {
				order = append(order, i)
			}
		}
	}
	r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	for _, i := range order {
		v, g := row(i), -1
		if i%copyEach == 0 {
			g = i / copyEach
			for j := range v {
				if metric == Cosine {
					v[j] *= float32(1 + len(group)%7) // rounds but for the powers of two
				} else if v[j] == 0 && len(group)%2 == 0 {
					v[j] *= -1
				}
			}
		}
		if metric == InnerProduct {
			vec.Normalize(v, copyDim)
		}
		data, group = append(data, v...), append(group, g)
	}
	return data, group
}

type searchable interface {
	Search(q []float32, k, ef int, skip func(int32) bool) ([]vec.Hit, error)
	SearchFiltered(q []float32, k, ef int, allowed []int32) ([]vec.Hit, error)
}

// copiesFound returns an error unless ix, which holds under each label l of
// live row l%n of data, finds rows as a graph should in which copies cost
// nothing: of the ten best for a query nearly all and always some, every copy
// of a row and, with a filter, just those it takes and k hits where it takes
// none. Searches for the copies of a row take ef.
func copiesFound(ix searchable, metric Metric, data []float32, group []int, live []int32, ef int) error {
	n := len(group)
	row := func(l int32) []float32 { i := int(l) % n; return data[i*copyDim : (i+1)*copyDim] }
	in := func(l int32, g int) bool { return group[int(l)%n] == g }
	near := 1e-6 // of scores that differ by a rounding
	if inBytes(ix) {
		near = .02 // or by what the codes lose of a query and a row
	}
	right, queries := 0, hashVectors(copyRows+100, copyDim)[copyRows*copyDim:]
	for i := range 100 {
		q := make([]float32, copyDim)
		for j := range q {
			q[j] = data[i*copyDim+j] + float32(.5*queries[i*copyDim+j])
		}
		all := make([]float64, len(live))
		for j, l := range live {
			all[j] = -score(metric, q, row(l))
		}
		slices.Sort(all)
		hits, found := must(ix.Search(q, 10, 64, nil)), 0
		for _, h := range hits {
			if -h.Score <= all[9]+near {
				found++
			}
		}
		if len(hits) < 10 || found == 0 {
			return fmt.Errorf("query %d: %d hits, %d of them right", i, len(hits), found)
		}
		right += found
	}
	if right < 980 {
		return fmt.Errorf("%d of 1000 hits are right", right)
	}
	for g := range copyGroups {
		var ids, others []int32
		for _, l := range live {
			if in(l, g) {
				ids = append(ids, l)
			} else {
				others = append(others, l)
			}
		}
		if len(ids) == 0 {
			continue
		}
		q := row(ids[0])
		sorted := func(hits []vec.Hit) (ids []int32) {
			for _, h := range hits {
				ids = append(ids, h.ID)
			}
			slices.Sort(ids)
			return ids
		}
		if got := sorted(must(ix.Search(q, len(ids), ef, nil))); !slices.Equal(got, ids) {
			return fmt.Errorf("group %d: a search for its row returns %v, want its copies %v", g, got, ids)
		}
		few := ids[len(ids)-min(3, len(ids)):]
		takes := func(l int32) bool { return !in(l, g) || slices.Contains(few, l) }
		if got := sorted(must(ix.Search(q, len(few), ef, func(l int32) bool { return !takes(l) }))); !slices.Equal(got, few) {
			return fmt.Errorf("group %d: a search that skips all but the copies %v returns %v", g, few, got)
		}
		for name, hits := range map[string][]vec.Hit{
			"Search":         must(ix.Search(q, 10, 10, func(l int32) bool { return in(l, g) })),
			"SearchFiltered": must(ix.SearchFiltered(q, 10, 10, others)),
		} {
			if len(hits) != 10 || slices.ContainsFunc(hits, func(h vec.Hit) bool { return in(h.ID, g) }) {
				return fmt.Errorf("group %d: a %s without its copies returns %v, want 10 others", g, name, hits)
			}
		}
	}
	return nil
}

// inBytes reports whether ix has its rows in one byte a value.
func inBytes(ix searchable) bool {
	if m, ok := ix.(*Mutable); ok {
		return m.x.bytes
	}
	return ix.(*Index).bytes
}

// Each way to make or change a graph gives one in which copies cost nothing,
// and by L2 one that fails if equal rows are linked as up to v0.9.0.
func TestCopies(t *testing.T) {
	ways := map[string]func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error){
		"Build": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			ix, err := build(data, copyDim, cfg, mut)
			return ix, upTo(len(group)), err
		},
		"Build on 4 goroutines": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			cfg.Workers = 4
			ix, err := build(data, copyDim, cfg, mut)
			return ix, upTo(len(group)), errors.Join(err, ix.Check())
		},
		"View": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			var file bytes.Buffer
			ix, err := build(data, copyDim, cfg, mut)
			if err == nil {
				_, err = ix.WriteAligned(&file)
			}
			if err != nil {
				return nil, nil, err
			}
			buf, _ := aligned(file.Bytes())
			if cfg.Bytes {
				data = nil
			}
			ix, err = View(buf, data, copyDim)
			return ix, upTo(len(group)), err
		},
		"inserts": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := inserted(data, group, cfg, mut, 0)
			return m, upTo(len(group)), err
		},
		"ReadMutable": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := inserted(data, group, cfg, mut, 0)
			if err != nil {
				return nil, nil, err
			}
			var file bytes.Buffer
			if _, err := m.WriteTo(&file); err != nil {
				return nil, nil, err
			}
			m, err = ReadMutable(&file, 1)
			return m, upTo(len(group)), err
		},
		"NewMutableFrom, inserts and Grow": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := inserted(data, group, cfg, mut, len(group)/2)
			return m, upTo(len(group)), err
		},
		"NewMutableFrom alone": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := fromBuild(data, cfg, mut)
			return m, upTo(len(group)), err
		},
		"Grow alone": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := fromBuild(data, cfg, mut)
			if err == nil {
				err = m.Grow(m.Cap() + 1)
			}
			return m, upTo(len(group)), err
		},
		// The copies that the search reached first go, one after the other.
		"deletes": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := inserted(data, group, cfg, mut, 0)
			live, gone := upTo(len(group)), make([]int, copyGroups)
			live = slices.DeleteFunc(live, func(l int32) bool {
				if g := group[l]; g < 0 || gone[g] == copyMore/3 {
					return false
				}
				gone[group[l]]++
				err = errors.Join(err, m.Delete(l))
				return true
			})
			return m, live, errors.Join(err, m.Check())
		},
		// Every row is inserted under a new label and then deleted under the
		// old one, or the other way round, with the repairs that this starts.
		"replacements": func(data []float32, group []int, cfg Config, mut mutation) (searchable, []int32, error) {
			m, err := inserted(data, group, cfg, mut, 0)
			n := int32(len(group))
			live := make([]int32, n)
			for l := range n {
				live[l] = l + n
				row := data[int(l)*copyDim:][:copyDim]
				if l%2 == 0 {
					err = errors.Join(err, m.Insert(l+n, row), m.Delete(l))
				} else {
					err = errors.Join(err, m.Delete(l), m.Insert(l+n, row))
				}
			}
			return m, live, errors.Join(err, m.Check())
		},
	}
	for kind := range 6 {
		metric := Metric(kind % 3)
		data, group := rowsWithCopies(metric)
		cfg := copiesCfg
		cfg.Metric, cfg.Bytes = metric, kind >= 3
		for name, way := range ways {
			t.Run(fmt.Sprintf("metric %d, bytes %v, %s", metric, cfg.Bytes, name), func(t *testing.T) {
				t.Parallel()
				ix, live, err := way(data, group, cfg, mutation{})
				if err != nil {
					t.Fatal(err)
				}
				// One goroutine builds the same graph in each run, so there ef 10 has to do; 4
				// build another each time, in which only ef at the number of rows is sure to find
				// each copy.
				ef := 10
				if name == "Build on 4 goroutines" {
					ef = len(live)
				}
				if err := copiesFound(ix, metric, data, group, live, ef); err != nil {
					t.Error(err)
				}
				x, _ := ix.(*Index)
				if m, ok := ix.(*Mutable); ok {
					x = m.x
				}
				if !x.chained.Load() {
					t.Error("searches do not know that there are copies, and count them toward ef")
				}
				if metric != L2 {
					return
				}
				ix, live, err = way(data, group, cfg, mutation{unchained: true})
				if err != nil {
					t.Fatal(err)
				}
				if err := copiesFound(ix, metric, data, group, live, ef); err == nil {
					t.Error("linked as up to v0.9.0, the copies cost nothing either: the test sees nothing")
				}
			})
		}
	}
}

// links returns node i's links on layer 0.
func links(x *Index, i int32) []int32 { l := x.list(i, 0); return l[1 : 1+l[0]] }

// upTo returns the labels 0 to n-1.
func upTo(n int) []int32 {
	ids := make([]int32, n)
	for i := range ids {
		ids[i] = int32(i)
	}
	return ids
}

// fromBuild returns NewMutableFrom of the index that Build makes of data.
func fromBuild(data []float32, cfg Config, mut mutation) (*Mutable, error) {
	x, err := build(data, copyDim, cfg, mut)
	if err != nil {
		return nil, err
	}
	return NewMutableFrom(x, x.n, cfg)
}

// inserted returns a Mutable of data's rows, row i under label i: the first
// built of them from a graph that Build made, and the others inserted, the
// last of these after a Grow if there are any built.
func inserted(data []float32, group []int, cfg Config, mut mutation, built int) (*Mutable, error) {
	m, err := NewMutable(copyDim, len(group)+1, cfg)
	if built > 0 {
		x, berr := build(data[:built*copyDim], copyDim, cfg, mut)
		if berr != nil {
			return nil, berr
		}
		m, err = NewMutableFrom(x, len(group)-100, cfg)
	}
	if err != nil {
		return nil, err
	}
	m.x.mut = mut
	for i := built; i < len(group); i++ {
		if i == m.Cap() {
			if err := m.Grow(len(group) + 1); err != nil {
				return nil, err
			}
		}
		if err := m.Insert(int32(i), data[i*copyDim:(i+1)*copyDim]); err != nil {
			return nil, err
		}
	}
	return m, m.Check()
}

// At ef no lower than the node count a search returns the exact order of all
// rows, copies too, also where rows have several nodes, and SearchFunc by the
// metric's distance returns what Search returns at any ef. A Mutable that
// inserts the rows in order has Build's graph.
func TestCopiesExhaustive(t *testing.T) {
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		data, group := rowsWithCopies(metric)
		cfg := Config{M: 16, EfConstruction: 200, Seed: 1, Metric: metric}
		x, err := Build(data, copyDim, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := x.Check(); err != nil {
			t.Fatal(err)
		}
		if !x.StronglyConnected() {
			t.Fatalf("metric %d: precondition: the graph is not strongly connected", metric)
		}
		if m, err := inserted(data, group, cfg, mutation{}, 0); err != nil || !slices.Equal(m.x.links0[:len(x.links0)], x.links0) {
			t.Errorf("metric %d: inserts give another graph than Build, %v", metric, err)
		}
		several := 0
		for g := range copyGroups {
			var levels []uint8
			for i := range int32(x.n) {
				if group[i] == g && x.mark(i) != isCopy {
					levels = append(levels, x.levels[i])
				}
			}
			if len(levels) > 1 {
				several++
			}
			if slices.Sort(levels); len(slices.Compact(slices.Clone(levels))) < len(levels) {
				t.Errorf("metric %d: the nodes of row %d have the levels %v, want different ones", metric, g, levels)
			}
		}
		if several == 0 {
			t.Fatalf("metric %d: precondition: no row has several nodes", metric)
		}
		for i := range 5 {
			q := data[i*copyDim : (i+1)*copyDim]
			for _, skip := range []func(int32) bool{nil, oddIDs} {
				ids := upTo(x.n)
				if skip != nil {
					ids = slices.DeleteFunc(ids, skip)
				}
				if got, want := must(x.Search(q, x.n, x.n, skip)), exactAmong(x, q, ids, x.n); !slices.Equal(got, want) {
					t.Fatalf("metric %d, query %d: %d hits differ from the exact order of %d", metric, i, len(got), len(want))
				}
				s := x.newSearcher()
				u := x.unit(s, q)
				for _, ef := range []int{1, 10, 64, 500} {
					if got, want := x.SearchFunc(func(j int32) float32 { return x.dist(u, j) }, ef, skip), must(x.Search(q, ef, ef, skip)); !slices.Equal(got, want) || len(got) != ef {
						t.Fatalf("metric %d, query %d, ef %d: SearchFunc returns %d hits, Search %d, not the same", metric, i, ef, len(got), len(want))
					}
				}
			}
		}
	}
}

// Copies of two rows at one distance come in the order of their IDs, whichever
// rows the filter takes and however few hits are asked for.
func TestCopiesInATie(t *testing.T) {
	const n = 12
	data := make([]float32, n)
	for i := range data {
		data[i] = float32(1 - i%2*2)
	}
	x, err := Build(data, 1, copiesCfg)
	if err != nil {
		t.Fatal(err)
	}
	for taken := range 1 << n {
		skip := func(i int32) bool { return taken>>i&1 == 0 }
		ids := slices.DeleteFunc(upTo(n), skip)
		for k := 1; k <= len(ids); k++ {
			if got, want := must(x.Search([]float32{0}, k, 100, skip)), exactAmong(x, []float32{0}, ids, k); !slices.Equal(got, want) {
				t.Fatalf("rows %v, k %d: got %v, want %v", ids, k, got, want)
			}
		}
	}
}

// A short row held 300 times among longer ones, which by inner product are
// nearer to it than its copies are, is one node or a few, and each of its
// copies is found.
func TestCopiesOfAShortRow(t *testing.T) {
	const n, copies = 3000, 300
	data := hashVectors(n, copyDim)
	for j := range copyDim {
		data[j] *= .25
	}
	for i := 0; i < n; i += 10 {
		copy(data[i*copyDim:], data[:copyDim])
	}
	x, err := Build(data, copyDim, copiesCfg)
	if err != nil {
		t.Fatal(err)
	}
	longer, nodes := 0, 0
	for i := range int32(n) {
		if x.between(i, 0) < x.between(0, 0) {
			longer++
		}
		if i%10 == 0 && x.mark(i) != isCopy {
			nodes++
		}
	}
	if longer < copiesCfg.EfConstruction || nodes > 4 {
		t.Fatalf("%d rows nearer than the copies, want more than an insert's search keeps; the row has %d nodes", longer, nodes)
	}
	if got := must(x.Search(data[:copyDim], n, n, func(i int32) bool { return i%10 != 0 })); len(got) != copies {
		t.Fatalf("a search returns %d of the %d copies", len(got), copies)
	}
}

// A filter that takes one of each two equal rows makes a search compute
// little more than one without a filter: a node that it leaves out holds a
// place among the ef for the copy that it takes. The rest is for the rows
// that have two nodes, of which it takes one.
func TestCopiesFiltered(t *testing.T) {
	const n, queries, dim = 4000, 100, 16
	rows := hashVectors(n+queries, dim)
	data := append(slices.Clone(rows[:n*dim]), rows[:n*dim]...) // row i also as row n+i
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		x, err := Build(data, dim, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: metric})
		if err != nil {
			t.Fatal(err)
		}
		for name, skip := range map[string]func(int32) bool{
			"first":  func(i int32) bool { return i >= n },
			"second": func(i int32) bool { return i < n },
		} {
			s := x.newSearcher()
			all, filtered := 0, 0
			for i := range queries {
				q := x.unit(s, rows[(n+i)*dim:][:dim])
				x.search(s, q, 10, 40, nil)
				all += marked(s)
				if hits := x.search(s, q, 10, 40, skip); len(hits) != 10 {
					t.Fatalf("metric %d, query %d: a filter that takes the %s of each two returns %v, want 10 hits", metric, i, name, hits)
				}
				filtered += marked(s)
			}
			if float64(filtered) > 1.25*float64(all) {
				t.Errorf("metric %d: a filter that takes the %s of each two equal rows computes %d distances over %d queries, without a filter %d", metric, name, filtered, queries, all)
			}
		}
	}
}

// A row deleted and inserted again and again without a repair between leaves
// no more than two nodes, and the search finds it and the rows around it.
func TestCopiesReplaced(t *testing.T) {
	data, group := rowsWithCopies(L2)
	for name, mut := range map[string]mutation{"": {}, "as up to v0.9.0": {unchained: true}} {
		cfg := copiesCfg
		cfg.Metric = L2
		m, err := inserted(data, group, cfg, mutation{}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Grow(m.Cap() + 100); err != nil {
			t.Fatal(err)
		}
		m.x.mut = mut
		l := int32(slices.Index(group, -1))
		row := data[int(l)*copyDim:][:copyDim]
		for range 60 {
			if err := errors.Join(m.Delete(l), m.Insert(l, row)); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
		hits := must(m.Search(row, 10, 64, nil))
		if ok := len(hits) == 10 && hits[0].ID == l && m.Deleted() < 2; ok != (name == "") {
			t.Errorf("%s: after 60 rounds, %d nodes deleted, a search for row %d returns %v", name, m.Deleted(), l, hits)
		}
	}
}

// Repair takes the copies of a graph linked as up to v0.9.0 apart, in an
// index loaded from its file or made of an Index, and a second Repair finds
// nothing to do. The lists of such a graph lead to many rows no more.
func TestRepairChainsCopies(t *testing.T) {
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		data, group := rowsWithCopies(metric)
		cfg := copiesCfg
		cfg.Metric = metric
		x, err := build(data, copyDim, cfg, mutation{unchained: true})
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewMutableFrom(x, x.n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		byLists(m.x, func() {
			if n := m.Unreachable(); n < x.n/10 {
				t.Fatalf("metric %d: precondition: the lists do not lead to %d of %d rows", metric, n, x.n)
			}
		})
		m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
		if err != nil {
			t.Fatal(err)
		}
		m.Repair()
		if err := errors.Join(m.Check(), copiesFound(m, metric, data, group, upTo(len(group)), 10)); err != nil {
			t.Errorf("metric %d: after Repair: %v", metric, err)
		}
		byLists(m.x, func() {
			if n := m.Unreachable(); n > 5 {
				t.Errorf("metric %d: after Repair the lists do not lead to %d rows", metric, n)
			}
		})
		file := saveMutable(t, m)
		if m.Repair(); !bytes.Equal(saveMutable(t, m), file) {
			t.Errorf("metric %d: a second Repair changes the index", metric)
		}
	}
}

// A save that such a Repair overtakes writes the rows of the graph it began
// with, also where the new graph takes other rows into the same slots.
func TestWriteToAmidRebuild(t *testing.T) {
	data, _ := rowsWithCopies(L2)
	cfg := copiesCfg
	cfg.Metric = L2
	x, err := build(data, copyDim, cfg, mutation{unchained: true})
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutableFrom(x, x.n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(0); err != nil { // the other rows get other slots
		t.Fatal(err)
	}
	want, old := saveMutable(t, m), m.x
	var file bytes.Buffer
	if _, err := m.WriteTo(writeFunc(func(p []byte) (int, error) {
		if file.Len() == 0 {
			m.Repair()
			for l := range int32(200) {
				if err := m.Delete(l + 1); err != nil {
					t.Fatal(err)
				}
			}
			m.Repair()
			for l := range int32(200) {
				if err := m.Insert(l, data[len(data)-copyDim:]); err != nil {
					t.Fatal(err)
				}
			}
		}
		return file.Write(p)
	})); err != nil {
		t.Fatal(err)
	}
	if m.x == old {
		t.Fatal("precondition: Repair made no new graph")
	}
	if !bytes.Equal(file.Bytes(), want) {
		t.Error("the file differs from the one saved where the save began")
	}
}

// A row does not take the place of a deleted node on the top layer of a live
// one with its values: Repair would take the two for those of v0.9.0 and build
// the graph anew.
func TestOneNodeOnATopLayer(t *testing.T) {
	m, err := NewMutable(2, 200, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	// insert inserts the row into the next slot of this level, and others into
	// the slots before that.
	insert := func(level uint8) int32 {
		l := int32(m.used())
		for ; m.x.levels[l] != level; l++ {
			err = errors.Join(err, m.Insert(l, []float32{float32(l), 1}))
		}
		err = errors.Join(err, m.Insert(l, []float32{1, 2}))
		return l
	}
	low, high := insert(0), insert(1)
	err = errors.Join(err, m.Delete(high))
	insert(1)
	err = errors.Join(err, m.Delete(low))
	insert(2)
	if err := errors.Join(err, m.Check()); err != nil {
		t.Fatal(err)
	}
	if m.tangled() {
		t.Error("two live nodes on the same top layer have one row")
	}
}

// Two equal rows deleted, of which the second took the place of the first:
// the table still holds their node, so Repair takes it out and a row inserted
// afterwards starts anew.
func TestDeleteAllCopies(t *testing.T) {
	m, err := NewMutable(2, 4, copiesCfg)
	if err != nil {
		t.Fatal(err)
	}
	row := []float32{1, 2}
	err = errors.Join(m.Insert(0, []float32{3, 4}), m.Insert(1, row), m.Insert(2, row), m.Delete(1), m.Delete(2))
	m.Repair()
	if err := errors.Join(err, m.Check(), m.Insert(3, row), m.Check()); err != nil {
		t.Fatal(err)
	}
	if got := must(m.Search(row, 4, 4, nil)); len(got) != 2 || got[0].ID != 0 || got[1].ID != 3 {
		t.Fatalf("a search returns %v, want the labels 0 and 3", got)
	}
}

// A repair that loses the entry point takes another node for it, not a copy,
// also where a copy lies in a lower slot and on the same top layer.
func TestRepairEntryPointIsNoCopy(t *testing.T) {
	const n = 60
	data := hashVectors(n, copyDim)
	m, err := NewMutable(copyDim, n, Config{M: 4, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	level := func(l int32) uint8 { return m.x.levels[l] }
	low := int32(slices.Index(m.x.levels, 1))
	high := low + 1 + int32(slices.Index(m.x.levels[low+1:], 1))
	row := func(l int32) []float32 { return data[l*copyDim:][:copyDim] }
	for l := range int32(n) {
		err = errors.Join(err, m.Insert(l, row(l)))
	}
	err = errors.Join(err, m.Delete(low))
	m.Repair()
	err = errors.Join(err, m.Insert(n, row(high)))
	for l := range int32(n) {
		if l != low && l != high && level(l) > 0 {
			err = errors.Join(err, m.Delete(l))
		}
	}
	if m.Repair(); err != nil {
		t.Fatal(err)
	}
	if m.x.mark(low) != isCopy || m.x.entry != high {
		t.Fatalf("slot %d has the mark %d and the entry point is %d; want a copy there and the entry point %d", low, m.x.mark(low), m.x.entry, high)
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

// v0.9.0 opens an index with chains of copies and does not know them: it links
// to copies and deletes them. The file is one that it changed (`fixture` in
// bench-results/ann/copies): of 300 rows, every third the same, it deleted the
// labels below 30, inserted 300 to 349, repaired, and deleted 30 to 39. It
// opens as an index without chains, and Repair makes them again.
func TestChainsChangedByV090(t *testing.T) {
	file, err := os.ReadFile("testdata/changed-by-v0.9.0.mutable")
	if err != nil {
		t.Fatal(err)
	}
	m, err := ReadMutable(bytes.NewReader(file), 1)
	if err != nil {
		t.Fatal(err)
	}
	var want, same []int32
	for l := int32(40); l < 350; l++ {
		if want = append(want, l); l%3 == 0 {
			same = append(same, l)
		}
	}
	for _, step := range []func(){func() {}, m.Repair} {
		step()
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
		if got := m.Labels(); !slices.Equal(got, want) {
			t.Fatalf("labels %v, want 40 to 349", got)
		}
		seen := map[int32]bool{}
		for _, h := range must(m.Search([]float32{0, 0, 0, 0}, m.Cap(), m.Cap(), nil)) {
			if seen[h.ID] || h.ID < 40 {
				t.Fatalf("label %d returned twice or though deleted", h.ID)
			}
			seen[h.ID] = true
		}
	}
	var got []int32
	for _, h := range must(m.Search([]float32{0, 0, 0, 0}, len(same), 10, nil)) {
		got = append(got, h.ID)
	}
	if slices.Sort(got); !slices.Equal(got, same) || m.Unreachable() > 0 {
		t.Fatalf("after Repair a search for the row held %d times returns %v, and %d rows cannot be found", len(same), got, m.Unreachable())
	}
}

// A repair of v0.9.0 can take a copy for the entry point and leave its chain
// as it was: the copy in slot 1 of the row in slot 3, once the row in slot 0
// is deleted. The file opens without chains. One whose entry point is a freed
// slot is an error, with chains or without.
func TestEntryPointChangedByV090(t *testing.T) {
	m, err := NewMutable(1, 8, Config{M: 16, EfConstruction: 200, Seed: 1, Metric: L2})
	if err != nil {
		t.Fatal(err)
	}
	for l, v := range []float32{0, -1, 1, 2} {
		err = errors.Join(err, m.Insert(int32(l), []float32{v}))
	}
	err = errors.Join(err, m.Delete(1))
	m.Repair()
	if err = errors.Join(err, m.Insert(4, []float32{2}), m.Delete(0)); err != nil {
		t.Fatal(err)
	}
	if m.x.mark(1) != isCopy || m.x.mark(3) != hasCopies || !m.freed[0] || m.x.entry != 2 {
		t.Fatalf("precondition: marks %d and %d, slot 0 freed %v, entry point %d", m.x.mark(1), m.x.mark(3), m.freed[0], m.x.entry)
	}
	m.x.entry = 1 // the lowest live slot, as v0.9.0 takes it
	got, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []func(){func() {}, got.Repair} {
		step()
		if err := got.Check(); err != nil {
			t.Fatal(err)
		}
		hits := must(got.Search([]float32{2}, 8, 8, nil))
		if want := []vec.Hit{{ID: 4, Score: 0}, {ID: 3, Score: 0}, {ID: 2, Score: -1}}; !slices.Equal(hits, want) {
			t.Fatalf("a search returns %v, want %v", hits, want)
		}
	}
	m.x.entry = 0
	for range 2 {
		if _, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err == nil {
			t.Fatal("a file whose entry point is a freed slot was opened")
		}
		for i := range int32(m.x.n) {
			m.x.list(i, 0)[m.x.m0] = 0
		}
	}
}

// The last slot of a full list holds a link, no mark: a file in which that is
// negative is an error, and does not open with a link to node 0 there.
func TestReadMutableRefusesALinkBelowZero(t *testing.T) {
	m, err := NewMutable(1, 200, Config{M: 2, EfConstruction: 200, Seed: 1, Metric: L2})
	for l := range int32(200) {
		err = errors.Join(err, m.Insert(l, []float32{float32(l * 17 % 211)}))
	}
	if err != nil {
		t.Fatal(err)
	}
	l := m.x.list(12, 0)
	if int(l[0]) != m.x.m0 {
		t.Fatalf("precondition: node 12 has %d links, want %d", l[0], m.x.m0)
	}
	l[m.x.m0] = -1
	if _, err := ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err == nil {
		t.Fatal("a file with a link to -1 was opened")
	}
}

// Check refuses each way in which marks and links can disagree, and returns:
// a search would walk some of them without end.
func TestCheckCatchesChains(t *testing.T) {
	data, group := rowsWithCopies(L2)
	cfg := copiesCfg
	cfg.Metric = L2
	m, err := inserted(data, group, cfg, mutation{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(int32(slices.Index(group, -1))); err != nil {
		t.Fatal(err)
	}
	file := saveMutable(t, m)
	for name, change := range map[string]func(m *Mutable, node, first, second, last, other int32){
		"a chain that turns back":       func(m *Mutable, _, first, second, _, _ int32) { m.x.list(second, 0)[2] = first },
		"a chain cut short":             func(m *Mutable, _, first, _, _, _ int32) { m.x.list(first, 0)[0] = 1 },
		"a copy that is no copy":        func(m *Mutable, _, _, second, _, _ int32) { m.x.list(second, 0)[m.x.m0] = 0 },
		"a node without its mark":       func(m *Mutable, node, _, _, _, _ int32) { m.x.list(node, 0)[m.x.m0] = 0 },
		"a mark on a node without":      func(m *Mutable, _, _, _, _, other int32) { m.x.list(other, 0)[m.x.m0] = hasCopies },
		"a mark that is none":           func(m *Mutable, _, _, _, _, other int32) { m.x.list(other, 0)[m.x.m0] = -3 },
		"a copy of another node":        func(m *Mutable, _, first, _, _, other int32) { m.x.list(first, 0)[1] = other },
		"a copy linked to from a node":  func(m *Mutable, _, _, _, last, other int32) { m.x.list(other, 0)[1] = last },
		"a deleted node with copies":    func(m *Mutable, node, _, _, _, _ int32) { m.deleted[node] = m.turn },
		"a deleted copy":                func(m *Mutable, _, _, _, last, _ int32) { m.deleted[last] = m.turn },
		"a mark in a slot not used yet": func(m *Mutable, _, _, _, _, _ int32) { m.x.list(int32(m.used()), 0)[m.x.m0] = hasCopies },
		"a copy that has more than two links": func(m *Mutable, node, first, _, _, other int32) {
			l := m.x.list(first, 0)
			l[0], l[3] = 3, other
		},
	} {
		m, err := ReadMutable(bytes.NewReader(file), 1)
		if err != nil {
			t.Fatal(err)
		}
		x := m.x
		var node int32
		for x.mark(node) != hasCopies {
			node++
		}
		first := links(x, node)[0]
		second := links(x, first)[1]
		last := second
		for len(links(x, last)) == 2 {
			last = links(x, last)[1]
		}
		other := int32(slices.Index(group, -1))
		for x.mark(other) < 0 || m.gone(other) {
			other++
		}
		change(m, node, first, second, last, other)
		if err := m.Check(); err != errCopies {
			t.Errorf("%s: Check returns %v", name, err)
		}
	}
}

// The insert of a row's first copy, parked while it changes the list of the
// row's node: a search returns only once the insert has gone on, and then no
// label twice.
func TestSearchWaitsForAChain(t *testing.T) {
	data := hashVectors(20, copyDim)
	m, err := NewMutable(copyDim, 21, copiesCfg)
	if err != nil {
		t.Fatal(err)
	}
	for l := range int32(20) {
		if err := m.Insert(l, data[l*copyDim:][:copyDim]); err != nil {
			t.Fatal(err)
		}
	}
	parked, release, inserted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	m.x.midWrite = func(int32, int) {
		close(parked)
		<-release
	}
	node := int32(slices.IndexFunc(m.x.levels, func(l uint8) bool { return l >= m.x.levels[20] }))
	row := data[node*copyDim:][:copyDim]
	go func() { inserted <- m.Insert(20, row) }()
	select {
	case <-parked:
	case <-time.After(5 * time.Second):
		t.Fatal("the insert has not begun to change the list after 5 s")
	}
	found := make(chan []vec.Hit, 1)
	go func() { found <- must(m.Search(row, 21, 21, nil)) }()
	var hits []vec.Hit
	select {
	case hits = <-found:
		t.Error("a search returned while the insert was changing the list")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-inserted; err != nil {
		t.Fatal(err)
	}
	if hits == nil {
		hits = <-found
	}
	seen := map[int32]bool{}
	for _, h := range hits {
		if seen[h.ID] {
			t.Errorf("label %d returned twice", h.ID)
		}
		seen[h.ID] = true
	}
	if len(hits) != 21 {
		t.Errorf("a search returns %d of the 21 labels", len(hits))
	}
}

// Searches that run beside inserts, deletes, repairs and a Grow of copies of
// the same few rows return each label that stays in the index throughout and
// that their filter takes, no label twice, and none that was deleted before
// they began.
func TestCopiesConcurrent(t *testing.T) {
	data, group := rowsWithCopies(L2)
	n := int32(len(group))
	cfg := copiesCfg
	cfg.Metric = L2
	m, err := inserted(data, group, cfg, mutation{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Grow(int(n) + 50); err != nil {
		t.Fatal(err)
	}
	row := func(l int32) []float32 { return data[int(l%n)*copyDim:][:copyDim] }
	// Of each group the labels in stay remain; the others come and go, the
	// round in which they are last deleted in gone.
	stay := make([][]int32, copyGroups)
	var move []int32
	for l, g := range group {
		if g >= 0 && len(stay[g]) < 20 && l%3 == 0 {
			stay[g] = append(stay[g], int32(l))
		} else if g >= 0 {
			move = append(move, int32(l))
		}
	}
	var mu sync.RWMutex
	gone := map[int32]bool{}
	stop := make(chan struct{})
	var searches sync.WaitGroup
	for w := range 3 {
		searches.Go(func() {
			for i := w; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				g := i % copyGroups
				skip := func(l int32) bool { return (l%n)%4 == int32(i%5) }
				mu.RLock()
				dead := maps.Clone(gone)
				mu.RUnlock()
				seen := map[int32]bool{}
				for _, h := range must(m.Search(row(stay[g][0]), 3*copyMore, 3*copyMore, skip)) {
					if seen[h.ID] || skip(h.ID) || dead[h.ID] {
						t.Errorf("label %d returned twice, though skipped, or though deleted before the search", h.ID)
					}
					seen[h.ID] = true
				}
				for _, l := range stay[g] {
					if !seen[l] && !skip(l) {
						t.Errorf("label %d, in the index throughout, not returned", l)
					}
				}
			}
		})
	}
	r := rand.New(rand.NewPCG(5, 5))
	for round := range int32(4) {
		r.Shuffle(len(move), func(i, j int) { move[i], move[j] = move[j], move[i] })
		for _, l := range move {
			// Labels are not used again: one that is gone stays gone.
			if err := m.Delete(l); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			gone[l] = true
			mu.Unlock()
		}
		for i, l := range move {
			move[i] = l%n + (round+1)*n
			if err := m.Insert(move[i], row(l)); err != nil {
				t.Fatal(err)
			}
		}
		if round%2 == 0 {
			m.Repair()
		} else if err := m.Grow(m.Cap() + 10); err != nil {
			t.Fatal(err)
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	searches.Wait()
}
