package hnsw

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/sHyanorn/vecindex/vec"
)

// spread returns n rows of dim values whose directions are uniform on the
// sphere and whose norms are log-uniform from lo to hi, so that the inner
// product and the Euclidean distance rank the rows differently.
func spread(seed uint64, n, dim int, lo, hi float64) []float32 {
	r := rand.New(rand.NewPCG(seed, 3))
	out := make([]float32, n*dim)
	row := make([]float64, dim)
	for i := range n {
		var ss float64
		for j := range row {
			row[j] = r.NormFloat64()
			ss += row[j] * row[j]
		}
		norm := lo * math.Pow(hi/lo, r.Float64())
		for j, v := range row {
			out[i*dim+j] = float32(v / math.Sqrt(ss) * norm)
		}
	}
	return out
}

func allIDs(n int) []int32 {
	ids := make([]int32, n)
	for i := range ids {
		ids[i] = int32(i)
	}
	return ids
}

// On an L2 or Cosine graph strongly connected on layer 0, a search with k
// and ef at the node count returns every node in the exact order of the
// metric, IDs and scores to the bit, and SearchFiltered's scan scores the
// allowed nodes the same way. On a Mutable after inserts, deletes, a repair,
// a Grow and inserts into the freed and the new slots, the same holds over
// the live labels.
func TestMetricExhaustiveSearchIsExact(t *testing.T) {
	t.Run("L2", func(t *testing.T) { exhaustiveSearchIsExact(t, L2, 0.1, 10) })
	t.Run("cosine", func(t *testing.T) { exhaustiveSearchIsExact(t, Cosine, 0.01, 100) })
}

// exhaustiveSearchIsExact searches rows of lengths from lo to hi.
func exhaustiveSearchIsExact(t *testing.T, metric Metric, lo, hi float64) {
	const n, nq, dim = 2000, 20, 8
	all := spread(5, n+nq, dim, lo, hi)
	given := slices.Clone(all)
	data, queries := all[:n*dim], all[n*dim:]
	ix, err := Build(data, dim, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: metric})
	if err != nil {
		t.Fatal(err)
	}
	if !ix.StronglyConnected() {
		t.Fatal("precondition: the graph is not strongly connected on layer 0")
	}
	r := rand.New(rand.NewPCG(5, 6))
	for i := range nq {
		q := queries[i*dim : (i+1)*dim]
		if got, want := ix.Search(q, n, n, nil), exactAmong(ix, q, allIDs(n), n); !sameBits(got, want) {
			t.Fatalf("query %d: Search %v, want %v", i, got[:10], want[:10])
		}
		allowed := randomIDs(r, n, 50) // below the limit of 800 at ef 40: scanned
		if got, want := ix.SearchFiltered(q, 10, 40, allowed), exactAmong(ix, q, allowed, 10); !sameBits(got, want) {
			t.Fatalf("query %d: SearchFiltered %v, want %v", i, got, want)
		}
	}

	m, err := NewMutable(dim, n-200, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: metric})
	if err != nil {
		t.Fatal(err)
	}
	m.SetRepairShare(0)
	for i := range n - 200 {
		if err := m.Insert(int32(i), data[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	for l := int32(0); l < int32(n-200); l += 5 {
		if err := m.Delete(l); err != nil {
			t.Fatal(err)
		}
	}
	m.Repair()
	if err := m.Grow(n); err != nil {
		t.Fatal(err)
	}
	for i := n - 200; i < n; i++ {
		if err := m.Insert(int32(i), data[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
	if err := liveSearchIsExact(t, m, queries); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(all, given) {
		t.Fatal("an index changed the caller's rows or queries")
	}
}

// metricRecall is the share of the k hits of each query whose distance by
// metric in float64, the squared distance or 1 minus the cosine, is at most
// the k-th smallest over the rows that skip does not leave out, within
// float32's precision: the recall by metric whatever the index's.
func metricRecall(metric Metric, search func(q []float32) []int32, data, queries []float32, dim, k int, skip func(int32) bool) float64 {
	d64 := func(q []float32, i int32) float64 {
		var s, qv, qq, vv float64
		for j, v := range data[int(i)*dim : (int(i)+1)*dim] {
			a, b := float64(q[j]), float64(v)
			s += (a - b) * (a - b)
			qv, qq, vv = qv+a*b, qq+a*a, vv+b*b
		}
		if metric == Cosine {
			return 1 - qv/math.Sqrt(qq*vv)
		}
		return s
	}
	slack := map[Metric]float64{Cosine: 1e-6}[metric] // a cosine is rounded near 1, not near its distance from it
	found, n := 0, len(data)/dim
	ds := make([]float64, n)
	var kth []float64
	for i := range len(queries) / dim {
		q := queries[i*dim : (i+1)*dim]
		kth = kth[:0]
		for id := range int32(n) {
			ds[id] = d64(q, id)
			if skip == nil || !skip(id) {
				kth = append(kth, ds[id])
			}
		}
		slices.Sort(kth)
		for _, id := range search(q) {
			if ds[id] <= kth[k-1]*(1+1e-5)+slack {
				found++
			}
		}
	}
	return float64(found) / float64(k*len(queries)/dim)
}

// The recall check tells the metrics apart: on rows of 8 values whose norms
// run from 0.1 to 10, an L2 graph searched at ef 100 finds at least 0.95 of
// the nearest 10 rows by Euclidean distance, also on a Mutable after a
// quarter of its rows are deleted and repaired out, where an inner-product
// graph of the same rows finds at most 0.5, and an L2 graph whose links
// were chosen by inner product, in Build or in a Mutable's inserts, below
// 0.95. The same holds for a Cosine graph by the cosine, on norms from 0.01
// to 100 and at ef 20.
func TestWrongMetricIsCaught(t *testing.T) {
	t.Run("L2", func(t *testing.T) { wrongMetricIsCaught(t, L2, 0.1, 10, 100) })
	t.Run("cosine", func(t *testing.T) { wrongMetricIsCaught(t, Cosine, 0.01, 100, 20) })
}

func wrongMetricIsCaught(t *testing.T, metric Metric, lo, hi float64, ef int) {
	const n, nq, dim, k = 5000, 100, 8, 10
	all := spread(8, n+nq, dim, lo, hi)
	data, queries := all[:n*dim], all[n*dim:]
	cfg := Config{M: 16, EfConstruction: 100, Seed: 1, Metric: metric}
	ipCfg := cfg
	ipCfg.Metric = InnerProduct
	deleted := func(l int32) bool { return l%4 == 0 }
	recall := func(search func(q []float32, k, ef int, skip func(int32) bool) []vec.Hit, skip func(int32) bool) float64 {
		return metricRecall(metric, func(q []float32) []int32 {
			var ids []int32
			for _, h := range search(q, k, ef, nil) {
				ids = append(ids, h.ID)
			}
			return ids
		}, data, queries, dim, k, skip)
	}
	build := func(cfg Config, mut mutation) float64 {
		return recall(mustBuild(t, dataset{data: data, dim: dim}, cfg, mut).Search, nil)
	}
	// mutable inserts every row, deletes every fourth and repairs.
	mutable := func(mut mutation) float64 {
		m, err := NewMutable(dim, n, cfg)
		if err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		m.x.mut = mut
		for i := range n {
			if err := m.Insert(int32(i), data[i*dim:(i+1)*dim]); err != nil {
				t.Fatal(err)
			}
		}
		for l := int32(0); l < n; l += 4 {
			if err := m.Delete(l); err != nil {
				t.Fatal(err)
			}
		}
		m.Repair()
		return recall(m.Search, deleted)
	}
	right, ip, linkedIP := build(cfg, mutation{}), build(ipCfg, mutation{}), build(cfg, mutation{innerProduct: true})
	mright, mlinkedIP := mutable(mutation{}), mutable(mutation{innerProduct: true})
	t.Logf("recall@%d at ef %d by the metric: its graph %.4f, inner-product graph %.4f, its graph linked by inner product %.4f; Mutable %.4f, linked by inner product %.4f",
		k, ef, right, ip, linkedIP, mright, mlinkedIP)
	if right < 0.95 || mright < 0.95 {
		t.Errorf("recall %.4f, Mutable %.4f, want at least 0.95", right, mright)
	}
	if ip > 0.5 {
		t.Errorf("inner-product graph's recall %.4f, want at most 0.5", ip)
	}
	for name, r := range map[string]float64{"Build": linkedIP, "Mutable": mlinkedIP} {
		if r >= 0.95 {
			t.Errorf("%s linked by inner product: recall %.4f passes the floor of 0.95", name, r)
		}
	}
}

// A repair writes each list it changes in Algorithm 4's order, so the
// list's first link is the candidate nearest to its node by the index's
// metric, L2's squared distance or the cosine: no other link of the list is
// nearer. Recall barely shows the repair's metric, since its candidates are
// its node's neighbors and theirs, near in the graph already; a repair that
// orders them by inner product fails this check.
func TestRepairOrdersByMetric(t *testing.T) {
	t.Run("L2", func(t *testing.T) { repairOrdersByMetric(t, L2, vec.L2Sq32) })
	t.Run("cosine", func(t *testing.T) {
		repairOrdersByMetric(t, Cosine, func(a, b []float32) float32 {
			inv := vec.Matrix{Dim: len(a), Data: slices.Concat(a, b)}.InvNorms()
			return -vec.Dot32(a, b) * (inv[0] * inv[1])
		})
	})
}

func repairOrdersByMetric(t *testing.T, metric Metric, dist func(a, b []float32) float32) {
	const n, dim = 2000, 8
	data := spread(10, n, dim, 0.1, 10)
	for _, mut := range []bool{false, true} {
		m, err := NewMutable(dim, n, Config{M: 8, EfConstruction: 64, Seed: 1, Metric: metric})
		if err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		for i := range n {
			if err := m.Insert(int32(i), data[i*dim:(i+1)*dim]); err != nil {
				t.Fatal(err)
			}
		}
		for l := int32(0); l < n; l += 4 {
			if err := m.Delete(l); err != nil {
				t.Fatal(err)
			}
		}
		var changed []int32 // live nodes with a deleted neighbor on layer 0
		for i := range int32(n) {
			l := m.x.list(i, 0)
			if !m.deleted[i] && slices.ContainsFunc(l[1:1+l[0]], func(j int32) bool { return m.deleted[j] }) {
				changed = append(changed, i)
			}
		}
		m.x.mut.innerProduct = mut
		m.Repair()
		out := 0
		for _, i := range changed {
			l := m.x.list(i, 0)
			first := item{dist(m.x.vec(i), m.x.vec(l[1])), l[1]}
			for _, j := range l[2 : 1+l[0]] {
				if closer(item{dist(m.x.vec(i), m.x.vec(j)), j}, first) {
					out++
					break
				}
			}
		}
		switch {
		case !mut && out > 0:
			t.Errorf("%d of %d repaired lists have a link nearer than their first", out, len(changed))
		case mut && out == 0:
			t.Errorf("a repair by inner product: all %d repaired lists start with their nearest link", len(changed))
		}
		t.Logf("repair by inner product %v: %d of %d repaired lists have a link nearer than their first", mut, out, len(changed))
	}
}

// l2HashRows returns the rows of TestFirstVersionHashes, each multiplied by
// k/4 for k from 1 to 16 drawn from a PCG stream: a correctly rounded
// product, the same on every platform.
func l2HashRows() []float32 {
	all := hashVectors(hashRows+hashQueries, hashDim)
	r := rand.NewPCG(3, 4)
	for i := 0; i < len(all); i += hashDim {
		s := float32(1+r.Uint64()>>60) / 4
		for j := range hashDim {
			all[i+j] *= s
		}
	}
	return all
}

// l2Hashes are the SHA-256 values that TestL2Hashes pins.
type l2Hashes struct {
	mutable, aligned                     string // Mutable.WriteTo's file and WriteAligned's
	ef10, ef50, ef100, ef400, odd, by100 string // the hits in the six settings
}

// TestL2Hashes pins two L2 graphs as TestFirstVersionHashes pins the
// inner-product graph: l2HashRows built with M 16, efConstruction 200,
// seed 1 and one goroutine, and searched with its 100 queries in that
// test's six settings. Build's graph and a Mutable's that takes the rows
// one at a time in order give the same hashes: of the input, of
// WriteAligned's file, vecindex-hnsw-4, and of the hits; the Mutable's own
// file, vecindex-mutable-2, is pinned too. All values hold with vec.L2Sq32 in
// AVX-512 and AVX2 assembly and in Go and on arm64; they are never updated to
// let a change pass.
//
// "up to v0.12.0" are the values of the code that added L2 (D029). That graph
// loses 44 of the 5,000 rows, and later versions do not build it any more
// (D054): the mutation lossy does, so that its hashes go on pinning the
// distances, the files and the search. "now" is the graph that users get.
func TestL2Hashes(t *testing.T) {
	for name, c := range map[string]struct {
		mut  mutation
		lost int
		want l2Hashes
	}{
		"up to v0.12.0": {mutation{lossy: true}, 44, l2Hashes{
			mutable: "3640f804304f4e0f56c4f8e49965659612e8ca3610e0c9b4144979aecaf4fd28",
			aligned: "74ed6708d91b50cf5eaa50610048bfa7092babc0ee060e1f755e2539707a0d35",
			ef10:    "32b05359e4768865f76d4cbfa0e1096317440eaa3c975e77d0bda67a88cd7e5d",
			ef50:    "7f0d884281feb08988dc8840b969efba3ecf947c0d741141f639804f5899f00d",
			ef100:   "009a9ac6b3bdf50fc290e80e882b5f6c896319fba737746e5e0e727170e40e2b",
			ef400:   "fb0e4219a42fd8bfd44df4f2a13267e7ec3efc6e59fb44ed4a0e148c6ca326d2",
			odd:     "f642b949bb9b3744a75d96396652a9217b1a4475b1e2393d786c7c79f171ba14",
			by100:   "9bcecf78506b7e6ba9fe7771275d0767fcd362e37e6d2e0f9ee3dccd20f2fa88",
		}},
		"now": {mutation{}, 0, l2Hashes{
			mutable: "a64aff82db78d0bed912d488705fd7072d7f8e52382ecff8729706a86d28b7af",
			aligned: "f106742e71542f7b5eb2312c447742d8196799dda261f8f18fc47f73ced2d69b",
			ef10:    "32b05359e4768865f76d4cbfa0e1096317440eaa3c975e77d0bda67a88cd7e5d",
			ef50:    "2e813f53ff50f4a0c9285bc003bb9d98aecb8fc960937065db8eb1cc4decaadd",
			ef100:   "c1f69820bf0593baaab8d06a7d5f0428cb85f745443d869eee29da8b9ca76690",
			ef400:   "803f5478aa9a200729125fdc5d86eb2ed349ac0d70d2a536bb2fad18995b12f4",
			odd:     "b1385a2b0e29d1d4edc40c07df60e5410a9a8b6128986ff0e6b579b18b3787d1",
			by100:   "9bcecf78506b7e6ba9fe7771275d0767fcd362e37e6d2e0f9ee3dccd20f2fa88",
		}},
	} {
		t.Run(name, func(t *testing.T) { checkL2Hashes(t, c.mut, c.lost, c.want) })
	}
}

func checkL2Hashes(t *testing.T, mut mutation, lost int, want l2Hashes) {
	all := l2HashRows()
	var raw []byte
	for _, v := range all {
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
	}
	if got, want := sha256Hex(raw), "f7ca0efd2ade38ad47bc2f14bf1fdaacd7522aab1a0024808941ea13974e89c3"; got != want {
		t.Fatalf("input: sha256 %s, want %s", got, want)
	}
	data, queries := all[:hashRows*hashDim], all[hashRows*hashDim:]
	cfg := Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: L2}
	built, err := build(data, hashDim, cfg, mut)
	if err != nil {
		t.Fatal(err)
	}
	if got := hashRows - reachable(built); got != lost {
		t.Errorf("%d rows are lost, want %d", got, lost)
	}
	m, err := NewMutable(hashDim, hashRows, cfg)
	if err != nil {
		t.Fatal(err)
	}
	m.x.mut = mut
	for i := range hashRows {
		if err := m.Insert(int32(i), data[i*hashDim:(i+1)*hashDim]); err != nil {
			t.Fatal(err)
		}
	}
	if got := sha256Hex(saveMutable(t, m)); got != want.mutable {
		t.Errorf("Mutable.WriteTo: sha256 %s, want %s", got, want.mutable)
	}
	for name, c := range map[string]struct {
		writeAligned func(io.Writer) (int64, error)
		search       func(q []float32, ef int, skip func(int32) bool) []vec.Hit
	}{
		"Build":   {built.WriteAligned, func(q []float32, ef int, skip func(int32) bool) []vec.Hit { return built.Search(q, ef, ef, skip) }},
		"Mutable": {m.x.WriteAligned, func(q []float32, ef int, skip func(int32) bool) []vec.Hit { return m.Search(q, ef, ef, skip) }},
	} {
		var file bytes.Buffer
		if _, err := c.writeAligned(&file); err != nil {
			t.Fatal(err)
		}
		if got := sha256Hex(file.Bytes()); got != want.aligned {
			t.Errorf("%s: WriteAligned: sha256 %s, want %s", name, got, want.aligned)
		}
		for _, s := range []struct {
			name string
			ef   int
			skip func(int32) bool
			want string
		}{
			{"ef 10", 10, nil, want.ef10},
			{"ef 50", 50, nil, want.ef50},
			{"ef 100", 100, nil, want.ef100},
			{"ef 400", 400, nil, want.ef400},
			{"ef 100, odd IDs skipped", 100, oddIDs, want.odd},
			{"ef 10, IDs divisible by 100 kept", 10, func(id int32) bool { return id%100 != 0 }, want.by100},
		} {
			var b []byte
			for i := range hashQueries {
				for _, h := range c.search(queries[i*hashDim:(i+1)*hashDim], s.ef, s.skip) {
					b = binary.LittleEndian.AppendUint32(b, uint32(h.ID))
					b = binary.LittleEndian.AppendUint64(b, math.Float64bits(h.Score))
				}
			}
			if got := sha256Hex(b); got != s.want {
				t.Errorf("%s, %s: sha256 %s, want %s", name, s.name, got, s.want)
			}
		}
	}
}

// An L2 or Cosine index saves with WriteAligned as vecindex-hnsw-4, whose
// header holds a tenth int64, the metric, and View reads it back with that
// metric and its arrays in place; WriteTo's pinned format has no room for
// the metric and refuses it. An inner-product index writes vecindex-hnsw-3
// as before, read as inner product. A file whose magic and contents do not
// agree, or with a metric that is no Metric, is an error.
func TestMetricFiles(t *testing.T) {
	t.Run("L2", func(t *testing.T) { metricFiles(t, L2) })
	t.Run("cosine", func(t *testing.T) { metricFiles(t, Cosine) })
}

func metricFiles(t *testing.T, by Metric) {
	const n, nq, dim = 1001, 20, 8
	all := spread(7, n+nq, dim, 0.1, 10)
	data, queries := all[:n*dim], all[n*dim:]
	ix, err := Build(data, dim, Config{M: 8, EfConstruction: 32, Seed: 1, Metric: by})
	if err != nil {
		t.Fatal(err)
	}
	var old bytes.Buffer
	if k, err := ix.WriteTo(&old); err == nil || !strings.Contains(err.Error(), "WriteAligned") || k != 0 || old.Len() != 0 {
		t.Errorf("WriteTo of the index: %d bytes, %v; want none and an error naming WriteAligned", k, err)
	}
	v, buf := viewOf(t, ix, data, dim)
	if magic := string(buf[:len(alignedMagic4)]); magic != alignedMagic4 || v.Metric() != by || v.Dim() != dim {
		t.Fatalf("magic %q, metric %d, dim %d", magic, v.Metric(), v.Dim())
	}
	if want := unsafe.Pointer(&buf[len(alignedMagic4)+headerLen+16]); unsafe.Pointer(unsafe.SliceData(v.links0)) != want {
		t.Error("links0 does not start after the 96 bytes of the magic and the header")
	}
	for i := range nq {
		q := queries[i*dim : (i+1)*dim]
		if a, b := ix.Search(q, 10, 40, nil), v.Search(q, 10, 40, nil); !sameBits(a, b) {
			t.Fatalf("query %d: viewed %v, built %v", i, b, a)
		}
	}
	ipx, err := Build(data, dim, Config{M: 8, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	vi, ibuf := viewOf(t, ipx, data, dim)
	if magic := string(ibuf[:len(alignedMagic)]); magic != alignedMagic || vi.Metric() != InnerProduct {
		t.Fatalf("inner product: magic %q, metric %d", magic, vi.Metric())
	}
	metric := func(v uint64) []byte {
		b := slices.Clone(buf)
		binary.LittleEndian.PutUint64(b[len(alignedMagic4)+headerLen+8:], v)
		return b
	}
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"v4 contents under v3's magic": {slices.Concat([]byte(alignedMagic), buf[len(alignedMagic4):]), "bytes, want"},
		"v3 contents under v4's magic": {slices.Concat([]byte(alignedMagic4), ibuf[len(alignedMagic):]), "bytes, want"},
		"inner product under v4":       {metric(0), "metric 0"}, // v4 holds L2 and Cosine graphs only
		"a metric that is no Metric":   {metric(3), "metric 3"},
	} {
		b, _ := aligned(c.b)
		if _, err := View(b, data, dim); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
	if _, err := Read(bytes.NewReader(buf), data, dim); err == nil || !strings.Contains(err.Error(), "magic") {
		t.Errorf("Read of a v4 file: got %v, want an error naming the magic", err)
	}
	for _, m := range []Metric{3, 255} {
		if _, err := Build(data, dim, Config{M: 8, EfConstruction: 32, Metric: m}); err == nil {
			t.Errorf("Build with metric %d accepted", m)
		}
		if _, err := NewMutable(dim, 10, Config{M: 8, EfConstruction: 32, Metric: m}); err == nil {
			t.Errorf("NewMutable with metric %d accepted", m)
		}
	}
}

// An L2 or Cosine Mutable saves as vecindex-mutable-2, whose header holds the
// metric after the repair share, and loads back equal in every slot, saving
// the same bytes and giving the same results over the next steps. An
// inner-product Mutable saves vecindex-mutable-1 as before and loads as
// inner product. A file whose magic and contents do not agree, or with a
// metric that is no Metric, is an error under a CRC-32 that matches.
func TestMetricMutableFiles(t *testing.T) {
	t.Run("L2", func(t *testing.T) { metricMutableFiles(t, L2) })
	t.Run("cosine", func(t *testing.T) { metricMutableFiles(t, Cosine) })
}

func metricMutableFiles(t *testing.T, by Metric) {
	const maxLive, dim, ops, more, nq = 300, 8, 3000, 500, 30
	all := spread(9, ops+more+nq, dim, 0.1, 10)
	s := &stream{r: rand.New(rand.NewPCG(9, 9)), rows: all[:(ops+more)*dim], dim: dim, maxLive: maxLive}
	queries := all[(ops+more)*dim:]
	m, err := NewMutable(dim, maxLive+maxLive/4, Config{M: 6, EfConstruction: 32, Seed: 1, Workers: 2, Metric: by})
	if err != nil {
		t.Fatal(err)
	}
	s.run(t, ops, []*Mutable{m}, nil)
	saved := saveMutable(t, m)
	if magic := string(saved[:len(mutableMagic2)]); magic != mutableMagic2 {
		t.Fatalf("magic %q, want %q", magic, mutableMagic2)
	}
	loaded, err := ReadMutable(bytes.NewReader(saved), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameState(m, loaded); err != nil || loaded.Metric() != by || loaded.Dim() != dim {
		t.Fatalf("loaded index differs: %v; metric %d, dim %d", err, loaded.Metric(), loaded.Dim())
	}
	if again := saveMutable(t, loaded); !bytes.Equal(again, saved) {
		t.Fatal("the loaded index saves other bytes than the saved one")
	}
	s.run(t, more, []*Mutable{m, loaded}, queries)

	ipm, err := NewMutable(dim, 10, Config{M: 4, EfConstruction: 16, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	ipSaved := saveMutable(t, ipm)
	if magic := string(ipSaved[:len(mutableMagic)]); magic != mutableMagic {
		t.Fatalf("inner product: magic %q, want %q", magic, mutableMagic)
	}
	if l, err := ReadMutable(bytes.NewReader(ipSaved), 1); err != nil || l.Metric() != InnerProduct {
		t.Fatalf("inner product: %v", err)
	}
	metric := func(v uint64) []byte {
		b := slices.Clone(saved)
		binary.LittleEndian.PutUint64(b[len(mutableMagic2)+8*10:], v)
		return withCRC(b)
	}
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"v2 contents under v1's magic": {withCRC(slices.Concat([]byte(mutableMagic), saved[len(mutableMagic2):])), "hnsw: "},
		"v1 contents under v2's magic": {withCRC(slices.Concat([]byte(mutableMagic2), ipSaved[len(mutableMagic):])), "hnsw: "},
		"inner product under v2":       {metric(0), "metric 0"}, // mutable-2 holds L2 and Cosine indexes only
		"a metric that is no Metric":   {metric(3), "metric 3"},
	} {
		if _, err := ReadMutable(bytes.NewReader(c.b), 1); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
}
