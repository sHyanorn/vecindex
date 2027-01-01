package hnsw

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/sHyanorn/vecindex/vec"
)

// clustered returns n L2-normalized rows of dim values: centers from a
// standard normal, each row a random center plus N(0, sigma²) noise.
func clustered(seed uint64, n, dim, centers int, sigma float64) []float32 {
	r := rand.New(rand.NewPCG(seed, 1))
	c := make([]float64, centers*dim)
	for i := range c {
		c[i] = r.NormFloat64()
	}
	out := make([]float32, n*dim)
	for i := range n {
		k := r.IntN(centers)
		var norm float64
		row := make([]float64, dim)
		for j := range row {
			row[j] = c[k*dim+j] + sigma*r.NormFloat64()
			norm += row[j] * row[j]
		}
		for j, v := range row {
			out[i*dim+j] = float32(v / math.Sqrt(norm))
		}
	}
	return out
}

type dataset struct {
	data, queries []float32
	dim           int
	kth           *sync.Map // thresholds: key {k, filtered} → per query the k-th true similarity
}

func newDataset(seed uint64, n, nq, dim, centers int, sigma float64) dataset {
	all := clustered(seed, n+nq, dim, centers, sigma)
	return dataset{data: all[:n*dim], queries: all[n*dim:], dim: dim, kth: &sync.Map{}}
}

func (d dataset) query(i int) []float32 { return d.queries[i*d.dim : (i+1)*d.dim] }
func (d dataset) nq() int               { return len(d.queries) / d.dim }
func (d dataset) row(i int32) []float32 { return d.data[int(i)*d.dim : (int(i)+1)*d.dim] }

// oddIDs is the one filter the tests use.
func oddIDs(id int32) bool { return id%2 == 1 }

// thresholds returns, per query, the k-th highest float64 inner product
// over the rows, leaving out odd IDs if filtered.
func (d dataset) thresholds(k int, filtered bool) []float64 {
	type key struct {
		k        int
		filtered bool
	}
	if v, ok := d.kth.Load(key{k, filtered}); ok {
		return v.([]float64)
	}
	out := make([]float64, d.nq())
	sims := make([]float64, 0, len(d.data)/d.dim)
	for i := range out {
		sims = sims[:0]
		for id := range int32(len(d.data) / d.dim) {
			if !filtered || !oddIDs(id) {
				sims = append(sims, vec.Dot(d.query(i), d.row(id)))
			}
		}
		slices.Sort(sims)
		out[i] = sims[max(0, len(sims)-k)]
	}
	d.kth.Store(key{k, filtered}, out)
	return out
}

// recall is the ann-benchmarks definition: the share of the k returned
// items at least as similar as the true k-th neighbor, less 1e-5.
func (d dataset) recall(ix *Index, k, ef int, filtered bool) float64 {
	var skip func(int32) bool
	if filtered {
		skip = oddIDs
	}
	thr := d.thresholds(k, filtered)
	var sum float64
	for i := range d.nq() {
		q := d.query(i)
		n := 0
		for _, h := range must(ix.Search(q, k, ef, skip)) {
			if vec.Dot(q, d.row(h.ID)) >= thr[i]-1e-5 {
				n++
			}
		}
		sum += float64(n) / float64(k)
	}
	return sum / float64(d.nq())
}

// reachable returns the number of nodes that Reachable marks.
func reachable(ix *Index) int {
	n := 0
	for _, v := range ix.Reachable() {
		if v {
			n++
		}
	}
	return n
}

func maxDegree0(ix *Index) int {
	most := 0
	for i := range int32(ix.n) {
		most = max(most, int(ix.list(i, 0)[0]))
	}
	return most
}

func mustBuild(t testing.TB, d dataset, cfg Config, mut mutation) *Index {
	t.Helper()
	ix := must(build(d.data, d.dim, cfg, mut))
	return ix
}

// The test datasets: tight clusters, where neighbor selection decides
// whether clusters stay connected, and a looser set for recall.
var (
	tight = newDataset(1, 3000, 100, 8, 60, 0.05)
	loose = newDataset(2, 10000, 200, 32, 100, 0.4)
)

var (
	tightCfg = Config{M: 4, EfConstruction: 32, Seed: 1}
	looseCfg = Config{M: 12, EfConstruction: 100, Seed: 1}
)

// The standard builds, shared by the tests that only read them.
var (
	tightBuild = sync.OnceValues(func() (*Index, error) { return build(tight.data, tight.dim, tightCfg, mutation{}) })
	looseBuild = sync.OnceValues(func() (*Index, error) { return build(loose.data, loose.dim, looseCfg, mutation{}) })
)

func tightIx(t testing.TB) *Index { t.Helper(); return shared(t, tightBuild) }
func looseIx(t testing.TB) *Index { t.Helper(); return shared(t, looseBuild) }

func shared(t testing.TB, build func() (*Index, error)) *Index {
	t.Helper()
	ix := must(build())
	return ix
}

const (
	looseK, looseEf = 10, 40
	// The recall floor of checks, set from measurements on these datasets
	// with margin: loose 1.000 at ef=40, tight 0.968 at ef=10.
	minRecall = 0.95
	// Pruning can remove every link to a node, so a few nodes may be
	// unreachable (also in hnswlib and faiss); measured: 3 of 3,000 on
	// tight, 0 to 16 of 10,000 on loose.
	minReachable = 0.995
)

// checks are the properties every build must have; each returns an error
// if the index lacks it. TestMutantsAreCaught runs them on broken builds.
func checks(tightIx, looseIx *Index) []error {
	var errs []error
	for name, ix := range map[string]*Index{"tight": tightIx, "loose": looseIx} {
		if err := ix.Check(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
		if n := reachable(ix); float64(n) < minReachable*float64(ix.n) {
			errs = append(errs, fmt.Errorf("%s: %d of %d nodes reachable", name, n, ix.n))
		}
	}
	if got := maxDegree0(looseIx); got <= looseCfg.M || got > 2*looseCfg.M {
		errs = append(errs, fmt.Errorf("loose: most layer-0 links %d, want in (M, 2M] = (%d, %d]", got, looseCfg.M, 2*looseCfg.M))
	}
	if r := loose.recall(looseIx, looseK, looseEf, false); r < minRecall {
		errs = append(errs, fmt.Errorf("loose: recall@%d at ef=%d is %.4f, want >= %.2f", looseK, looseEf, r, minRecall))
	}
	if r := tight.recall(tightIx, 10, 10, false); r < minRecall {
		errs = append(errs, fmt.Errorf("tight: recall@10 at ef=10 is %.4f, want >= %.2f", r, minRecall))
	}
	return errs
}

func TestBuildHasAllProperties(t *testing.T) {
	if errs := checks(tightIx(t), looseIx(t)); len(errs) > 0 {
		t.Fatal(errors.Join(errs...))
	}
}

// Each broken variant of D024 must fail at least one of the checks.
func TestMutantsAreCaught(t *testing.T) {
	for name, mut := range map[string]mutation{
		"nearest instead of Algorithm 4": {simpleSelect: true},
		"layer 0 capped at M":            {layer0M: true},
		"entry point never moves":        {frozenEntry: true},
	} {
		errs := checks(mustBuild(t, tight, tightCfg, mut), mustBuild(t, loose, looseCfg, mut))
		if len(errs) == 0 {
			t.Errorf("%s: passed every check", name)
		}
		t.Logf("%s: %v", name, errors.Join(errs...))
	}
}

// score is the score of row for q by metric m: the float32 inner product,
// minus the float32 squared distance, or the inner product of q, scaled to
// unit length, and row times the inverse of row's length.
func score(m Metric, q, row []float32) float64 {
	switch m {
	case L2:
		return -float64(vec.L2Sq32(q, row))
	case Cosine:
		q = slices.Clone(q)
		if err := vec.Normalize(q, len(q)); err != nil {
			panic(err)
		}
		return float64(float32(vec.Dot32(q, row) * vec.Matrix{Dim: len(row), Data: row}.InvNorms()[0]))
	}
	return float64(vec.Dot32(q, row))
}

// scores returns what gives a node its score for q. TestBytesScores compares that
// of a coded row with the definition.
func scores(x *Index, q []float32) func(i int32) float64 {
	if x.bytes {
		u := x.unit(x.newSearcher(), q)
		return func(i int32) float64 { return float64(-x.dist(u, i)) }
	}
	return func(i int32) float64 { return score(x.metric, q, x.vec(i)) }
}

// exactAmong returns the top k of ids by their score for q by ix's metric,
// ties to the lower ID.
func exactAmong(ix *Index, q []float32, ids []int32, k int) []vec.Hit {
	all := make([]vec.Hit, 0, len(ids))
	score := scores(ix, q)
	for _, id := range ids {
		all = append(all, vec.Hit{ID: id, Score: score(id)})
	}
	slices.SortFunc(all, func(a, b vec.Hit) int {
		if vec.Better(a, b) {
			return -1
		}
		return 1
	})
	return all[:min(k, len(all))]
}

// With ef at least the node count, layer 0 is searched exhaustively from
// where the descent ends, so the result is the exact top k among the nodes
// reachable from there. Those are the nodes reachable from the entry point
// when the descent's end and the entry point reach each other, as they do
// for these queries; StronglyConnected guarantees it for every start.
// On random unit vectors every node is reachable and recall is 1.
func TestExhaustiveSearchIsExact(t *testing.T) {
	uniform := newDataset(9, 2000, 50, 8, 2050, 0) // one center per row: uniform on the sphere
	u := mustBuild(t, uniform, Config{M: 8, EfConstruction: 64, Seed: 1}, mutation{})
	if n := reachable(u); n != u.n {
		t.Fatalf("precondition: %d of %d nodes reachable", n, u.n)
	}
	if got := uniform.recall(u, 10, u.n, false); got != 1 {
		t.Fatalf("recall@10 with ef = n is %v, want 1", got)
	}
	for name, c := range map[string]struct {
		d   dataset
		cfg Config
	}{"uniform": {uniform, Config{M: 8, EfConstruction: 64, Seed: 1}}, "tight": {tight, tightCfg}} {
		ix := mustBuild(t, c.d, c.cfg, mutation{})
		var ids []int32
		for i, ok := range ix.Reachable() {
			if ok {
				ids = append(ids, int32(i))
			}
		}
		for i := range c.d.nq() {
			q := c.d.query(i)
			if got, want := must(ix.Search(q, 10, ix.n, nil)), exactAmong(ix, q, ids, 10); !slices.Equal(got, want) {
				t.Fatalf("%s query %d: got %v, want %v", name, i, got, want)
			}
		}
	}
}

func TestFilteredSearch(t *testing.T) {
	ix := looseIx(t)
	for i := range loose.nq() {
		for _, h := range must(ix.Search(loose.query(i), 10, 40, oddIDs)) {
			if oddIDs(h.ID) {
				t.Fatalf("query %d returned filtered node %d", i, h.ID)
			}
		}
	}
	if r := loose.recall(ix, 10, 40, true); r < minRecall {
		t.Fatalf("filtered recall %.4f, want >= %.2f", r, minRecall)
	}
	all := func(int32) bool { return true }
	if got := must(ix.Search(loose.query(0), 10, 40, all)); len(got) != 0 {
		t.Fatalf("everything filtered, got %v", got)
	}
}

// A parallel build gives a different graph; its recall must stay close to
// the reproducible single-threaded build's.
func TestParallelBuild(t *testing.T) {
	serial := looseIx(t)
	cfg := looseCfg
	cfg.Workers = 4
	par := mustBuild(t, loose, cfg, mutation{})
	if err := par.Check(); err != nil {
		t.Fatal(err)
	}
	if n := reachable(par); float64(n) < minReachable*float64(par.n) {
		t.Fatalf("%d of %d nodes reachable", n, par.n)
	}
	// Small builds with many workers make concurrent inserts meet often.
	for seed := range uint64(20) {
		d := newDataset(seed, 1500, 1, 8, 30, 0.1)
		ix := mustBuild(t, d, Config{M: 4, EfConstruction: 24, Seed: seed, Workers: 8}, mutation{})
		if err := ix.Check(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
	for _, ef := range []int{10, 40} {
		rs, rp := loose.recall(serial, looseK, ef, false), loose.recall(par, looseK, ef, false)
		t.Logf("ef=%d recall serial %.4f parallel %.4f", ef, rs, rp)
		if math.Abs(rs-rp) > 0.01 {
			t.Errorf("ef=%d: serial %.4f and parallel %.4f differ by more than 0.01", ef, rs, rp)
		}
	}
}

func TestSerialBuildIsReproducible(t *testing.T) {
	a, b := tightIx(t), mustBuild(t, tight, tightCfg, mutation{})
	if !slices.Equal(a.links0, b.links0) || !slices.Equal(a.upper, b.upper) || a.entry != b.entry {
		t.Fatal("two builds with the same seed differ")
	}
}

// P(level >= 1) is 1/M with mL = 1/ln M.
func TestLevelDistribution(t *testing.T) {
	const n, m = 200000, 16
	above := 0
	for _, l := range drawLevels(n, m, 7) {
		if l > 0 {
			above++
		}
	}
	if got, want := float64(above)/n, 1.0/m; math.Abs(got-want) > 0.005 {
		t.Fatalf("share above layer 0 %.4f, want %.4f", got, want)
	}
}

func TestSmallAndDegenerate(t *testing.T) {
	cfg := Config{M: 4, EfConstruction: 16, Seed: 3}
	empty, err := Build(nil, 4, cfg)
	if err != nil || must(empty.Search([]float32{1, 0, 0, 0}, 5, 10, nil)) != nil || empty.Check() != nil {
		t.Fatalf("empty index: %v", err)
	}
	one := must(Build([]float32{0, 1}, 2, cfg))
	if got := must(one.Search([]float32{1, 0}, 5, 10, nil)); len(got) != 1 || got[0].ID != 0 {
		t.Fatalf("one node: %v", got)
	}
	// 3 distinct vectors, 100 copies each: a search returns copies of the best
	// alone while there are any (D036).
	data := make([]float32, 0, 600)
	for i := range 300 {
		data = append(data, float32(i%3), 1)
	}
	dup := must(Build(data, 2, cfg))
	if err := dup.Check(); err != nil {
		t.Fatal(err)
	}
	got := must(dup.Search([]float32{1, 0}, 20, 50, nil))
	ids := map[int32]bool{}
	for _, h := range got {
		ids[h.ID] = true
		if h.Score != 2 {
			t.Fatalf("duplicates: %v", got)
		}
	}
	if len(got) != 20 || len(ids) != len(got) {
		t.Fatalf("duplicates: got %d results, %d distinct, want 20", len(got), len(ids))
	}
	for _, bad := range []struct {
		data []float32
		dim  int
		cfg  Config
	}{{[]float32{1, 2, 3}, 2, cfg}, {[]float32{1, 2}, 0, cfg}, {[]float32{1, 2}, 2, Config{M: 1, EfConstruction: 4}}} {
		if _, err := Build(bad.data, bad.dim, bad.cfg); err == nil {
			t.Errorf("Build(%v, %d, %+v) accepted", bad.data, bad.dim, bad.cfg)
		}
	}
}

// must returns v, for a call that has to go well.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// mustInsert returns a Mutable of slots slots with the rows of data inserted one at a
// time, each under its number.
func mustInsert(data []float32, dim, slots int, cfg Config) *Mutable {
	m := must(NewMutable(dim, slots, cfg))
	if err := insertRows(m, data, 0, len(data)/dim); err != nil {
		panic(err)
	}
	return m
}

// insertRows inserts the rows from to to-1 of data one at a time, each under its number.
func insertRows(m *Mutable, data []float32, from, to int) (err error) {
	dim := m.Dim()
	for l := from; l < to; l++ {
		err = errors.Join(err, m.Insert(int32(l), data[l*dim:][:dim]))
	}
	return err
}

// deleteEach deletes the labels from, from+step and so on below to.
func deleteEach(m *Mutable, from, to, step int) (err error) {
	for l := from; l < to; l += step {
		err = errors.Join(err, m.Delete(int32(l)))
	}
	return err
}

// A search refuses what it cannot answer, also over no rows and for no hits, and says
// what it was given and what it takes. What only just passes is searched.
func TestSearchRefuses(t *testing.T) {
	const dim, n = 4, 300
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	rows := make([]float32, n*dim)
	for i := range rows {
		rows[i] = float32(1 + i*i%17)
	}
	q := rows[:dim]
	for _, c := range []struct {
		q       []float32
		allowed []int32
		want    string // of the error, "" for none
		cosine  bool   // an error by Cosine alone
		nodes   bool   // an error of an Index alone, whose nodes are 0 to n-1
	}{
		{q: nil, want: "query of 0 values, the index takes 4"},
		{q: q[:3], want: "query of 3 values, the index takes 4"},
		{q: rows[:5], want: "query of 5 values, the index takes 4"},
		{q: []float32{1, 2, nan, 4}, want: "query with NaN as value 2, the index takes finite ones"},
		{q: []float32{1, 2, 3, inf}, want: "query with +Inf as value 3, the index takes finite ones"},
		{q: []float32{-inf, 2, 3, inf}, want: "query with -Inf as value 0, the index takes finite ones"},
		{q: []float32{0, 2e18, 0, 0}, want: "query of Euclidean length 1.999999969e+18, the index takes at most 1e18"},
		{q: []float32{0, 1.5e18, 0, 0}, want: "query of Euclidean length 1.499999942e+18, the index takes at most 1e18"},
		{q: []float32{0, 1.0000001e18, 0, 0}, want: "query of Euclidean length 1.0000001"},
		{q: []float32{math.MaxFloat32, 0, 0, 0}, want: "query of Euclidean length 3.402823466e+38, the index takes at most 1e18"},
		{q: []float32{0, 0, 0, 0}, want: "query of Euclidean length 0, Cosine takes 1e-18 to 1e18", cosine: true},
		{q: []float32{0, 0, 9e-19, 0}, want: "query of Euclidean length 9", cosine: true},
		{q: []float32{0, 9e17, 0, 0}},
		{q: []float32{0, 0, 2e-18, 0}},
		{q: q, allowed: []int32{3, 2}, want: "allowed IDs 3 and 2 at 0 and 1 are not increasing"},
		{q: q, allowed: []int32{1, 2, 2}, want: "allowed IDs 2 and 2 at 1 and 2 are not increasing"},
		{q: q, allowed: []int32{-1, 2}, want: "allowed IDs from -1 to 2, the index has %d nodes", nodes: true},
		{q: q, allowed: []int32{2, n}, want: "allowed IDs from 2 to 300, the index has %d nodes", nodes: true},
	} {
		for _, metric := range []Metric{InnerProduct, L2, Cosine} {
			for _, size := range []int{0, n} {
				for _, bytes := range []bool{false, true} {
					cfg := Config{M: 4, EfConstruction: 16, Metric: metric, Bytes: bytes}
					ix := must(Build(rows[:size*dim], dim, cfg))
					m := must(NewMutableFrom(ix, n, cfg))
					for _, k := range []int{0, 3} {
						check := func(what, want string, hits []vec.Hit, err error) {
							if err == nil && want == "" && (k == 0 || size == 0 || c.allowed != nil || len(hits) == k) {
								return
							}
							if err == nil || want == "" || hits != nil || !strings.HasPrefix(err.Error(), "hnsw: "+want) {
								t.Errorf("%s over %d rows by metric %d, bytes %v, k %d, query %v, allowed %v: %v, %v, want %q", what, size, metric, bytes, k, c.q, c.allowed, hits, err, want)
							}
						}
						want, wantMutable := c.want, c.want
						if c.cosine && metric != Cosine {
							want, wantMutable = "", ""
						}
						if c.nodes {
							want, wantMutable = fmt.Sprintf(c.want, size), ""
						}
						if c.allowed == nil {
							hits, err := ix.Search(c.q, k, 10, nil)
							check("Search", want, hits, err)
							hits, err = m.Search(c.q, k, 10, nil)
							check("Mutable.Search", wantMutable, hits, err)
						}
						if c.allowed != nil || want != "" {
							hits, err := ix.SearchFiltered(c.q, k, 10, c.allowed)
							check("SearchFiltered", want, hits, err)
							hits, err = m.SearchFiltered(c.q, k, 10, c.allowed)
							check("Mutable.SearchFiltered", wantMutable, hits, err)
						}
					}
				}
			}
		}
	}
}

// A row with a NaN or infinite value is an error in Build, Insert and
// ReadMutable, naming the row, the dimension and the value: its inner
// products are NaN or infinite, which no search can order (D027).
func TestRowsMustBeFinite(t *testing.T) {
	const n, dim, row, j = 10, 4, 6, 2
	cfg := Config{M: 4, EfConstruction: 16, Seed: 1}
	good := hashVectors(n, dim)
	m := must(NewMutable(dim, n+1, cfg))
	for i := range n {
		if err := m.Insert(int32(100+i), good[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	saved := saveMutable(t, m)
	// The value in m's file: after the magic, the header's ten int64, the
	// links, the upper offsets and the levels.
	at := len(mutableMagic) + 80 + 4*(len(m.x.links0)+m.x.n+len(m.x.upper)) + m.x.n + 4*(row*dim+j)
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		data := slices.Clone(good)
		data[row*dim+j] = bad
		mfile := slices.Clone(saved)
		binary.LittleEndian.PutUint32(mfile[at:], math.Float32bits(bad))
		_, errBuild := Build(data, dim, cfg)
		_, errMutable := ReadMutable(bytes.NewReader(withCRC(mfile)), 1)
		want := fmt.Sprintf("row %d, dimension %d is %v", row, j, bad)
		for name, err := range map[string]error{"Build": errBuild, "ReadMutable": errMutable} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s, %v: got %v, want an error with %q", name, bad, err, want)
			}
		}
		err := m.Insert(200, data[row*dim:(row+1)*dim])
		if want := fmt.Sprintf("label 200, dimension %d is %v", j, bad); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Insert, %v: got %v, want an error with %q", bad, err, want)
		}
	}
	if err := m.Check(); err != nil || m.Len() != n {
		t.Fatalf("after the refused inserts: %v, %d labels", err, m.Len())
	}
	if err := m.Insert(200, []float32{math.MaxFloat32, -math.MaxFloat32, math.SmallestNonzeroFloat32, 0}); err != nil {
		t.Fatalf("finite extremes: %v", err)
	}
}

// TestReadRejectsWrappingRowCount gives Read headers whose row count times
// dim wraps around to the length of the data: Read must return an error,
// not allocate from the row count.
func TestReadRejectsWrappingRowCount(t *testing.T) {
	for _, tc := range []struct {
		n   int64
		dim int
	}{{4 - 1<<63, 2}, {1<<62 + 4, 4}} {
		// n, dim, M, Mmax0, efConstruction, entry, top, len(upper)
		head := []int64{tc.n, int64(tc.dim), 16, 32, 1, 0, 0, 0}
		b := []byte(fileMagic)
		for _, v := range head {
			b = binary.LittleEndian.AppendUint64(b, uint64(v))
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("n %d, dim %d: Read panicked: %v", tc.n, tc.dim, r)
				}
			}()
			if _, err := Read(bytes.NewReader(b), make([]float32, 4*tc.dim), tc.dim); err == nil {
				t.Errorf("n %d, dim %d: accepted", tc.n, tc.dim)
			}
		}()
	}
}

func TestSaveAndRead(t *testing.T) {
	ix := looseIx(t)
	var buf bytes.Buffer
	if _, err := ix.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	saved := buf.Bytes()
	got := must(Read(bytes.NewReader(saved), loose.data, loose.dim))
	for i := range loose.nq() {
		q := loose.query(i)
		if a, b := must(ix.Search(q, 10, 40, nil)), must(got.Search(q, 10, 40, nil)); !slices.Equal(a, b) {
			t.Fatalf("query %d: %v after reading, %v before", i, b, a)
		}
	}
	corrupt := slices.Clone(saved)
	corrupt[len(fileMagic)+8*8+100] = 200 // a level above the cap
	for name, b := range map[string][]byte{
		"truncated": saved[:len(saved)-4],
		"trailing":  append(slices.Clone(saved), 0),
		"corrupt":   corrupt,
		"magic":     append([]byte("x"), saved[1:]...),
	} {
		if _, err := Read(bytes.NewReader(b), loose.data, loose.dim); err == nil {
			t.Errorf("%s file accepted", name)
		}
	}
	if _, err := Read(bytes.NewReader(saved), loose.data[:len(loose.data)-loose.dim], loose.dim); err == nil {
		t.Error("data of another size accepted")
	}
}

// TestReadReportsReadErrors fails the reader before the magic and after the
// graph: the error is the reader's, not a verdict on the file.
func TestReadReportsReadErrors(t *testing.T) {
	var buf bytes.Buffer
	if _, err := looseIx(t).WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	errRead := errors.New("disk failure")
	for name, r := range map[string]io.Reader{
		"before the magic": iotest.ErrReader(errRead),
		"after the graph":  io.MultiReader(bytes.NewReader(buf.Bytes()), iotest.ErrReader(errRead)),
	} {
		if _, err := Read(r, loose.data, loose.dim); !errors.Is(err, errRead) {
			t.Errorf("failing %s: got %v, want %v", name, err, errRead)
		}
	}
	_, err := Read(bytes.NewReader(append([]byte("x"), buf.Bytes()[1:]...)), loose.data, loose.dim)
	if err == nil || !strings.Contains(err.Error(), "magic") {
		t.Errorf("wrong magic: got %v, want an error naming the magic", err)
	}
}
