package vec

import "fmt"

// Dot is the inner product, accumulated in float64. len(b) must be at
// least len(a). The additions follow one fixed order, the one AVX2 runs
// fastest in (D053): 16 partial sums over the full blocks of 16 elements,
// the first 4 of them also over the remaining blocks of 4, then the lanes,
// then the last elements one at a time. On amd64 with AVX2 and FMA and on
// arm64 it runs in assembly, elsewhere in Go, with the same result to the bit:
// a product of two float32 values is exact in float64, so fusing it with the
// addition changes nothing.
func Dot(a, b []float32) float64 {
	b = b[:len(a)]
	if useAVX2 {
		return dotAVX2(a, b)
	}
	if useNEON {
		return dotNEON(a, b)
	}
	return dotGo(a, b)
}

func dotGo(a, b []float32) float64 {
	b = b[:len(a)]
	var acc [4][4]float64 // acc[j][l] sums elements 16i + 4j + l
	i := 0
	for ; i+16 <= len(a); i += 16 {
		x, y := a[i:i+16:i+16], b[i:i+16:i+16]
		for j := range 4 {
			for l := range 4 {
				acc[j][l] += float64(x[4*j+l]) * float64(y[4*j+l])
			}
		}
	}
	for ; i+4 <= len(a); i += 4 {
		for l := range 4 {
			acc[0][l] += float64(a[i+l]) * float64(b[i+l])
		}
	}
	var v [4]float64
	for l := range 4 {
		v[l] = (acc[0][l] + acc[1][l]) + (acc[2][l] + acc[3][l])
	}
	s := (v[0] + v[2]) + (v[1] + v[3])
	for ; i < len(a); i++ {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}

// Dot32 is the inner product in float32, for the HNSW index and MMR, where
// float32 rounding is enough. len(b) must be at least len(a). Each product
// is rounded to float32 and the additions follow one fixed order (D055): 32
// partial sums over the full blocks of 32 elements, the first 8 of them also
// over the last blocks of 8, then the lanes, then the last elements one at a
// time. On amd64 with AVX-512 or AVX2 and on arm64 it runs in assembly,
// elsewhere in Go, with the same result to the bit; none fuses a multiply with
// an add.
func Dot32(a, b []float32) float32 {
	b = b[:len(a)]
	if useAVX512 {
		return dot32AVX512(a, b)
	}
	if useAVX2 {
		return dot32AVX2(a, b)
	}
	if useNEON {
		return dot32NEON(a, b)
	}
	return dot32Go(a, b)
}

// dot32Go converts every product to float32, which keeps the compiler from
// fusing it with the addition on CPUs that have FMA.
func dot32Go(a, b []float32) float32 {
	b = b[:len(a)]
	var acc [4][8]float32 // acc[j][l] sums elements 32i + 8j + l
	i := 0
	for ; i+32 <= len(a); i += 32 {
		x, y := a[i:i+32:i+32], b[i:i+32:i+32]
		for j := range 4 {
			for l := range 8 {
				acc[j][l] += float32(x[8*j+l] * y[8*j+l])
			}
		}
	}
	for ; i+8 <= len(a); i += 8 {
		for l := range 8 {
			acc[0][l] += float32(a[i+l] * b[i+l])
		}
	}
	var v [8]float32
	for l := range 8 {
		v[l] = (acc[0][l] + acc[1][l]) + (acc[2][l] + acc[3][l])
	}
	s := ((v[0] + v[4]) + (v[2] + v[6])) + ((v[1] + v[5]) + (v[3] + v[7]))
	for ; i < len(a); i++ {
		s += float32(a[i] * b[i])
	}
	return s
}

// Dot32Rows sets out[k] to Dot32(q, row ids[k] of data) for every k, to the
// bit, where data holds rows of len(q) values. It panics if out is shorter
// than ids or an id is not a row of data; with len(q) == 0 every out[k] is
// 0. Where Dot32 runs in assembly, one loop runs its instructions on each row
// and prefetches the rows of the next ids, one row, 4 KB or 6 KB ahead by the
// size of data, and one row where the ids follow each other: in a graph search
// the rows lie at random places in memory, and their loads then overlap each
// other and the arithmetic (D016, D046). Elsewhere it calls Dot32's Go code per
// row.
func Dot32Rows(q, data []float32, ids []int32, out []float32) {
	if !checkIDs("Dot32Rows", len(q), len(data), ids, len(out)) {
		clear(out[:len(ids)])
		return
	}
	if useAVX512 {
		dot32RowsAVX512(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	if useAVX2 {
		dot32RowsAVX2(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	if useNEON {
		dot32RowsNEON(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	dot32RowsGo(q, data, ids, out)
}

// checkIDs panics in the name of the kernel f unless each id is a row of n values in
// data of so many and out holds a result for each. It returns whether the rows have
// values: if not, every result is 0.
func checkIDs(f string, n, values int, ids []int32, out int) bool {
	if out < len(ids) {
		panic(fmt.Sprintf("vec: %s: %d ids, out holds %d", f, len(ids), out))
	}
	if n == 0 {
		return false
	}
	rows, most := values/n, uint32(0) // an id below 0 is above all rows
	for _, id := range ids {
		most = max(most, uint32(id))
	}
	if len(ids) > 0 && uint(most) >= uint(rows) {
		panic(fmt.Sprintf("vec: %s: row %d, data holds %d rows", f, int32(most), rows))
	}
	return true
}

// How many bytes before it needs them a row kernel in assembly asks for rows,
// by the size of the data (D046).
const (
	nearData  = 16 << 20  // below it the rows are in a cache, and one row ahead is enough
	nearAhead = 4 << 10   // into the first cache, which has room for few loads at a time
	farData   = 256 << 20 // from it on most rows come from main memory
	farAhead  = 6 << 10   // into the second cache
)

// rowsAhead chooses among them for the rows ids of data of so many values, 0
// for one row. That is enough for ids that follow each other, whose rows the
// CPU's own prefetcher brings: asking for more costs time there. It looks at
// the first and the last id only. Other ids between two that fit get one row
// as well, which changes the speed and not the results.
func rowsAhead(values int, ids []int32) int {
	if n := len(ids); n == 0 || int(ids[n-1])-int(ids[0]) == n-1 {
		return 0
	}
	switch {
	case values < nearData/4:
		return 0
	case values < farData/4:
		return nearAhead
	}
	return farAhead
}

func dot32RowsGo(q, data []float32, ids []int32, out []float32) {
	n := len(q)
	for k, id := range ids {
		out[k] = dot32Go(q, data[int(id)*n:][:n])
	}
}
