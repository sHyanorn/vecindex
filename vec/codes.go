package vec

import (
	"fmt"
	"math"
	"math/bits"
)

// Int8 is the range of an int8 code: per dimension the smallest and largest
// value over the rows it was fitted on (D009). Value x of dimension j codes
// as round((x - Min[j]) / s_j) - 128 with s_j = (Max[j] - Min[j]) / 255,
// rounding half to even, so Min[j] codes as -128, Max[j] as 127, and
// Min[j] + (c + 128) s_j is within s_j / 2 of x. A dimension whose Min and
// Max are equal codes every value as -128.
type Int8 struct {
	Min, Max []float32
}

// FitInt8 returns the range of the rows of data, dim values each. A value
// that is NaN or infinite is an error.
func FitInt8(data []float32, dim int) (Int8, error) {
	if dim <= 0 || len(data)%dim != 0 || len(data) == 0 {
		return Int8{}, fmt.Errorf("vec: %d values do not form one or more rows of %d", len(data), dim)
	}
	q := Int8{Min: append([]float32(nil), data[:dim]...), Max: append([]float32(nil), data[:dim]...)}
	for i, x := range data {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return Int8{}, fmt.Errorf("vec: row %d, dimension %d is %v", i/dim, i%dim, x)
		}
		j := i % dim
		q.Min[j] = min(q.Min[j], x)
		q.Max[j] = max(q.Max[j], x)
	}
	return q, nil
}

// Step is s_j, the width of dimension j's buckets.
func (q Int8) Step(j int) float64 { return (float64(q.Max[j]) - float64(q.Min[j])) / 255 }

// Encode writes x's code into dst and panics if dst is shorter. A value
// outside the range codes as the nearer end, -128 or 127.
func (q Int8) Encode(x []float32, dst []int8) {
	if len(x) != len(q.Min) {
		panic(fmt.Sprintf("vec: Encode of %d values with a range of %d", len(x), len(q.Min)))
	}
	dst = dst[:len(x):len(dst)] // as in Dot
	for j, v := range x {
		u := 0.0
		if s := q.Step(j); s > 0 {
			u = min(max(math.RoundToEven((float64(v)-float64(q.Min[j]))/s), 0), 255)
		}
		dst[j] = int8(int(u) - 128)
	}
}

// Query writes into dst the int16 query that DotInt8 takes with the codes:
// v_j = round(w_j (Qmax / A)), w_j = x_j s_j, A the largest |w_j|,
// rounding half to even. Then x · decode(c) = Σ x_j Min[j] + 128 Σ w_j +
// (A / Qmax) DotInt8(c, v), up to the rounding of v, and the first two
// terms are the same for every code, so DotInt8 orders codes as the inner
// product with their decoded rows does. Qmax is the largest value up to
// 32767 for which DotInt8 cannot overflow over len(x) dimensions:
// 128 len(x) Qmax < 2^31. It panics if dst is shorter than x.
func (q Int8) Query(x []float32, dst []int16) {
	if len(x) != len(q.Min) {
		panic(fmt.Sprintf("vec: Query of %d values with a range of %d", len(x), len(q.Min)))
	}
	dst = dst[:len(x):len(dst)] // as in Dot
	clear(dst)
	if len(x) == 0 {
		return
	}
	qmax := float64(QueryMax(len(x)))
	var a float64
	for j, v := range x {
		a = max(a, math.Abs(float64(float64(v)*q.Step(j))))
	}
	if a == 0 {
		return
	}
	f := qmax / a
	for j, v := range x {
		w := float64(float64(v) * q.Step(j))
		dst[j] = int16(math.RoundToEven(float64(w * f)))
	}
}

// QueryMax is Qmax of Query for dim dimensions. From 2^24 dimensions up it
// is 0, and Query writes zeros.
func QueryMax(dim int) int {
	switch {
	case dim <= 0:
		return math.MaxInt16
	case dim > math.MaxInt32/128:
		// 128 dim would exceed 2^31 - 1, and overflow where int has 32 bits.
		return 0
	}
	return min(math.MaxInt16, math.MaxInt32/(128*dim))
}

// DotInt8 is the inner product of a code and an int16 query, summed in
// int32. It panics if v is shorter than c. The sum is exact unless it
// overflows, which a query from Query with codes from Encode of the same
// dimension cannot; int32 addition wraps around and is associative, so the
// assembly, which runs on arm64 and on amd64 CPUs with AVX-512 or with AVX2
// and FMA (the checks of the other kernels), and the Go code give the same
// result to the bit in any case.
func DotInt8(c []int8, v []int16) int32 {
	v = v[:len(c):len(v)] // as in Dot
	if useAVX512 {
		return dotInt8AVX512(c, v)
	}
	if useAVX2 {
		return dotInt8AVX2(c, v)
	}
	if useNEON {
		return dotInt8NEON(c, v)
	}
	return dotInt8Go(c, v)
}

func dotInt8Go(c []int8, v []int16) int32 {
	v = v[:len(c)]
	var s int32
	for j, x := range c {
		s += int32(x) * int32(v[j])
	}
	return s
}

// Words is the number of uint64 words SignBits writes for dim dimensions.
func Words(dim int) int { return (dim + 63) / 64 }

// SignBits writes x's binary code into dst: bit j%64 of word j/64 is set
// where x_j > 0 (D010). Zero, negative zero and NaN give 0; bits past
// len(x) are 0. It panics if dst has fewer than Words(len(x)) words.
func SignBits(x []float32, dst []uint64) {
	dst = dst[:Words(len(x)):len(dst)] // as in Dot
	clear(dst)
	for j, v := range x {
		if v > 0 {
			dst[j/64] |= 1 << (j % 64)
		}
	}
}

// Hamming is the number of bits that differ between a and b. It panics if b is
// shorter than a.
func Hamming(a, b []uint64) int {
	b = b[:len(a):len(b)] // as in Dot
	n := 0
	for i, w := range a {
		n += bits.OnesCount64(w ^ b[i])
	}
	return n
}
