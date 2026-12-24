// Command four compares the AVX-512, AVX2 and Go kernels of 258e94e and plain
// ones, written from the text of D004, on random input, to the bit.
//
//	four DURATION [SEED]
//
// q, the rows, the ids and the results each end where a page begins that may
// not be read, or start right after one, at any offset of 4 bytes. A read or a
// write outside them ends the program with a fault.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"amd/lib/both/vec"

	"golang.org/x/sys/unix"
)

// plain is D004: 32 partial sums over the full blocks of 32, the first 8 also
// over the remaining blocks of 8, the lanes, then the last values one by one.
// Every step is rounded to float32.
func plain(a, b []float32, l2 bool) float32 {
	term := func(i int) float32 {
		if l2 {
			d := float32(a[i] - b[i])
			return float32(d * d)
		}
		return float32(a[i] * b[i])
	}
	var s [32]float32
	n := len(a)
	for i := 0; i < n-n%32; i++ {
		s[i%32] = float32(s[i%32] + term(i))
	}
	for i := n - n%32; i < n-n%8; i++ {
		s[i%8] = float32(s[i%8] + term(i))
	}
	var l [8]float32
	for i := range l {
		x, y := float32(s[i]+s[8+i]), float32(s[16+i]+s[24+i])
		l[i] = float32(x + y)
	}
	x := float32(float32(l[0]+l[4]) + float32(l[2]+l[6]))
	y := float32(float32(l[1]+l[5]) + float32(l[3]+l[7]))
	sum := float32(x + y)
	for i := n - n%8; i < n; i++ {
		sum = float32(sum + term(i))
	}
	return sum
}

func plainInt8(c []int8, v []int16) int32 {
	var s int64
	for i := range c {
		s += int64(c[i]) * int64(v[i])
	}
	return int32(s)
}

// arena is memory with a page before and after it that may not be read.
type arena struct{ mem []byte }

func newArena(size int) arena {
	page := os.Getpagesize()
	size = (size + page - 1) / page * page
	m, err := unix.Mmap(-1, 0, size+2*page, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
	if err != nil {
		log.Fatal(err)
	}
	for _, edge := range [][]byte{m[:page], m[page+size:]} {
		if err := unix.Mprotect(edge, unix.PROT_NONE); err != nil {
			log.Fatal(err)
		}
	}
	return arena{m[page : page+size]}
}

// take returns n values of T at the end of a, at its start, or near either.
func take[T any](a arena, r *rand.Rand, n int) []T {
	size := int(unsafe.Sizeof(*new(T)))
	if n == 0 {
		return unsafe.Slice((*T)(unsafe.Pointer(&a.mem[0])), 1)[:0]
	}
	free := len(a.mem)/size - n
	off := free
	switch r.IntN(6) {
	case 0:
		off = 0
	case 1:
		off = min(free, r.IntN(16))
	case 2:
		off = max(0, free-r.IntN(16))
	}
	return unsafe.Slice((*T)(unsafe.Pointer(&a.mem[off*size])), n)
}

var special = []float32{0, float32(math.Copysign(0, -1)), 1, -1, math.MaxFloat32, -math.MaxFloat32, math.SmallestNonzeroFloat32,
	-math.SmallestNonzeroFloat32, 1.1754944e-38, 1e-20, -1e-20, 1e19, -1e19, 1.8446744e19, float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), 16777216, 1.0000001}

func fill(s []float32, r *rand.Rand, mode int) {
	for i := range s {
		switch mode {
		case 0: // ordinary
			s[i] = r.Float32()*2 - 1
		case 1: // any bits
			s[i] = math.Float32frombits(r.Uint32())
		case 2: // magnitudes far apart: every other order gives other bits
			s[i] = float32(math.Ldexp(r.Float64()*2-1, r.IntN(40)-20))
		case 3: // a few special values among ordinary ones
			s[i] = r.Float32()*2 - 1
			if r.IntN(16) == 0 {
				s[i] = special[r.IntN(len(special))]
			}
		case 4: // special values
			s[i] = special[r.IntN(len(special))]
		case 5: // products and sums at the end of the range
			s[i] = float32(math.Ldexp(r.Float64()*2-1, r.IntN(8)+58))
		case 6: // results below the normal range
			s[i] = float32(math.Ldexp(r.Float64()*2-1, r.IntN(12)-75))
		}
	}
}

func same(a, b float32) bool {
	return math.Float32bits(a) == math.Float32bits(b) || a != a && b != b
}

func length(r *rand.Rand) int {
	switch r.IntN(8) {
	case 0:
		return r.IntN(9)
	case 1:
		return 32*r.IntN(20) + r.IntN(3)
	case 2:
		return max(0, 32*r.IntN(20)-r.IntN(3))
	case 3:
		return r.IntN(2100)
	}
	return r.IntN(300)
}

var cases, values, nans, payloads atomic.Int64

func main() {
	for_, err := time.ParseDuration(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	seed := uint64(time.Now().UnixNano())
	if len(os.Args) > 2 {
		if seed, err = strconv.ParseUint(os.Args[2], 10, 64); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("seed %d, AVX2 %v, AVX-512 %v\n", seed, vec.UseAVX2, vec.UseAVX512)
	kernels := map[string]vec.Kernels{"Go": vec.Go}
	if vec.UseAVX2 {
		kernels["AVX2"] = vec.AVX2
	}
	if vec.UseAVX512 {
		kernels["AVX512"] = vec.AVX512
	}
	end := time.Now().Add(for_)
	var wg sync.WaitGroup
	for w := range runtime.NumCPU() {
		wg.Go(func() { run(rand.New(rand.NewPCG(seed, uint64(w))), kernels, end) })
	}
	wg.Wait()
	fmt.Printf("%d cases, %d results equal in %d kernels and the plain form; %d NaN, of which %d with another payload\n",
		cases.Load(), values.Load(), len(kernels), nans.Load(), payloads.Load())
}

func run(r *rand.Rand, kernels map[string]vec.Kernels, end time.Time) {
	const maxRows, maxIDs = 40, 120
	qa, da, ia, oa := newArena(4*2200), newArena(4*2200*maxRows), newArena(4*maxIDs), newArena(4*(maxIDs+2))
	ca, va := newArena(2200), newArena(2*2200)
	fail := func(what, k string, args ...any) {
		log.Fatalf("DIFFERENT: %s %s: %v", what, k, args)
	}
	for time.Now().Before(end) {
		n, l2 := length(r), r.IntN(2) == 0
		q, rows := take[float32](qa, r, n), 1+r.IntN(maxRows)
		data := take[float32](da, r, n*rows)
		fill(q, r, r.IntN(7))
		fill(data, r, r.IntN(7))
		if l2 && r.IntN(4) == 0 && n > 0 { // rows equal to q, or nearly
			i := r.IntN(rows)
			copy(data[i*n:], q)
			data[i*n+r.IntN(n)] += 0.5
		}
		ids := take[int32](ia, r, r.IntN(maxIDs+1))
		for i := range ids {
			ids[i] = int32(r.IntN(rows)) // repeats, in any order
			if r.IntN(8) == 0 {
				ids[i] = int32(rows - 1)
			}
		}
		want := make([]float32, len(ids))
		for i, id := range ids {
			want[i] = plain(q, data[int(id)*n:][:n], l2)
		}
		for name, k := range kernels {
			one, many := k.Dot, k.DotRows
			if l2 {
				one, many = k.L2, k.L2Rows
			}
			for i, id := range ids {
				if got := one(q, data[int(id)*n:][:n]); !same(got, want[i]) {
					fail("pair", name, "l2", l2, "n", n, got, want[i])
				}
			}
			// The three distances of D046, and others.
			ahead := []int{0, 4 << 10, 6 << 10, r.IntN(1 << 16)}[r.IntN(4)]
			out := take[float32](oa, r, len(ids))
			if len(ids) == 0 && n == 0 {
				continue
			}
			mark := func(b []byte) (sum uint32) {
				for i := range b {
					sum = sum*31 + uint32(b[i])
				}
				return sum
			}
			for i := range out {
				out[i] = 42
			}
			before := mark(oa.mem)
			many(q, data, ids, out, ahead)
			for i := range out {
				if !same(out[i], want[i]) {
					fail("rows", name, "l2", l2, "n", n, "ahead", ahead, "ids", len(ids), "at", i, out[i], want[i])
				}
				if out[i] != out[i] {
					nans.Add(1)
					if math.Float32bits(out[i]) != math.Float32bits(want[i]) {
						payloads.Add(1)
					}
				}
				out[i] = 42
			}
			if mark(oa.mem) != before {
				fail("rows", name, "wrote outside out", "n", n, "ids", len(ids))
			}
			values.Add(int64(2 * len(ids)))
		}
		c, v := take[int8](ca, r, n), take[int16](va, r, n)
		wide := r.IntN(2) == 0
		for i := range c {
			c[i], v[i] = int8(r.Uint32()), int16(r.Uint32())
			if wide { // the ends of both ranges: sums that wrap around
				c[i], v[i] = -128, -32768
				if r.IntN(50) == 0 {
					c[i] = 127
				}
			}
		}
		for name, k := range kernels {
			if got, want := k.DotInt8(c, v), plainInt8(c, v); got != want {
				fail("DotInt8", name, "n", n, got, want)
			}
			values.Add(1)
		}
		cases.Add(1)
	}
}
