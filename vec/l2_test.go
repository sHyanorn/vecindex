package vec

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// thirtyTwoLanesL2 is the definition L2Sq32 follows, written out element by
// element: the difference of each pair of elements is rounded to float32,
// its square is rounded to float32, and the squares are added in
// thirtyTwoLanes' order.
func thirtyTwoLanesL2(a, b []float32) float32 {
	return inThirtyTwoLanes(len(a), func(k int) float32 {
		d := a[k] - b[k]
		return float32(d * d)
	})
}

func implementationsL2() map[string]func(a, b []float32) float32 {
	m := map[string]func(a, b []float32) float32{"L2Sq32": L2Sq32, "Go": l2Sq32Go}
	if useAVX2 {
		m["AVX2"] = func(a, b []float32) float32 { return l2Sq32AVX2(a, b[:len(a)]) }
	}
	if useAVX512 {
		m["AVX512"] = func(a, b []float32) float32 { return l2Sq32AVX512(a, b[:len(a)]) }
	}
	if useNEON {
		m["NEON"] = func(a, b []float32) float32 { return l2Sq32NEON(a, b[:len(a)]) }
	}
	return m
}

// L2Sq32, the Go code and the assembly (where the CPU runs it) all follow
// the definition to the bit.
func TestL2Sq32SumsInThirtyTwoLanes(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 11))
	for n := range 301 {
		for range 20 {
			a, b := randomVector(r, n), randomVector(r, n+r.IntN(3))
			want := thirtyTwoLanesL2(a, b)
			for name, l2 := range implementationsL2() {
				if got := l2(a, b); math.Float32bits(got) != math.Float32bits(want) {
					t.Fatalf("n %d: %s %v, want %v", n, name, got, want)
				}
			}
		}
	}
}

func TestL2Sq32SpecialValues(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	cases := []struct {
		a, b []float32
		want float32
	}{
		{nil, nil, 0},
		{[]float32{1, 2, 3}, []float32{1, 2, 3}, 0},
		{[]float32{float32(math.Copysign(0, -1))}, []float32{0}, 0},
		{[]float32{math.MaxFloat32}, []float32{-math.MaxFloat32}, inf},
		{[]float32{2e19}, []float32{0}, inf},
		{[]float32{math.SmallestNonzeroFloat32}, []float32{0}, 0},
		{[]float32{inf, 1}, []float32{0, 1}, inf},
		{[]float32{-inf, 1}, []float32{0, 1}, inf},
		{[]float32{inf}, []float32{inf}, nan},
		{[]float32{nan, 1, 2, 3, 4, 5, 6, 7, 8}, []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}, nan},
	}
	for i, c := range cases {
		for name, l2 := range implementationsL2() {
			got := l2(c.a, c.b)
			if !(got == c.want || isNaN32(got) && isNaN32(c.want)) {
				t.Errorf("case %d: %s %v, want %v", i, name, got, c.want)
			}
		}
	}
}

// The result is within γ_(n+3) = (n+3) u / (1 - (n+3) u), u = 2^-24, of the
// exact squared distance: each difference and each square is rounded once,
// and the squares, none negative, are added in float32.
func TestL2Sq32Accuracy(t *testing.T) {
	r := rand.New(rand.NewPCG(12, 12))
	for range 200 {
		n := r.IntN(300)
		a, b := randomVector(r, n), randomVector(r, n)
		exact := new(big.Float).SetPrec(2000)
		for i := range a {
			d := new(big.Float).SetPrec(2000).Sub(big.NewFloat(float64(a[i])), big.NewFloat(float64(b[i])))
			exact.Add(exact, d.Mul(d, d))
		}
		want, _ := exact.Float64()
		nu := float64(n+3) * 0x1p-24
		if diff := math.Abs(float64(L2Sq32(a, b)) - want); diff > nu/(1-nu)*want {
			t.Fatalf("n %d: off by %g, bound %g", n, diff, nu/(1-nu)*want)
		}
	}
}

func FuzzL2Sq32(f *testing.F) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := floats(x), floats(y)
		n := min(len(a), len(b))
		a, b = a[:n], b[:n]
		want := thirtyTwoLanesL2(a, b)
		for name, l2 := range implementationsL2() {
			if got := l2(a, b); math.Float32bits(got) != math.Float32bits(want) && !(isNaN32(got) && isNaN32(want)) {
				t.Fatalf("%s %v, want %v", name, got, want)
			}
		}
	})
}

// l2RowImplementations are L2Sq32Rows, its Go loop and its assembly, where
// the CPU runs it.
func l2RowImplementations() map[string]rowsFunc {
	m := map[string]rowsFunc{"L2Sq32Rows": L2Sq32Rows, "Go": l2Sq32RowsGo}
	if useAVX2 {
		addRows(m, "AVX2", l2Sq32RowsAVX2)
	}
	if useAVX512 {
		addRows(m, "AVX512", l2Sq32RowsAVX512)
	}
	if useNEON {
		addRows(m, "NEON", l2Sq32RowsNEON)
	}
	return m
}

// L2Sq32Rows, its Go loop and its assembly equal L2Sq32 row by row to the
// bit, for the rows and ids of TestDot32RowsEqualsDot32.
func TestL2Sq32RowsEqualsL2Sq32(t *testing.T) {
	r := rand.New(rand.NewPCG(13, 13))
	const rows = 7
	for n := range 301 {
		q, data := randomVector(r, n), randomVector(r, rows*n)
		random := make([]int32, 64)
		for k := range random {
			random[k] = int32(r.IntN(rows))
		}
		for _, ids := range [][]int32{nil, {0}, {rows - 1}, {rows - 1, 0}, {0, rows - 1, 0, 3, rows - 1, rows - 1}, random} {
			checkRowsOf(t, l2RowImplementations(), L2Sq32, q, data, ids)
		}
	}
}

func TestL2Sq32RowsSpecialValues(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	q := []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}
	data := []float32{
		inf, 1, 1, 1, 1, 1, 1, 1, 1,
		inf, -inf, 1, 1, 1, 1, 1, 1, 1,
		nan, 1, 2, 3, 4, 5, 6, 7, 8,
		math.MaxFloat32, -math.MaxFloat32, 0, 0, 0, 0, 0, 0, 0,
		1, 1, 1, 1, 1, 1, 1, 1, 1,
	}
	checkRowsOf(t, l2RowImplementations(), L2Sq32, q, data, []int32{0, 1, 2, 3, 4, 2, 0})
}

func TestL2Sq32RowsPanics(t *testing.T) {
	q, data := []float32{1, 2}, []float32{1, 2, 3, 4, 5, 6, 7} // 3 rows and a part
	for name, c := range map[string]struct {
		ids []int32
		out []float32
	}{
		"negative id":     {[]int32{0, -1}, make([]float32, 2)},
		"id past the end": {[]int32{3}, make([]float32, 1)},
		"short out":       {[]int32{0, 1}, make([]float32, 1)},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			L2Sq32Rows(q, data, c.ids, c.out)
		}()
	}
	out := []float32{1, 1}
	L2Sq32Rows(nil, data, []int32{5, -1}, out)
	if out[0] != 0 || out[1] != 0 {
		t.Errorf("rows of 0 values: %v, want zeros", out)
	}
}

func FuzzL2Sq32Rows(f *testing.F) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64, 0, 0, 128, 191, 0, 0, 0, 0}, []byte{1, 0, 1})
	f.Fuzz(func(t *testing.T, x, y, z []byte) {
		q, data := floats(x), floats(y)
		if len(q) == 0 || len(data) < len(q) {
			return
		}
		rows := len(data) / len(q)
		ids := make([]int32, len(z))
		for k, b := range z {
			ids[k] = int32(int(b) % rows)
		}
		checkRowsOf(t, l2RowImplementations(), L2Sq32, q, data, ids)
	})
}
