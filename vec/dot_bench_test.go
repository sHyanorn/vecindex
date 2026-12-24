package vec

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

// BenchmarkDot uses nothing but Dot, so that scripts/bench-compare.sh can
// run it on a commit from before Dot changed.
func BenchmarkDot(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, n := range []int{64, 100} {
		x, y := benchVector(r, n), benchVector(r, n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var s float64
			for b.Loop() {
				s += Dot(x, y)
			}
			_ = s
		})
	}
}

// BenchmarkDot32 uses nothing but Dot32, for the same reason.
func BenchmarkDot32(b *testing.B) { benchPair(b, Dot32) }

func BenchmarkL2Sq32(b *testing.B) { benchPair(b, L2Sq32) }

func benchPair(b *testing.B, f func(a, b []float32) float32) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, n := range []int{64, 100, 128, 200, 384, 768} {
		x, y := benchVector(r, n), benchVector(r, n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var s float32
			for b.Loop() {
				s += f(x, y)
			}
			_ = s
		})
	}
}

// BenchmarkDot32Rows and BenchmarkL2Sq32Rows take 32 rows per operation at
// random places in 32 KB, where all are in the cache, and in 512 MB, where
// few are, as in a search of a large graph.
func BenchmarkDot32Rows(b *testing.B) { benchRows(b, Dot32Rows) }

func BenchmarkL2Sq32Rows(b *testing.B) { benchRows(b, L2Sq32Rows) }

func benchRows(b *testing.B, f rowsFunc) {
	r := rand.New(rand.NewPCG(1, 1))
	data := make([]float32, 128<<20)
	for i := range data {
		data[i] = float32(i%1021) / 1021
	}
	for _, size := range []struct {
		name   string
		values int
	}{{"32KB", 8 << 10}, {"512MB", len(data)}} {
		for _, n := range []int{100, 128, 200, 384, 768} {
			ids, out := make([]int32, 32<<14), make([]float32, 32)
			for k := range ids {
				ids[k] = r.Int32N(int32(size.values / n))
			}
			b.Run(size.name+"/"+strconv.Itoa(n), func(b *testing.B) {
				for k := 0; b.Loop(); k = (k + 32) % len(ids) {
					f(data[:n], data[:size.values], ids[k:k+32], out)
				}
			})
		}
	}
}

func benchVector(r *rand.Rand, n int) []float32 {
	v := make([]float32, n)
	for i := range v {
		v[i] = float32(r.NormFloat64())
	}
	return v
}

// BenchmarkDotInt8 and BenchmarkHamming run at the dimensions of the
// models retrieval-lab serves.
func BenchmarkDotInt8(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, n := range []int{384, 768, 1024} {
		c, v := make([]int8, n), make([]int16, n)
		for j := range n {
			c[j], v[j] = int8(r.Uint32()), int16(r.IntN(2*QueryMax(n)+1)-QueryMax(n))
		}
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var s int32
			for b.Loop() {
				s += DotInt8(c, v)
			}
			_ = s
		})
	}
}

func BenchmarkHamming(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, n := range []int{384, 768, 1024} {
		x, y := make([]uint64, Words(n)), make([]uint64, Words(n))
		for i := range x {
			x[i], y[i] = r.Uint64(), r.Uint64()
		}
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			s := 0
			for b.Loop() {
				s += Hamming(x, y)
			}
			_ = s
		})
	}
}
