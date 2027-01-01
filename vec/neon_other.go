//go:build !arm64

package vec

const useNEON = false

// As in dot_other.go, these are there to be named.

func dotNEON(a, b []float32) float64 { return dotGo(a, b) }

func dot32NEON(a, b []float32) float32 { return dot32Go(a, b) }

func dot32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int) {
	dot32RowsGo(q, data, ids, out)
}

func dotInt8NEON(c []int8, v []int16) int32 { return dotInt8Go(c, v) }

func dotBytesNEON(a, b []int8) int32 { return dotBytesGo(a, b) }

func dotBytesRowsNEON(q, data []int8, ids, out []int32, ahead int) {
	dotBytesRowsGo(q, data, ids, out)
}

func l2Sq32NEON(a, b []float32) float32 { return l2Sq32Go(a, b) }

func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int) {
	l2Sq32RowsGo(q, data, ids, out)
}
