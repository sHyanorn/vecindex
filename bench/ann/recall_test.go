package ann

import (
	"math"
	"slices"
	"testing"
)

// The knn rule's known answers. Three broken rules each fail one: counting
// past the k-th returned row, no epsilon, and matching IDs instead of
// distances (TestCountsByDistance).
func TestCountWithin(t *testing.T) {
	truth := []float64{0.1, 0.2, 0.5, 0.9}
	edge := 0.5 + Epsilon // the threshold for k = 3, as Python computes it
	for _, c := range []struct {
		name string
		run  []float64
		k    int
		want int
	}{
		{"all within", []float64{0.1, 0.2, 0.5}, 3, 3},
		{"at the threshold", []float64{0.1, 0.2, edge}, 3, 3},
		{"one ulp above", []float64{0.1, 0.2, math.Nextafter(edge, 1)}, 3, 2},
		{"within epsilon", []float64{0.1, 0.2, 0.5005}, 3, 3},
		{"past k not counted", []float64{0.1, 0.9, 0.9, 0.2}, 3, 1},
		{"fewer returned", []float64{0.2}, 3, 1},
		{"k 1", []float64{0.1 + Epsilon, 0.1}, 1, 1},
	} {
		if got := countWithin(c.run, truth, c.k); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// TestCountsByDistance: a returned row tied with the k-th true neighbor but
// not among the true IDs counts, as ann-benchmarks counts it.
func TestCountsByDistance(t *testing.T) {
	m := Synth(103, 16, 9)
	copy(m.Row(5), m.Row(2)) // rows 2 and 5 tie
	train, test := split(m, 100)
	copy(test.Row(0), train.Row(2))
	tids, td := Truth(train, test, 10, 1, Dist)
	if tids.Row(0)[0] != 2 || tids.Row(0)[1] != 5 {
		t.Fatalf("truth of query 0 starts %v", tids.Row(0)[:2])
	}
	ids := Matrix[int32]{Rows: 3, Cols: 10, Data: slices.Clone(tids.Data[:30])}
	ids.Row(0)[0] = 5 // rank 0 returns the tied row twice
	ids.Row(1)[9] = -1
	got := Counts(train, test, td, ids, 1, Dist)
	if !slices.Equal(got, []int{1, 1, 1}) {
		t.Errorf("k 1: %v, want [1 1 1]", got)
	}
	got = Counts(train, test, td, ids, 10, Dist)
	if !slices.Equal(got, []int{10, 9, 10}) {
		t.Errorf("k 10: %v, want [10 9 10]", got)
	}
	sum, n, k := 29.0, 3.0, 10.0 // at run time, as Recall and numpy divide
	if r := Recall(got, 10); r != sum/n/k {
		t.Errorf("recall %v, want %v", r, sum/n/k)
	}
}
