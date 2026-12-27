//go:build !arm64

package vec

const useNEON = false

func l2Sq32NEON(a, b []float32) float32 { return l2Sq32Go(a, b) }

func l2Sq32RowsNEON(q, data []float32, ids []int32, out []float32, ahead int) {
	l2Sq32RowsGo(q, data, ids, out)
}
