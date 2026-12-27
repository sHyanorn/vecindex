package vec

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// Each check below runs on the code as written and on broken variants of
// it, written out here; the code must pass and every variant must fail.

type encodeFunc func(q Int8, x []float32, dst []int8)

// checkEncode holds an encoder to known answers and, on random rows, to
// decoding within half a bucket of every value.
func checkEncode(enc encodeFunc) error {
	// Steps 1 and 1/128 are exact, so the halves below are ties.
	known := Int8{Min: []float32{0, -1, 5}, Max: []float32{255, 0.9921875, 5}}
	for _, c := range []struct {
		x    []float32
		want []int8
	}{
		{[]float32{0, -1, 5}, []int8{-128, -128, -128}},
		{[]float32{255, 0.9921875, 5}, []int8{127, 127, -128}},
		{[]float32{2.5, 0, 5}, []int8{-126, 0, -128}}, // 2.5 rounds half to even
		{[]float32{3.5, -0.5, 5}, []int8{-124, -64, -128}},
		{[]float32{127.4, 0.98828125, 5}, []int8{-1, 126, -128}}, // so does 254.5
	} {
		got := make([]int8, 3)
		enc(known, c.x, got)
		if !slices.Equal(got, c.want) {
			return fmt.Errorf("Encode(%v) = %v, want %v", c.x, got, c.want)
		}
	}
	r := rand.New(rand.NewPCG(3, 3))
	const rows, dim = 200, 37
	data := make([]float32, rows*dim)
	for i := range data {
		data[i] = float32(r.NormFloat64() * math.Pow(10, float64(i%dim%5-2)))
	}
	q, err := FitInt8(data, dim)
	if err != nil {
		return err
	}
	c := make([]int8, dim)
	for i := range rows {
		x := data[i*dim : (i+1)*dim]
		enc(q, x, c)
		for j, v := range x {
			s := q.Step(j)
			if d := math.Abs(float64(q.Min[j]) + float64(int(c[j])+128)*s - float64(v)); d > s/2*(1+1e-9) {
				return fmt.Errorf("row %d dimension %d: %v decodes %v away, half a bucket is %v", i, j, v, d, s/2)
			}
		}
	}
	return nil
}

func TestEncode(t *testing.T) {
	if err := checkEncode(Int8.Encode); err != nil {
		t.Fatal(err)
	}
	bucket := func(round func(float64) float64, buckets float64) encodeFunc {
		return func(q Int8, x []float32, dst []int8) {
			for j, v := range x {
				u := 0.0
				if s := (float64(q.Max[j]) - float64(q.Min[j])) / buckets; s > 0 {
					u = min(max(round((float64(v)-float64(q.Min[j]))/s), 0), 255)
				}
				dst[j] = int8(int(u) - 128)
			}
		}
	}
	for name, enc := range map[string]encodeFunc{
		"256 buckets":         bucket(math.RoundToEven, 256),
		"truncated":           bucket(math.Floor, 255),
		"half away from zero": bucket(math.Round, 255),
		"no offset of 128": func(q Int8, x []float32, dst []int8) {
			Int8.Encode(q, x, dst)
			for j := range dst {
				dst[j] += -128
			}
		},
	} {
		if checkEncode(enc) == nil {
			t.Errorf("broken encoder %q passes", name)
		}
	}
}

func TestFitInt8(t *testing.T) {
	q, err := FitInt8([]float32{0, -1, 5, 2, 1, 5, 1, 0, 5}, 3)
	if err != nil || !slices.Equal(q.Min, []float32{0, -1, 5}) || !slices.Equal(q.Max, []float32{2, 1, 5}) {
		t.Fatalf("FitInt8 = %v, %v", q, err)
	}
	for _, bad := range [][]float32{nil, {1, 2}, {1, float32(math.NaN()), 3}, {1, float32(math.Inf(-1)), 3}} {
		if _, err := FitInt8(bad, 3); err == nil {
			t.Errorf("FitInt8(%v) accepted", bad)
		}
	}
}

type queryFunc func(q Int8, x []float32, dst []int16)

// checkQuery holds a query encoder, which scales its largest value to
// qmax(dimension), to known answers with ties, to rounding to nearest in
// every component, to |v| reaching qmax, and to a DotInt8 that does not
// overflow when every product is at its largest. Each check names itself in
// its error, so that a broken encoder can be shown to fail the one it
// breaks.
func checkQuery(query queryFunc, qmax func(int) int) error {
	// Steps of 1 and a largest value of qmax(2) = 32767 make the scale 1, so
	// 2.5 and -3.5 are ties.
	one := Int8{Min: []float32{0, 0}, Max: []float32{255, 255}}
	for _, c := range []struct {
		x    []float32
		want []int16
	}{{[]float32{32767, 2.5}, []int16{32767, 2}}, {[]float32{-32767, -3.5}, []int16{-32767, -4}}} {
		v := make([]int16, 2)
		query(one, c.x, v)
		if !slices.Equal(v, c.want) {
			return fmt.Errorf("known answer: Query(%v) = %v, want %v", c.x, v, c.want)
		}
	}
	r := rand.New(rand.NewPCG(4, 4))
	for _, dim := range []int{1, 3, 384, 768, 1024, 1030} {
		q := Int8{Min: make([]float32, dim), Max: make([]float32, dim)}
		for j := range dim {
			q.Min[j] = float32(-r.Float64())
			q.Max[j] = q.Min[j] + float32(r.Float64()*2+0.01)
		}
		x := make([]float32, dim)
		for j := range x {
			x[j] = float32(r.NormFloat64())
		}
		v := make([]int16, dim)
		query(q, x, v)
		var a float64
		for j, xj := range x {
			a = max(a, math.Abs(float64(xj)*q.Step(j)))
		}
		f, top := float64(qmax(dim))/a, 0
		for j, xj := range x {
			if d := math.Abs(float64(v[j]) - float64(xj)*q.Step(j)*f); d > 0.5+1e-9 {
				return fmt.Errorf("rounding: dimension %d of %d: %d is %v from %v", j, dim, v[j], d, float64(xj)*q.Step(j)*f)
			}
			top = max(top, int(math.Abs(float64(v[j]))))
		}
		if top != qmax(dim) {
			return fmt.Errorf("range: %d dimensions: largest |v| %d, want %d", dim, top, qmax(dim))
		}
		// Every product at its largest: codes -128 against -Qmax.
		for j := range q.Min {
			q.Min[j], q.Max[j] = 0, 1
			x[j] = -1
		}
		query(q, x, v)
		c := make([]int8, dim)
		for j := range c {
			c[j] = -128
		}
		var want int64
		for j := range c {
			want += int64(c[j]) * int64(v[j])
		}
		if got := DotInt8(c, v); int64(got) != want {
			return fmt.Errorf("overflow: %d dimensions at the extremes: DotInt8 %d, exact %d", dim, got, want)
		}
	}
	return nil
}

func TestQuery(t *testing.T) {
	if err := checkQuery(Int8.Query, QueryMax); err != nil {
		t.Fatal(err)
	}
	scaled := func(qmax func(int) int, round func(float64) float64) queryFunc {
		return func(q Int8, x []float32, dst []int16) {
			var a float64
			for j, v := range x {
				a = max(a, math.Abs(float64(v)*q.Step(j)))
			}
			for j, v := range x {
				dst[j] = int16(round(float64(v) * q.Step(j) * float64(qmax(len(x))) / a))
			}
		}
	}
	always32767 := func(int) int { return math.MaxInt16 }
	for name, c := range map[string]struct {
		query queryFunc
		qmax  func(int) int
		check string
	}{
		"Qmax 32767 at every dimension": {scaled(always32767, math.RoundToEven), always32767, "overflow"},
		"truncated":                     {scaled(QueryMax, math.Trunc), QueryMax, "known answer"},
		"half away from zero":           {scaled(QueryMax, math.Round), QueryMax, "known answer"},
	} {
		if err := checkQuery(c.query, c.qmax); err == nil || !strings.HasPrefix(err.Error(), c.check) {
			t.Errorf("broken query encoder %q: %v, want a failure of the %s check", name, err, c.check)
		}
	}
	if QueryMax(768) != 21845 || QueryMax(1024) != 16383 || QueryMax(384) != 32767 || QueryMax(1<<24) != 0 {
		t.Errorf("QueryMax: %d, %d, %d, %d", QueryMax(768), QueryMax(1024), QueryMax(384), QueryMax(1<<24))
	}
	// Where int has 32 bits, 128 dim overflows from 2^24 on: a negative Qmax
	// at 3 · 2^23, a division by zero at 2^25. GOARCH=386 runs these.
	for dim, want := range map[int]int{1<<24 - 1: 1, 3 << 23: 0, 1 << 25: 0, math.MaxInt32: 0} {
		if got := QueryMax(dim); got != want {
			t.Errorf("QueryMax(%d) = %d, want %d", dim, got, want)
		}
	}
}

func implementationsInt8() map[string]func(c []int8, v []int16) int32 {
	m := map[string]func(c []int8, v []int16) int32{"DotInt8": DotInt8, "Go": dotInt8Go}
	if useAVX2 {
		m["AVX2"] = func(c []int8, v []int16) int32 { return dotInt8AVX2(c, v[:len(c)]) }
	}
	if useAVX512 {
		m["AVX512"] = func(c []int8, v []int16) int32 { return dotInt8AVX512(c, v[:len(c)]) }
	}
	if useNEON {
		m["NEON"] = func(c []int8, v []int16) int32 { return dotInt8NEON(c, v[:len(c)]) }
	}
	return m
}

// dotInt8Def is the definition: the exact sum, wrapped into int32.
func dotInt8Def(c []int8, v []int16) int32 {
	var s int64
	for j := range c {
		s += int64(c[j]) * int64(v[j])
	}
	return int32(s)
}

// DotInt8, the Go code and the assembly equal the definition, with values
// over their whole ranges, at lengths 0 to 300, and with every product at
// its largest at lengths up to 1,031, where the sums overflow and wrap. A
// kernel that saturates instead of wrapping fails there.
func TestDotInt8(t *testing.T) {
	saturating := func(c []int8, v []int16) int32 {
		var s int64
		for j := range c {
			s += int64(c[j]) * int64(v[j])
		}
		return int32(min(max(s, math.MinInt32), math.MaxInt32))
	}
	caught := false
	for _, n := range []int{16, 511, 512, 513, 600, 1031} {
		for _, sign := range []int16{1, -1} {
			c, v := make([]int8, n), make([]int16, n)
			for j := range n {
				c[j], v[j] = -128, -32768
				if sign < 0 {
					v[j] = 32767
				}
			}
			want := dotInt8Def(c, v)
			for name, dot := range implementationsInt8() {
				if got := dot(c, v); got != want {
					t.Fatalf("n %d at the extremes: %s %d, want %d", n, name, got, want)
				}
			}
			caught = caught || saturating(c, v) != want
		}
	}
	if !caught {
		t.Error("a saturating kernel passes the extremes")
	}
	r := rand.New(rand.NewPCG(6, 6))
	for n := range 301 {
		for range 20 {
			c := make([]int8, n)
			v := make([]int16, n+r.IntN(3))
			for j := range c {
				c[j] = int8(r.Uint32())
			}
			for j := range v {
				v[j] = int16(r.Uint32())
			}
			want := dotInt8Def(c, v)
			for name, dot := range implementationsInt8() {
				if got := dot(c, v); got != want {
					t.Fatalf("n %d: %s %d, want %d", n, name, got, want)
				}
			}
		}
	}
}

func FuzzDotInt8(f *testing.F) {
	f.Add([]byte{1, 255, 128}, []byte{1, 0, 255, 127, 0, 128})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		n := min(len(x), len(y)/2)
		c, v := make([]int8, n), make([]int16, n)
		for j := range n {
			c[j] = int8(x[j])
			v[j] = int16(binary.LittleEndian.Uint16(y[2*j:]))
		}
		want := dotInt8Def(c, v)
		for name, dot := range implementationsInt8() {
			if got := dot(c, v); got != want {
				t.Fatalf("%s %d, want %d", name, got, want)
			}
		}
	})
}

type signFunc func(x []float32, dst []uint64)

func checkSignBits(sign signFunc) error {
	nan := float32(math.NaN())
	x := []float32{1, -1, 0, float32(math.Copysign(0, -1)), nan, math.SmallestNonzeroFloat32, -math.SmallestNonzeroFloat32, float32(math.Inf(1))}
	got := []uint64{^uint64(0)}
	sign(x, got)
	if want := uint64(1<<0 | 1<<5 | 1<<7); got[0] != want {
		return fmt.Errorf("SignBits(%v) = %b, want %b", x, got[0], want)
	}
	long := make([]float32, 130)
	long[129], long[64] = 1, 2
	got = []uint64{1, 1, 1}
	sign(long, got)
	if !slices.Equal(got, []uint64{0, 1, 1 << 1}) {
		return fmt.Errorf("130 dimensions: %b", got)
	}
	return nil
}

func TestSignBits(t *testing.T) {
	if err := checkSignBits(SignBits); err != nil {
		t.Fatal(err)
	}
	if checkSignBits(func(x []float32, dst []uint64) {
		clear(dst)
		for j, v := range x {
			if v >= 0 {
				dst[j/64] |= 1 << (j % 64)
			}
		}
	}) == nil {
		t.Error("broken SignBits with >= 0 passes")
	}
	if Words(0) != 0 || Words(64) != 1 || Words(65) != 2 || Words(768) != 12 {
		t.Error("Words")
	}
}

func TestHamming(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7))
	for n := range 20 {
		a, b := make([]uint64, n), make([]uint64, n+1)
		for i := range a {
			a[i], b[i] = r.Uint64(), r.Uint64()
		}
		want := 0
		for i := range a {
			for k := range 64 {
				if a[i]>>k&1 != b[i]>>k&1 {
					want++
				}
			}
		}
		if got := Hamming(a, b); got != want {
			t.Fatalf("n %d: %d, want %d", n, got, want)
		}
	}
	if Hamming([]uint64{0b1011}, []uint64{0b0110}) != 3 || bits.OnesCount64(0) != 0 {
		t.Error("Hamming known answer")
	}
}
