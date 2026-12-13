package ann

import (
	"slices"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/hnsw"
)

// True neighbors written once per search step and read back give
// RunRunbook's results computed in the run, and ReadStepTruth refuses
// files that do not fit the step.
func TestStepTruth(t *testing.T) {
	all := SynthIP(450, 16, 8)
	data := Matrix[float32]{Rows: 400, Cols: 16, Data: all.Data[:400*16]}
	test := Matrix[float32]{Rows: 50, Cols: 16, Data: all.Data[400*16:]}
	rb := Runbook{MaxPts: 300, Steps: []Step{
		{"insert", 0, 300}, {Op: "search"}, {"delete", 0, 100}, {"delete", 250, 300}, {Op: "search"},
		{"insert", 300, 400}, {"insert", 0, 50}, {Op: "search"},
	}}
	cfg := StreamConfig{Index: hnsw.Config{M: 8, EfConstruction: 64, Seed: 1}, K: 10, Ef: 20, TruthK: 100, Workers: 2}
	want, err := RunRunbook(rb, data, test, cfg)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var steps []int
	lives := map[int][]int32{}
	for step, live := range SearchStates(rb, data.Rows) {
		steps = append(steps, step)
		lives[step] = slices.Clone(live)
		ids, ips := TruthIP(data, live, test, cfg.TruthK, 1)
		if err := WriteStepTruth(dir, step, ids, ips); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(steps, []int{2, 5, 8}) || len(lives[5]) != want[1].Live || len(lives[8]) != want[2].Live {
		t.Fatalf("search states %v with %d and %d live; RunRunbook %+v", steps, len(lives[5]), len(lives[8]), want)
	}
	cfg.Truth = func(step int, live []int32) (Matrix[int32], Matrix[float64], error) {
		return ReadStepTruth(dir, step, live, test.Rows, cfg.TruthK)
	}
	got, err := RunRunbook(rb, data, test, cfg)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("with truth files: %+v, %v; want %+v", got, err, want)
	}
	// Step 8's truth names rows 300 to 399, not live at step 2.
	if _, _, err := ReadStepTruth(dir, 8, lives[2], test.Rows, cfg.TruthK); err == nil || !strings.Contains(err.Error(), "not live") {
		t.Errorf("truth of another live set: %v", err)
	}
	if _, _, err := ReadStepTruth(dir, 2, lives[2], test.Rows+1, cfg.TruthK); err == nil {
		t.Error("truth of another query count: no error")
	}
	if _, _, err := ReadStepTruth(dir, 3, lives[2], test.Rows, cfg.TruthK); err == nil {
		t.Error("missing step: no error")
	}
	for name, corrupt := range map[string]func(ids Matrix[int32], ips Matrix[float64]){
		"repeated":     func(ids Matrix[int32], ips Matrix[float64]) { ids.Data[1] = ids.Data[0] },
		"out of order": func(ids Matrix[int32], ips Matrix[float64]) { ips.Data[1] = ips.Data[0] + 1 },
	} {
		ids, ips := TruthIP(data, lives[2], test, cfg.TruthK, 1)
		corrupt(ids, ips)
		if err := WriteStepTruth(dir, 2, ids, ips); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ReadStepTruth(dir, 2, lives[2], test.Rows, cfg.TruthK); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
