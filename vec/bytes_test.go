package vec

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

func implementationsBytes() map[string]func(a, b []int8) int32 {
	m := map[string]func(a, b []int8) int32{"DotBytes": DotBytes, "Go": dotBytesGo}
	if useAVX2 {
		m["AVX2"] = func(a, b []int8) int32 { return dotBytesAVX2(a, b[:len(a)]) }
	}
	if useNEON {
		m["NEON"] = func(a, b []int8) int32 { return dotBytesNEON(a, b[:len(a)]) }
	}
	return m
}

type byteRowsFunc = func(q, data []int8, ids, out []int32)

// byteRowImplementations are DotBytesRows, its Go loop and its assembly with
// each distance of rowsAhead.
func byteRowImplementations() map[string]byteRowsFunc {
	m := map[string]byteRowsFunc{"DotBytesRows": DotBytesRows, "Go": dotBytesRowsGo}
	add := func(name string, f func(q, data []int8, ids, out []int32, ahead int)) {
		for _, ahead := range []int{0, nearAhead, farAhead} {
			m[name+" "+strconv.Itoa(ahead)] = func(q, data []int8, ids, out []int32) { f(q, data, ids, out, ahead) }
		}
	}
	if useAVX2 {
		add("AVX2", dotBytesRowsAVX2)
	}
	if useNEON {
		add("NEON", dotBytesRowsNEON)
	}
	return m
}

// dotBytesDef is the definition: the exact sum, wrapped into int32.
func dotBytesDef(a, b []int8) int32 {
	var s int64
	for j := range a {
		s += int64(a[j]) * int64(b[j])
	}
	return int32(s)
}

// randomByte is a value that DotBytes takes.
func randomByte(r *rand.Rand) int8 { return int8(r.IntN(255) - 127) }

// DotBytes, the Go code and the assembly equal the definition at lengths 0 to
// 300, with any b where a holds 0, as in the head of a row. So they do with
// every product at its largest, up to the longest sum that fits in int32 and
// one value beyond it.
func TestDotBytes(t *testing.T) {
	check := func(a, b []int8) {
		t.Helper()
		want := dotBytesDef(a, b)
		for name, dot := range implementationsBytes() {
			if got := dot(a, b); got != want {
				t.Fatalf("%d values: %s %d, want %d", len(a), name, got, want)
			}
		}
	}
	r := rand.New(rand.NewPCG(71, 1))
	for n := range 301 {
		for range 20 {
			a, b := make([]int8, n), make([]int8, n+r.IntN(3))
			for j := range b {
				b[j] = randomByte(r)
			}
			for j := range a {
				if a[j] = randomByte(r); r.IntN(4) == 0 {
					a[j], b[j] = 0, []int8{-128, int8(r.Uint32())}[r.IntN(2)]
				}
			}
			check(a, b)
		}
	}
	for _, x := range []int8{127, -127} {
		for _, y := range []int8{127, -127} {
			for _, n := range []int{64, 300, 133_144, 133_145} {
				a, b := slices.Repeat([]int8{x}, n), slices.Repeat([]int8{y}, n)
				check(a, b)
				if exact := int64(n) * int64(x) * int64(y); (int64(DotBytes(a, b)) == exact) != (n <= 133_144) {
					t.Fatalf("%d products of %d and %d: %d, the exact sum is %d", n, x, y, DotBytes(a, b), exact)
				}
			}
		}
	}
}

// DotBytesRows, its Go loop and its assembly equal DotBytes row by row for rows
// of 0 to 300 values, ids that name the first and the last row of data, repeat,
// or come in any order, and write nothing past the last id.
func TestDotBytesRowsEqualsDotBytes(t *testing.T) {
	r := rand.New(rand.NewPCG(71, 2))
	const rows, mark = 7, -987654321
	random := make([]int32, 64)
	for k := range random {
		random[k] = int32(r.IntN(rows))
	}
	for n := range 301 {
		q, data := make([]int8, n), make([]int8, rows*n)
		for j := range q {
			q[j] = randomByte(r)
		}
		for j := range data {
			data[j] = randomByte(r)
		}
		for _, ids := range [][]int32{nil, {0}, {rows - 1}, {0, rows - 1, 0, 3, rows - 1, rows - 1}, random} {
			want := make([]int32, len(ids)+1)
			for k, id := range ids {
				want[k] = DotBytes(q, data[int(id)*n:][:n])
			}
			want[len(ids)] = mark
			for name, f := range byteRowImplementations() {
				got := make([]int32, len(ids)+1)
				got[len(ids)] = mark
				if f(q, data, ids, got); !slices.Equal(got, want) {
					t.Fatalf("n %d, ids %v: %s %v, want %v", n, ids, name, got, want)
				}
			}
		}
	}
}

func TestDotBytesRowsPanics(t *testing.T) {
	q, data := []int8{1, 2}, []int8{1, 2, 3, 4, 5, 6, 7} // 3 rows and a part
	for name, c := range map[string]struct{ ids, out []int32 }{
		"negative id":     {[]int32{0, -1}, make([]int32, 2)},
		"id past the end": {[]int32{3}, make([]int32, 1)},
		"short out":       {[]int32{0, 1}, make([]int32, 1)},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			DotBytesRows(q, data, c.ids, c.out)
		}()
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
		want := dotBytesDef(a, b)
		for name, dot := range implementationsBytes() {
			if got := dot(a, b); got != want {
				t.Fatalf("%s %d, want %d", name, got, want)
			}
		}
	})
}

// BenchmarkDotBytesRows is BenchmarkDot32Rows for rows of one byte a value.
func BenchmarkDotBytesRows(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	data := make([]int8, 512<<20)
	for i := range data {
		data[i] = int8(i%255 - 127)
	}
	for _, size := range []struct {
		name  string
		bytes int
	}{{"32KB", 32 << 10}, {"512MB", len(data)}} {
		for _, n := range []int{100, 128, 200, 384, 768, 1536} {
			ids, out := make([]int32, 32<<14), make([]int32, 32)
			for k := range ids {
				ids[k] = r.Int32N(int32(size.bytes / n))
			}
			b.Run(size.name+"/"+strconv.Itoa(n), func(b *testing.B) {
				for k := 0; b.Loop(); k = (k + 32) % len(ids) {
					DotBytesRows(data[:n], data[:size.bytes], ids[k:k+32], out)
				}
			})
		}
	}
}
