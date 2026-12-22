package hnsw

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// hashSearches are the six settings of TestFirstVersionHashes.
var hashSearches = []struct {
	ef   int
	skip func(int32) bool
}{{10, nil}, {50, nil}, {100, nil}, {400, nil}, {100, oddIDs}, {10, func(id int32) bool { return id%100 != 0 }}}

// cosineIndexes returns the index that Build makes of data by cosine and
// the one that a Mutable's inserts of its rows in order make.
func cosineIndexes(t *testing.T, data []float32, dim int, cfg Config) (*Index, *Mutable) {
	t.Helper()
	cfg.Metric = Cosine
	ix, err := Build(data, dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutable(dim, len(data)/dim, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range len(data) / dim {
		if err := m.Insert(int32(i), data[i*dim:(i+1)*dim]); err != nil {
			t.Fatal(err)
		}
	}
	return ix, m
}

// Multiplying a row by a power of two changes no bit of its cosines, so the
// rows and queries of TestFirstVersionHashes, each multiplied by one from
// 2^-7 to 2^7, give by cosine the graph that test pins by inner product,
// link for link, and its hits to the bit in the six settings.
func TestCosineEqualsInnerProductOfUnitRows(t *testing.T) {
	ip, _, _ := hashGraph(t)
	unit := hashVectors(hashRows+hashQueries, hashDim)
	all := slices.Clone(unit)
	r := rand.New(rand.NewPCG(15, 15))
	for i := 0; i < len(all); i += hashDim {
		s := float32(math.Ldexp(1, r.IntN(15)-7))
		for j := range hashDim {
			all[i+j] *= s
		}
	}
	ix, m := cosineIndexes(t, all[:hashRows*hashDim], hashDim, Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
	for name, x := range map[string]*Index{"Build": ix, "Mutable": m.x} {
		if !slices.Equal(x.links0, ip.links0) || !slices.Equal(x.upper, ip.upper) || x.entry != ip.entry {
			t.Errorf("%s: the graph is not the inner product's over the unit rows", name)
		}
	}
	for i := range hashQueries {
		at := (hashRows + i) * hashDim
		q, u := all[at:at+hashDim], unit[at:at+hashDim]
		for _, s := range hashSearches {
			want := ip.Search(u, s.ef, s.ef, s.skip)
			if got := ix.Search(q, s.ef, s.ef, s.skip); !sameBits(got, want) {
				t.Fatalf("query %d, ef %d: %v, want %v", i, s.ef, got, want)
			}
			if got := m.Search(q, s.ef, s.ef, s.skip); !sameBits(got, want) {
				t.Fatalf("query %d, ef %d: Mutable %v, want %v", i, s.ef, got, want)
			}
		}
	}
}

// TestCosineHashes pins a Cosine graph over 2,000 of l2HashRows, whose
// inverse lengths are rounded, as TestL2Hashes pins an L2 graph: one SHA-256 of
// WriteAligned's file, vecindex-hnsw-4, the Mutable's, vecindex-mutable-2,
// and the hits of the 100 queries in the six settings, which Build's index
// and the Mutable share. The value was taken with the code that added
// Cosine (D035) and holds with vec's kernels in AVX2 assembly and in Go and
// on arm64; it is never updated to let a change pass.
func TestCosineHashes(t *testing.T) {
	all := l2HashRows()
	ix, m := cosineIndexes(t, all[:2000*hashDim], hashDim, Config{M: 16, EfConstruction: 64, Seed: 1, Workers: 1})
	h := sha256.New()
	if _, err := ix.WriteAligned(h); err != nil {
		t.Fatal(err)
	}
	h.Write(saveMutable(t, m))
	for _, s := range hashSearches {
		for i := range hashQueries {
			q := all[(hashRows+i)*hashDim:][:hashDim]
			hits := ix.Search(q, s.ef, s.ef, s.skip)
			if got := m.Search(q, s.ef, s.ef, s.skip); !sameBits(got, hits) {
				t.Fatalf("query %d, ef %d: Mutable %v, Build %v", i, s.ef, got, hits)
			}
			for _, hit := range hits {
				binary.Write(h, binary.LittleEndian, hit)
			}
		}
	}
	if got, want := hex.EncodeToString(h.Sum(nil)), "7ef1607f406a78ba4c2aa65e7fb4fd3373109f94839c4f0d256aa92fb8636d5d"; got != want {
		t.Errorf("sha256 %s, want %s", got, want)
	}
}

// Each hit's score is the cosine in float64 within float32's precision, on
// rows and queries of lengths from 0.01 to 100 and at the ends of the range
// that Cosine takes.
func TestCosineScores(t *testing.T) {
	const n, nq, dim = 500, 20, 24
	all := spread(16, n+nq, dim, 0.01, 100)
	for i, s := range []float32{1e-16, 1e16} { // lengths 1e-18 to 1e-14 and 1e14 to 1e18
		for j := range dim {
			all[i*dim+j] *= s
		}
	}
	data := all[:n*dim]
	ix, err := Build(data, dim, Config{M: 8, EfConstruction: 32, Seed: 1, Metric: Cosine})
	if err != nil {
		t.Fatal(err)
	}
	for i := range nq {
		q := all[(n+i)*dim:][:dim]
		for _, h := range ix.SearchFiltered(q, n, 1, allIDs(n)) {
			row := ix.vec(h.ID)
			want := vec.Dot(q, row) / math.Sqrt(vec.Dot(q, q)*vec.Dot(row, row))
			if math.Abs(h.Score-want) > 5e-7 {
				t.Fatalf("query %d, row %d: score %v, cosine %v", i, h.ID, h.Score, want)
			}
		}
	}
}

// A row of a length that Cosine does not take is an error that names the
// row and the length, in Build, View, ReadMutable and Insert.
func TestCosineRefusesLengths(t *testing.T) {
	const n, dim = 60, 4
	cfg := Config{M: 4, EfConstruction: 16, Seed: 1, Metric: Cosine}
	good := spread(17, n, dim, 0.01, 100)
	ix, m := cosineIndexes(t, good, dim, cfg)
	_, aligned4 := viewOf(t, ix, good, dim)
	saved := saveMutable(t, m)
	rowsAt := len(saved) - 4 - n - 4*n - 4*n*dim // the rows, labels, marks and CRC-32 end the file
	for _, c := range []struct {
		v    float32 // the row is v, 0, 0, 0
		want string
	}{{0, "has length 0,"}, {5e-19, "has length 5"}, {1 << 61, "has length 2.3"}} {
		bad := slices.Clone(good)
		copy(bad[7*dim:], []float32{c.v, 0, 0, 0})
		check := func(name, row string, err error) {
			if err == nil || !strings.Contains(err.Error(), row+" "+c.want) {
				t.Errorf("%s, a row of length %v: %v", name, c.v, err)
			}
		}
		_, err := Build(bad, dim, cfg)
		check("Build", "row 7", err)
		binary.LittleEndian.PutUint64(aligned4[len(alignedMagic4)+headerLen:], uint64(rowsCRC(bad)))
		_, err = View(aligned4, bad, dim)
		check("View", "row 7", err)
		b := slices.Clone(saved)
		binary.LittleEndian.PutUint32(b[rowsAt+4*7*dim:], math.Float32bits(c.v))
		clear(b[rowsAt+4*7*dim+4 : rowsAt+4*8*dim])
		_, err = ReadMutable(bytes.NewReader(withCRC(b)), 1)
		check("ReadMutable", "row 7", err)
		empty, err := NewMutable(dim, 1, cfg)
		if err != nil {
			t.Fatal(err)
		}
		check("Insert", "label 7", empty.Insert(7, bad[7*dim:8*dim]))
	}
}

// An insert that is refused for its row changes nothing: the label can be
// inserted with another row, and the index then saves the file of one that
// never saw the refused rows. That holds with a slot unused, with a slot
// freed, and with none left, where an insert that is taken repairs first.
func TestCosineRefusedInsertChangesNothing(t *testing.T) {
	const n, dim = 40, 4
	rows := spread(18, n+20, dim, 0.01, 100)
	nan := float32(math.NaN())
	run := func(refuse bool) []byte {
		m, err := NewMutable(dim, n, Config{M: 4, EfConstruction: 16, Seed: 1, Metric: Cosine})
		if err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		for i := range n + 20 {
			if i == n { // full: the next insert repairs, and those after it take freed slots
				for l := range int32(20) {
					if err := m.Delete(l); err != nil {
						t.Fatal(err)
					}
				}
			}
			if refuse {
				before := saveMutable(t, m)
				for _, bad := range [][]float32{{0, 0, 0, 0}, {0, 5e-19, 0, 0}, {2e18, 0, 0, 0}, {1, nan, 0, 0}, {1}} {
					if err := m.Insert(int32(i), bad); err == nil {
						t.Fatalf("label %d: the row %v was taken", i, bad)
					}
				}
				if !bytes.Equal(saveMutable(t, m), before) {
					t.Fatalf("label %d: the refused rows changed the index", i)
				}
			}
			if err := m.Insert(int32(i), rows[i*dim:(i+1)*dim]); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
		return saveMutable(t, m)
	}
	if !bytes.Equal(run(true), run(false)) {
		t.Error("the index that refused rows saves another file than one that never saw them")
	}
}

// A query with no direction, of zeros or with a NaN or infinite value,
// returns hits scored NaN from every search, as an inner-product index does
// for a NaN, and a query is scaled without an allocation or a change to it.
func TestCosineQueryWithoutDirection(t *testing.T) {
	const n, dim = 2000, 8
	ix, m := cosineIndexes(t, spread(19, n, dim, 0.01, 100), dim, Config{M: 8, EfConstruction: 32, Seed: 1})
	m.SetRepairShare(0)
	for l := int32(0); l < n; l += 5 {
		if err := m.Delete(l); err != nil {
			t.Fatal(err)
		}
	}
	few, many := []int32{1, 2, 3, 4, 6}, make([]int32, 0, n) // below and above the filtered search's limit
	for i := range int32(n) {
		if i%5 != 0 && i%7 != 0 {
			many = append(many, i)
		}
	}
	for name, v := range map[string]float32{"zeros": 0, "NaN": float32(math.NaN()), "+Inf": float32(math.Inf(1))} {
		q := make([]float32, dim)
		q[3] = v
		if v != 0 {
			q[0] = 1
		}
		for search, hits := range map[string][]vec.Hit{
			"Search":                                ix.Search(q, 5, 40, nil),
			"Search with a skip function":           ix.Search(q, 5, 40, oddIDs),
			"SearchFiltered by a scan":              ix.SearchFiltered(q, 5, 40, few),
			"SearchFiltered by the graph":           ix.SearchFiltered(q, 5, 40, many),
			"Mutable.Search":                        m.Search(q, 5, 40, nil),
			"Mutable.SearchFiltered by a scan":      m.SearchFiltered(q, 5, 40, few),
			"Mutable.SearchFiltered by the graph":   m.SearchFiltered(q, 5, 40, many),
			"Mutable.Search with ef over the slots": m.Search(q, 5, 2*n, oddIDs),
		} {
			if len(hits) != 5 || slices.ContainsFunc(hits, func(h vec.Hit) bool { return !math.IsNaN(h.Score) }) {
				t.Errorf("%s for a query with %s: %v, want 5 hits scored NaN", search, name, hits)
			}
		}
	}
	s, q := ix.newSearcher(), []float32{3, 0, 0, 0, 0, 0, 4, 0}
	if a := testing.AllocsPerRun(10, func() { ix.unit(s, q) }); a != 0 {
		t.Errorf("scaling a query allocated %v times a search", a)
	}
	if fmt.Sprint(q, s.q) != "[3 0 0 0 0 0 4 0] [0.6 0 0 0 0 0 0.8 0]" {
		t.Errorf("the query is %v, its scaled copy %v", q, s.q)
	}
}
