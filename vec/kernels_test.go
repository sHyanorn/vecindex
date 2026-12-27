package vec

import (
	"math"
	"math/rand/v2"
	"testing"
)

// Which assembly runs depends on the CPU, so a log must be able to say which
// it was: go test -v -run TestAVX512 ./vec. The other tests of this package
// go through the lists of implementations, which hold the AVX-512 kernels
// only where they run.
func TestAVX512(t *testing.T) {
	if !useAVX512 {
		t.Skip("NOT TESTED HERE: the AVX-512 kernels, which vec does not use on this CPU and operating system, or GODEBUG turns off")
	}
	t.Log("the AVX-512 kernels run on this CPU, and the tests of this package cover them")
}

// aKernel is one implementation of a kernel. run returns the bits of its
// result over n values and of the Go code's: a[off:] and b[off/2:], or for
// DotInt8 the codes and the query from there, or for DotBytes the bytes.
type aKernel struct {
	name string
	run  func(n, off int) (got, want uint64)
	// three is the result where one pair of values is 3 and 2, for L2 3 and
	// 0, and every other first value is 0, for L2 the second too.
	three uint64
}

// pairs is the input of the kernels: float32 values for most, codes and a
// query for DotInt8, and bytes from -127 to 127 for DotBytes.
type pairs struct {
	a, b []float32
	c    []int8
	v    []int16
	d, e []int8
}

func newPairs(n int) pairs {
	return pairs{make([]float32, n), make([]float32, n), make([]int8, n), make([]int16, n), make([]int8, n), make([]int8, n)}
}

// resultBits is x's bits, the same for every NaN: its sign and payload are
// not part of a kernel's definition.
func resultBits(x float64) uint64 {
	if math.IsNaN(x) {
		return math.MaxUint64
	}
	return math.Float64bits(x)
}

// kernels returns every implementation that runs on this CPU over p.
func kernels(p pairs) []aKernel {
	var out []aKernel
	for name, f := range implementations() {
		out = append(out, aKernel{"Dot " + name, func(n, off int) (uint64, uint64) {
			a, b := p.a[off:][:n:n], p.b[off/2:][:n:n]
			return resultBits(f(a, b)), resultBits(dotGo(a, b))
		}, resultBits(6)})
	}
	for _, k := range []struct {
		name  string
		code  func(a, b []float32) float32
		impls map[string]func(a, b []float32) float32
		rows  map[string]rowsFunc
		three float64
	}{
		{"Dot32", dot32Go, implementations32(), rowImplementations(), 6},
		{"L2Sq32", l2Sq32Go, implementationsL2(), l2RowImplementations(), 9},
	} {
		add := func(name string, f func(a, b []float32) float32) {
			out = append(out, aKernel{k.name + name, func(n, off int) (uint64, uint64) {
				a, b := p.a[off:][:n:n], p.b[off/2:][:n:n]
				return resultBits(float64(f(a, b))), resultBits(float64(k.code(a, b)))
			}, resultBits(k.three)})
		}
		for name, f := range k.impls {
			add(" "+name, f)
		}
		for name, rows := range k.rows {
			ids, sum := []int32{0}, make([]float32, 1)
			add("Rows "+name, func(a, b []float32) float32 {
				if len(a) == 0 {
					return 0 // which the exported function returns without the kernel
				}
				rows(a, b, ids, sum)
				return sum[0]
			})
		}
	}
	for name, f := range implementationsInt8() {
		out = append(out, aKernel{"DotInt8 " + name, func(n, off int) (uint64, uint64) {
			c, v := p.c[off:][:n:n], p.v[off/2:][:n:n]
			return uint64(uint32(f(c, v))), uint64(uint32(dotInt8Go(c, v)))
		}, 6})
	}
	addBytes := func(name string, f func(a, b []int8) int32) {
		out = append(out, aKernel{"DotBytes" + name, func(n, off int) (uint64, uint64) {
			d, e := p.d[off:][:n:n], p.e[off/2:][:n:n]
			return uint64(uint32(f(d, e))), uint64(uint32(dotBytesGo(d, e)))
		}, 6})
	}
	for name, f := range implementationsBytes() {
		addBytes(" "+name, f)
	}
	for name, rows := range byteRowImplementations() {
		ids, sum := []int32{0}, make([]int32, 1)
		addBytes("Rows "+name, func(a, b []int8) int32 {
			if len(a) == 0 {
				return 0 // as above
			}
			rows(a, b, ids, sum)
			return sum[0]
		})
	}
	return out
}

// AVX-512, AVX2 and the Go code give the same bits, and so do the exported
// functions, whichever they choose: at every length from 0 to 300 from every
// offset in a cache line, on random values, on values at the ends of their
// range, on subnormal ones, and with infinities and NaN.
func TestKernelsUnaligned(t *testing.T) {
	const n, offsets = 300, 64
	r := rand.New(rand.NewPCG(21, 21))
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	finite := []float32{0, float32(math.Copysign(0, -1)), 1, -1, math.SmallestNonzeroFloat32, -math.SmallestNonzeroFloat32, 0x1p-126, 1e19, -1e19, math.MaxFloat32, -math.MaxFloat32}
	for name, ends := range map[string][]float32{
		"random":          nil,
		"finite":          finite,
		"subnormal":       {0x1p-149, -0x1p-140, 0x1.8p-130, -0x1.fp-127, 0x1p-126, 3, -0x1p-10}, // some sums and products are subnormal, some differences too
		"with infinities": {0, 1, -2, inf},
		"with NaN":        append([]float32{inf, -inf, nan}, finite...),
	} {
		p := newPairs(n + offsets)
		copy(p.a, randomVector(r, len(p.a)))
		copy(p.b, randomVector(r, len(p.b)))
		for i := range p.c {
			p.c[i], p.v[i] = int8(r.Uint32()), int16(r.Uint32())
			p.d[i], p.e[i] = randomByte(r), randomByte(r)
			if ends != nil {
				p.c[i], p.v[i] = []int8{-128, 127, 0}[r.IntN(3)], []int16{-32768, 32767, 0}[r.IntN(3)]
				p.d[i], p.e[i] = []int8{-127, 127, 0}[r.IntN(3)], []int8{-127, 127, 0}[r.IntN(3)]
				if r.IntN(4) > 0 {
					p.a[i], p.b[i] = ends[r.IntN(len(ends))], ends[r.IntN(len(ends))]
				}
			}
		}
		for _, k := range kernels(p) {
			for m := range n + 1 {
				for off := range offsets {
					if got, want := k.run(m, off); got != want {
						t.Fatalf("%s, %s, %d values from %d on: %x, want %x", k.name, name, m, off, got, want)
					}
				}
			}
		}
	}
}

// Every value counts once at every place: where one pair differs from 0 the
// result is that pair's term. A lane, a block or a last value that a kernel
// drops, or counts twice, fails here at its place.
func TestKernelsCountEveryValue(t *testing.T) {
	const n = 300
	p := newPairs(n)
	for _, k := range kernels(p) {
		second := float32(2)
		if k.three == resultBits(9) {
			second = 0
		}
		for i := range n {
			p.b[i], p.v[i], p.e[i] = second, 2, 2
		}
		for m := 1; m <= n; m++ {
			for i := range m {
				p.a[i], p.c[i], p.d[i] = 3, 3, 3
				if got, _ := k.run(m, 0); got != k.three {
					t.Fatalf("%s, %d values, all 0 but the one at %d: %x, want %x", k.name, m, i, got, k.three)
				}
				p.a[i], p.c[i], p.d[i] = 0, 0, 0
			}
		}
	}
}

// The rows of large data are asked for further ahead (D046), but for ids that
// follow each other, as in a scan of all rows.
func TestRowsAhead(t *testing.T) {
	const near, far = nearData / 4, farData / 4 // in values
	random, all := []int32{5, 2, 9, 7}, make([]int32, 1000)
	for i := range all {
		all[i] = int32(i)
	}
	for _, c := range []struct {
		name   string
		values int
		ids    []int32
		want   int
	}{
		{"no data", 0, random, 0},
		{"below 16 MiB", near - 1, random, 0},
		{"16 MiB", near, random, nearAhead},
		{"below 256 MiB", far - 1, random, nearAhead},
		{"256 MiB", far, random, farAhead},
		{"no ids", far, nil, 0},
		{"one id", far, []int32{8}, 0},
		{"all rows in order", far, all, 0},
		{"rows in order from the middle on", far, all[400:], 0},
		{"rows in order in 16 MiB", near, all, 0},
		{"rows in order, one left out", far, append(all[:500:500], all[501:]...), farAhead},
		{"rows in order, one twice", far, append(all[:500:500], all[499:]...), farAhead},
		{"rows in falling order", far, []int32{4, 3, 2, 1}, farAhead},
		{"one row again and again", far, []int32{3, 3, 3}, farAhead},
		{"out of order between two ends that fit", far, []int32{10, 90, 5, 13}, 0},
	} {
		if got := rowsAhead(c.values, c.ids); got != c.want {
			t.Errorf("%s: %d bytes ahead, want %d", c.name, got, c.want)
		}
	}
}
