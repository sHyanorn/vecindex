package vec

import (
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

// Each kernel, its Go code and its assembly follow the definition to the bit.

func TestDot(t *testing.T)    { dotKernel.checkLengths(t, randomVector, randomVector) }
func TestDot32(t *testing.T)  { dot32Kernel.checkLengths(t, randomVector, randomVector) }
func TestL2Sq32(t *testing.T) { l2Sq32Kernel.checkLengths(t, randomVector, randomVector) }

// special is a pair of rows and what every form of a kernel gives for it.
type special[R number] struct {
	a, b []float32
	want R
}

func checkSpecial[R number](t *testing.T, k kernel[float32, float32, R], cases []special[R]) {
	for i, c := range cases {
		for name, f := range k.forms {
			if got := f(c.a, c.b); got != c.want && bitsOf(got) != bitsOf(c.want) {
				t.Errorf("case %d: %s %v, want %v", i, name, got, c.want)
			}
		}
	}
}

func TestSpecialValues(t *testing.T) {
	const most, least = math.MaxFloat32, math.SmallestNonzeroFloat32
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	ones := []float32{1, 1, 1, 1, 1, 1, 1, 1, 1}
	t.Run("Dot", func(t *testing.T) {
		checkSpecial(t, dotKernel, []special[float64]{
			{nil, nil, 0},
			{[]float32{most}, []float32{most}, float64(most) * most},
			{[]float32{least}, []float32{least}, float64(least) * least},
			{[]float32{inf, 1}, ones, math.Inf(1)},
			{[]float32{inf, -inf}, ones, math.NaN()},
			{[]float32{nan, 1, 2, 3, 4}, ones, math.NaN()},
		})
	})
	t.Run("Dot32", func(t *testing.T) {
		checkSpecial(t, dot32Kernel, []special[float32]{
			{nil, nil, 0},
			{[]float32{most}, []float32{2}, inf},
			{[]float32{least}, []float32{0.5}, 0},
			{[]float32{inf, 1}, ones, inf},
			{[]float32{inf, -inf}, ones, nan},
			{[]float32{nan, 1, 2, 3, 4, 5, 6, 7, 8}, ones, nan},
		})
	})
	t.Run("L2Sq32", func(t *testing.T) {
		checkSpecial(t, l2Sq32Kernel, []special[float32]{
			{nil, nil, 0},
			{[]float32{1, 2, 3}, []float32{1, 2, 3}, 0},
			{[]float32{float32(math.Copysign(0, -1))}, []float32{0}, 0},
			{[]float32{most}, []float32{-most}, inf},
			{[]float32{2e19}, []float32{0}, inf},
			{[]float32{least}, []float32{0}, 0},
			{[]float32{inf, 1}, []float32{0, 1}, inf},
			{[]float32{-inf, 1}, []float32{0, 1}, inf},
			{[]float32{inf}, []float32{inf}, nan},
			{[]float32{nan, 1, 2, 3, 4, 5, 6, 7, 8}, ones, nan},
		})
	})
}

// Each result is within the usual bound of the exact one, γ_n = n u / (1 - n u)
// times the sum of the terms' magnitudes, where u is half the distance from 1 to
// the next value and n the number of roundings that a term can go through: one for
// each addition, and for L2Sq32 three for its difference and its square.
func TestAccuracy(t *testing.T) {
	const prec = 2000
	product := func(a, b float32) *big.Float {
		return new(big.Float).SetPrec(prec).Mul(big.NewFloat(float64(a)), big.NewFloat(float64(b)))
	}
	square := func(a, b float32) *big.Float {
		d := new(big.Float).SetPrec(prec).Sub(big.NewFloat(float64(a)), big.NewFloat(float64(b)))
		return d.Mul(d, d)
	}
	r := rand.New(rand.NewPCG(9, 9))
	for _, k := range []struct {
		name string
		f    func(a, b []float32) float64
		term func(a, b float32) *big.Float
		more int
		u    float64
	}{
		{"Dot", Dot, product, 0, 0x1p-53},
		{"Dot32", func(a, b []float32) float64 { return float64(Dot32(a, b)) }, product, 0, 0x1p-24},
		{"L2Sq32", func(a, b []float32) float64 { return float64(L2Sq32(a, b)) }, square, 3, 0x1p-24},
	} {
		for range 200 {
			n := r.IntN(300)
			a, b := randomVector(r, n), randomVector(r, n)
			exact, magnitude := new(big.Float).SetPrec(prec), new(big.Float).SetPrec(prec)
			for i := range a {
				term := k.term(a[i], b[i])
				exact.Add(exact, term)
				magnitude.Add(magnitude, term.Abs(term))
			}
			want, _ := exact.Float64()
			sum, _ := magnitude.Float64()
			nu := float64(n+k.more) * k.u
			if off, bound := math.Abs(k.f(a, b)-want), nu/(1-nu)*sum; off > bound {
				t.Fatalf("%s of %d values: off by %g, bound %g", k.name, n, off, bound)
			}
		}
	}
}
