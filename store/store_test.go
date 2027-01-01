package store

import (
	"cmp"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const dim = 8

func open(t testing.TB, dir string, metric hnsw.Metric) *Store {
	t.Helper()
	return openAs(t, dir, metric, false)
}

func openAs(t testing.TB, dir string, metric hnsw.Metric, inBytes bool) *Store {
	t.Helper()
	s, err := openStore(dir, dim, metric, inBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fewer makes stores save after n writes for the time of a test.
func fewer(t testing.TB, n int) {
	old := saveEvery
	saveEvery = n
	t.Cleanup(func() { saveEvery = old })
}

func randomVector(r *rand.Rand) []float32 {
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64()) * 3
	}
	return v
}

// randomDoc returns one of ids documents. Half of them have one of five vectors.
func randomDoc(r *rand.Rand, ids int) Doc {
	d := Doc{ID: fmt.Sprint("doc ", r.IntN(ids)), Text: fmt.Sprint("text\xff ", r.Uint64()), Vector: randomVector(r)}
	if r.IntN(2) == 0 {
		d.Vector = randomVector(rand.New(rand.NewPCG(7, r.Uint64N(5))))
	}
	for _, name := range []string{"a", "b", "c"} {
		if n := r.IntN(4); n > 0 {
			if d.Fields == nil {
				d.Fields = map[string]string{}
			}
			d.Fields[name] = strings.Repeat("x", n-1) // "", x or xx
		}
	}
	return d
}

func matches(d Doc, where map[string]string) bool {
	for name, value := range where {
		if v, ok := d.Fields[name]; !ok || v != value {
			return false
		}
	}
	return true
}

// kept returns v as s returns it.
func kept(s *Store, v []float32) []float32 {
	if s.bytes {
		v, _ = alone(s, v).Vector(0)
	}
	return v
}

// alone returns an index in bytes that holds v and nothing else.
func alone(s *Store, v []float32) *hnsw.Mutable {
	m, err := hnsw.NewMutable(dim, 1, hnsw.Config{M: 2, EfConstruction: 1, Metric: s.metric, Bytes: true})
	if err = errors.Join(err, m.Insert(0, v)); err != nil {
		panic(err)
	}
	return m
}

// scoreIn returns the score of a document with the vector v in s for q.
func scoreIn(s *Store, q, v []float32) float64 {
	if s.bytes {
		hits, err := alone(s, v).Search(q, 1, 1, nil)
		if err != nil {
			panic(err)
		}
		return hits[0].Score
	}
	return score(s.metric, q, v)
}

// score returns the score of v for q as hnsw computes it.
func score(metric hnsw.Metric, q, v []float32) float64 {
	switch metric {
	case hnsw.L2:
		return -float64(vec.L2Sq32(q, v))
	case hnsw.Cosine:
		q = slices.Clone(q)
		if err := vec.Normalize(q, len(q)); err != nil {
			panic(err)
		}
		return float64(vec.Dot32(q, v) * vec.Matrix{Dim: len(v), Data: v}.InvNorms()[0])
	}
	return float64(vec.Dot32(q, v))
}

// compare checks what a search for k documents returns against the scores of
// all documents in want, and that Get and All return those documents.
func compare(t testing.TB, s *Store, want map[string]Doc, q []float32, k int, where map[string]string) {
	t.Helper()
	var scores []float64
	n := 0
	as := func(d Doc) Doc { d.Vector = kept(s, d.Vector); return d }
	for d := range s.All(where) {
		if n++; !reflect.DeepEqual(d, as(want[d.ID])) || !matches(d, where) {
			t.Fatalf("All of %v yields %+v, want %+v", where, d, want[d.ID])
		}
	}
	for id, d := range want {
		if matches(d, where) {
			scores = append(scores, scoreIn(s, q, d.Vector))
		}
		if got, ok := s.Get(id); !ok || !reflect.DeepEqual(got, as(d)) {
			t.Fatalf("Get returns %+v, %v; want %+v", got, ok, d)
		}
	}
	if s.Len() != len(want) || n != len(scores) {
		t.Fatalf("Len is %d, want %d; All of %v yields %d documents, want %d", s.Len(), len(want), where, n, len(scores))
	}
	slices.SortFunc(scores, func(a, b float64) int { return cmp.Compare(b, a) })
	scores = scores[:min(k, len(scores))]
	hits, err := s.Search(q, k, where)
	must(t, err)
	seen := map[string]bool{}
	for i, h := range hits {
		d := want[h.ID]
		if seen[h.ID] || i >= len(scores) || h.Score != scores[i] || !matches(d, where) || !reflect.DeepEqual(h, Hit{d.ID, d.Text, d.Fields, scoreIn(s, q, d.Vector)}) {
			t.Fatalf("where %v, k %d: hit %d is %+v; want the scores %v", where, k, i, h, scores)
		}
		seen[h.ID] = true
	}
	if len(hits) != len(scores) {
		t.Fatalf("where %v, k %d: %d hits, want %d", where, k, len(hits), len(scores))
	}
}

// After every step of random Puts and Deletes, and after the store was closed
// or its files copied and opened again, searches, Get, All and Len give what
// a map and the scores of all its documents give. The labels wrap around.
func TestModel(t *testing.T) {
	fewer(t, 40)
	for metric := range hnsw.Cosine + 1 {
		for _, inBytes := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d, bytes %v", metric, inBytes), func(t *testing.T) {
				t.Parallel()
				model(t, metric, inBytes)
			})
		}
	}
}

func model(t *testing.T, metric hnsw.Metric, inBytes bool) {
	r := rand.New(rand.NewPCG(1, uint64(metric)))
	dir, want := t.TempDir(), map[string]Doc{}
	s := openAs(t, dir, metric, inBytes)
	s.next = math.MaxInt32 - 300
	saves, large, wrapped := 0, 0, false
	for range 1500 {
		switch n := r.IntN(100); {
		case n < 60:
			var docs []Doc
			many := 4
			if n == 0 { // more than go into the index at once
				many = 1000
			}
			for range 1 + r.IntN(many) {
				if d := randomDoc(r, 150); !slices.ContainsFunc(docs, func(e Doc) bool { return d.ID == e.ID }) {
					docs = append(docs, d)
				}
			}
			must(t, s.Put(docs...))
			large = max(large, len(docs))
			for _, d := range docs {
				want[d.ID] = d
			}
		case n < 97:
			ids := []string{randomDoc(r, 150).ID, randomDoc(r, 150).ID}
			must(t, s.Delete(ids...))
			for _, id := range ids {
				delete(want, id)
			}
		default:
			if n == 97 { // as a kill leaves them
				s.wmu.Lock()
				for s.saving {
					s.saved.Wait()
				}
				copied := t.TempDir()
				must(t, os.CopyFS(copied, os.DirFS(dir)))
				s.wmu.Unlock()
				dir = copied
			}
			must(t, s.Close())
			s = openAs(t, dir, metric, inBytes)
		}
		wrapped = wrapped || s.next < math.MaxInt32/2
		if all := s.lists[field{}]; len(all) > 0 && all[0] < 0 {
			t.Fatalf("a document has label %d", all[0])
		}
		if s.head.Log > 1 {
			saves++
		}
		where := maps.Clone(randomDoc(r, 1).Fields)
		compare(t, s, want, randomVector(r), []int{1, 10, 1000}[r.IntN(3)], where)
	}
	compare(t, s, want, randomVector(r), 10, nil)
	if saves == 0 || large <= putRows || !wrapped {
		t.Errorf("precondition: %d steps with a save, a Put of %d documents, labels wrapped %v", saves, large, wrapped)
	}
	must(t, s.index.Check())
	must(t, s.Close())
	if files, err := os.ReadDir(dir); err != nil || len(files) != 3 {
		t.Errorf("the directory holds %v, %v; want lock, save and a log", files, err)
	}
}

// A search beside Puts that replace documents, one or all, some with the vector they
// have, finds each document exactly once: never both versions and never none. That
// holds where it scores all documents, a filter's, and through the graph.
// Others come and go meanwhile.
func TestReplaceBesideSearches(t *testing.T) {
	fewer(t, 100)
	const n = 400
	s, graph := open(t, t.TempDir(), hnsw.Cosine), open(t, t.TempDir(), hnsw.Cosine)
	graph.SetEf(20)              // above 320 documents a search goes through the graph
	s.next = math.MaxInt32 - 700 // the labels wrap around amid the searches
	r := rand.New(rand.NewPCG(2, 2))
	docs := make([]Doc, n)
	for i := range docs {
		docs[i] = Doc{ID: fmt.Sprint(i), Fields: map[string]string{"all": "", "half": fmt.Sprint(i % 2)}, Vector: randomVector(r)}
	}
	must(t, errors.Join(s.Put(docs...), graph.Put(docs...)))
	var stop atomic.Bool
	var wg sync.WaitGroup
	search := func(name string, want, among int, f func(d Doc) ([]Hit, error)) {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(3, uint64(want)))
			for searches := 0; !stop.Load() || searches < 10; searches++ {
				d := docs[r.IntN(among)]
				hits, err := f(d)
				hits = slices.DeleteFunc(hits, func(h Hit) bool { return h.ID == "other" })
				ids := map[string]bool{}
				for _, h := range hits {
					ids[h.ID] = true
				}
				if err != nil || len(hits) != want || len(ids) != want || !ids[d.ID] && name != "filter" {
					t.Errorf("%s: %d hits with %d IDs, %v; want %d with %s", name, len(hits), len(ids), err, want, d.ID)
					return
				}
			}
		})
	}
	search("all", n, n, func(d Doc) ([]Hit, error) { return s.Search(d.Vector, 2*n, nil) })
	search("filter", n/2, n, func(d Doc) ([]Hit, error) {
		return s.Search(d.Vector, 2*n, map[string]string{"half": "1", "all": ""})
	})
	for range 2 {
		search("graph", 2, 3, func(d Doc) ([]Hit, error) { return graph.Search(d.Vector, 2, nil) })
	}
	for i := range 400 {
		must(t, graph.Put(docs[i%3]))
		d := docs[r.IntN(n)]
		if i%2 == 0 {
			d.Vector = randomVector(r)
		}
		must(t, errors.Join(s.Put(d), s.Put(Doc{ID: "other", Fields: map[string]string{"all": ""}, Vector: d.Vector})))
		must(t, s.Delete("other"))
		if i%40 == 0 {
			must(t, errors.Join(s.Put(docs...), graph.Put(docs...)))
		}
	}
	stop.Store(true)
	wg.Wait()
	if s.next > math.MaxInt32/2 {
		t.Error("precondition: the labels did not wrap around")
	}
}

// The loop over All may write and search. It leaves out what is gone when it
// gets there.
func TestAllWhileWriting(t *testing.T) {
	s := open(t, t.TempDir(), hnsw.Cosine)
	r := rand.New(rand.NewPCG(4, 4))
	for i := range 100 {
		must(t, s.Put(Doc{ID: fmt.Sprint(i), Fields: map[string]string{"customer": []string{"b", ""}[i%2]}, Vector: randomVector(r)}))
	}
	done := make(chan bool)
	go func() {
		defer close(done)
		n := 0
		for d := range s.All(map[string]string{"customer": ""}) {
			if n == 0 { // after this neither of the two matches
				if d.ID == "97" || d.ID == "99" {
					t.Errorf("the first document is %s", d.ID)
				}
				must(t, s.Delete("97"))
				must(t, s.Put(Doc{ID: "99", Vector: d.Vector})) // without the field
			}
			n++
			must(t, s.Delete(d.ID))
			must(t, s.Put(Doc{ID: "new " + d.ID, Fields: d.Fields, Vector: d.Vector}))
			if _, err := s.Search(d.Vector, 3, nil); err != nil {
				t.Error(err)
			}
		}
		if n != 48 || s.Len() != 99 {
			t.Errorf("the loop saw %d documents, and %d are left; want 48 and 99", n, s.Len())
		}
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the loop is stuck")
	}
}

// What the caller does with its slices and maps after a Put, and with those of
// Get, All and Search, does not change the store.
func TestCopies(t *testing.T) {
	s := open(t, t.TempDir(), hnsw.Cosine)
	want := Doc{ID: "a", Text: "t", Fields: map[string]string{"f": "1"}, Vector: []float32{1, 2, 3, 4, 5, 6, 7, 8}}
	spoil := func(fields map[string]string, v []float32) {
		fields["f"], fields["g"] = "2", "3"
		clear(v)
	}
	d := Doc{ID: "a", Text: "t", Fields: maps.Clone(want.Fields), Vector: slices.Clone(want.Vector)}
	must(t, s.Put(d))
	spoil(d.Fields, d.Vector)
	got, _ := s.Get("a")
	spoil(got.Fields, got.Vector)
	for d := range s.All(nil) {
		spoil(d.Fields, d.Vector)
	}
	hits, err := s.Search(want.Vector, 1, nil)
	must(t, err)
	spoil(hits[0].Fields, nil)
	compare(t, s, map[string]Doc{"a": want}, want.Vector, 1, map[string]string{"f": "1"})
}

// A search refuses a query by each of the two ways that it goes, over the graph too.
func TestSearchRefusesOverTheGraph(t *testing.T) {
	s := open(t, t.TempDir(), hnsw.L2)
	s.SetEf(1) // or a store of so few documents would score all
	docs := make([]Doc, 40)
	for i := range docs {
		docs[i] = Doc{ID: fmt.Sprint(i), Vector: slices.Repeat([]float32{float32(i)}, dim)}
	}
	must(t, s.Put(docs...))
	if hits, err := s.Search(slices.Repeat([]float32{float32(math.NaN())}, dim), 1, nil); err == nil {
		t.Errorf("a query of NaN returns %v and no error", hits)
	}
	must(t, s.Close())
}

// What the store does not take is an error that says what is wrong, and
// changes nothing.
func TestRefuses(t *testing.T) {
	good := []float32{1, 2, 3, 4, 5, 6, 7, 8}
	with := func(x float32) []float32 { return append([]float32{x}, good[1:]...) }
	for metric := range hnsw.Cosine + 1 {
		dir := t.TempDir()
		s := open(t, dir, metric)
		must(t, s.Put(Doc{ID: "a", Vector: good}))
		must(t, s.Put())
		must(t, s.Delete())
		must(t, s.Delete("", "b"))
		for want, v := range map[[2]string][]float32{ // what the errors of Put and of Search say
			{"7 values", "7 values"}: good[1:], {"0 values", "0 values"}: nil, {"16 values", "16 values"}: append(good, good...),
			{"a NaN", "NaN as value 0"}: with(float32(math.NaN())), {"infinite", "-Inf as value 0"}: with(float32(math.Inf(-1))),
			{"length above", "at most 1e18"}: with(1e19), {"zeros", "length 0"}: make([]float32, dim),
		} {
			err := s.Put(Doc{ID: "b", Vector: good}, Doc{ID: "c", Vector: v})
			_, qerr := s.Search(v, 1, nil)
			if want[0] == "zeros" && metric != hnsw.Cosine {
				must(t, errors.Join(err, qerr, s.Delete("b", "c")))
				continue
			}
			for i, err := range []error{err, qerr} {
				if err == nil || !strings.Contains(err.Error(), want[i]) || errors.Is(err, os.ErrClosed) {
					t.Errorf("metric %d: %v, want an error with %q", metric, err, want[i])
				}
			}
			if err != nil && !strings.Contains(err.Error(), `"c"`) {
				t.Errorf("%v does not name the document", err)
			}
		}
		_, kerr := s.Search(good, 0, nil)
		_, again := Open(dir, dim, metric)
		compare(t, s, map[string]Doc{"a": {ID: "a", Vector: good}}, good, 10, nil)
		must(t, s.Close())
		_, otherDim := Open(dir, dim+1, metric)
		_, otherMetric := Open(dir, dim, (metric+1)%3)
		_, noMetric := Open(dir, dim, 3)
		_, noDim := Open(dir, 0, metric)
		t.Chdir(t.TempDir())
		_, noDir := Open("", dim, metric)
		s = open(t, dir, metric)
		for want, err := range map[string]error{
			"no ID": s.Put(Doc{Vector: good}), "twice": s.Put(Doc{ID: "b", Vector: good}, Doc{ID: "b", Vector: good}),
			"0 documents": kerr, "open already": again, "opened for 9": otherDim, "was opened for 8 by": otherMetric, "metric 3": noMetric, "0 values": noDim,
			"empty path": noDir,
		} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("metric %d: %v, want an error with %q", metric, err, want)
			}
		}
		compare(t, s, map[string]Doc{"a": {ID: "a", Vector: good}}, good, 10, nil)
	}
}

// Each of Open and OpenBytes refuses the other's store, names the function that opens
// it, and changes nothing.
func TestOtherKind(t *testing.T) {
	for _, inBytes := range []bool{false, true} {
		dir := t.TempDir()
		s := openAs(t, dir, hnsw.L2, inBytes)
		want := map[string]Doc{"a": {ID: "a", Vector: randomVector(rand.New(rand.NewPCG(1, 1)))}}
		must(t, s.Put(want["a"]))
		must(t, s.Close())
		other, by := OpenBytes, "float32: open it with Open"
		if inBytes {
			other, by = Open, "one byte a value: open it with OpenBytes"
		}
		if _, err := other(dir, dim, hnsw.L2); err == nil || !strings.HasSuffix(err.Error(), by) {
			t.Errorf("bytes %v: %v, want an error that ends in %q", inBytes, err, by)
		}
		compare(t, openAs(t, dir, hnsw.L2, inBytes), want, want["a"].Vector, 1, nil)
	}
	if _, err := OpenBytes(t.TempDir(), 1<<20, hnsw.L2); err == nil {
		t.Error("OpenBytes takes vectors of 1,048,576 values")
	}
}

// After Close every method returns an error or nothing.
func TestClosed(t *testing.T) {
	s := open(t, t.TempDir(), hnsw.Cosine)
	d := randomDoc(rand.New(rand.NewPCG(5, 5)), 1)
	must(t, s.Put(d))
	must(t, s.Close())
	must(t, s.Close())
	_, err := s.Search(d.Vector, 1, nil)
	for name, err := range map[string]error{"Put": s.Put(d), "Delete": s.Delete(d.ID), "Search": err} {
		if !errors.Is(err, os.ErrClosed) {
			t.Errorf("%s: %v, want os.ErrClosed", name, err)
		}
	}
	for range s.All(nil) {
		t.Error("All yields a document")
	}
	if _, ok := s.Get(d.ID); ok || s.Len() != 0 {
		t.Errorf("Get returns %v, Len %d", ok, s.Len())
	}
	s.SetEf(10)
}

// On 4,000 documents a search without a filter and one with a filter that
// takes most of them find at least 0.99 of the ten nearest, also after a third
// was replaced and a tenth deleted. With the smallest ef they do not, and SetEf(0)
// and SetEf(-1) bring the default back.
func TestRecall(t *testing.T) {
	s := open(t, t.TempDir(), hnsw.Cosine)
	r := rand.New(rand.NewPCG(6, 6))
	docs := make([]Doc, 4000)
	fill := func(docs []Doc) {
		for i := range docs {
			docs[i] = Doc{ID: fmt.Sprint(r.Uint64()), Fields: map[string]string{"most": fmt.Sprint(r.IntN(10) > 0)}, Vector: randomVector(r)}
		}
		must(t, s.Put(docs...))
	}
	recall := func(where map[string]string) float64 {
		found, all := 0, slices.Collect(s.All(where))
		for range 100 {
			q := randomVector(r)
			var scores []float64
			for _, d := range all {
				scores = append(scores, score(hnsw.Cosine, q, d.Vector))
			}
			slices.Sort(scores)
			hits, err := s.Search(q, 10, where)
			must(t, err)
			for _, h := range hits {
				if h.Score >= scores[len(scores)-10] {
					found++
				}
			}
		}
		return float64(found) / 1000
	}
	fill(docs)
	for _, ef := range []int{0, -1, 0} {
		for _, where := range []map[string]string{nil, {"most": "true"}} {
			if got := recall(where); got < 0.99 {
				t.Errorf("where %v: recall %v", where, got)
			}
		}
		var old []string
		for _, d := range docs[:1500] {
			old = append(old, d.ID)
		}
		must(t, s.Delete(old...))
		fill(docs[:1100])
		s.SetEf(1)
		if got := recall(nil); got >= 0.99 {
			t.Errorf("precondition: recall %v at the smallest ef", got)
		}
		s.SetEf(ef)
	}
}

// A store that v0.11.1 wrote, in whose graph pruning cut documents off, finds
// each of them once it is open, and still does after it was saved and opened
// again. v0.11.1 missed 66 of the 1,100 in the same searches
// (bench-results/ann/ring/oldstore made it).
func TestOpenFindsLostDocuments(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"save", "log.2"} {
		f, err := os.Open(filepath.Join("testdata", "v0.11.1", name+".gz"))
		must(t, err)
		z, err := gzip.NewReader(f)
		must(t, err)
		b, err := io.ReadAll(z)
		must(t, errors.Join(err, f.Close(), os.WriteFile(filepath.Join(dir, name), b, 0o600)))
	}
	for _, when := range []string{"opened", "saved and opened again"} {
		s, err := Open(dir, 24, hnsw.L2)
		must(t, err)
		s.SetEf(64) // below 1,100/16, or a search would score all documents
		n := 0
		for d := range s.All(nil) {
			n++
			if hits, err := s.Search(d.Vector, 1, nil); err != nil || len(hits) != 1 || hits[0].ID != d.ID {
				t.Errorf("%s: a search for %q finds %v, %v", when, d.ID, hits, err)
			}
		}
		if n != 1100 {
			t.Fatalf("%s: %d documents", when, n)
		}
		for i := range 12 { // more than a hundredth, so that Close saves
			d, _ := s.Get(fmt.Sprint("doc ", i))
			must(t, s.Put(d))
		}
		must(t, s.Close())
	}
}

// without takes the labels out of a list and leaves the others as they were.
func TestWithout(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 4))
	for range 2000 {
		var list, labels, want []int32
		for l := range int32(1 + r.IntN(40)) {
			if l == 0 || r.IntN(3) == 0 {
				labels = append(labels, l*3)
			} else {
				want = append(want, l*3)
			}
			list = append(list, l*3)
		}
		r.Shuffle(len(labels), func(i, j int) { labels[i], labels[j] = labels[j], labels[i] })
		if got := without(list, slices.Clone(labels)); !slices.Equal(got, want) {
			t.Fatalf("%v taken out leave %v, want %v", labels, got, want)
		}
	}
}

// A store that is put again as a whole does not get slots for its documents a second
// time, which its files would hold: a repair frees those of the old ones, also once the
// store has been opened again.
func TestPutAgainTakesNoSlots(t *testing.T) {
	const n = 2000
	dir := t.TempDir()
	s := open(t, dir, hnsw.L2)
	r := rand.New(rand.NewPCG(10, 10))
	docs := make([]Doc, n+n/2)
	for i := range docs {
		docs[i] = Doc{ID: fmt.Sprint(i), Vector: randomVector(r)}
	}
	must(t, s.Put(docs[:n]...))
	for range 3 {
		must(t, s.Put(docs[:n]...))
	}
	if c := s.index.Cap(); c > n+n/4 {
		t.Errorf("%d documents have %d slots", n, c)
	}
	must(t, s.Put(docs...))
	if c := s.index.Cap(); s.Len() != len(docs) || c > len(docs)+len(docs)/4 {
		t.Errorf("%d documents have %d slots", s.Len(), c)
	}
	must(t, s.Close())
	s = open(t, dir, hnsw.L2)
	for i := range docs { // with new vectors, or they would be copies
		docs[i].Vector = randomVector(r)
	}
	for docs := range slices.Chunk(docs, 10) {
		must(t, s.Put(docs...))
	}
	// A tenth of the rows are deleted when a repair begins, and more come until it ends.
	if c := s.index.Cap(); c > len(docs)+len(docs)/3 {
		t.Errorf("%d documents have %d slots after Open", s.Len(), c)
	}
}
