//go:build ignore

// count_test.go counts the distances a search computes, to compare recall
// at the same cost (docs/DECISIONS.md D021). Copied into hnsw/ without its
// build line, in a checkout with count.diff applied, `go test -run
// TestCountDistances -v ./hnsw` runs three cases on 20,000 unit rows of 32
// uniform values and 2,000 queries, made as bench/ann.Synth makes them, in
// a Mutable of 25,000 slots at M 16 and efConstruction 200 that repairs at
// the share 0.1:
//
//   - seed 7: the rows of the cycle test in CI (`annbench synth -seed 7`)
//     and levels from Seed 1, then 60 rounds that each delete 1,000 rows
//     and insert them again, drawn from PCG(1, 0x5eed) as `annbench cycle`
//     draws them;
//   - seed 11: rows from seed 11, levels from Seed 2 and rounds from
//     PCG(3, 0x5eed);
//   - delete only: the rows and levels of seed 7, then 2,000 of the rows
//     deleted, drawn from PCG(1, 0x5eed), which runs one repair.
//
// After the inserts, after rounds 20 and 60 and after the deletes it logs
// per ef recall@10 against the exact top 10 of the live rows in float64
// and the distances each search computed. With COUNT_GLOVE set to a
// directory that bench/py/convert.py wrote for glove-100-angular,
// TestCountDistancesGlove does the same for 20 rounds that delete 5,000 of
// its first 100,000 rows, with its 10,000 queries, as the 5% cycle of
// bench-results/ann/cycle does.
package hnsw

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

func TestCountDistances(t *testing.T) {
	const rows, queries, dim = 20000, 2000, 32
	for _, c := range []struct {
		name                 string
		data, levels, sched  uint64
		deletes, roundsCount int
	}{
		{"seed 7", 7, 1, 1, 0, 60},
		{"seed 11", 11, 2, 3, 0, 60},
		{"delete only", 7, 1, 1, 2000, 0},
	} {
		r := rand.NewPCG(c.data, 2)
		all := make([]float32, (rows+queries)*dim)
		for i := range all {
			all[i] = float32(int32(r.Uint64()>>40)-1<<23) / (1 << 23)
		}
		if err := vec.Normalize(all, dim); err != nil {
			t.Fatal(err)
		}
		countRun(t, c.name, all[:rows*dim], all[rows*dim:], dim, c.levels, c.sched, rows/20, c.roundsCount, c.deletes)
	}
}

func TestCountDistancesGlove(t *testing.T) {
	dir := os.Getenv("COUNT_GLOVE")
	if dir == "" {
		t.Skip("COUNT_GLOVE is not set")
	}
	read := func(name string, most int) ([]float32, int) {
		b, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		rows, cols := int(binary.LittleEndian.Uint64(b[8:])), int(binary.LittleEndian.Uint64(b[16:]))
		out := make([]float32, min(rows, most)*cols)
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[24+4*i:]))
		}
		return out, cols
	}
	data, dim := read("train.f32", 100000)
	test, _ := read("test.f32", 10000)
	countRun(t, "glove", data, test, dim, 1, 1, 5000, 20, 0)
}

// countRun inserts the rows, then deletes the given number of them or runs
// the rounds, and logs recall and distances as the file's comment says.
func countRun(t *testing.T, name string, data, test []float32, dim int, levels, schedSeed uint64, count, rounds, deletes int) {
	const k = 10
	rows, queries := len(data)/dim, len(test)/dim
	row := func(l int) []float32 { return data[l*dim : (l+1)*dim] }
	live := make([]bool, rows)
	m, err := NewMutable(dim, rows+rows/4, Config{M: 16, EfConstruction: 200, Seed: levels, Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		if err := m.Insert(int32(i), row(i)); err != nil {
			t.Fatal(err)
		}
		live[i] = true
	}
	measure := func(when string) {
		truth := make([][]int32, queries)
		var wg sync.WaitGroup
		for w := range 4 {
			wg.Go(func() {
				ids, score := make([]int32, 0, rows), make([]float64, rows)
				for q := w; q < queries; q += 4 {
					ids = ids[:0]
					for i := range rows {
						if live[i] {
							ids, score[i] = append(ids, int32(i)), vec.Dot(test[q*dim:(q+1)*dim], row(i))
						}
					}
					slices.SortFunc(ids, func(a, b int32) int {
						if score[a] != score[b] {
							if score[a] > score[b] {
								return -1
							}
							return 1
						}
						return int(a - b)
					})
					truth[q] = slices.Clone(ids[:k])
				}
			})
		}
		wg.Wait()
		for _, ef := range []int{20, 30, 40, 50, 60} {
			hit := 0
			before := dotsCount.Load()
			for q := range queries {
				for _, h := range m.Search(test[q*dim:(q+1)*dim], k, ef, nil) {
					if slices.Contains(truth[q], h.ID) {
						hit++
					}
				}
			}
			t.Logf("%s\t%s\tef %d\trecall %.4f\tdistances %.0f", name, when, ef,
				float64(hit)/float64(queries*k), float64(dotsCount.Load()-before)/float64(queries)+1)
		}
	}
	measure("inserted")
	sched := rand.New(rand.NewPCG(schedSeed, 0x5eed))
	if deletes > 0 {
		for _, l := range sched.Perm(rows)[:deletes] {
			if err := m.Delete(int32(l)); err != nil {
				t.Fatal(err)
			}
			live[l] = false
		}
		if m.Deleted() != 0 {
			t.Fatalf("%d deleted nodes not repaired", m.Deleted())
		}
		measure("deleted")
		return
	}
	for round := 1; round <= rounds; round++ {
		labels := sched.Perm(rows)[:count]
		for _, l := range labels {
			if err := m.Delete(int32(l)); err != nil {
				t.Fatal(err)
			}
		}
		for _, l := range labels {
			if err := m.Insert(int32(l), row(l)); err != nil {
				t.Fatal(err)
			}
		}
		if round == 20 || round == 60 {
			measure(fmt.Sprintf("round %d", round))
		}
	}
}
