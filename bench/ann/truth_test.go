package ann

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"slices"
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
func sortTruth(train Matrix[float32], q []float32, k int) []neighbor {
	all := make([]neighbor, train.Rows)
	for r := range all {
		all[r] = neighbor{Dist(q, train.Row(r)), int32(r)}
	}
	slices.SortFunc(all, func(a, b neighbor) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.id, b.id)) })
	return all[:k]
}

func TestTruthEqualsSort(t *testing.T) {
	m := Synth(820, 24, 5)
	// Rows 3 and 7 copy row 1 and query 0 copies row 1: three exact ties.
	copy(m.Row(3), m.Row(1))
	copy(m.Row(7), m.Row(1))
	train, test := split(m, 800)
	copy(test.Row(0), train.Row(1))
	for _, workers := range []int{1, 3} {
		ids, ds := Truth(train, test, 15, workers)
		for i := range test.Rows {
			for j, w := range sortTruth(train, test.Row(i), 15) {
				if ids.Row(i)[j] != w.id || ds.Row(i)[j] != w.d {
					t.Fatalf("workers %d, query %d, rank %d: (%d, %v), want (%d, %v)", workers, i, j, ids.Row(i)[j], ds.Row(i)[j], w.id, w.d)
				}
			}
		}
		if got := ids.Row(0)[:3]; !slices.Equal(got, []int32{1, 3, 7}) {
			t.Errorf("tied rows ranked %v, want [1 3 7]", got)
		}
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
