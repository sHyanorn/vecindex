package vec

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// DotBytes, the Go code and the assembly equal the definition at lengths 0 to
// 300, with any b where a holds 0, as in the head of a row. So they do with
// every product at its largest, up to the longest sum that fits in int32 and
// one value beyond it.
func TestDotBytes(t *testing.T) {
	r := rand.New(rand.NewPCG(71, 1))
	for n := range 301 {
		for range 20 {
			a, b := randomBytes(r, n), randomBytes(r, n+r.IntN(3))
			for j := range a {
				if r.IntN(4) == 0 {
					a[j], b[j] = 0, []int8{-128, int8(r.Uint32())}[r.IntN(2)]
				}
			}
			dotBytesKernel.check(t, a, b)
		}
	}
	for _, x := range []int8{127, -127} {
		for _, y := range []int8{127, -127} {
			for _, n := range []int{64, 300, 133_144, 133_145} {
				a, b := slices.Repeat([]int8{x}, n), slices.Repeat([]int8{y}, n)
				dotBytesKernel.check(t, a, b)
				if exact := int64(n) * int64(x) * int64(y); (int64(DotBytes(a, b)) == exact) != (n <= 133_144) {
					t.Fatalf("%d products of %d and %d: %d, the exact sum is %d", n, x, y, DotBytes(a, b), exact)
				}
			}
		}
	}
}

func FuzzDotBytes(f *testing.F) {
	f.Add([]byte{1, 0, 129}, []byte{255, 128, 127})
	f.Fuzz(func(t *testing.T, x, y []byte) {
		n := min(len(x), len(y))
		a, b := make([]int8, n), make([]int8, n)
		for j := range n {
			a[j], b[j] = int8(x[j]), int8(y[j])
			if a[j] != 0 {
				a[j], b[j] = max(a[j], -127), max(b[j], -127)
			}
		}
		dotBytesKernel.check(t, a, b)
	})
}
