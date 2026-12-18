package ann

import (
	"math/rand/v2"

	"github.com/sHyanorn/vecindex/vec"
)

// Synth returns rows of dim values, each scaled to unit length, by the
// route of vecindex's hnsw/hash_test.go: a PCG stream through integer
// arithmetic, then vec.Normalize, so the rows are the same on every
// platform. Seed 1 gives the hash test's vectors.
func Synth(rows, dim int, seed uint64) Matrix[float32] {
	r := rand.NewPCG(seed, 2)
	out := make([]float32, rows*dim)
	for i := range out {
		out[i] = float32(int32(r.Uint64()>>40)-1<<23) / (1 << 23) // uniform on [-1, 1)
	}
	if err := vec.Normalize(out, dim); err != nil {
		panic(err)
	}
	return Matrix[float32]{Rows: rows, Cols: dim, Data: out}
}
