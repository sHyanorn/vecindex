package codes

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

// kernels runs f with each kernel that the CPU has.
func kernels(f func(name string)) {
	avx2, vnni := useAVX2, useVNNI
	defer func() { useAVX2, useVNNI = avx2, vnni }()
	if vnni {
		f("VNNI")
	}
	if useVNNI = false; avx2 {
		f("AVX2")
	}
	useAVX2 = false
	f("Go")
}

// TestDot compares each kernel with the exact sum, at every length up to 300
// and with all products at their largest, where VPMADDUBSW is nearest to the
// end of int16.
func TestDot(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	kernels(func(name string) {
		for n := range 301 {
			rows := make([]int8, 3*n)
			for _, fill := range []func() int8{
				func() int8 { return int8(r.IntN(255) - 127) },
				func() int8 { return 127 },
				func() int8 { return -127 },
				func() int8 { return int8(254*r.IntN(2) - 127) },
			} {
				for i := range rows {
					rows[i] = fill()
				}
				q := rows[n : 2*n]
				var want [3]int32
				for i := range rows {
					want[i/n] += int32(rows[i]) * int32(q[i%n])
				}
				out := make([]int32, 3)
				if n > 0 {
					DotRows(q, rows, []int32{2, 0, 1}, out)
				}
				for i, k := range []int{2, 0, 1} {
					if got := Dot(q, rows[k*n:(k+1)*n]); got != want[k] || out[i] != want[k] {
						t.Fatalf("%s, %d values: Dot %d, DotRows %d, want %d", name, n, got, out[i], want[k])
					}
				}
			}
		}
	})
}

// BenchmarkRows scores 32 rows per operation, at random places in 32 KB,
// where all are in the cache, and in 512 MB, where few are: float32 by vec, a
// byte a value here, and a byte a value with a query of int16 by vec.DotInt8.
// Run it with GODEBUG=cpu.avx512f=off for vec's AVX2, and cpu.avx2=off for its
// Go code.
func BenchmarkRows(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, dim := range []int{128, 512, 768, 1536} {
		for _, size := range []int{32 << 10, 512 << 20} {
			ids := make([]int32, 1<<16)
			run := func(kernel string, rows int, f func(ids []int32)) {
				for i := range ids {
					ids[i] = int32(r.IntN(rows))
				}
				b.Run(fmt.Sprintf("%d/%dKB/%s", dim, size>>10, kernel), func(b *testing.B) {
					i := 0
					for b.Loop() {
						f(ids[i : i+32])
						i = (i + 32) % len(ids)
					}
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/32, "ns/row")
				})
			}
			f, fq, fout := make([]float32, size/4), make([]float32, dim), make([]float32, 32)
			for i := range f {
				f[i] = float32(i%1021) / 1021
			}
			run("float32", len(f)/dim, func(ids []int32) { vec.Dot32Rows(fq, f, ids, fout) })
			f = nil
			c, q, out, wide := make([]int8, size), make([]int8, dim), make([]int32, 32), make([]int16, dim)
			for i := range c {
				c[i] = int8(i%255 - 127)
			}
			for i := range q {
				q[i], wide[i] = int8(i%255-127), int16(i)
			}
			run("byte-int16", len(c)/dim, func(ids []int32) {
				for k, id := range ids {
					out[k] = vec.DotInt8(c[int(id)*dim:][:dim], wide)
				}
			})
			kernels(func(name string) {
				run("byte-"+strings.ToLower(name), len(c)/dim, func(ids []int32) { DotRows(q, c, ids, out) })
			})
		}
	}
}
