package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/vec"
)

// TestLevel compares the order by L2 and by the cosine over the rows with the added
// value with that by the inner product, on rows whose lengths differ by up to 100 times.
func TestLevel(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	random := func(rows int) ann.Matrix[float32] {
		m := ann.Matrix[float32]{Rows: rows, Cols: 8, Data: make([]float32, rows*8)}
		for i := range rows {
			long := math.Pow(100, r.Float64())
			for j := range m.Row(i) {
				m.Row(i)[j] = float32(long * r.NormFloat64())
			}
		}
		return m
	}
	s := set{rows: random(1000), test: random(50)}
	order := func(score func(row int32) float64) []int32 {
		top := vec.NewTop(k)
		for i := range int32(s.rows.Rows) {
			top.Push(vec.Hit{ID: i, Score: score(i)})
		}
		var ids []int32
		for _, h := range top.Hits() {
			ids = append(ids, h.ID)
		}
		return ids
	}
	rows, test, _, err := s.as("l2")
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.test.Rows {
		q := test.Row(i)
		want := order(func(row int32) float64 { return vec.Dot(s.test.Row(i), s.rows.Row(int(row))) })
		l2 := order(func(row int32) float64 {
			d := 0.0
			for j, x := range rows.Row(int(row)) {
				d -= (float64(q[j]) - float64(x)) * (float64(q[j]) - float64(x))
			}
			return d
		})
		cosine := order(func(row int32) float64 {
			x := rows.Row(int(row))
			return vec.Dot(q, x) / math.Sqrt(vec.Dot(x, x))
		})
		if !slices.Equal(l2, want) || !slices.Equal(cosine, want) {
			t.Fatalf("query %d: by L2 %v, by the cosine %v, by the inner product %v", i, l2, cosine, want)
		}
	}
}
