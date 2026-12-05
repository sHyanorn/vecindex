package ann

import (
	"math"
	"math/rand/v2"
)

// Synth returns rows of dim values, each scaled to unit length, by the
// route of vecindex's hnsw/hash_test.go: a PCG stream through integer
// arithmetic, a square root and a division, each exact or correctly
// rounded, so the rows are the same on every platform. Seed 1 gives the
// hash test's vectors.
func Synth(rows, dim int, seed uint64) Matrix[float32] {
	r := rand.NewPCG(seed, 2)
	out := make([]float32, rows*dim)
	for i := range rows {
		row := out[i*dim : (i+1)*dim]
		var ss float64
		for j := range row {
			row[j] = float32(int32(r.Uint64()>>40)-1<<23) / (1 << 23) // uniform on [-1, 1)
			ss += float64(float64(row[j]) * float64(row[j]))          // no fused multiply-add
		}
		norm := math.Sqrt(ss)
		for j := range row {
			row[j] = float32(float64(row[j]) / norm)
		}
	}
	return Matrix[float32]{Rows: rows, Cols: dim, Data: out}
}
