package vec

import "fmt"

// L2Sq32 is the squared Euclidean distance in float32, for the HNSW index
// of hnsw.L2. It panics if b is shorter than a. Each difference a[k] - b[k] is
// rounded to float32 and its square to float32, and the squares are added
// in Dot32's order (D055): 32 partial sums over the full blocks of 32
// elements, the first 8 of them also over the last blocks of 8, then the
// lanes, then the last elements one at a time. On amd64 with AVX-512 or AVX2
// and on arm64 it runs in assembly, elsewhere in Go, with the same result to
// the bit; none fuses a multiply with an add.
func L2Sq32(a, b []float32) float32 {
	b = b[:len(a):len(b)] // as in Dot
	if useAVX512 {
		return l2Sq32AVX512(a, b)
	}
	if useAVX2 {
		return l2Sq32AVX2(a, b)
	}
	if useNEON {
		return l2Sq32NEON(a, b)
	}
	return l2Sq32Go(a, b)
}

// l2Sq32Go is dot32Go with a subtraction before each product.
func l2Sq32Go(a, b []float32) float32 {
	b = b[:len(a)]
	var acc [4][8]float32 // acc[j][l] sums elements 32i + 8j + l
	i := 0
	for ; i+32 <= len(a); i += 32 {
		x, y := a[i:i+32:i+32], b[i:i+32:i+32]
		for j := range 4 {
			for l := range 8 {
				d := x[8*j+l] - y[8*j+l]
				acc[j][l] += float32(d * d)
			}
		}
	}
	for ; i+8 <= len(a); i += 8 {
		for l := range 8 {
			d := a[i+l] - b[i+l]
			acc[0][l] += float32(d * d)
		}
	}
	var v [8]float32
	for l := range 8 {
		v[l] = (acc[0][l] + acc[1][l]) + (acc[2][l] + acc[3][l])
	}
	s := ((v[0] + v[4]) + (v[2] + v[6])) + ((v[1] + v[5]) + (v[3] + v[7]))
	for ; i < len(a); i++ {
		d := a[i] - b[i]
		s += float32(d * d)
	}
	return s
}

// L2Sq32Rows sets out[k] to L2Sq32(q, row ids[k] of data) for every k, to
// the bit, as Dot32Rows does for Dot32: nothing tells if the rows have another
// length than q, and the scores are wrong then; it panics if out is shorter than ids
// or an id is not a row of data; with len(q) == 0 every out[k] is 0; in
// assembly one loop prefetches the rows of the next ids (D046).
func L2Sq32Rows(q, data []float32, ids []int32, out []float32) {
	if len(out) < len(ids) {
		panic(fmt.Sprintf("vec: L2Sq32Rows: %d ids, out holds %d", len(ids), len(out)))
	}
	n := len(q)
	if n == 0 {
		clear(out[:len(ids)])
		return
	}
	rows := len(data) / n
	for _, id := range ids {
		if uint(id) >= uint(rows) {
			panic(fmt.Sprintf("vec: L2Sq32Rows: row %d, data holds %d rows", id, rows))
		}
	}
	if useAVX512 {
		l2Sq32RowsAVX512(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	if useAVX2 {
		l2Sq32RowsAVX2(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	if useNEON {
		l2Sq32RowsNEON(q, data, ids, out, rowsAhead(len(data), ids))
		return
	}
	l2Sq32RowsGo(q, data, ids, out)
}

func l2Sq32RowsGo(q, data []float32, ids []int32, out []float32) {
	n := len(q)
	for k, id := range ids {
		out[k] = l2Sq32Go(q, data[int(id)*n:][:n])
	}
}
