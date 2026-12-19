package ann

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestSynthIsTheHashTestRoute ties Synth to vecindex's hnsw/hash_test.go:
// seed 1 gives its input vectors, whose SHA-256 that test pins.
func TestSynthIsTheHashTestRoute(t *testing.T) {
	m := Synth(5100, 50, 1)
	var b []byte
	for _, v := range m.Data {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v))
	}
	s := sha256.Sum256(b)
	if got, want := hex.EncodeToString(s[:]), "3b5de973ea5f92633aa91dfc63c8316571e7b2ec9aab04b1ffc6bc65352f98e6"; got != want {
		t.Fatalf("sha256 %s, want %s", got, want)
	}
	if err := CheckUnit(m); err != nil {
		t.Fatal(err)
	}
}

func split(m Matrix[float32], n int) (Matrix[float32], Matrix[float32]) {
	return Matrix[float32]{Rows: n, Cols: m.Cols, Data: m.Data[:n*m.Cols]},
		Matrix[float32]{Rows: m.Rows - n, Cols: m.Cols, Data: m.Data[n*m.Cols:]}
}

// sortTruth is the definition: every distance, sorted, ties to the lower ID.
func sortTruth(train Matrix[float32], q []float32, k int, dist func(a, b []float32) float64) []neighbor {
	all := make([]neighbor, train.Rows)
	for r := range all {
		all[r] = neighbor{dist(q, train.Row(r)), int32(r)}
	}
	slices.SortFunc(all, func(a, b neighbor) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.id, b.id)) })
	return all[:k]
}

func TestTruthEqualsSort(t *testing.T) {
	for _, space := range []Space{Angular, Euclidean} {
		m := Synth(820, 24, 5)
		if space.Name == Euclidean.Name {
			m = Uniform(820, 24, 5)
		}
		// Rows 3 and 7 copy row 1 and query 0 copies row 1: three exact ties.
		copy(m.Row(3), m.Row(1))
		copy(m.Row(7), m.Row(1))
		train, test := split(m, 800)
		copy(test.Row(0), train.Row(1))
		for _, workers := range []int{1, 3} {
			ids, ds := Truth(train, test, 15, workers, space.Dist)
			for i := range test.Rows {
				for j, w := range sortTruth(train, test.Row(i), 15, space.Dist) {
					if ids.Row(i)[j] != w.id || ds.Row(i)[j] != w.d {
						t.Fatalf("%s, workers %d, query %d, rank %d: (%d, %v), want (%d, %v)", space.Name, workers, i, j, ids.Row(i)[j], ds.Row(i)[j], w.id, w.d)
					}
				}
			}
			if got := ids.Row(0)[:3]; !slices.Equal(got, []int32{1, 3, 7}) {
				t.Errorf("%s: tied rows ranked %v, want [1 3 7]", space.Name, got)
			}
		}
	}
}

// L2Dist is the Euclidean distance: within float64 rounding of the exact
// one, 0 for equal rows, and the same both ways.
func TestL2Dist(t *testing.T) {
	m := Uniform(200, 37, 3)
	for i := 0; i+1 < m.Rows; i += 2 {
		a, b := m.Row(i), m.Row(i+1)
		exact := new(big.Float).SetPrec(2000)
		for j := range a {
			d := new(big.Float).SetPrec(2000).Sub(big.NewFloat(float64(a[j])), big.NewFloat(float64(b[j])))
			exact.Add(exact, d.Mul(d, d))
		}
		want, _ := exact.Sqrt(exact).Float64()
		if got := L2Dist(a, b); math.Abs(got-want) > 1e-14*want || got != L2Dist(b, a) || L2Dist(a, a) != 0 {
			t.Fatalf("rows %d and %d: %v, %v the other way, want %v", i, i+1, got, L2Dist(b, a), want)
		}
	}
}

// A dataset directory names its space in its file space; without one it is
// angular. Each space checks rows its own way.
func TestSpaces(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		file string // "" for none
		want string
	}{{"", "angular"}, {"angular\n", "angular"}, {"euclidean\n", "euclidean"}, {"l2\n", ""}} {
		if c.file != "" {
			if err := os.WriteFile(filepath.Join(dir, "space"), []byte(c.file), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		s, err := ReadSpace(dir)
		if c.want == "" && err == nil || c.want != "" && (err != nil || s.Name != c.want) {
			t.Errorf("space file %q: %q, %v; want %q", c.file, s.Name, err, c.want)
		}
	}
	m := Uniform(10, 8, 1)
	if Euclidean.Check(m) != nil || Angular.Check(m) == nil {
		t.Error("rows of uniform values: euclidean refused them or angular took them")
	}
	m.Row(6)[3] = float32(math.Inf(-1))
	if err := Euclidean.Check(m); err == nil || !strings.Contains(err.Error(), "row 6, column 3") {
		t.Errorf("an infinite value: %v", err)
	}
}

// TestCheckUnit: rows a converter left unscaled are refused.
func TestCheckUnit(t *testing.T) {
	m := Synth(10, 8, 1)
	if err := CheckUnit(m); err != nil {
		t.Fatal(err)
	}
	for j := range m.Row(4) {
		m.Row(4)[j] *= 1.001
	}
	if err := CheckUnit(m); err == nil {
		t.Fatal("a row of norm 1.001 passed")
	}
}
