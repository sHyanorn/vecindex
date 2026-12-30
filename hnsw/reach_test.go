package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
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
// takes one row of each group a search for that row with ef returns it.
func lostRows(ix searchable, data []float32, group []int, live []int32, ef int) error {
	for i := range 10 {
		q := data[i*nearDim:][:nearDim]
		if hits := must(ix.Search(q, len(live), len(live), nil)); len(hits) != len(live) {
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
			hits := must(ix.Search(data[l*nearDim:][:nearDim], 1, ef, func(j int32) bool { return group[j] >= 0 && !taken[j] }))
			if len(hits) != 1 || hits[0].ID != l {
				return fmt.Errorf("with a filter that takes one row of each group a search for row %d returns %v", l, hits)
			}
		}
	}
	return nil
}

// No way to make or change an index loses a row of a group of nearly equal
// ones (D056). Each loses some if searches go by the lists alone.
func TestNoRowIsLost(t *testing.T) {
	ways := map[string]func(data []float32, cfg Config) (searchable, *Index, []int32, error){
		"Build": func(data []float32, cfg Config) (searchable, *Index, []int32, error) {
			x, err := Build(data, nearDim, cfg)
			return x, x, upTo(len(data) / nearDim), err
		},
		"Build on 4 goroutines": func(data []float32, cfg Config) (searchable, *Index, []int32, error) {
			cfg.Workers = 4
			x, err := Build(data, nearDim, cfg)
			return x, x, upTo(len(data) / nearDim), err
		},
		"inserts after a build on 4 goroutines": func(data []float32, cfg Config) (searchable, *Index, []int32, error) {
			cfg.Workers = 4
			n := len(data) / nearDim
			x, err := Build(data[:n/2*nearDim], nearDim, cfg)
			if err != nil {
				return nil, nil, nil, err
			}
			m, err := NewMutableFrom(x, n, cfg)
			if err != nil {
				return nil, nil, nil, err
			}
			for l := n / 2; l < n; l++ {
				err = errors.Join(err, m.Insert(int32(l), data[l*nearDim:][:nearDim]))
			}
			return m, m.x, upTo(n), errors.Join(err, m.Check())
		},
		"inserts, deletes, repairs, a save and a Grow": func(data []float32, cfg Config) (searchable, *Index, []int32, error) {
			n := len(data) / nearDim
			m, err := NewMutable(nearDim, n, cfg)
			if err != nil {
				return nil, nil, nil, err
			}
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
				return nil, nil, nil, e
			}
			if m, e := ReadMutable(&file, 4); e != nil {
				return nil, nil, nil, e
			} else {
				err = errors.Join(err, m.Grow(n+100))
				for l := int32(n - 200); l < int32(n); l++ {
					err = errors.Join(err, m.Insert(l, row(l)))
				}
				for l := int32(0); l < int32(n); l += 9 {
					err = errors.Join(err, m.Delete(l))
				}
				m.Repair()
				return m, m.x, m.Labels(), errors.Join(err, m.Check())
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
				ix, x, live, err := way(data, cfg)
				if err != nil {
					t.Fatal(err)
				}
				// One goroutine builds the same graph in each run, so there ef 64 has to do; 4
				// build another each time, in which only ef at the number of rows is sure to find
				// each row.
				ef := 64
				if strings.HasSuffix(name, "on 4 goroutines") {
					ef = len(live)
				}
				if err := lostRows(ix, data, group, live, ef); err != nil {
					t.Error(err)
				}
				byLists(x, func() {
					if lostRows(ix, data, group, live, ef) == nil {
						t.Error("no row is lost by the lists alone")
					}
				})
			})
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

// byLists runs f while searches of x go by the lists alone, as in v0.12.0.
func byLists(x *Index, f func()) {
	cut := x.cut.Load()
	x.cut.Store(false)
	defer x.cut.Store(cut)
	f()
}

// allLead returns an error unless each of nodes leads to every other on layer 0,
// by the lists and, while searches go along it, by the ring.
func allLead(x *Index, nodes []int32) error {
	fwd, back := make([][]int32, x.n), make([][]int32, x.n)
	for i := range int32(x.n) {
		l := x.list(i, 0)
		fwd[i] = slices.Clone(l[1 : 1+l[0]])
		if x.cut.Load() {
			fwd[i] = append(fwd[i], x.follower(i))
		}
		for _, j := range fwd[i] {
			back[j] = append(back[j], i)
		}
	}
	for way, next := range [][][]int32{fwd, back} {
		seen, queue := make([]bool, x.n), slices.Clone(nodes[:min(1, len(nodes))])
		for h := 0; h < len(queue); h++ {
			for _, j := range append(next[queue[h]], queue[h]) {
				if !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		for _, i := range nodes {
			if !seen[i] {
				return fmt.Errorf("way %d: node %d and node %d do not lead to each other", way, nodes[0], i)
			}
		}
	}
	return nil
}

// insertAll inserts the rows of data under labels, one by one or by InsertAll
// in calls of up to 200, and calls check after each.
func insertAll(m *Mutable, data []float32, labels []int32, one bool, r *rand.Rand, check func(string)) error {
	for len(labels) > 0 {
		k := 1
		if !one {
			k = min(1+r.IntN(200), len(labels))
		}
		var rows []float32
		for _, l := range labels[:k] {
			rows = append(rows, data[int(l)*m.x.dim:][:m.x.dim]...)
		}
		if err := m.InsertAll(labels[:k], rows); err != nil {
			return err
		}
		check(fmt.Sprintf("an insert of %d rows", k))
		labels = labels[k:]
	}
	return nil
}

// Whatever is inserted, one by one or many at once, deleted, repaired, saved and
// grown, after each step every node leads to every other, at any M and
// EfConstruction, and Check agrees.
func TestEveryNodeStaysInReach(t *testing.T) {
	partsOf(t, 256)
	cuts := [2]atomic.Int64{}
	phases := [placing + 1]atomic.Int64{}
	t.Run("", func(t *testing.T) {
		for part := range uint64(4) {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				for seed := part; seed < 180; seed += 4 { // from 108 on in bytes
					one := seed < 72 || seed >= 144
					r := rand.New(rand.NewPCG(seed, 9))
					kind, n := int(seed)%hardKinds, 30+r.IntN(170)
					rows, dim := hardRows(r, kind, n)
					row := func(l int) []float32 { return rows[l*dim:][:dim] }
					cfg := Config{M: 2 + r.IntN(8), EfConstruction: 1 + r.IntN([]int{4, 80}[r.IntN(2)]), Seed: seed, Workers: 1 + r.IntN(3), Metric: hardMetric(r, kind), Bytes: seed >= 108}
					m, err := NewMutable(dim, n-5, cfg)
					check := func(step string) {
						if err = errors.Join(err, m.Check(), allLead(m.x, slices.Collect(maps.Values(m.slot)))); err == nil && m.Unreachable() > 0 {
							err = fmt.Errorf("%d rows are lost", m.Unreachable())
						}
						if live := m.Len(); live > 0 && err == nil {
							if hits := must(m.Search(asked(row(r.IntN(n))), live, live, nil)); len(hits) != live {
								err = fmt.Errorf("a search with ef %d returns %d rows", live, len(hits))
							}
						}
						if err != nil {
							t.Fatalf("seed %d, rows of kind %d, %+v: after %s: %v", seed, kind, cfg, step, err)
						}
						if m.x.cut.Load() {
							cuts[1].Add(1)
						} else {
							cuts[0].Add(1)
						}
						phases[m.round.phase].Add(1)
					}
					check("nothing")
					err = errors.Join(err, insertAll(m, rows, upTo(n-5), one, r, check), m.Grow(n), insertAll(m, rows, upTo(n)[n-5:], one, r, check))
					for round := range 6 {
						some := r.Perm(n)[:1+r.IntN(n/3)]
						if round == 4 {
							some = r.Perm(n)
						}
						for _, l := range some {
							if err = errors.Join(err, m.Delete(int32(l))); one {
								check("a delete")
							}
						}
						check("the deletes")
						if round == 3 {
							m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 2)
							check("a load")
						}
						var again []int32
						for _, l := range some {
							again = append(again, int32(l))
						}
						err = errors.Join(err, insertAll(m, rows, again, one, r, check))
						check("the inserts again")
					}
					m.Repair()
					check("a repair")
					file := saveMutable(t, m)
					if m.Repair(); !bytes.Equal(saveMutable(t, m), file) {
						t.Fatalf("seed %d: a second repair changes the lists", seed)
					}
					check("a second repair")
					for cfg.Workers = range 5 {
						x, err := Build(rows, dim, cfg)
						if err = errors.Join(err, x.Check(), allLead(x, upTo(n))); err != nil || slices.Contains(x.Reachable(), false) || !x.StronglyConnected() || (x.next != nil) != x.cut.Load() {
							t.Fatalf("seed %d, rows of kind %d, %+v: Build: %v, or some rows are lost", seed, kind, cfg, err)
						}
						sameHitsViewed(t, x)
					}
				}
			})
		}
	})
	if cuts[0].Load() < 500 || cuts[1].Load() < 10000 {
		t.Errorf("precondition: searches went by the lists alone after %d steps and along the ring after %d", cuts[0].Load(), cuts[1].Load())
	}
	for p := range phases {
		if n := phases[p].Load(); n < 100 {
			t.Errorf("precondition: a repair was in phase %d after %d steps", p, n)
		}
	}
}

// asked returns row, or ones if it is longer than a query may be.
func asked(row []float32) []float32 {
	if vec.Dot(row, row) > 1e36 {
		return slices.Repeat([]float32{1}, len(row))
	}
	return row
}

// sameHitsViewed checks that x returns the same hits once it is read from its
// file, which does not hold the ring, and by SearchFunc with its own distance.
func sameHitsViewed(t *testing.T, x *Index) {
	t.Helper()
	var file bytes.Buffer
	if _, err := x.WriteAligned(&file); err != nil {
		t.Fatal(err)
	}
	buf, _ := aligned(file.Bytes())
	rows, row := x.data, func(i int32) []float32 { return asked(x.vec(i)) }
	if x.bytes {
		rows, row = nil, func(i int32) []float32 { return asked(x.decode(x.vec(i))) }
	}
	y, err := View(buf, rows, x.dim)
	if err != nil {
		t.Fatal(err)
	}
	s := x.newSearcher()
	for i := range int32(min(x.n, 20)) {
		for _, ef := range []int{1, 10, x.n} {
			if a, b := must(x.Search(row(i), ef, ef, nil)), must(y.Search(row(i), ef, ef, nil)); !sameBits(a, b) {
				t.Fatalf("a search for node %d with ef %d returns %v, and from its file %v", i, ef, a, b)
			} else if q := x.unit(s, row(i)); !sameBits(a, x.SearchFunc(func(j int32) float32 { return x.dist(q, j) }, ef, nil)) {
				t.Fatalf("a search for node %d with ef %d returns %v, and SearchFunc other hits", i, ef, a)
			}
		}
	}
}

// A graph over rows with NaN and infinite values, which View takes from versions up
// to v0.8.0, gets a ring too, of each node once.
func TestRingOverNaN(t *testing.T) {
	for _, metric := range []Metric{InnerProduct, L2} {
		data := largeGroups()
		x, err := Build(data, 32, Config{M: 8, EfConstruction: 40, Seed: 1, Metric: metric})
		if err != nil {
			t.Fatal(err)
		}
		for i := range x.n / 3 {
			x.vec(int32(i * 3))[i%32] = []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))}[i%3]
		}
		var file bytes.Buffer
		if _, err := x.WriteAligned(&file); err != nil {
			t.Fatal(err)
		}
		buf, _ := aligned(file.Bytes())
		y, err := View(buf, data, 32)
		if err != nil {
			t.Fatal(err)
		}
		if err := y.Check(); err != nil || !y.cut.Load() {
			t.Errorf("metric %d: %v, or no row was cut off", metric, err)
		}
		must(y.Search(data[32:64], 10, 100, nil))
	}
}

// At any moment of an insert or a repair every node inserted before, but for those that
// the repair takes out, leads to every other: before each list that it changes, searches
// that begin go along the ring if the lists will not lead to a node any more. In a round
// of InsertAll these are the rows linked before.
func TestReachWhileAnInsertRuns(t *testing.T) {
	partsOf(t, 256)
	var steps, lost, byRing, relinks atomic.Int64
	t.Run("", func(t *testing.T) {
		for seed := range uint64(120) {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				r := rand.New(rand.NewPCG(seed, 11))
				n := 40 + r.IntN(60)
				kind := int(seed) % hardKinds
				rows, dim := hardRows(r, kind, n)
				m, err := NewMutable(dim, n, Config{M: 2 + r.IntN(4), EfConstruction: 1 + r.IntN(30), Seed: seed, Metric: hardMetric(r, kind)})
				if err != nil {
					t.Fatal(err)
				}
				var before []int32
				m.x.midWrite = func(int32, int) {
					steps.Add(1)
					before = slices.DeleteFunc(before, func(i int32) bool { return !m.inGraph(i) || m.doomed(i) })
					if err := allLead(m.x, before); err != nil {
						t.Errorf("seed %d, rows of kind %d: %v", seed, kind, err)
					}
					if m.round.phase == relinking {
						relinks.Add(1)
					}
					if m.x.cut.Load() {
						byRing.Add(1)
						byLists(m.x, func() {
							if allLead(m.x, before) != nil {
								lost.Add(1)
							}
						})
					}
				}
				insert := func(l int) {
					if m.used() == n && len(m.free) == 0 {
						m.Repair() // or the insert does, and takes nodes out
					}
					before = before[:0]
					for i := range int32(m.used()) {
						if m.inGraph(i) {
							before = append(before, i)
						}
					}
					if err := m.Insert(int32(l), rows[l*dim:][:dim]); err != nil {
						t.Fatal(err)
					}
				}
				if seed >= 60 {
					m.beforeLink = func() {
						before = before[:0]
						for i := range int32(m.used()) {
							if m.inGraph(i) && (m.x.onRing(i) || m.x.mark(i) == isCopy) {
								before = append(before, i)
							}
						}
					}
					if err := m.InsertAll(upTo(n), rows); err != nil {
						t.Fatal(err)
					}
					m.beforeLink = nil
					return
				}
				for l := range n {
					insert(l)
				}
				for range 4 {
					some := r.Perm(n)[:1+r.IntN(n/3)]
					for _, l := range some {
						if err := m.Delete(int32(l)); err != nil {
							t.Fatal(err)
						}
					}
					for _, l := range some {
						insert(l)
					}
				}
			})
		}
	})
	if steps.Load() < 20000 || lost.Load() < 1000 || steps.Load()-byRing.Load() < 1000 || relinks.Load() < 1000 {
		t.Errorf("precondition: %d changes of a list, %d of them by a repair, %d while searches go along the ring, %d without which rows are lost", steps.Load(), relinks.Load(), byRing.Load(), lost.Load())
	}
}

// A search that began while the lists sufficed finds each row that an insert cuts
// off meanwhile.
func TestSearchOverAnInsert(t *testing.T) {
	over := 0
	for seed := range uint64(120) {
		r := rand.New(rand.NewPCG(seed, 12))
		const n = 60
		kind := int(seed) % hardKinds
		rows, dim := hardRows(r, kind, n)
		grown := func(k int) *Mutable { // to k rows, or if k is 0 to the first without which the lists suffice
			m, err := NewMutable(dim, n, Config{M: 2 + int(seed%3), EfConstruction: 20, Seed: seed, Metric: hardMetric(rand.New(rand.NewPCG(seed, 1)), kind)})
			for l := 0; l < n && (k == 0 && !m.x.cut.Load() || l < k); l++ {
				err = errors.Join(err, m.Insert(int32(l), rows[l*dim:][:dim]))
			}
			if err != nil {
				t.Fatal(err)
			}
			return m
		}
		m := grown(0)
		old := m.Len() - 1
		if !m.x.cut.Load() || int(m.x.levels[old]) == m.x.top { // the insert of a new top node waits for searches
			continue
		}
		for when := range old {
			m, calls := grown(old), 0
			hits := must(m.Search(asked(rows[:dim]), n, n, func(int32) bool {
				if calls++; calls == when+1 {
					if err := m.Insert(int32(old), rows[old*dim:][:dim]); err != nil {
						t.Fatal(err)
					}
				}
				return false
			}))
			found := 0
			for _, h := range hits {
				if int(h.ID) < old {
					found++
				}
			}
			if over++; found < old {
				t.Errorf("seed %d, rows of kind %d: a search during which row %d comes, at its result %d, finds %d of the %d rows before", seed, kind, old, when, found, old)
				break
			}
		}
	}
	if over < 500 {
		t.Errorf("precondition: %d searches", over)
	}
}

// walk tells which nodes the lists of random graphs lead to and whether all lead
// back, as allLead does.
func TestWalk(t *testing.T) {
	var count [2][2]int
	for seed := range uint64(3000) {
		r := rand.New(rand.NewPCG(seed, 12))
		n := 1 + r.IntN(12)
		x := &Index{dim: 1, n: n, m: 2, m0: 4, levels: make([]uint8, n), entry: int32(r.IntN(n))}
		if err := x.allocate(); err != nil {
			t.Fatal(err)
		}
		for i := range int32(n) {
			l := x.list(i, 0)
			for range r.IntN(3) {
				if j := int32(r.IntN(n)); j != i && !slices.Contains(l[1:1+l[0]], j) {
					l[0]++
					l[l[0]] = j
				}
			}
		}
		low, back := x.walk(x.newSearcher(), false)
		var led []int32
		for i := range int32(n) {
			if low[i] >= 0 {
				led = append(led, i)
			}
			for _, j := range x.links(x.newSearcher(), i) {
				if low[i] >= 0 && low[j] < 0 {
					t.Fatalf("seed %d: the walk comes to %d and not on to %d", seed, i, j)
				}
			}
		}
		if want := allLead(x, led) == nil; back != want || low[x.entry] != 0 {
			t.Fatalf("seed %d: of %d nodes %d are led to; all lead back: %v, want %v", seed, n, len(led), back, want)
		}
		count[map[bool]int{true: 1}[back]][map[bool]int{true: 1}[len(led) == n]]++
	}
	if min(count[0][0], count[0][1], count[1][0], count[1][1]) < 50 {
		t.Errorf("precondition: %v graphs of each kind", count)
	}
}

// own returns how many of the rows of ix, row l of data under each label l of
// live, a search for themselves with ef 64 misses.
func own(ix searchable, data []float32, dim int, live []int32) (miss int) {
	for _, l := range live {
		if !slices.ContainsFunc(must(ix.Search(data[int(l)*dim:][:dim], 10, 64, nil)), func(h vec.Hit) bool { return h.ID == l }) {
			miss++
		}
	}
	return miss
}

// largeGroups returns 3,990 rows of 32 values, of which 10 have 299 near copies
// each, in random order: larger groups than a search with ef 64 returns.
func largeGroups() []float32 {
	const n, dim, size = 1000, 32, 299
	all := hashVectors(n+10*size, dim)
	order, data := rand.New(rand.NewPCG(6, 6)).Perm(n+10*size), make([]float32, len(all))
	for i, to := range order {
		v := data[to*dim:][:dim]
		copy(v, all[i*dim:])
		for j := range v {
			if i >= n {
				v[j] = all[(i-n)/size*100*dim+j] + float32(.001*v[j])
			}
		}
	}
	return data
}

// rounds deletes a tenth of the rows of m, row l of data under label l, and inserts
// it again, n times.
func rounds(m *Mutable, data []float32, n int) (err error) {
	r := rand.New(rand.NewPCG(1, 13))
	dim := m.Dim()
	for range n {
		some := r.Perm(len(data) / dim)[:len(data)/dim/10]
		for _, l := range some {
			err = errors.Join(err, m.Delete(int32(l)))
		}
		for _, l := range some {
			err = errors.Join(err, m.Insert(int32(l), data[l*dim:][:dim]))
		}
	}
	return err
}

// A row that only the ring leads to is found by a search for itself with a usual
// ef, not only in principle, and so it is where many rows are at one distance.
func TestRowsOnTheRingAreFound(t *testing.T) {
	groups := largeGroups()
	units := slices.Clone(groups)
	vec.Normalize(units, 32)
	hot := make([]float32, 1000*1000)
	for i := range 1000 {
		hot[i*1000+i] = 1
	}
	for _, c := range []struct {
		name   string
		data   []float32
		dim    int
		metric Metric
		// The most that searches may miss after a build, inserts alone, one by one or all
		// at once (D066), five rounds of deletes and inserts, and as many where the repairs
		// go on in parts, and the least that they miss by the lists alone.
		most, lists [4]int
	}{
		{"groups", groups, 32, L2, [4]int{96, 270, 120, 120}, [4]int{1000, 1000, 1200, 1000}},
		{"groups of unit rows by inner product", units, 32, InnerProduct, [4]int{76, 118, 103, 90}, [4]int{600, 600, 650, 600}},
		{"one-hot", hot, 1000, L2, [4]int{16, 59, 30, 150}, [4]int{960, 960, 960, 900}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			n, cfg := len(c.data)/c.dim, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: c.metric}
			x, err := Build(c.data, c.dim, cfg)
			if err != nil {
				t.Fatal(err)
			}
			m, err := NewMutable(c.dim, n, cfg)
			for l := range n {
				err = errors.Join(err, m.Insert(int32(l), c.data[l*c.dim:][:c.dim]))
			}
			check := func(way int, name string, ix searchable, graph *Index) {
				if err != nil {
					t.Fatal(err)
				}
				miss, lists := own(ix, c.data, c.dim, upTo(n)), 0
				byLists(graph, func() { lists = own(ix, c.data, c.dim, upTo(n)) })
				if miss > c.most[way] || lists < c.lists[way] {
					t.Errorf("after %s searches for themselves miss %d of %d rows, want at most %d; by the lists alone %d, want at least %d", name, miss, n, c.most[way], lists, c.lists[way])
				}
			}
			check(0, "a build", x, x)
			check(1, "inserts", m, m.x)
			all, err := NewMutable(c.dim, n, cfg)
			err = errors.Join(err, all.InsertAll(upTo(n), c.data))
			check(1, "inserts all at once", all, all.x)
			err = rounds(m, c.data, 5) // each repair at once, since no slot is free
			check(2, "rounds", m, m.x)
			err = errors.Join(all.Grow(2*n), rounds(all, c.data, 5))
			for all.round.phase != resting {
				all.part(partWork)
			}
			check(3, "rounds with repairs in parts", all, all.x)
		})
	}
}

// Where all rows are at one distance a search goes on along the ring, but past at
// most ef nodes for each that it expands. Here all distances are 0, being so small.
func TestRingHasAnEnd(t *testing.T) {
	const n = 5000
	rows := hashVectors(n, 4)
	for i := range rows {
		rows[i] *= 1e-25
	}
	m, err := NewMutable(4, n, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: L2})
	for i := range n {
		err = errors.Join(err, m.Insert(int32(i), rows[i*4:][:4]))
	}
	if err != nil {
		t.Fatal(err)
	}
	s, scored, calls := m.x.newSearcher(), 0, 0
	m.x.search(s, rows[:4], 10, 10, nil)
	for _, e := range s.visited {
		if e == s.epoch {
			scored++
		}
	}
	m.x.SearchFunc(func(int32) float32 { calls++; return 0 }, 10, nil)
	if min(scored, calls) < 50 || max(scored, calls) > 1000 {
		t.Errorf("a search with ef 10 scores %d of %d rows, and SearchFunc %d", scored, n, calls)
	}
}

// By InnerProduct the ring leads to short rows that few queries want: searches
// with a small ef find as much as by the lists alone and score hardly more rows,
// where stepping on for each node costs a tenth more.
func TestRingCostsLittle(t *testing.T) {
	const n, dim, nq = 4000, 32, 300
	all := spread(3, n+nq, dim, .2, 5)
	data, queries := all[:n*dim], all[n*dim:]
	cfg := Config{M: 8, EfConstruction: 64, Seed: 1}
	m, err := NewMutable(dim, n, cfg)
	for l := range n {
		err = errors.Join(err, m.Insert(int32(l), data[l*dim:][:dim]))
	}
	for _, when := range []string{"inserts", "rounds"} {
		if when == "rounds" {
			err = errors.Join(err, rounds(m, data, 3))
		}
		if err != nil {
			t.Fatal(err)
		}
		x := m.x
		count := func() (right, scored int) {
			s := x.newSearcher()
			for i := range nq {
				q := queries[i*dim:][:dim]
				best := x.scan(s, q, 10, upTo(n))
				hits := x.search(s, q, 10, 20, nil)
				for _, e := range s.visited {
					if e == s.epoch {
						scored++
					}
				}
				for _, h := range hits {
					if slices.Contains(best, h) {
						right++
					}
				}
			}
			return right, scored
		}
		right, scored := count()
		byLists(x, func() {
			listRight, listScored := count()
			lost := m.Unreachable()
			if lost < n/10 || right < listRight-3 || float64(scored) > 1.01*float64(listScored) {
				t.Errorf("after %s, %d rows on the ring alone: %d of %d hits are right and %d rows scored, by the lists alone %d and %d", when, lost, right, 10*nq, scored, listRight, listScored)
			}
		})
	}
}

// Where the lists lead from each node to every other, searches go by them alone,
// so that hits and times are those of v0.12.0, also after thousands of inserts
// that drop links: the short test says so for nearly all, and a search for others.
func TestListsAloneWhereTheySuffice(t *testing.T) {
	searched, seen := 0, 0
	for _, c := range []struct{ n, dim, m, efc int }{{3000, 100, 6, 24}, {4000, 16, 6, 20}, {4000, 30, 8, 16}} {
		data := hashVectors(c.n, c.dim)
		cfg := Config{M: c.m, EfConstruction: c.efc, Seed: 1}
		x, err := Build(data, c.dim, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewMutable(c.dim, c.n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		alarms := 0
		for l := range c.n {
			if err := m.Insert(int32(l), data[l*c.dim:][:c.dim]); err != nil {
				t.Fatal(err)
			}
			alarms += len(m.s.gone)
			for i := range m.x.n {
				if len(m.s.gone) > 0 && m.s.visited[i] == m.s.epoch { // by the last search
					seen++
				}
			}
		}
		if x.next != nil || x.cut.Load() || m.x.cut.Load() || allLead(m.x, upTo(c.n)) != nil {
			t.Errorf("%+v: searches go along the ring", c)
		}
		if alarms > c.n/50 {
			t.Errorf("%+v: %d inserts needed %d searches for a way round", c, c.n, alarms)
		}
		searched += alarms
	}
	if searched == 0 {
		t.Fatal("precondition: the short test sufficed for all")
	}
	if seen > 200*searched {
		t.Errorf("a search for a way round comes to %d nodes in the mean: it goes on after it has found one", seen/searched)
	}
}

// before returns for each node on x's ring the one before it.
func wanted(x *Index, s *searcher, i int32) bool {
	ok, _ := x.wanted(s, i, math.MaxInt)
	return ok
}

func before(x *Index) []int32 {
	at := make([]int32, x.n)
	for i := range int32(x.n) {
		at[x.follower(i)] = i
	}
	return at
}

// A repair keeps the places that searches chose for rows that only the ring leads to,
// but beside the nodes it takes out. It marks no step to others: with these, searches
// for themselves missed twice as many rows after ten rounds in groups of 300.
func TestRepairKeepsPlaces(t *testing.T) {
	data := largeGroups()
	m, err := NewMutable(32, len(data)/32, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	for l := range len(data) / 32 {
		err = errors.Join(err, m.Insert(int32(l), data[l*32:][:32]))
	}
	low, _ := m.x.walk(m.s, false)
	old, next := before(m.x), m.x.next
	for l := range int32(3) {
		err = errors.Join(err, m.Delete(l*1000))
	}
	m.Repair()
	if err = errors.Join(err, m.Check()); err != nil {
		t.Fatal(err)
	}
	after, _ := m.x.walk(m.s, false)
	kept, moved := 0, 0
	for i, e := range before(m.x) {
		if after[i] >= 0 && m.x.next[e] < 0 {
			t.Fatalf("the repair marks the step to row %d, which the lists lead to", i)
		}
		if low[i] >= 0 || after[i] >= 0 || !m.inGraph(int32(i)) || next[old[i]] >= 0 { // the last if inserts cut it off
			continue
		}
		if kept++; old[i] != e {
			moved++
		}
	}
	if kept < 500 || moved > kept/10 {
		t.Errorf("of %d rows with a place that a search chose %d have another after a repair that takes 3 nodes out", kept, moved)
	}
}

// Inserts cut off rows that no search has found a place on the ring, since the
// lists led to them when they came. A repair finds each of them one.
func TestRepairFindsPlaces(t *testing.T) {
	data := largeGroups()
	n := len(data) / 32
	m, err := NewMutable(32, n, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	for l := range n {
		err = errors.Join(err, m.Insert(int32(l), data[l*32:][:32]))
	}
	without := func() (k int) {
		low, _ := m.x.walk(m.s, false)
		for i, e := range before(m.x) {
			if low[i] < 0 && m.inGraph(int32(i)) && m.x.next[e] >= 0 {
				k++
			}
		}
		return k
	}
	some := without()
	err = errors.Join(err, m.Delete(0))
	m.Repair()
	if err = errors.Join(err, m.Check()); err != nil {
		t.Fatal(err)
	}
	if k := without(); some == 0 || k > 0 {
		t.Errorf("%d rows that only the ring leads to have no place that a search chose, and after a repair %d", some, k)
	}
}

// Check finds an index whose searches do not go along the ring though the lists
// lose rows, and a ring that does not hold each node once.
func TestCheckFindsRing(t *testing.T) {
	data := largeGroups()
	m, err := NewMutable(32, len(data)/32, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	for l := range 2000 {
		err = errors.Join(err, m.Insert(int32(l), data[l*32:][:32]))
	}
	m.SetRepairShare(0)
	for l := range int32(5) {
		err = errors.Join(err, m.Delete(l))
	}
	m.Repair()
	if err = errors.Join(err, m.Insert(0, data[:32]), m.Check()); err != nil {
		t.Fatal(err)
	}
	next := m.x.next
	x, freed := m.x, m.free[0]
	a, b := x.entry, x.follower(x.follower(x.entry))
	for name, change := range map[string]func(){
		"cut is not set":         func() { x.cut.Store(false) },
		"a node is left out":     func() { x.next[a] = b },
		"part of it is a circle": func() { x.next[b] = x.follower(a) },
		"a freed slot is on it":  func() { x.next[freed], x.next[a] = x.next[a], freed },
		"an unused slot is":      func() { x.next[x.n-1], x.next[a] = x.next[a], int32(x.n-1) },
	} {
		x.next = slices.Clone(next)
		change()
		if m.Check() == nil {
			t.Errorf("%s: Check finds nothing", name)
		}
		x.cut.Store(true)
	}
	x.next = next
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}

// Beside inserts a node on the ring leads on at once, and none that was there is
// left out.
func TestRingBesideInserts(t *testing.T) {
	const n = 1 << 21
	x := &Index{n: n, next: make([]int32, n)}
	for i := range x.next {
		x.next[i] = int32(i)
	}
	var wg sync.WaitGroup
	var done atomic.Bool
	wg.Go(func() {
		for i := int32(1); i < n; i++ {
			x.enter(i, 0, i%3 == 0)
		}
		done.Store(true)
	})
	for !done.Load() {
		if i := x.follower(0); i != 0 && x.follower(i) == i {
			t.Fatalf("node %d leads nowhere", i)
		}
	}
	wg.Wait()
	k := int32(1)
	for i := x.follower(0); i != 0; i = x.follower(i) {
		k++
	}
	if k != n {
		t.Errorf("the ring holds %d of %d nodes", k, n)
	}
}

// aroundOne returns rows around the first, which the lists of nearly all others lead
// to alone, so that hardly any is led to itself.
func aroundOne(n, dim int) []float32 {
	rows := hashVectors(n, dim)
	for i := dim; i < len(rows); i++ {
		rows[i] = rows[i%dim] + .01*rows[i]
	}
	return rows
}

// An insert looks for a place from the end of its descent, as searches do. From the
// nearest node it would find some that a search for the row does not come past.
func TestInsertsFindPlacesThatSearchesPass(t *testing.T) {
	const n, dim = 4000, 64
	data := aroundOne(n, dim)
	m, err := NewMutable(dim, n, Config{M: 3, EfConstruction: 64, Seed: 1, Metric: L2})
	if err != nil {
		t.Fatal(err)
	}
	x, looked := m.x, 0
	x.cut.Store(true)
	for i := range int32(n) {
		q, s := data[int(i)*dim:][:dim], m.s
		ground := i > 0 && x.levels[i] == 0
		if ground {
			end := x.greedy(s, q, item{x.dist(q, x.entry), x.entry}, x.top, 0)
			s = x.newSearcher()
			s.ring, s.writer = true, true
			x.searchLayer(s, q, []item{end}, placeEf, 0, nil)
		}
		if err := m.Insert(i, data[int(i)*dim:][:dim]); err != nil {
			t.Fatal(err)
		}
		if e := before(x)[i]; ground {
			if looked++; s.visited[e] != s.epoch {
				t.Fatalf("row %d is behind node %d, which a search for it does not come past", i, e)
			}
		}
	}
	if looked < n/2 {
		t.Errorf("precondition: %d rows on layer 0 alone", looked)
	}
}

// A load and a repair search places for a part of the rows that the lists lose, or
// they would take a hundred times as long where these are most rows. By InnerProduct
// they search none for rows that few queries want.
func TestLoadsSearchLittle(t *testing.T) {
	const n, dim = 5000, 64
	for _, c := range []struct {
		name       string
		data       []float32
		metric     Metric
		lost, most int
	}{
		{"around one", aroundOne(n, dim), L2, n / 2, n / 4},
		{"of any length", spread(3, n, dim, .2, 5), InnerProduct, n / 3, n / 20},
	} {
		cfg := Config{M: 6, EfConstruction: 64, Seed: 1, Metric: c.metric}
		x, err := Build(c.data, dim, cfg)
		if err != nil {
			t.Fatal(err)
		}
		s, lost := x.newSearcher(), 0
		x.thread(s, nil, func(int32) bool { return true })
		low, _ := x.walk(s, false)
		for i, v := range low {
			if v < 0 {
				lost++
			}
			if v := x.next[i]; v < 0 && !wanted(x, s, ^v) {
				t.Fatalf("%s: the step to node %d is marked, which few queries want", c.name, ^v)
			}
		}
		marks := func(left float64) (n int) {
			for i := range x.next {
				x.next[i] = int32(i)
			}
			low, _ := x.walk(s, true)
			x.markBeside(s, low, left)
			for _, v := range x.next {
				if v < 0 {
					n++
				}
			}
			return n
		}
		next := slices.Clone(x.next)
		if all, none := marks(effort*n), marks(20*(dim+24)); (all < none) != (c.metric == InnerProduct) {
			t.Errorf("%s: %d steps are marked, and %d if the effort is all but spent", c.name, all, none)
		}
		copy(x.next, next)
		if lost < c.lost || int(s.epoch) > c.most { // each search takes a new epoch
			t.Errorf("%s: %d rows are lost by the lists, and a load searches %d times, want at most %d", c.name, lost, s.epoch, c.most)
		}
		m, err := NewMutableFrom(x, n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		for i := range int32(n / 10) {
			err = errors.Join(err, m.Delete(i*10))
		}
		m.s.epoch = 0
		if m.Repair(); err != nil || m.Check() != nil || int(m.s.epoch) > c.most {
			t.Errorf("%s: a repair searches %d times, want at most %d; %v, %v", c.name, m.s.epoch, c.most, err, m.Check())
		}
	}
}

// Where rows are so long that the effort of a load is less than one search it makes none,
// and computes hardly more distances than the effort buys.
func TestLongRowsCostLittle(t *testing.T) {
	const n, dim = 400, 20000
	data := make([]float32, n*dim)
	for i := range n {
		data[i*dim+i] = 1
	}
	for _, metric := range []Metric{L2, InnerProduct} {
		x, err := Build(data, dim, Config{M: 8, EfConstruction: 20, Seed: 1, Metric: metric})
		if err != nil {
			t.Fatal(err)
		}
		s := x.newSearcher()
		x.thread(s, nil, func(int32) bool { return true })
		if s.epoch != 0 || !x.cut.Load() {
			t.Errorf("metric %d: a load makes %d searches, whether the lists lose rows %v", metric, s.epoch, x.cut.Load())
		}
		for _, k := range []int{5, n - 1} { // a search would cost more than there is, also for few
			low, last := slices.Repeat([]int32{-1}, n), x.entry
			var lost []int32
			for i := range int32(n) {
				if x.next[i] = i; i != x.entry && len(lost) < k {
					lost = append(lost, i)
				} else if low[i] = 0; i != x.entry {
					x.enter(i, last, false)
					last = i
				}
			}
			asked := 0
			for _, i := range lost {
				if metric == InnerProduct {
					asked += min(len(x.links(s, i)), 8) + 1
				}
			}
			all := float64(effort * n / (dim + 24))
			left := x.placeAll(s, slices.Clone(lost), low, effort*n) / (dim + 24)
			if left < -8 || k == 5 && math.Abs(all-left-float64(asked+k)) > 1 {
				t.Errorf("metric %d: of the %.0f distances that the effort buys a load leaves %.0f with %d lost rows, of whose links it asks %d", metric, all, left, k, asked)
			}
		}
		if ok, k := x.wanted(s, 1, math.MaxInt); !ok || metric == L2 && k != 0 || k > 9 {
			t.Errorf("metric %d: row 1 is wanted %v, by %d distances", metric, ok, k)
		}
		if ok, k := x.wanted(s, 1, 3); !ok || k > 3 {
			t.Errorf("metric %d: row 1 is wanted %v, by %d distances of 3", metric, ok, k)
		}
	}
}

// An insert among rows at one distance comes past a small part of them, and a load
// takes all steps along ties, or searches for themselves miss twice as many.
func TestTiesCostLittle(t *testing.T) {
	const n = 2000
	data := make([]float32, n*n)
	for i := range n {
		data[i*n+i] = 1
	}
	m, err := NewMutable(n, n, Config{M: 4, EfConstruction: 10, Seed: 1, Metric: L2})
	most := 0
	for i := range int32(n) {
		err = errors.Join(err, m.Insert(i, data[i*n:][:n]))
		seen := 0
		for _, e := range m.s.visited { // by the search for a place, the last of an insert
			if e == m.s.epoch && e > 0 {
				seen++
			}
		}
		most = max(most, seen)
	}
	if err != nil || !m.x.cut.Load() || most > n/4 {
		t.Errorf("an insert comes past %d of %d rows, %v", most, n, err)
	}
	t.Logf("an insert comes past at most %d", most)
	m.x.thread(m.s, nil, m.inGraph)
	if missed := own(m, data, n, m.Labels()); missed > n*3/8 {
		t.Errorf("after a load %d of %d rows are not found by a search for themselves", missed, n)
	}
}

// Where none of the rows that the lists lose is wanted a load marks steps only to
// rows that are, as elsewhere.
func TestLoadsMarkWantedRows(t *testing.T) {
	const n, dim = 5000, 8
	x, err := Build(spread(3, n, dim, .2, 5), dim, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: InnerProduct})
	if err != nil {
		t.Fatal(err)
	}
	s := x.newSearcher()
	low, _ := x.walk(s, false)
	lost, marked := 0, 0
	for i, v := range low {
		if v < 0 {
			if lost++; wanted(x, s, int32(i)) {
				t.Fatalf("precondition: node %d is lost and wanted", i)
			}
		}
		if v := x.next[i]; v < 0 {
			if marked++; !wanted(x, s, ^v) {
				t.Fatalf("the step to node %d is marked, which few queries want", ^v)
			}
		}
	}
	if lost < n/10 || marked == 0 {
		t.Errorf("precondition: %d rows are lost, and %d steps marked", lost, marked)
	}
}

// A search with a filter that leaves no other row of its group finds each row that only
// the ring leads to. After a load it would miss those behind a node of another group,
// and after inserts those that these have cut off, which have no mark.
func TestLostRowsStayInTheirGroup(t *testing.T) {
	const plain, groups, size, dim = 4000, 6, 700, 64
	const n = plain + groups*size
	data := hashVectors(n, dim)
	for i := plain; i < n; i++ {
		for j := range dim {
			data[i*dim+j] = data[(i-plain)/size*dim+j] + 1e-3*data[i*dim+j]
		}
	}
	order := rand.New(rand.NewPCG(1, 1)).Perm(n)
	rows, group := make([]float32, n*dim), make([]int, n)
	for at, i := range order {
		copy(rows[at*dim:], data[i*dim:][:dim])
		if group[at] = -1 - i; i >= plain {
			group[at] = (i - plain) / size
		} else if i < groups {
			group[at] = i
		}
	}
	x, err := Build(rows, dim, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutable(dim, n, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	for i := range int32(n) {
		err = errors.Join(err, m.Insert(i, rows[int(i)*dim:][:dim]))
	}
	if err != nil {
		t.Fatal(err)
	}
	for name, ix := range map[string]searchable{"a build": x, "inserts": m} {
		var lost []int32
		low, _ := x.walk(x.newSearcher(), false) // the lists are the same
		miss := 0
		for i := range int32(n) {
			if low[i] >= 0 || group[i] < 0 {
				continue
			}
			lost = append(lost, i)
			hits := must(ix.Search(x.vec(i), 1, 100, func(j int32) bool { return j != i && group[j] == group[i] }))
			if len(hits) != 1 || hits[0].ID != i {
				miss++
			}
		}
		if len(lost) < n/5 || miss > 0 {
			t.Errorf("after %s, of %d rows that only the ring leads to %d are missed by a search with a filter", name, len(lost), miss)
		}
		// One long chain of a group would hide hundreds of a search without one.
		if miss := own(ix, rows, dim, lost); ix == x && miss > 60 {
			t.Errorf("after %s, of %d rows %d are missed by a search without a filter", name, len(lost), miss)
		}
	}
}

// A long chain of rows that only the ring leads to does not make a place expensive.
func TestLongChainsCostLittle(t *testing.T) {
	const n = 1000
	x := &Index{n: n, dim: 1, data: make([]float32, n), metric: L2}
	low := make([]int32, n)
	for i := range int32(n) {
		x.data[i], low[i] = 1, ^(i - 1)
	}
	low[0] = 0
	if at, long, k := x.nearestFree(0, []int32{n - 1, n - 2, 3}, low, 1, 20); at != 2 || long || k > 14 {
		t.Errorf("place %d, long: %v, by %d distances", at, long, k)
	}
}

// NewMutableFrom takes the ring of an Index as it is, or makes one in any order if
// the lists suffice, and searches no places.
func TestNewMutableFromTakesTheRing(t *testing.T) {
	for name, data := range map[string][]float32{"groups": largeGroups(), "random": append(hashVectors(3000, 32), hashVectors(5, 32)...)} {
		n, cfg := len(data)/32, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2}
		x, err := Build(data, 32, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewMutableFrom(x, n+10, cfg)
		if err = errors.Join(err, m.Check()); err != nil {
			t.Fatal(err)
		}
		if cut := x.cut.Load(); cut != (name == "groups") || m.x.cut.Load() != cut || cut && !slices.Equal(m.x.next[:n], x.next) || m.s.epoch > 0 {
			t.Errorf("%s: the ring is not that of the Index, or made by %d searches", name, m.s.epoch)
		}
		// Rows inserted now can cut others off.
		for l := range int32(10) {
			err = errors.Join(err, m.Insert(int32(n)+l, data[l*32:][:32]), m.Check())
		}
		if hits := must(m.Search(data[:32], n+10, n+10, nil)); err != nil || len(hits) != n+10 {
			t.Errorf("%s: a search with ef %d returns %d rows, %v", name, n+10, len(hits), err)
		}
	}
}

// Where the lists lose a row in a hundred or fewer, searches along the ring score
// hardly more rows than by the lists alone.
func TestFewLostRowsCostLittle(t *testing.T) {
	const n, dim = 8000, 64
	data := hashVectors(n+200, dim)
	x, err := Build(data[:n*dim], dim, Config{M: 4, EfConstruction: 100, Seed: 1, Metric: L2})
	if err != nil {
		t.Fatal(err)
	}
	scored := func() (k int) {
		s := x.newSearcher()
		for i := n; i < n+200; i++ {
			x.search(s, data[i*dim:][:dim], 10, 100, nil)
			for _, e := range s.visited {
				if e == s.epoch {
					k++
				}
			}
		}
		return k
	}
	ring, lists, lost := scored(), 0, 0
	byLists(x, func() {
		lists = scored()
		for _, ok := range x.Reachable() {
			if !ok {
				lost++
			}
		}
	})
	if lost < 10 || lost > n/100 || float64(ring) > 1.01*float64(lists) {
		t.Errorf("%d rows are lost by the lists; searches score %d rows, and %d by the lists alone", lost, ring, lists)
	}
}

// The files hold the lists alone, as those of v0.12.0 do, whose searches do not
// come to some rows. Read or viewed, an index finds them, also a row inserted
// since that is equal to one.
func TestFilesFindTheRowsThatListsLose(t *testing.T) {
	data := largeGroups()
	n := len(data) / 32
	m, err := NewMutable(32, n+1, Config{M: 8, EfConstruction: 100, Seed: 1, Metric: L2})
	for l := range n {
		err = errors.Join(err, m.Insert(int32(l), data[l*32:][:32]))
	}
	if err != nil {
		t.Fatal(err)
	}
	if m, err = ReadMutable(bytes.NewReader(saveMutable(t, m)), 1); err != nil {
		t.Fatal(err)
	}
	if hits := must(m.Search(data[:32], n, n, nil)); len(hits) != n {
		t.Errorf("a search with ef %d returns %d rows", n, len(hits))
	}
	lost := int32(-1)
	byLists(m.x, func() {
		if k := m.Unreachable(); k < n/10 {
			t.Fatalf("precondition: the lists lead to all rows but %d", k)
		}
		lost = int32(slices.Index(m.usedGraph().Reachable(), false))
	})
	row := data[lost*32:][:32]
	if err := m.Insert(int32(n), row); err != nil {
		t.Fatal(err)
	}
	if hits := must(m.Search(row, 2, 64, nil)); len(hits) != 2 || hits[0].Score != 0 || hits[1].Score != 0 {
		t.Errorf("a search for row %d and its copy returns %v", lost, hits)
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
				must(m.Search(row(i%int32(n)), 10, 64, nil))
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
	// The rows come in another order in each run, and so give another graph, in which only
	// ef at their number is sure to find each row.
	if err := errors.Join(append(errs, m.Check(), lostRows(m, data, group, upTo(n), n))...); err != nil {
		t.Fatal(err)
	}
}
