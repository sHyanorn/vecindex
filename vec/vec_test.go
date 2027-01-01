package vec

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTopKMatchesSort(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for trial := range 200 {
		rows, dim := 1+r.IntN(60), 1+r.IntN(8)
		data := make([]float32, rows*dim)
		for i := range data {
			data[i] = float32(r.IntN(5) - 2) // small integers make ties common
		}
		m, err := NewMatrix(dim, data)
		if err != nil {
			t.Fatal(err)
		}
		q := data[:dim]
		skip := func(id int32) bool { return id%7 == 3 }
		var all []Hit
		for id := int32(1); int(id) < rows; id++ {
			if !skip(id) {
				all = append(all, Hit{id, Dot(q, m.Row(id))})
			}
		}
		slices.SortFunc(all, func(a, b Hit) int {
			if Better(a, b) {
				return -1
			}
			return 1
		})
		k := r.IntN(rows + 2)
		want := all[:min(k, len(all))]
		if got := m.TopK(q, k, skip); len(got)+len(want) > 0 && !slices.Equal(got, want) {
			t.Fatalf("trial %d k=%d: got %v want %v", trial, k, got, want)
		}
	}
}

func TestInvNorms(t *testing.T) {
	m, err := NewMatrix(2, []float32{0, 0, 3, 4, 0, 0.5})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.InvNorms(); !slices.Equal(got, []float32{0, 0.2, 2}) {
		t.Fatalf("got %v", got)
	}
}

// TestInvNormsOfTinyRows covers rows whose norm, though not 0, is below
// 1/math.MaxFloat32: 1/norm is not a float32, so they count as zero rows.
func TestInvNormsOfTinyRows(t *testing.T) {
	m, err := NewMatrix(2, []float32{1e-45, 0, 1e-39, 1e-39, 1.1754942e-38, 0})
	if err != nil {
		t.Fatal(err)
	}
	got := m.InvNorms()
	if got[0] != 0 || got[1] != 0 {
		t.Errorf("rows of norm %g and %g: inverse norms %v, want 0", 1e-45, math.Sqrt2*1e-39, got[:2])
	}
	if want := float32(1 / float64(float32(1.1754942e-38))); got[2] != want {
		t.Errorf("row of norm 1.1754942e-38: inverse norm %g, want %g", got[2], want)
	}
}

func TestMean(t *testing.T) {
	m, err := NewMatrix(2, []float32{0, 0, 1, 2, 3, 6})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Mean([]int32{1, 2}); !slices.Equal(got, []float32{2, 4}) {
		t.Fatalf("got %v", got)
	}
	if m.Mean(nil) != nil {
		t.Fatal("mean of nothing")
	}
}

func TestNormalize(t *testing.T) {
	rows := []float32{3, 4, 0, -2, 1e-30, 0}
	if err := Normalize(rows, 2); err != nil {
		t.Fatal(err)
	}
	if want := []float32{0.6, 0.8, 0, -1, 1, 0}; !slices.Equal(rows, want) {
		t.Fatalf("got %v, want %v", rows, want)
	}
}

func TestNormalizeErrors(t *testing.T) {
	rows := []float32{3, 4, 0, 0, 1, 0}
	err := Normalize(rows, 2)
	if err == nil || err.Error() != "row 1 has norm 0 and cannot be scaled to unit length" {
		t.Fatalf("zero row: %v", err)
	}
	if !slices.Equal(rows, []float32{3, 4, 0, 0, 1, 0}) {
		t.Fatalf("rows changed to %v", rows)
	}
	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(-1))} {
		if err := Normalize([]float32{1, v}, 2); err == nil {
			t.Errorf("row with %v: no error", v)
		}
	}
	for _, dim := range []int{0, -1, 4} {
		if err := Normalize(rows, dim); err == nil {
			t.Errorf("dim %d: no error", dim)
		}
	}
}

// A slice that is one value too short is a panic, also where its array goes on, as that
// of a row does.
func TestShortSecondSlice(t *testing.T) {
	x := make([]float32, 65) // 2 words of bits
	codes, err := FitInt8(x, len(x))
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]func(){
		"Dot":      func() { Dot(x, make([]float32, 64, 65)) },
		"Dot32":    func() { Dot32(x, make([]float32, 64, 65)) },
		"L2Sq32":   func() { L2Sq32(x, make([]float32, 64, 65)) },
		"DotInt8":  func() { DotInt8(make([]int8, 65), make([]int16, 64, 65)) },
		"DotBytes": func() { DotBytes(make([]int8, 65), make([]int8, 64, 65)) },
		"Hamming":  func() { Hamming(make([]uint64, 2), make([]uint64, 1, 2)) },
		"Encode":   func() { codes.Encode(x, make([]int8, 64, 65)) },
		"Query":    func() { codes.Query(x, make([]int16, 64, 65)) },
		"SignBits": func() { SignBits(x, make([]uint64, 1, 2)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}
