//go:build ignore

package hnsw

import (
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"
)

// TestParts times each part of a repair of the index in the file PARTS, of whose rows a tenth
// is deleted, on one core: parts as deletes do them, and those of Repair, four times as large.
func TestParts(t *testing.T) {
	for _, times := range []int{1, 4} {
		f, err := os.Open(os.Getenv("PARTS"))
		if err != nil {
			t.Fatal(err)
		}
		m, err := ReadMutable(f, 1)
		if f.Close(); err != nil {
			t.Fatal(err)
		}
		m.SetRepairShare(0)
		labels := m.Labels()
		for _, i := range rand.New(rand.NewPCG(5, 5)).Perm(len(labels))[:len(labels)/10] {
			if err := m.Delete(labels[i]); err != nil {
				t.Fatal(err)
			}
		}
		runtime.GC()
		debug.SetGCPercent(-1)
		m.begin()
		var took []float64
		sum := 0.
		for m.round.phase != resting {
			start := time.Now()
			m.part(times * partWork)
			ms := time.Since(start).Seconds() * 1000
			took, sum = append(took, ms), sum+ms
		}
		debug.SetGCPercent(100)
		slices.Sort(took)
		t.Logf("parts_%dx\tsum_ms\t%.1f\tmedian_ms\t%.3f\t99%%_ms\t%.3f\tlongest_ms\t%.3f\tparts\t%d", times, sum, took[len(took)/2], took[len(took)*99/100], took[len(took)-1], len(took))
	}
}
