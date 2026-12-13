package ann

import (
	"fmt"
	"iter"
	"path/filepath"
	"slices"
)

// SearchStates yields each search step of rb, numbered from 1, with the
// rows of a dataset of rows rows live at it, in increasing order, as
// RunRunbook tracks them. The slice is reused between steps.
func SearchStates(rb Runbook, rows int) iter.Seq2[int, []int32] {
	return func(yield func(int, []int32) bool) {
		live := make([]bool, rows)
		var ids []int32
		for n, s := range rb.Steps {
			if s.Op != "search" {
				for r := s.Start; r < s.End; r++ {
					live[r] = s.Op == "insert"
				}
				continue
			}
			ids = ids[:0]
			for r, ok := range live {
				if ok {
					ids = append(ids, int32(r))
				}
			}
			if !yield(n+1, ids) {
				return
			}
		}
	}
}

func stepTruthPath(dir string, step int) string {
	return filepath.Join(dir, fmt.Sprintf("step%d", step))
}

// WriteStepTruth writes a search step's true neighbors and their inner
// products to dir/step<N>.i32 and dir/step<N>.f64.
func WriteStepTruth(dir string, step int, ids Matrix[int32], ips Matrix[float64]) error {
	if err := WriteMatrix(stepTruthPath(dir, step)+".i32", ids); err != nil {
		return err
	}
	return WriteMatrix(stepTruthPath(dir, step)+".f64", ips)
}

// ReadStepTruth reads what WriteStepTruth wrote for a step and checks it:
// queries rows of k true neighbors, each live (live is sorted) and none
// twice in a row, with inner products best first. A file of another step
// or runbook fails the check of the live rows, unless the two live sets
// hold the same true neighbors.
func ReadStepTruth(dir string, step int, live []int32, queries, k int) (Matrix[int32], Matrix[float64], error) {
	ids, err := ReadMatrix[int32](stepTruthPath(dir, step) + ".i32")
	if err != nil {
		return ids, Matrix[float64]{}, err
	}
	ips, err := ReadMatrix[float64](stepTruthPath(dir, step) + ".f64")
	if err != nil {
		return ids, ips, err
	}
	k = min(k, len(live))
	if ids.Rows != queries || ids.Cols != k || ips.Rows != queries || ips.Cols != k {
		return ids, ips, fmt.Errorf("step %d: truth of %d×%d and %d×%d, want %d×%d", step, ids.Rows, ids.Cols, ips.Rows, ips.Cols, queries, k)
	}
	for q := range queries {
		row, ip := ids.Row(q), ips.Row(q)
		for j, id := range row {
			if _, ok := slices.BinarySearch(live, id); !ok || slices.Contains(row[:j], id) || (j > 0 && ip[j] > ip[j-1]) {
				return ids, ips, fmt.Errorf("step %d, query %d: true neighbor %d at rank %d is not live, repeated or out of order", step, q, id, j)
			}
		}
	}
	return ids, ips, nil
}

// ScoreSteps scores the IDs another index returned at each search step of
// rb, ids(step), as RunRunbook scores its own: against truth(step, live),
// live being the rows of a dataset of rows rows live then. Deleted is 0.
func ScoreSteps(rb Runbook, rows, k int, ids func(step int) (Matrix[int32], error), truth func(step int, live []int32) (Matrix[int32], Matrix[float64], error)) ([]StreamStep, error) {
	var out []StreamStep
	for step, live := range SearchStates(rb, rows) {
		got, err := ids(step)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", step, err)
		}
		t, ips, err := truth(step, live)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", step, err)
		}
		if got.Rows != t.Rows || got.Cols != k {
			return nil, fmt.Errorf("step %d: IDs of %d×%d, want %d×%d", step, got.Rows, got.Cols, t.Rows, k)
		}
		out = append(out, StreamStep{Step: step, Live: len(live), Recall: Recall(CountsTies(t, ips, got, k), k), ResultsSHA256: IDsSHA256(got)})
	}
	return out, nil
}
