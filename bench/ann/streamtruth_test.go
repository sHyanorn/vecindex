package ann

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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

// The static build holds the rows live at the last search step: with ef
// above their count it is exact, with a small ef it returns what a build
// of those rows in row order returns, and its IDs are rows.
func TestRunStatic(t *testing.T) {
	all := SynthIP(450, 16, 8)
	data := Matrix[float32]{Rows: 400, Cols: 16, Data: all.Data[:400*16]}
	test := Matrix[float32]{Rows: 50, Cols: 16, Data: all.Data[400*16:]}
	rb := Runbook{MaxPts: 300, Steps: []Step{
		{"insert", 0, 300}, {Op: "search"}, {"delete", 0, 100}, {"delete", 250, 300}, {Op: "search"},
		{"insert", 300, 400}, {"insert", 0, 50}, {Op: "search"}, {"delete", 300, 310},
	}}
	cfg := StreamConfig{Index: hnsw.Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 1}, K: 10, Ef: 1000, TruthK: 100, Workers: 2}
	s, err := RunStatic(rb, data, test, cfg)
	if err != nil || s.Step != 8 || s.Live != 300 || s.Deleted != 0 || s.Recall != 1 {
		t.Fatalf("ef 1000: %+v, %v; want step 8, 300 live, recall 1", s, err)
	}
	cfg.Ef = 12
	var called []StreamStep
	cfg.Step = func(s StreamStep, _ time.Duration, ids Matrix[int32]) error {
		called = append(called, s)
		if IDsSHA256(ids) != s.ResultsSHA256 {
			t.Error("Step got other IDs")
		}
		return nil
	}
	s, err = RunStatic(rb, data, test, cfg)
	if err != nil || !slices.Equal(called, []StreamStep{s}) {
		t.Fatalf("ef 12: %+v, %v; Step got %+v", s, err, called)
	}
	var rows []int32
	var sub []float32
	for r := range data.Rows {
		if r < 50 || r >= 100 && r < 250 || r >= 300 {
			rows = append(rows, int32(r))
			sub = append(sub, data.Row(r)...)
		}
	}
	x, err := hnsw.Build(sub, data.Cols, cfg.Index)
	if err != nil {
		t.Fatal(err)
	}
	want := Matrix[int32]{Rows: test.Rows, Cols: cfg.K, Data: make([]int32, test.Rows*cfg.K)}
	for i := range test.Rows {
		hits, err := x.Search(test.Row(i), cfg.K, cfg.Ef, nil)
		if err != nil {
			t.Fatal(err)
		}
		for j, h := range hits {
			want.Row(i)[j] = rows[h.ID]
		}
	}
	if s.ResultsSHA256 != IDsSHA256(want) {
		t.Error("ef 12: IDs differ from a build of the live rows in row order")
	}
	truth, ips := TruthIP(data, rows, test, cfg.TruthK, 1)
	if r := Recall(CountsTies(truth, ips, want, cfg.K), cfg.K); s.Recall != r || r >= 1 {
		t.Errorf("ef 12: recall %v, want %v below 1", s.Recall, r)
	}
	cfg.Step = nil
	for name, bad := range map[string][]Step{
		"no search":         {{"insert", 0, 10}},
		"fewer live than k": {{"insert", 0, 20}, {Op: "search"}, {"delete", 0, 15}, {Op: "search"}},
	} {
		if _, err := RunStatic(Runbook{MaxPts: 20, Steps: bad}, data, test, cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// IDs another runner wrote, scored by ScoreSteps, give the recall
// RunRunbook gave the same IDs.
func TestScoreSteps(t *testing.T) {
	all := SynthIP(450, 16, 8)
	data := Matrix[float32]{Rows: 400, Cols: 16, Data: all.Data[:400*16]}
	test := Matrix[float32]{Rows: 50, Cols: 16, Data: all.Data[400*16:]}
	rb := Runbook{MaxPts: 300, Steps: []Step{
		{"insert", 0, 300}, {Op: "search"}, {"delete", 0, 100}, {"delete", 250, 300}, {Op: "search"},
		{"insert", 300, 400}, {"insert", 0, 50}, {Op: "search"},
	}}
	got := map[int]Matrix[int32]{}
	cfg := StreamConfig{Index: hnsw.Config{M: 8, EfConstruction: 64, Seed: 1}, K: 10, Ef: 12, TruthK: 100, Workers: 2}
	cfg.Step = func(s StreamStep, _ time.Duration, ids Matrix[int32]) error {
		got[s.Step] = Matrix[int32]{Rows: ids.Rows, Cols: ids.Cols, Data: slices.Clone(ids.Data)}
		return nil
	}
	want, err := RunRunbook(rb, data, test, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(step int) (Matrix[int32], error) {
		m, ok := got[step]
		if !ok {
			return m, fmt.Errorf("no IDs")
		}
		return m, nil
	}
	truth := func(step int, live []int32) (Matrix[int32], Matrix[float64], error) {
		t, ips := TruthIP(data, live, test, cfg.TruthK, 1)
		return t, ips, nil
	}
	steps, err := ScoreSteps(rb, data.Rows, cfg.K, ids, truth)
	if err != nil || len(steps) != len(want) {
		t.Fatalf("%+v, %v; want %d steps", steps, err, len(want))
	}
	for i, s := range steps {
		w := want[i]
		if s.Step != w.Step || s.Live != w.Live || s.Recall != w.Recall || s.ResultsSHA256 != w.ResultsSHA256 || s.Deleted != 0 {
			t.Errorf("step %d: %+v, want %+v with 0 deleted", w.Step, s, w)
		}
	}
	if want[0].Recall >= 1 {
		t.Errorf("recall %v at ef 12: the test cannot tell IDs apart", want[0].Recall)
	}
	delete(got, 5)
	if _, err := ScoreSteps(rb, data.Rows, cfg.K, ids, truth); err == nil {
		t.Error("missing step: no error")
	}
	if _, err := ScoreSteps(rb, data.Rows, cfg.K+1, ids, truth); err == nil {
		t.Error("IDs of another k: no error")
	}
}
