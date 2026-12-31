// Package codes has prototypes of kernels for rows of one byte a value, to
// find their speed beside the float32 kernels of vec (docs/DECISIONS.md D071).
package codes

// Dot is the inner product of two codes of values from -127 to 127, summed in
// int32. b is at least as long as a. The sum is exact below 2^31 / 127^2,
// 133,144 values, so every kernel gives the same.
func Dot(a, b []int8) int32 {
	b = b[:len(a)]
	switch {
	case useVNNI:
		return dotVNNI(a, b)
	case useAVX2:
		return dotAVX2(a, b)
	}
	return dotGo(a, b)
}

func dotGo(a, b []int8) int32 {
	b = b[:len(a)]
	var s int32
	for i, x := range a {
		s += int32(x) * int32(b[i])
	}
	return s
}

// DotRows sets out[k] to Dot(q, row ids[k] of rows), as vec.Dot32Rows does for
// float32, with its rule for how far ahead it asks for rows. The ids are rows.
func DotRows(q, rows []int8, ids, out []int32) {
	if len(ids) == 0 {
		return
	}
	out = out[:len(ids)]
	switch {
	case useVNNI:
		dotRowsVNNI(q, rows, ids, out, rowsAhead(len(rows), ids))
	case useAVX2:
		dotRowsAVX2(q, rows, ids, out, rowsAhead(len(rows), ids))
	default:
		n := len(q)
		for k, id := range ids {
			out[k] = dotGo(q, rows[int(id)*n:][:n])
		}
	}
}

// Those of vec, by bytes.
const (
	nearData  = 16 << 20
	nearAhead = 4 << 10
	farData   = 256 << 20
	farAhead  = 6 << 10
)

func rowsAhead(bytes int, ids []int32) int {
	if n := len(ids); int(ids[n-1])-int(ids[0]) == n-1 {
		return 0
	}
	switch {
	case bytes < nearData:
		return 0
	case bytes < farData:
		return nearAhead
	}
	return farAhead
}
