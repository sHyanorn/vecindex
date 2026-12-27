package vec

import (
	"encoding/binary"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// sixteenLanes is the definition Dot follows (docs/DECISIONS.md D053),
// written out element by element: element k of each full block of 16 goes
// to partial sum k mod 16, those of the remaining blocks of 4 to sums 0 to
// 3; the sums are added as (s_l + s_4+l) + (s_8+l + s_12+l) for each lane
// l, the lanes as (l0 + l2) + (l1 + l3), and the last elements one at a
// time.
func sixteenLanes(a, b []float32) float64 {
	var s [16]float64
	n16 := len(a) / 16 * 16
	n4 := len(a) / 4 * 4
	for k := range n4 {
		lane := k % 16
		if k >= n16 {
			lane = k % 4
		}
		s[lane] += float64(a[k]) * float64(b[k])
	}
	var l [4]float64
	for i := range l {
		l[i] = (s[i] + s[4+i]) + (s[8+i] + s[12+i])
	}
	sum := (l[0] + l[2]) + (l[1] + l[3])
	for k := n4; k < len(a); k++ {
		sum += float64(a[k]) * float64(b[k])
	}
	return sum
}

// randomVector draws values over many orders of magnitude, so that the
// order of the additions shows in the result.
func randomVector(r *rand.Rand, n int) []float32 {
	v := make([]float32, n)
	for i := range v {
		v[i] = float32(r.NormFloat64() * math.Pow(10, float64(r.IntN(12)-6)))
	}
	return v
}

// Dot, the Go code and the assembly (where the CPU runs it) all follow
// the definition to the bit.
func TestDotSumsInSixteenLanes(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 5))
	for n := range 301 {
		for range 20 {
			a, b := randomVector(r, n), randomVector(r, n+r.IntN(3))
			want := sixteenLanes(a, b)
			for name, dot := range implementations() {
				if got := dot(a, b); math.Float64bits(got) != math.Float64bits(want) {
					t.Fatalf("n %d: %s %v, want %v", n, name, got, want)
				}
			}
		}
	}
}

func implementations() map[string]func(a, b []float32) float64 {
	m := map[string]func(a, b []float32) float64{"Dot": Dot, "Go": dotGo}
	if useAVX2 {
		m["AVX2"] = func(a, b []float32) float64 { return dotAVX2(a, b[:len(a)]) }
	}
	if useNEON {
		m["NEON"] = func(a, b []float32) float64 { return dotNEON(a, b[:len(a)]) }
	}
	return m
}

func TestDotSpecialValues(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	cases := []struct {
		a, b []float32
		want float64
	}{
		{nil, nil, 0},
		{[]float32{math.MaxFloat32}, []float32{math.MaxFloat32}, float64(math.MaxFloat32) * math.MaxFloat32},
		{[]float32{math.SmallestNonzeroFloat32}, []float32{math.SmallestNonzeroFloat32}, float64(math.SmallestNonzeroFloat32) * math.SmallestNonzeroFloat32},
		{[]float32{inf, 1}, []float32{1, 1}, math.Inf(1)},
		{[]float32{inf, -inf}, []float32{1, 1}, math.NaN()},
		{[]float32{nan, 1, 2, 3, 4}, []float32{1, 1, 1, 1, 1}, math.NaN()},
	}
	for i, c := range cases {
		for name, dot := range implementations() {
			got := dot(c.a, c.b)
			if !(got == c.want || math.IsNaN(got) && math.IsNaN(c.want)) {
				t.Errorf("case %d: %s %v, want %v", i, name, got, c.want)
			}
		}
	}
}

// The result is within the usual bound of a float64 sum of n exact
// products: n * 2^-53 * the sum of their magnitudes.
func TestDotAccuracy(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 9))
	for range 200 {
		n := r.IntN(300)
		a, b := randomVector(r, n), randomVector(r, n)
		exact, magnitude := new(big.Float).SetPrec(2000), 0.0
		for i := range a {
			p := float64(a[i]) * float64(b[i])
			exact.Add(exact, big.NewFloat(p))
			magnitude += math.Abs(p)
		}
		want, _ := exact.Float64()
		if diff := math.Abs(Dot(a, b) - want); diff > float64(n)*0x1p-53*magnitude {
			t.Fatalf("n %d: off by %g, bound %g", n, diff, float64(n)*0x1p-53*magnitude)
		}
	}
}

func FuzzDot(f *testing.F) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := floats(x), floats(y)
		n := min(len(a), len(b))
		a, b = a[:n], b[:n]
		want := sixteenLanes(a, b)
		for name, dot := range implementations() {
			if got := dot(a, b); math.Float64bits(got) != math.Float64bits(want) && !(math.IsNaN(got) && math.IsNaN(want)) {
				t.Fatalf("%s %v, want %v", name, got, want)
			}
		}
	})
}

func floats(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

// thirtyTwoLanes is the definition Dot32 follows (docs/DECISIONS.md D055),
// written out element by element: each product is rounded to float32;
// element k of each full block of 32 goes to partial sum k mod 32, those of
// a last block of 8 to sums 0 to 7; the sums are added as
// (s_l + s_8+l) + (s_16+l + s_24+l) for each lane l, the lanes as
// ((l0 + l4) + (l2 + l6)) + ((l1 + l5) + (l3 + l7)), and the last elements
// one at a time.
func thirtyTwoLanes(a, b []float32) float32 {
	return inThirtyTwoLanes(len(a), func(k int) float32 { return float32(a[k] * b[k]) })
}

// inThirtyTwoLanes adds term(0) to term(n-1) in thirtyTwoLanes' order.
func inThirtyTwoLanes(n int, term func(k int) float32) float32 {
	var s [32]float32
	n32 := n / 32 * 32
	n8 := n / 8 * 8
	for k := range n8 {
		lane := k % 32
		if k >= n32 {
			lane = k % 8
		}
		s[lane] += term(k)
	}
	var l [8]float32
	for i := range l {
		l[i] = (s[i] + s[8+i]) + (s[16+i] + s[24+i])
	}
	sum := ((l[0] + l[4]) + (l[2] + l[6])) + ((l[1] + l[5]) + (l[3] + l[7]))
	for k := n8; k < n; k++ {
		sum += term(k)
	}
	return sum
}

// Dot32, the Go code and the assembly (where the CPU runs it) all follow
// the definition to the bit.
func TestDot32SumsInThirtyTwoLanes(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 6))
	for n := range 301 {
		for range 20 {
			a, b := randomVector(r, n), randomVector(r, n+r.IntN(3))
			want := thirtyTwoLanes(a, b)
			for name, dot := range implementations32() {
				if got := dot(a, b); math.Float32bits(got) != math.Float32bits(want) {
					t.Fatalf("n %d: %s %v, want %v", n, name, got, want)
				}
			}
		}
	}
}

func implementations32() map[string]func(a, b []float32) float32 {
	m := map[string]func(a, b []float32) float32{"Dot32": Dot32, "Go": dot32Go}
	if useAVX2 {
		m["AVX2"] = func(a, b []float32) float32 { return dot32AVX2(a, b[:len(a)]) }
	}
	if useAVX512 {
		m["AVX512"] = func(a, b []float32) float32 { return dot32AVX512(a, b[:len(a)]) }
	}
	if useNEON {
		m["NEON"] = func(a, b []float32) float32 { return dot32NEON(a, b[:len(a)]) }
	}
	return m
}

func TestDot32SpecialValues(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	cases := []struct {
		a, b []float32
		want float32
	}{
		{nil, nil, 0},
		{[]float32{math.MaxFloat32}, []float32{2}, inf},
		{[]float32{math.SmallestNonzeroFloat32}, []float32{0.5}, 0},
		{[]float32{inf, 1}, []float32{1, 1}, inf},
		{[]float32{inf, -inf}, []float32{1, 1}, nan},
		{[]float32{nan, 1, 2, 3, 4, 5, 6, 7, 8}, []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}, nan},
	}
	for i, c := range cases {
		for name, dot := range implementations32() {
			got := dot(c.a, c.b)
			if !(got == c.want || isNaN32(got) && isNaN32(c.want)) {
				t.Errorf("case %d: %s %v, want %v", i, name, got, c.want)
			}
		}
	}
}

func isNaN32(v float32) bool { return v != v }

// The result is within the usual bound of a float32 inner product of n
// terms: γ_n = n u / (1 - n u), u = 2^-24, times the sum of the products'
// magnitudes.
func TestDot32Accuracy(t *testing.T) {
	r := rand.New(rand.NewPCG(10, 10))
	for range 200 {
		n := r.IntN(300)
		a, b := randomVector(r, n), randomVector(r, n)
		exact, magnitude := new(big.Float).SetPrec(2000), 0.0
		for i := range a {
			p := float64(a[i]) * float64(b[i])
			exact.Add(exact, big.NewFloat(p))
			magnitude += math.Abs(p)
		}
		want, _ := exact.Float64()
		nu := float64(n) * 0x1p-24
		if diff := math.Abs(float64(Dot32(a, b)) - want); diff > nu/(1-nu)*magnitude {
			t.Fatalf("n %d: off by %g, bound %g", n, diff, nu/(1-nu)*magnitude)
		}
	}
}

func FuzzDot32(f *testing.F) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := floats(x), floats(y)
		n := min(len(a), len(b))
		a, b = a[:n], b[:n]
		want := thirtyTwoLanes(a, b)
		for name, dot := range implementations32() {
			if got := dot(a, b); math.Float32bits(got) != math.Float32bits(want) && !(isNaN32(got) && isNaN32(want)) {
				t.Fatalf("%s %v, want %v", name, got, want)
			}
		}
	})
}

type rowsFunc = func(q, data []float32, ids []int32, out []float32)

// addRows adds an assembly loop to m, with each distance of rowsAhead.
func addRows(m map[string]rowsFunc, name string, f func(q, data []float32, ids []int32, out []float32, ahead int)) {
	m[name+" one"] = func(q, data []float32, ids []int32, out []float32) { f(q, data, ids, out, 0) }
	m[name+" near"] = func(q, data []float32, ids []int32, out []float32) { f(q, data, ids, out, nearAhead) }
	m[name+" far"] = func(q, data []float32, ids []int32, out []float32) { f(q, data, ids, out, farAhead) }
}

// rowImplementations are Dot32Rows, its Go loop and its assembly, where the
// CPU runs it; GODEBUG=cpu.avx2=off turns the assembly off.
func rowImplementations() map[string]rowsFunc {
	m := map[string]rowsFunc{"Dot32Rows": Dot32Rows, "Go": dot32RowsGo}
	if useAVX2 {
		addRows(m, "AVX2", dot32RowsAVX2)
	}
	if useAVX512 {
		addRows(m, "AVX512", dot32RowsAVX512)
	}
	if useNEON {
		addRows(m, "NEON", dot32RowsNEON)
	}
	return m
}

// checkRows runs every row implementation on q, data and ids and requires
// each out[k] to equal Dot32 of q and row ids[k] to the bit, and the slot
// after the last to stay as it was.
func checkRows(t *testing.T, q, data []float32, ids []int32) {
	t.Helper()
	checkRowsOf(t, rowImplementations(), Dot32, q, data, ids)
}

// checkRowsOf is checkRows for the row implementations impls of the kernel one.
func checkRowsOf(t *testing.T, impls map[string]rowsFunc, one func(a, b []float32) float32, q, data []float32, ids []int32) {
	t.Helper()
	n := len(q)
	const mark = 0x7fc0dead // a NaN no product makes
	for name, rows := range impls {
		out := make([]float32, len(ids)+1)
		out[len(ids)] = math.Float32frombits(mark)
		rows(q, data, ids, out)
		for k, id := range ids {
			want := one(q, data[int(id)*n:][:n])
			if got := out[k]; math.Float32bits(got) != math.Float32bits(want) && !(isNaN32(got) && isNaN32(want)) {
				t.Fatalf("n %d, ids %v: %s out[%d] %v, want %v", n, ids, name, k, got, want)
			}
		}
		if math.Float32bits(out[len(ids)]) != mark {
			t.Fatalf("n %d, ids %v: %s wrote past the last id", n, ids, name)
		}
	}
}

// Dot32Rows, its Go loop and its assembly equal Dot32 row by row to the bit
// for rows of 0 to 300 values, ids that name the first and the last row of
// data, repeat, or come in any order.
func TestDot32RowsEqualsDot32(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7))
	const rows = 7
	for n := range 301 {
		q, data := randomVector(r, n), randomVector(r, rows*n)
		random := make([]int32, 64)
		for k := range random {
			random[k] = int32(r.IntN(rows))
		}
		for _, ids := range [][]int32{nil, {0}, {rows - 1}, {rows - 1, 0}, {0, rows - 1, 0, 3, rows - 1, rows - 1}, random} {
			checkRows(t, q, data, ids)
		}
	}
}

func TestDot32RowsSpecialValues(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	q := []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}
	data := []float32{
		inf, 1, 1, 1, 1, 1, 1, 1, 1,
		inf, -inf, 1, 1, 1, 1, 1, 1, 1,
		nan, 1, 2, 3, 4, 5, 6, 7, 8,
		math.MaxFloat32, math.MaxFloat32, 0, 0, 0, 0, 0, 0, 0,
	}
	checkRows(t, q, data, []int32{0, 1, 2, 3, 2, 0})
}

func TestDot32RowsPanics(t *testing.T) {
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
			Dot32Rows(q, data, c.ids, c.out)
		}()
	}
	out := []float32{1, 1}
	Dot32Rows(nil, data, []int32{5, -1}, out)
	if out[0] != 0 || out[1] != 0 {
		t.Errorf("rows of 0 values: %v, want zeros", out)
	}
}

func FuzzDot32Rows(f *testing.F) {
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
		checkRows(t, q, data, ids)
	})
}
