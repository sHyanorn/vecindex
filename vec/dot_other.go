//go:build !amd64

package vec

const useAVX2, useAVX512 = false, false

// No CPU of these platforms calls the kernels below. The code that chooses among the
// kernels names them, so they have to exist.

func dotAVX2(a, b []float32) float64 { return dotGo(a, b) }

func dot32AVX2(a, b []float32) float32 { return dot32Go(a, b) }

func dot32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int) {
	dot32RowsGo(q, data, ids, out)
}

func dotInt8AVX2(c []int8, v []int16) int32 { return dotInt8Go(c, v) }

func dotBytesAVX2(a, b []int8) int32 { return dotBytesGo(a, b) }

func dotBytesRowsAVX2(q, data []int8, ids, out []int32, ahead int) {
	dotBytesRowsGo(q, data, ids, out)
}

func l2Sq32AVX2(a, b []float32) float32 { return l2Sq32Go(a, b) }

func l2Sq32RowsAVX2(q, data []float32, ids []int32, out []float32, ahead int) {
	l2Sq32RowsGo(q, data, ids, out)
}

func dot32AVX512(a, b []float32) float32 { return dot32Go(a, b) }

func dot32RowsAVX512(q, data []float32, ids []int32, out []float32, ahead int) {
	dot32RowsGo(q, data, ids, out)
}

func dotInt8AVX512(c []int8, v []int16) int32 { return dotInt8Go(c, v) }

func l2Sq32AVX512(a, b []float32) float32 { return l2Sq32Go(a, b) }

func l2Sq32RowsAVX512(q, data []float32, ids []int32, out []float32, ahead int) {
	l2Sq32RowsGo(q, data, ids, out)
}
