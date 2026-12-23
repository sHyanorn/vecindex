package ann

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// TestValid: the median of the Go sentinels is 1000 and of the Python ones
// 2000; a pass is valid when the mean of its sentinels lies within 5% of
// its own language's median.
func TestValid(t *testing.T) {
	recs := []Record{
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{1000, 1100}}, // mean 1050
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{1000, 1102}}, // mean 1051
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{900, 1000}},  // mean 950
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{898, 1000}},  // mean 949
		// One interrupt: a sentinel 15% out, the mean 3%.
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{1000, 1000, 1000, 1000, 1150}},
		// Time slicing beside a busy loop, as in the pilot: the pass's median
		// sentinel is 1000, its mean 12.5% out.
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{1000, 1000, 1000, 1500}},
		{Lang: "python", Timed: true, CPUs: "2", SentinelNS: []int64{2000, 2100}},
		{Lang: "python", Timed: true, CPUs: "2", SentinelNS: []int64{2000, 2000}},
		{Lang: "go", Timed: false, CPUs: "2", SentinelNS: []int64{1000}},
		{Lang: "go", Timed: true, CPUs: "2"},
		// A sentinel a GC cycle ended in is left out, here 5000.
		{Lang: "go", Timed: true, CPUs: "2", SentinelNS: []int64{1000, 5000}, SentinelGC: []bool{false, true}},
		// Not pinned to one CPU.
		{Lang: "go", Timed: true, CPUs: "0-7", SentinelNS: []int64{1000}},
		{Lang: "go", Timed: true, CPUs: "2,3", SentinelNS: []int64{1000}},
		// Another slot has its own median: 1200 is far from 1000 but at it there.
		{Lang: "go", Slot: "B", Timed: true, CPUs: "2", SentinelNS: []int64{1200, 1200}},
	}
	want := []bool{true, false, true, false, true, false, true, true, false, false, true, false, false, true}
	if got := Valid(recs); !slices.Equal(got, want) {
		t.Errorf("valid %v, want %v", got, want)
	}
}

func TestCheckResults(t *testing.T) {
	base := Record{Dataset: "d", Impl: "hnswlib", M: 16, Ef: 10, Deterministic: true, Results: "a", Graph: "g"}
	untimed, same, other := base, base, base
	same.Timed, same.Rep = true, 1
	other.Timed, other.Rep, other.Results = true, 2, "b"
	batch := same
	batch.Mode = "batch"
	coder := other
	coder.Impl, coder.Deterministic = Coder, false
	if errs := CheckResults([]Record{untimed, same, batch}); len(errs) != 0 {
		t.Errorf("equal results: %v", errs)
	}
	if errs := CheckResults([]Record{untimed, same, other}); len(errs) != 1 {
		t.Errorf("one differing pass: %v", errs)
	}
	if errs := CheckResults([]Record{same}); len(errs) != 1 {
		t.Errorf("no untimed pass: %v", errs)
	}
	coderUntimed := untimed
	coderUntimed.Impl, coderUntimed.Deterministic = Coder, false
	if errs := CheckResults([]Record{coderUntimed, coder}); len(errs) != 0 {
		t.Errorf("coder-hnsw is not deterministic: %v", errs)
	}
	coder.Graph = "h"
	if errs := CheckResults([]Record{coderUntimed, coder}); len(errs) != 1 {
		t.Errorf("another graph: %v", errs)
	}
	// Two builds, each with its graph and its untimed pass.
	untimed2, same2 := untimed, same
	untimed2.Graph, untimed2.Results = "h", "b"
	same2.Graph, same2.Results = "h", "b"
	if errs := CheckResults([]Record{untimed, untimed2, same, same2}); len(errs) != 0 {
		t.Errorf("a graph for each build: %v", errs)
	}
	same2.Results = "a"
	if errs := CheckResults([]Record{untimed, untimed2, same, same2}); len(errs) != 1 {
		t.Errorf("the IDs of the other build's graph: %v", errs)
	}
}

// fixture: two implementations on one dataset, three passes per point.
func fixture() []Record {
	var recs []Record
	add := func(impl, mode string, m, ef int, recall float64, qps ...float64) {
		for i, q := range qps {
			recs = append(recs, Record{Lang: "go", CPUs: "2", Impl: impl, Dataset: "glove-100-angular", M: m, Ef: ef, Mode: mode, Timed: true, Rep: i + 1,
				Recall: recall, QPS: q, P50NS: int64(1e9 / q), P99NS: int64(3e9 / q), SentinelNS: []int64{2000000}})
		}
	}
	add(Vecindex, "single", 16, 10, 0.80, 9000, 9100, 8900)
	add(Vecindex, "single", 16, 40, 0.90, 5000, 5200, 4800)
	add(Vecindex, "single", 32, 40, 0.95, 4000, 4100, 3900)
	add(Vecindex, "single", 32, 80, 0.97, 4500, 4400, 4600) // beats ef 40 at M 32: the frontier drops that point
	add("hnswlib", "single", 16, 40, 0.91, 6000, 6100, 5900)
	add("hnswlib", "single", 16, 120, 0.96, 3000, 3100, 2900)
	add("hnswlib", "batch", 16, 120, 0.96, 3200)
	add("hnswlib", "batch", 16, 40, 0.91, 6100)
	return recs
}

func TestPointsAndHeadline(t *testing.T) {
	recs := fixture()
	points := Points(recs, Valid(recs))
	if len(points) != 8 {
		t.Fatalf("%d points", len(points))
	}
	p, ok := AtRecall(points, "glove-100-angular", Vecindex, "single", 0.90)
	if !ok || p.M != 16 || p.Ef != 40 || p.QPS != 5000 || p.QPSMin != 4800 || p.QPSMax != 5200 {
		t.Errorf("vecindex at 0.90 (recall equal to the threshold counts): %+v", p)
	}
	if p, ok := AtRecall(points, "glove-100-angular", Vecindex, "single", 0.95); !ok || p.Ef != 80 {
		t.Errorf("vecindex at 0.95: %+v", p)
	}
	if _, ok := AtRecall(points, "glove-100-angular", Vecindex, "single", 0.98); ok {
		t.Error("0.98 reached")
	}
	// Batch 3200 is more than 3% above 3000 at 0.95; 6100 is not above 6000 by 3% at 0.90.
	if h, _ := Headline(points, "glove-100-angular", "hnswlib", 0.95); h.Mode != "batch" {
		t.Errorf("hnswlib at 0.95 uses %s", h.Mode)
	}
	if h, _ := Headline(points, "glove-100-angular", "hnswlib", 0.90); h.Mode != "single" {
		t.Errorf("hnswlib at 0.90 uses %s", h.Mode)
	}
	v, _ := Headline(points, "glove-100-angular", Vecindex, 0.90)
	h, _ := Headline(points, "glove-100-angular", "hnswlib", 0.90)
	if mid, lo, hi := Ratio(v, h); mid != 5000.0/6000 || lo != 4800.0/6100 || hi != 5200.0/5900 {
		t.Errorf("ratio %v [%v, %v]", mid, lo, hi)
	}
}

// TestGolden pins the tables and the curve of the fixture.
func TestGolden(t *testing.T) {
	recs := fixture()
	points := Points(recs, Valid(recs))
	for name, got := range map[string]string{
		"tables.md":             Tables(points),
		"glove-100-angular.svg": SVG(points, "glove-100-angular"),
	} {
		path := filepath.Join("testdata", name)
		if *update {
			os.MkdirAll("testdata", 0o755)
			os.WriteFile(path, []byte(got), 0o644)
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s differs from the golden file; run with -update after checking the change", name)
		}
	}
}

func TestFrontier(t *testing.T) {
	s := []Point{{Recall: 0.5, QPS: 100}, {Recall: 0.6, QPS: 120}, {Recall: 0.7, QPS: 50}, {Recall: 0.7, QPS: 60}, {Recall: 0.9, QPS: 10}}
	var got []float64
	for _, p := range Frontier(s) {
		got = append(got, p.QPS)
	}
	if !slices.Equal(got, []float64{120, 60, 10}) {
		t.Errorf("frontier %v", got)
	}
}
