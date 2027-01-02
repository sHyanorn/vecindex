package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// TestInsertAllHashes pins what InsertAll makes, as TestCosineHashes pins a build:
// one SHA-256 of the index's file and of the hits of hashSearches, after 2,000 of
// l2HashRows came in calls of 700, a third of them left and came back in one call.
// The rounds decide the graph, so it is the same for any number of workers (D067):
// 1, 2 and 7 by InnerProduct, and 7 by the others, since that takes a while. In the last
// two a search for neighbors finds fewer nodes than a place on the ring is chosen from
// (D121), and the hits after a load, which makes the ring anew, count too. By
// InnerProduct not every step on it is marked.
func TestInsertAllHashes(t *testing.T) {
	const rows = 2000
	all := l2HashRows()
	data, queries := all[:rows*hashDim], all[hashRows*hashDim:]
	for _, c := range []struct {
		metric  Metric
		m, efc  int
		workers []int
		load    bool
		want    string
	}{
		{InnerProduct, 16, 200, []int{1, 2, 7}, false, "73c96908150983b85c61e0de4ef2ed11b7fb05b4329771095104516cdfbb8c70"},
		{L2, 16, 200, []int{7}, false, "4818d622ea4bc838f609ec9cdfd75f740485491ec1a4018fe9138d7d5f107694"},
		{Cosine, 16, 200, []int{7}, false, "70a2f09b7a3e794fcb94e718351b6d1e89c0def0f4bd831a874810ba45123b91"},
		{InnerProduct, 16, 60, []int{7}, true, "9abbffa91836706909a932563c25be98e069596c046beffcbbf524a07a960002"},
		{L2, 8, 40, []int{7}, true, "fde2a345263d3209b115b808a7e439e8632227953f1503d7a9414c503599baf2"},
	} {
		for _, workers := range c.workers {
			t.Run(fmt.Sprintf("metric %d, M %d, efConstruction %d, %d workers", c.metric, c.m, c.efc, workers), func(t *testing.T) {
				t.Parallel()
				m := must(NewMutable(hashDim, rows, Config{M: c.m, EfConstruction: c.efc, Seed: 1, Workers: workers, Metric: c.metric}))
				var err error
				for labels := range slices.Chunk(upTo(rows), 700) {
					err = errors.Join(err, m.InsertAll(labels, data[int(labels[0])*hashDim:][:len(labels)*hashDim]))
				}
				var again []int32
				var back []float32
				for l := int32(0); l < rows; l += 3 {
					err = errors.Join(err, m.Delete(l))
					again, back = append(again, l), append(back, data[l*hashDim:][:hashDim]...)
				}
				if err = errors.Join(err, m.InsertAll(again, back), m.Check()); err != nil {
					t.Fatal(err)
				}
				b := saveMutable(t, m)
				ms := []*Mutable{m}
				if c.load {
					ms = append(ms, must(ReadMutable(bytes.NewReader(b), workers)))
				}
				for _, m := range ms {
					for _, s := range hashSearches {
						b = append(b, hitBytes(m, queries, s.ef, s.skip)...)
					}
				}
				if got := sha256Hex(b); got != c.want {
					t.Errorf("sha256 %s, want %s", got, c.want)
				}
			})
		}
	}
}

// InsertAll refuses a call for the row that inserts one by one would stop at, with
// the same error, and changes nothing. Else it takes all rows, also those for which
// a repair has to free slots.
func TestInsertAllRefuses(t *testing.T) {
	const dim, slots, live = 4, 300, 150
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	data := hashVectors(slots+1, dim)
	filled := func(metric Metric) *Mutable { // 151 slots are free, or are once a repair ran
		m, err := NewMutable(dim, slots, Config{M: 4, EfConstruction: 20, Seed: 1, Workers: 3, Metric: metric})
		err = errors.Join(err, m.InsertAll(upTo(slots), data[:slots*dim]))
		m.SetRepairShare(0)
		for l := range int32(slots) {
			if l >= live-1 {
				err = errors.Join(err, m.Delete(l))
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		for _, c := range []struct {
			name  string
			n     int
			spoil func(labels []int32, rows []float32)
			want  string // in the error
		}{
			{"nothing wrong", 151, nil, ""},
			{"a row too many", 152, nil, "slots are used"},
			{"a label twice", 140, func(l []int32, _ []float32) { l[135] = l[7] }, "label 1007 is already in the index"},
			{"a live label", 140, func(l []int32, _ []float32) { l[139] = 5 }, "label 5 is already"},
			{"a NaN", 140, func(_ []int32, r []float32) { r[139*dim+2] = nan }, "label 1139, dimension 2 is NaN"},
			{"an infinite value before a NaN", 140, func(_ []int32, r []float32) { r[130*dim], r[133*dim] = -inf, nan }, "label 1130, dimension 0 is -Inf"},
			{"a row of zeros", 140, func(_ []int32, r []float32) { clear(r[138*dim:][:dim]) }, "label 1138 has length 0"},
		} {
			if c.name == "a row of zeros" && metric != Cosine {
				c.want = ""
			}
			all, one := filled(metric), filled(metric)
			labels, rows := make([]int32, c.n), slices.Clone(data[:c.n*dim])
			for i := range labels {
				labels[i] = int32(1000 + i)
			}
			if c.spoil != nil {
				c.spoil(labels, rows)
			}
			before := saveMutable(t, all)
			err := all.InsertAll(labels, rows)
			var first error
			for i, l := range labels {
				if first = one.Insert(l, rows[i*dim:][:dim]); first != nil {
					break
				}
			}
			switch {
			case fmt.Sprint(err) != fmt.Sprint(first) || (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want):
				t.Errorf("metric %d, %s: InsertAll returns %v, and inserts one by one %v; want %q", metric, c.name, err, first, c.want)
			case err != nil && string(saveMutable(t, all)) != string(before):
				t.Errorf("metric %d, %s: InsertAll changed the index", metric, c.name)
			case err == nil && !slices.Equal(all.Labels(), one.Labels()):
				t.Errorf("metric %d, %s: the index has other labels than after inserts one by one", metric, c.name)
			}
			if err := all.Check(); err != nil {
				t.Errorf("metric %d, %s: %v", metric, c.name, err)
			}
		}
		m := filled(metric)
		if err := m.InsertAll([]int32{1000, 1001}, data[:2*dim-1]); err == nil || m.Len() != live-1 {
			t.Errorf("metric %d: 7 values for 2 rows of 4: %v, and %d rows live", metric, err, m.Len())
		}
		if err := errors.Join(m.InsertAll(nil, nil), m.Check()); err != nil || m.Len() != live-1 {
			t.Errorf("metric %d: no rows: %v, and %d rows live", metric, err, m.Len())
		}
	}
}

// 300 near copies of one row that come in one call look for neighbors before most
// of the others are linked, so those of a round are compared with each other. None
// is lost. Searches for themselves miss at most 3% more of them than after inserts
// one by one, and with a filter that leaves out the rest of the group no more. Ten
// such groups come to 1,000 other rows.
func TestNearCopiesInOneCall(t *testing.T) {
	const base, groups, size, dim = 1000, 10, 300, 32
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		t.Run(fmt.Sprint(metric), func(t *testing.T) {
			t.Parallel()
			const n = base + groups*size
			data := hashVectors(n, dim)
			for i := base; i < n; i++ {
				of := data[(i-base)/size*100*dim:][:dim]
				for j, v := range data[i*dim:][:dim] {
					data[i*dim+j] = of[j] + float32(.001*v)
				}
			}
			if metric == InnerProduct {
				vec.Normalize(data, dim)
			}
			var miss, alone [2]int
			for way := range miss {
				m, err := NewMutable(dim, n, Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 4, Metric: metric})
				err = errors.Join(err, m.InsertAll(upTo(base), data[:base*dim]))
				for g := range groups {
					labels := upTo(n)[base+g*size:][:size]
					if way == 0 {
						for _, l := range labels {
							err = errors.Join(err, m.Insert(l, data[int(l)*dim:][:dim]))
						}
					} else {
						err = errors.Join(err, m.InsertAll(labels, data[int(labels[0])*dim:][:size*dim]))
					}
				}
				if err = errors.Join(err, m.Check(), allLead(m.x, upTo(n))); err != nil {
					t.Fatal(err)
				}
				miss[way] = own(m, data, dim, upTo(n)[base:])
				for l := int32(base); l < n; l++ {
					g := (l - base) / size
					hits := must(m.Search(data[l*dim:][:dim], 1, 64, func(j int32) bool { return j != l && (j == g*100 || j >= base && (j-base)/size == g) }))
					if len(hits) != 1 || hits[0].ID != l {
						alone[way]++
					}
				}
			}
			if miss[1] > miss[0]+groups*size*3/100 || alone[1] > alone[0] {
				t.Errorf("of %d near copies searches for themselves miss %d, and with the filter %d; after inserts one by one %d and %d", groups*size, miss[1], alone[1], miss[0], alone[0])
			}
		})
	}
}

// Calls of many rows, more than the index has slots for at first, run beside
// searches, deletes, saves and a goroutine that grows the index, which waits for a
// call and lets the next one in. The rows are near copies, so searches go along the
// ring. No row is lost.
func TestInsertAllBesideOthers(t *testing.T) {
	data, group := nearCopies(L2)
	n := len(data) / nearDim
	cfg := nearCfg
	cfg.Metric, cfg.Workers = L2, 4
	m := must(NewMutable(nearDim, 10, cfg))
	var done atomic.Bool
	var others sync.WaitGroup
	for w := range 2 {
		others.Go(func() {
			for i := w; !done.Load(); i++ {
				must(m.Search(data[i%n*nearDim:][:nearDim], 10, 64, nil))
			}
		})
	}
	others.Go(func() {
		for !done.Load() {
			if c := m.Cap(); c < n {
				if err := m.Grow(c + 100); err != nil {
					t.Error(err)
					return
				}
			}
		}
	})
	others.Go(func() {
		for !done.Load() {
			var b strings.Builder
			if _, err := m.WriteTo(&b); err != nil {
				t.Error(err)
				return
			}
			if _, err := ReadMutable(strings.NewReader(b.String()), 2); err != nil {
				t.Errorf("a save beside InsertAll: %v", err)
				return
			}
		}
	})
	refused := 0
	insert := func(labels []int32, rows []float32) {
		for {
			err := m.InsertAll(labels, rows)
			if err == nil {
				return
			}
			if refused++; !strings.Contains(err.Error(), "slots are used") {
				t.Error(err)
				return
			}
		}
	}
	for labels := range slices.Chunk(upTo(n), 300) {
		insert(labels, data[int(labels[0])*nearDim:][:len(labels)*nearDim])
	}
	for from := range int32(3) {
		var labels []int32
		var rows []float32
		for l := from; l < int32(n); l += 7 {
			labels, rows = append(labels, l), append(rows, data[l*nearDim:][:nearDim]...)
			if err := m.Delete(l); err != nil {
				t.Error(err)
			}
		}
		insert(labels, rows)
	}
	done.Store(true)
	others.Wait()
	if err := errors.Join(m.Check(), lostRows(m, data, group, upTo(n), n)); err != nil {
		t.Error(err)
	}
	if refused == 0 {
		t.Error("precondition: no call found too few slots")
	}
}

// take copies the rows of data from slot m.used() on into their slots, as a round
// does before its rows look for neighbors.
func take(m *Mutable, data []float32) {
	x := m.x
	for i := int32(m.used()); int(i) < len(data)/x.dim; i++ {
		m.setRow(i, data[int(i)*x.dim:][:x.dim])
		if x.metric == Cosine {
			x.inv[i], _ = inverseLength(x.vec(i))
		}
		x.used.Add(1)
	}
}

// The rows of a round are among what seek finds once each, on any layer (D069).
func TestSeekCountsARoundOnce(t *testing.T) {
	const n, round, dim = 500, 64, 8
	data := hashVectors(n+round, dim)
	for i := n; i < n+round; i++ { // near copies of row 0, so that seek finds them
		for j := range dim {
			data[i*dim+j] = data[j] + float32(.001*data[i*dim+j])
		}
	}
	for _, metric := range []Metric{InnerProduct, L2, Cosine} {
		m, err := NewMutable(dim, n+round, Config{M: 2, EfConstruction: round / 2, Seed: 1, Metric: metric})
		if err = errors.Join(err, m.InsertAll(upTo(n), data[:n*dim])); err != nil {
			t.Fatal(err)
		}
		take(m, data)
		x, last := m.x, int32(n+round-1)
		x.levels[last] = uint8(x.top) // so that it goes through each layer
		x.seek(m.s, last, x.m, x.entry, x.top, upTo(n + round)[n:last])
		of, seen := 0, map[int32]bool{}
		for _, it := range m.s.w {
			if it.id >= n {
				of++
			}
			if seen[it.id] {
				t.Errorf("metric %d: node %d is twice in the results", metric, it.id)
			}
			seen[it.id] = true
		}
		if of == 0 {
			t.Errorf("metric %d: precondition: no row of the round is found", metric)
		}
	}
}

// No list leads out of the rows of a round yet. A row selects nodes of the graph
// also where the nearest EfConstruction nodes of layer 1 are rows of its round: the
// graph has near nodes on layer 0 alone, and those on layer 1 are farther than the
// round (D069).
func TestSeekLeavesTheRound(t *testing.T) {
	const n, round, dim = 200, 64, 64 // of so many values no two rows of the round are near
	data := hashVectors(n+round, dim)
	m := must(NewMutable(dim, n+round, Config{M: 2, EfConstruction: 4, Seed: 1, Metric: L2}))
	x := m.x
	for i := range n + round {
		by := float32(10)
		switch {
		case i < n && x.levels[i] == 0:
			by = .1
		case i < n:
			by = 100
		}
		for j := range dim {
			data[i*dim+j] *= by
		}
	}
	if err := m.InsertAll(upTo(n), data[:n*dim]); err != nil {
		t.Fatal(err)
	}
	take(m, data)
	above, tried := 0, 0
	for i := int32(n); i < n+round; i++ {
		if x.levels[i] == 0 {
			continue
		}
		if above++; above <= x.efc {
			continue
		}
		x.seek(m.s, i, x.m, x.entry, x.top, upTo(n + round)[n:i])
		sel := m.s.back[:len(m.s.back)-2]
		for k := 0; k < len(sel); k += 1 + int(sel[k]) {
			if next := k + 1 + int(sel[k]); next == len(sel) { // layer 0 comes last
				if tried++; !slices.ContainsFunc(sel[k+1:], func(j int32) bool { return j < n }) {
					t.Errorf("row %d of the round links to %v alone", i-n, sel[k+1:])
				}
			}
		}
	}
	if tried < 10 {
		t.Errorf("precondition: %d rows on layer 1", tried)
	}
}

// A row of a round looks for its place on the ring from where its search for neighbors
// ended (D121): it scores none of the rows again that this scored, and few others. To
// search anew, as a row alone does, scores several times as many.
func TestPlacesOfARoundCostLittle(t *testing.T) {
	const n, round, dim = 3000, 64, 16
	data := hashVectors(n+round, dim)
	m := must(NewMutable(dim, n+round, Config{M: 3, EfConstruction: 100, Seed: 1, Metric: L2}))
	if err := m.InsertAll(upTo(n), data[:n*dim]); err != nil {
		t.Fatal(err)
	}
	take(m, data)
	x, s := m.x, m.s
	if !x.cut.Load() {
		t.Fatal("precondition: the lists lead to every row")
	}
	on, anew := 0, 0
	for i := int32(n); i < n+round; i++ {
		x.seek(s, i, x.m, x.entry, x.top, nil)
		ep := s.back[len(s.back)-2]
		before := map[int32]bool{}
		for j, v := range s.visited {
			before[int32(j)] = v == s.epoch
		}
		s.scored = []int32{}
		spots := x.ahead(s, i)
		on += len(s.scored)
		if slices.ContainsFunc(s.scored, func(j int32) bool { return before[j] }) {
			t.Errorf("row %d: rows are scored twice", i)
		}
		if len(spots) != placeEf || s.ring {
			t.Errorf("row %d: %d spots, and the searcher goes along the ring: %v", i, len(spots), s.ring)
		}
		s.scored = s.scored[:0]
		x.spot(s, i, x.unitRow(s, i), ep, nil)
		anew += len(s.scored)
		s.scored = nil
	}
	if on == 0 || on > anew/5 {
		t.Errorf("%d rows are scored to go on, and %d to search anew", on, anew)
	}
}

// A row before another in its round counts for its place only if a search for it would
// keep that row. Of rows around one, which are all about as far from each other, searches
// for themselves would miss 225 if it always did, for 122 (D121).
func TestPlacesOfARoundAreFound(t *testing.T) {
	const n, dim = 4000, 32
	data, miss := aroundOne(n, dim), 0
	m := must(NewMutable(dim, n, Config{M: 8, EfConstruction: 100, Seed: 1, Workers: 4, Metric: L2}))
	if err := m.InsertAll(upTo(n), data); err != nil {
		t.Fatal(err)
	}
	for l := range int32(n) {
		if !slices.ContainsFunc(must(m.Search(data[l*dim:][:dim], 10, 400, nil)), func(h vec.Hit) bool { return h.ID == l }) {
			miss++
		}
	}
	if miss > 160 {
		t.Errorf("searches for themselves miss %d of %d rows", miss, n)
	}
}

// A row that takes the node of a deleted one changes its label and its marks while
// no search reads them. Only the race detector tells if one does: without -race, with
// which CI runs it, this test passes either way.
func TestInsertAllTakesNodesBesideSearches(t *testing.T) {
	const n, dim = 60, 4
	data := hashVectors(n, dim)
	m, err := NewMutable(dim, n+2, Config{M: 4, EfConstruction: 20, Seed: 1})
	if err = errors.Join(err, m.InsertAll(upTo(n), data)); err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	var done atomic.Bool
	var searches sync.WaitGroup
	for range 2 {
		searches.Go(func() {
			for !done.Load() {
				must(m.Search(data[:dim], 10, 20, nil))
			}
		})
	}
	for range 200 {
		if err := errors.Join(m.Delete(0), m.InsertAll([]int32{0}, data[:dim])); err != nil {
			t.Error(err)
			break
		}
	}
	done.Store(true)
	searches.Wait()
	if m.used() > n+1 || m.Deleted() != 1 {
		t.Errorf("precondition: %d slots are used and %d nodes deleted, so no row took a node", m.used(), m.Deleted())
	}
}
