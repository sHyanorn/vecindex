package vec

import "fmt"

// DotBytes is the inner product of two rows of one byte a value, summed in
// int32 (D074). It panics if b is shorter than a. The values go from -127 to 127,
// so the codes of Int8, which have -128 too, are not for it. Where a holds 0, b
// may hold any value. The sum is exact up to 133,144 values and wraps around
// beyond, so the assembly, on amd64 with AVX2 and on arm64, and the Go code
// give the same result.
func DotBytes(a, b []int8) int32 {
	b = b[:len(a):len(b)] // as in Dot
	if useAVX2 {
		return dotBytesAVX2(a, b)
	}
	if useNEON {
		return dotBytesNEON(a, b)
	}
	return dotBytesGo(a, b)
}

func dotBytesGo(a, b []int8) int32 {
	b = b[:len(a)]
	var s int32
	for j, x := range a {
		s += int32(x) * int32(b[j])
	}
	return s
}

// DotBytesRows sets out[k] to DotBytes(q, row ids[k] of data) for every k, as
// Dot32Rows does for Dot32: nothing tells if the rows have another length than
// q, and the sums are wrong then; it panics if out is shorter than ids or an id is
// not a row of data; with len(q) == 0 every out[k] is 0; in assembly one loop
// prefetches the rows of the next ids (D046).
func DotBytesRows(q, data []int8, ids, out []int32) {
	if len(out) < len(ids) {
		panic(fmt.Sprintf("vec: DotBytesRows: %d ids, out holds %d", len(ids), len(out)))
	}
	n := len(q)
	if n == 0 {
		clear(out[:len(ids)])
		return
	}
	rows := len(data) / n
	for _, id := range ids {
		if uint(id) >= uint(rows) {
			panic(fmt.Sprintf("vec: DotBytesRows: row %d, data holds %d rows", id, rows))
		}
	}
	ahead := rowsAhead(len(data)/4, ids) // it counts values of float32
	if useAVX2 {
		dotBytesRowsAVX2(q, data, ids, out, ahead)
		return
	}
	if useNEON {
		dotBytesRowsNEON(q, data, ids, out, ahead)
		return
	}
	dotBytesRowsGo(q, data, ids, out)
}

func dotBytesRowsGo(q, data []int8, ids, out []int32) {
	n := len(q)
	for k, id := range ids {
		out[k] = dotBytesGo(q, data[int(id)*n:][:n])
	}
}
