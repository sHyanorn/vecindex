package ann

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sHyanorn/vecindex/hnsw"
)

// shifted breaks an adapter on purpose: its IDs are one too high.
type shifted struct{ Searcher }

func (s shifted) Search(q []float32, k, ef int, out []int32) []int32 {
	out = s.Searcher.Search(q, k, ef, out)
	for i := range out {
		out[i]++
	}
	return out
}

// exactTop10 returns the number of queries whose 10 returned IDs are not
// the true top 10 in order.
func exactTop10(s Searcher, train, test Matrix[float32], ef int) int {
	tids, _ := Truth(train, test, 10, 2)
	bad := 0
	for i := range test.Rows {
		if !slices.Equal(s.Search(test.Row(i), 10, ef, nil), tids.Row(i)) {
			bad++
		}
	}
	return bad
}

// TestAdaptersExact: with ef at least the row count each Go adapter, built,
// written and read back, returns the exact top 10, and an adapter whose IDs
// are shifted by one does not.
func TestAdaptersExact(t *testing.T) {
	train, test := split(Synth(2050, 32, 11), 2000)
	for _, impl := range []string{Vecindex, Coder} {
		path := filepath.Join(t.TempDir(), impl)
		if _, err := Build(impl, train, 16, 100, path); err != nil {
			t.Fatal(err)
		}
		s, err := Load(impl, train, path)
		if err != nil {
			t.Fatal(err)
		}
		if bad := exactTop10(s, train, test, 2000); bad != 0 {
			t.Errorf("%s: %d of %d queries not the exact top 10", impl, bad, test.Rows)
		}
		if bad := exactTop10(shifted{s}, train, test, 2000); bad != test.Rows {
			t.Errorf("%s shifted by one: %d of %d queries caught", impl, bad, test.Rows)
		}
	}
}

// TestVecindexBuildReproducible: two builds write one file; a build with
// another seed writes another, so the comparison can fail.
func TestVecindexBuildReproducible(t *testing.T) {
	train, _ := split(Synth(3000, 16, 4), 3000)
	dir := t.TempDir()
	a, err := Build(Vecindex, train, 16, 200, filepath.Join(dir, "a"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build(Vecindex, train, 16, 200, filepath.Join(dir, "b"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Errorf("two builds: %s and %s", a, b)
	}
	ix, err := hnsw.Build(train.Data, train.Cols, hnsw.Config{M: 16, EfConstruction: 200, Seed: 2, Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	ix.WriteTo(&buf)
	if sha256Hex(buf.Bytes()) == a {
		t.Error("seed 2 wrote the file of seed 1")
	}
	if got, _ := FileSHA256(filepath.Join(dir, "a")); got != a {
		t.Errorf("Build returned %s, the file hashes to %s", a, got)
	}
}

func TestLoadChecksRows(t *testing.T) {
	train, _ := split(Synth(300, 8, 4), 300)
	path := filepath.Join(t.TempDir(), "g")
	if _, err := Build(Coder, train, 8, 50, path); err != nil {
		t.Fatal(err)
	}
	fewer, _ := split(train, 299)
	if _, err := Load(Coder, fewer, path); err == nil {
		t.Error("coder-hnsw graph of 300 nodes loaded for 299 rows")
	}
}
