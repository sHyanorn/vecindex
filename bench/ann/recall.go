package ann

// Epsilon is ann-benchmarks' knn tolerance (plotting/metrics.py at 2e081ad):
// a returned row counts when its distance is at most the k-th true
// distance plus Epsilon.
const Epsilon = 1e-3

// Counts returns per query how many of the first k IDs in ids lie within
// the query's k-th true distance plus Epsilon, the distance computed by
// dist from the rows; ann-benchmarks' get_recall_values counts the same
// way. ids holds at least k columns, -1 where a search returned fewer;
// truth holds each query's true distances by dist, nearest first, at least k.
func Counts(train, test Matrix[float32], truth Matrix[float64], ids Matrix[int32], k int, dist func(a, b []float32) float64) []int {
	out := make([]int, test.Rows)
	d := make([]float64, 0, k)
	for i := range test.Rows {
		d = d[:0]
		for _, id := range ids.Row(i)[:k] {
			if id >= 0 {
				d = append(d, dist(test.Row(i), train.Row(int(id))))
			}
		}
		out[i] = countWithin(d, truth.Row(i), k)
	}
	return out
}

// countWithin is the loop of get_recall_values: how many of the first k
// run distances are at most the k-th true distance plus Epsilon.
func countWithin(run, truth []float64, k int) int {
	t := truth[k-1] + Epsilon
	n := 0
	for _, d := range run[:min(k, len(run))] {
		if d <= t {
			n++
		}
	}
	return n
}

// Recall is the mean of counts over k.
func Recall(counts []int, k int) float64 {
	s := 0
	for _, c := range counts {
		s += c
	}
	return float64(s) / float64(len(counts)) / float64(k)
}
