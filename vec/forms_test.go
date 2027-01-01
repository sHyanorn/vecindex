package vec

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

type number interface{ int32 | float32 | float64 }

// kernel is a kernel over two rows: its definition, written out element by
// element, and each form of it that runs on this CPU, by name.
type kernel[A, B any, R number] struct {
	def   func(a []A, b []B) R
	forms map[string]func(a []A, b []B) R
}

var (
	dotKernel      = kernel[float32, float32, float64]{sixteenLanes, forms(Dot, dotGo, dotAVX2, dotNEON)}
	dot32Kernel    = kernel[float32, float32, float32]{thirtyTwoLanes, forms(Dot32, dot32Go, dot32AVX2, dot32NEON, dot32AVX512)}
	l2Sq32Kernel   = kernel[float32, float32, float32]{thirtyTwoLanesL2, forms(L2Sq32, l2Sq32Go, l2Sq32AVX2, l2Sq32NEON, l2Sq32AVX512)}
	dotInt8Kernel  = kernel[int8, int16, int32]{wrapped[int8, int16], forms(DotInt8, dotInt8Go, dotInt8AVX2, dotInt8NEON, dotInt8AVX512)}
	dotBytesKernel = kernel[int8, int8, int32]{wrapped[int8, int8], forms(DotBytes, dotBytesGo, dotBytesAVX2, dotBytesNEON)}
)

// forms names the exported function, the Go code and the assembly that the CPU
// runs; GODEBUG=cpu.avx512f=off, cpu.avx2=off and cpu.asimd=off leave out theirs.
func forms[F any](exported, code, avx2, neon F, avx512 ...F) map[string]F {
	m := assembly(avx2, neon, avx512...)
	m["exported"], m["Go"] = exported, code
	return m
}

func assembly[F any](avx2, neon F, avx512 ...F) map[string]F {
	m := map[string]F{}
	if useAVX2 {
		m["AVX2"] = avx2
	}
	if useNEON {
		m["NEON"] = neon
	}
	if useAVX512 && len(avx512) > 0 {
		m["AVX512"] = avx512[0]
	}
	return m
}

// rowKernel is a kernel of one row with many: the kernel over two rows that it
// equals on each, and its forms.
type rowKernel[T float32 | int8, S float32 | int32] struct {
	one   func(a, b []T) S
	forms map[string]rowsFunc[T, S]
}

type rowsFunc[T float32 | int8, S float32 | int32] = func(q, data []T, ids []int32, out []S)

var (
	dot32RowKernel    = rowKernel[float32, float32]{Dot32, rowForms(Dot32Rows, dot32RowsGo, dot32RowsAVX2, dot32RowsNEON, dot32RowsAVX512)}
	l2Sq32RowKernel   = rowKernel[float32, float32]{L2Sq32, rowForms(L2Sq32Rows, l2Sq32RowsGo, l2Sq32RowsAVX2, l2Sq32RowsNEON, l2Sq32RowsAVX512)}
	dotBytesRowKernel = rowKernel[int8, int32]{DotBytes, rowForms(DotBytesRows, dotBytesRowsGo, dotBytesRowsAVX2, dotBytesRowsNEON)}
)

// rowForms is forms for a row kernel, its assembly with each distance of rowsAhead.
func rowForms[T float32 | int8, S float32 | int32](exported, code rowsFunc[T, S], avx2, neon func(q, data []T, ids []int32, out []S, ahead int), avx512 ...func(q, data []T, ids []int32, out []S, ahead int)) map[string]rowsFunc[T, S] {
	m := map[string]rowsFunc[T, S]{"exported": exported, "Go": code}
	for name, f := range assembly(avx2, neon, avx512...) {
		for _, ahead := range []int{0, nearAhead, farAhead} {
			m[name+" "+strconv.Itoa(ahead)] = func(q, data []T, ids []int32, out []S) { f(q, data, ids, out, ahead) }
		}
	}
	return m
}

// bitsOf is x's bits, the same for every NaN: its sign and payload are not
// part of a kernel's definition.
func bitsOf[R number](x R) uint64 {
	if x != x {
		return math.MaxUint64
	}
	return math.Float64bits(float64(x))
}

// check requires each form of k to equal the definition to the bit.
func (k kernel[A, B, R]) check(t *testing.T, a []A, b []B) {
	t.Helper()
	want := k.def(a, b)
	for name, f := range k.forms {
		if got := f(a, b); bitsOf(got) != bitsOf(want) {
			t.Fatalf("%d values: %s %v, want %v", len(a), name, got, want)
		}
	}
}

// checkLengths runs check on 20 pairs of rows at each length from 0 to 300, the
// second up to 2 values longer.
func (k kernel[A, B, R]) checkLengths(t *testing.T, first func(r *rand.Rand, n int) []A, second func(r *rand.Rand, n int) []B) {
	r := rand.New(rand.NewPCG(5, 5))
	for n := range 301 {
		for range 20 {
			k.check(t, first(r, n), second(r, n+r.IntN(3)))
		}
	}
}

// check requires each form of k to equal the kernel over two rows on each id, and
// to write nothing past the last id.
func (k rowKernel[T, S]) check(t *testing.T, q, data []T, ids []int32) {
	t.Helper()
	const mark = -987654321
	for name, rows := range k.forms {
		out := slices.Repeat([]S{mark}, len(ids)+1)
		rows(q, data, ids, out)
		for i, id := range ids {
			if want := k.one(q, data[int(id)*len(q):][:len(q)]); bitsOf(out[i]) != bitsOf(want) {
				t.Fatalf("%d values, ids %v: %s out[%d] %v, want %v", len(q), ids, name, i, out[i], want)
			}
		}
		if out[len(ids)] != S(mark) {
			t.Fatalf("%d values, ids %v: %s wrote past the last id", len(q), ids, name)
		}
	}
}

// checkLengths runs check at each length from 0 to 300 on ids that name the first
// and the last row of data, repeat, or come in any order.
func (k rowKernel[T, S]) checkLengths(t *testing.T, values func(r *rand.Rand, n int) []T) {
	r := rand.New(rand.NewPCG(7, 7))
	const rows = 7
	random := make([]int32, 64)
	for n := range 301 {
		q, data := values(r, n), values(r, rows*n)
		for i := range random {
			random[i] = int32(r.IntN(rows))
		}
		for _, ids := range [][]int32{nil, {0}, {rows - 1}, {rows - 1, 0}, {0, rows - 1, 0, 3, rows - 1, rows - 1}, random} {
			k.check(t, q, data, ids)
		}
	}
}

// checkPanics requires the exported function to panic where a row or a result does
// not fit, and to give zeros for rows of no values.
func (k rowKernel[T, S]) checkPanics(t *testing.T) {
	rows := k.forms["exported"]
	q, data := make([]T, 2), make([]T, 7) // 3 rows and a part
	for name, c := range map[string]struct {
		ids []int32
		out int
	}{
		"negative id":     {[]int32{0, -1}, 2},
		"id past the end": {[]int32{3}, 1},
		"short out":       {[]int32{0, 1}, 1},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			rows(q, data, c.ids, make([]S, c.out))
		}()
	}
	out := []S{1, 1}
	if rows(nil, data, []int32{5, -1}, out); out[0] != 0 || out[1] != 0 {
		t.Errorf("rows of 0 values: %v, want zeros", out)
	}
}

func TestDot32Rows(t *testing.T) {
	dot32RowKernel.checkLengths(t, randomVector)
	dot32RowKernel.checkPanics(t)
}

func TestL2Sq32Rows(t *testing.T) {
	l2Sq32RowKernel.checkLengths(t, randomVector)
	l2Sq32RowKernel.checkPanics(t)
}

func TestDotBytesRows(t *testing.T) {
	dotBytesRowKernel.checkLengths(t, randomBytes)
	dotBytesRowKernel.checkPanics(t)
}

// wrapped is the definition of the kernels over whole numbers: the exact sum,
// wrapped into int32.
func wrapped[A int8, B int8 | int16](a []A, b []B) int32 {
	var s int64
	for j := range a {
		s += int64(a[j]) * int64(b[j])
	}
	return int32(s)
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

// randomBytes draws values that DotBytes takes.
func randomBytes(r *rand.Rand, n int) []int8 {
	v := make([]int8, n)
	for i := range v {
		v[i] = int8(r.IntN(255) - 127)
	}
	return v
}

// floats reads float32 values for the fuzz tests.
func floats(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

func fuzzFloats[R number](f *testing.F, k kernel[float32, float32, R]) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := floats(x), floats(y)
		n := min(len(a), len(b))
		k.check(t, a[:n], b[:n])
	})
}

func FuzzDot(f *testing.F)    { fuzzFloats(f, dotKernel) }
func FuzzDot32(f *testing.F)  { fuzzFloats(f, dot32Kernel) }
func FuzzL2Sq32(f *testing.F) { fuzzFloats(f, l2Sq32Kernel) }

func fuzzRows(f *testing.F, k rowKernel[float32, float32]) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64}, []byte{0, 0, 64, 64, 0, 0, 128, 64, 0, 0, 128, 191, 0, 0, 0, 0}, []byte{1, 0, 1})
	f.Fuzz(func(t *testing.T, x, y, z []byte) {
		q, data := floats(x), floats(y)
		if len(q) == 0 || len(data) < len(q) {
			return
		}
		ids := make([]int32, len(z))
		for k, b := range z {
			ids[k] = int32(int(b) % (len(data) / len(q)))
		}
		k.check(t, q, data, ids)
	})
}

func FuzzDot32Rows(f *testing.F)  { fuzzRows(f, dot32RowKernel) }
func FuzzL2Sq32Rows(f *testing.F) { fuzzRows(f, l2Sq32RowKernel) }
