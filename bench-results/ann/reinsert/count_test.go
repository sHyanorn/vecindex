//go:build ignore

// count_test.go counts the distances a search computes, to compare recall
// at the same cost (docs/DECISIONS.md D021). Copied into hnsw/ without its
// build line, in a checkout with count.diff applied, `go test -run
// TestCountDistances -v ./hnsw` inserts 20,000 unit rows of 32 uniform
// values, made as bench/ann.Synth makes them with seed 7, into a Mutable of
// 25,000 slots at M 16, efConstruction 200, and runs 60 rounds that each
// delete 1,000 of them and insert them again, repairing at the share 0.1.
// After the inserts and after rounds 20 and 60 it searches 2,000 queries
// at k 10 and logs, per ef, recall@10 against the exact top 10 in float64
// and the distances each search computed.
package hnsw

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/sHyanorn/vecindex/vec"
)

func TestCountDistances(t *testing.T) {
	const rows, queries, dim, count, k = 20000, 2000, 32, 1000, 10
	r := rand.NewPCG(7, 2)
	all := make([]float32, (rows+queries)*dim)
	for i := range all {
		all[i] = float32(int32(r.Uint64()>>40)-1<<23) / (1 << 23)
	}
	if err := vec.Normalize(all, dim); err != nil {
		t.Fatal(err)
	}
	data, test := all[:rows*dim], all[rows*dim:]
	row := func(l int) []float32 { return data[l*dim : (l+1)*dim] }
	truth := make([][]int32, queries)
	ids, score := make([]int32, rows), make([]float64, rows)
	for q := range queries {
		for i := range rows {
			ids[i], score[i] = int32(i), vec.Dot(test[q*dim:(q+1)*dim], row(i))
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
	m, err := NewMutable(dim, rows+rows/4, Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		if err := m.Insert(int32(i), row(i)); err != nil {
			t.Fatal(err)
		}
	}
	measure := func(round int) {
		for _, ef := range []int{30, 40, 50, 60} {
			hit := 0
			before := dotsCount.Load()
			for q := range queries {
				for _, h := range m.Search(test[q*dim:(q+1)*dim], k, ef, nil) {
					if slices.Contains(truth[q], h.ID) {
						hit++
					}
				}
			}
			t.Logf("round %d\tef %d\trecall %.4f\tdistances %.0f", round, ef,
				float64(hit)/(queries*k), float64(dotsCount.Load()-before)/queries+1)
		}
	}
	measure(0)
	sched := rand.New(rand.NewPCG(1, 0x5eed))
	for round := 1; round <= 60; round++ {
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
			measure(round)
		}
	}
}
