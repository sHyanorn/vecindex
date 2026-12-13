package ann

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// Two datasets in the form of the track's runbook files, with quoted
// values, comments and trailing spaces as in its simple_runbook.yaml.
const twoRunbooks = `random-xs:
  max_pts: 10000
  1: 
    operation: "insert"
    start: 0
    end: 10000
  2:
    operation: "search"
  # a comment
  3:
    operation: "delete"
    start: 0
    end: 5000 # half of them
  4:
    operation: search
  gt_url: "https://example.com/a#b"
other:
  max_pts: 7
  1:
    operation: insert
    start: 0
    end: 7
`

func TestParseRunbook(t *testing.T) {
	rb, err := ParseRunbook(strings.NewReader(twoRunbooks), "random-xs", 10000)
	if err != nil {
		t.Fatal(err)
	}
	want := Runbook{MaxPts: 10000, Steps: []Step{{"insert", 0, 10000}, {Op: "search"}, {"delete", 0, 5000}, {Op: "search"}}}
	if rb.MaxPts != want.MaxPts || !slices.Equal(rb.Steps, want.Steps) {
		t.Fatalf("got %+v, want %+v", rb, want)
	}
	if rb.Inserts() != 10000 {
		t.Fatalf("Inserts %d", rb.Inserts())
	}
	rb, err = ParseRunbook(strings.NewReader(twoRunbooks), "other", 7)
	if err != nil || rb.MaxPts != 7 || !slices.Equal(rb.Steps, []Step{{"insert", 0, 7}}) {
		t.Fatalf("other: %+v, %v", rb, err)
	}
}

func TestParseRunbookRefuses(t *testing.T) {
	step := "  1:\n    operation: insert\n    start: 0\n    end: 10\n"
	for name, text := range map[string]string{
		"no dataset":          "x:\n  max_pts: 10\n" + step,
		"no max_pts":          "d:\n" + step,
		"max_pts twice":       "d:\n  max_pts: 10\n  max_pts: 10\n" + step,
		"dataset twice":       "d:\n  max_pts: 10\n" + step + "d:\n  max_pts: 10\n",
		"step after a gap":    "d:\n  max_pts: 10\n" + step + "  3:\n    operation: search\n",
		"step twice":          "d:\n  max_pts: 10\n" + step + step,
		"step 0":              "d:\n  max_pts: 10\n  0:\n    operation: search\n",
		"replace":             "d:\n  max_pts: 10\n  1:\n    operation: replace\n    tags_start: 0\n",
		"unknown operation":   "d:\n  max_pts: 10\n  1:\n    operation: upsert\n    start: 0\n    end: 10\n",
		"no end":              "d:\n  max_pts: 10\n  1:\n    operation: insert\n    start: 0\n",
		"end past the rows":   "d:\n  max_pts: 10\n  1:\n    operation: insert\n    start: 0\n    end: 11\n",
		"empty range":         "d:\n  max_pts: 10\n  1:\n    operation: delete\n    start: 4\n    end: 4\n",
		"search with a range": "d:\n  max_pts: 10\n  1:\n    operation: search\n    start: 0\n",
		"field repeated":      "d:\n  max_pts: 10\n  1:\n    operation: search\n    operation: search\n",
		"unknown key":         "d:\n  max_pts: 10\n  steps: 3\n",
		"field outside":       "d:\n  max_pts: 10\n    operation: search\n",
		"three spaces":        "d:\n   max_pts: 10\n",
		"tab":                 "d:\n\tmax_pts: 10\n",
	} {
		if rb, err := ParseRunbook(strings.NewReader(text), "d", 10); err == nil {
			t.Errorf("%s: no error, %+v", name, rb)
		}
	}
}

// The committed synthetic runbook: 10,000 rows inserted, 6,000 deleted,
// 4,000 live at the end, at most 4,500 at once as its max_pts says.
func TestSynthRunbook(t *testing.T) {
	f, err := os.Open("../runbooks/synth-ip.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rb, err := ParseRunbook(f, "synth-ip", 10000)
	if err != nil {
		t.Fatal(err)
	}
	live, peak, searches := 0, 0, 0
	for _, s := range rb.Steps {
		switch s.Op {
		case "insert":
			live += s.End - s.Start
		case "delete":
			live -= s.End - s.Start
		default:
			searches++
		}
		peak = max(peak, live)
	}
	if rb.Inserts() != 10000 || live != 4000 || peak != 4500 || rb.MaxPts != peak || searches != 20 || len(rb.Steps) != 52 {
		t.Fatalf("%d inserted, %d live at the end, %d at most, max_pts %d, %d searches, %d steps", rb.Inserts(), live, peak, rb.MaxPts, searches, len(rb.Steps))
	}
}

func TestSynthIP(t *testing.T) {
	ip, unit := SynthIP(300, 16, 4), Synth(300, 16, 4)
	norms := map[float64]bool{}
	for i := range ip.Rows {
		s := math.Sqrt(vec.Dot(ip.Row(i), ip.Row(i)))
		if !(s >= 0.5-1e-6 && s <= 1.484375+1e-6) {
			t.Fatalf("row %d has norm %v", i, s)
		}
		norms[math.Round(s*64)] = true
		// A scaled unit row: the same direction.
		if c := vec.Dot(ip.Row(i), unit.Row(i)) / s; math.Abs(c-1) > 1e-6 {
			t.Fatalf("row %d: cosine with Synth's row %v", i, c)
		}
	}
	if len(norms) < 50 {
		t.Fatalf("%d distinct norms among 300 rows", len(norms))
	}
}

// Known answers for the rule of compute_recall_with_distance_ties: the
// true neighbors are taken up to the k-th and on while their distances
// differ from the k-th's by less than 1e-6; NaN ends the run.
func TestCountsTies(t *testing.T) {
	const tie, apart = 0x1p-20, 0x1p-19 // 9.5e-7 and 1.9e-6
	for _, c := range []struct {
		name  string
		truth []int32
		dists []float64
		run   []int32
		want  int
	}{
		{"ties extend the set", []int32{5, 7, 9, 11, 13}, []float64{0.9, 0.7, 0.5, 0.5 + tie, 0.5 - tie}, []int32{11, 13, 2}, 2},
		{"a distance 1.9e-6 away ends it", []int32{5, 7, 9, 11, 13}, []float64{0.9, 0.7, 0.5, 0.5 + tie, 0.5 + apart}, []int32{11, 13, 2}, 1},
		{"inner products work the same", []int32{5, 7, 9, 11, 13}, []float64{-0.5, -0.7, -0.9, -0.9 - tie, -0.95}, []int32{9, 11, 13}, 2},
		{"exactly k true neighbors", []int32{5, 7, 9}, []float64{0.9, 0.7, 0.5}, []int32{9, 5, 1}, 2},
		{"NaN ends it", []int32{5, 7, 9, 11, 13}, []float64{0.9, 0.7, 0.5, math.NaN(), 0.5}, []int32{11, 13, 9}, 1},
		{"no result and repeats count nothing", []int32{5, 7, 9, 11}, []float64{0.9, 0.7, 0.5, 0.4}, []int32{5, 5, -1}, 1},
		{"order does not matter", []int32{5, 7, 9, 11}, []float64{0.9, 0.7, 0.5, 0.4}, []int32{9, 7, 5}, 3},
	} {
		truth := Matrix[int32]{Rows: 1, Cols: len(c.truth), Data: c.truth}
		dists := Matrix[float64]{Rows: 1, Cols: len(c.dists), Data: c.dists}
		ids := Matrix[int32]{Rows: 1, Cols: len(c.run), Data: c.run}
		if got := CountsTies(truth, dists, ids, 3); got[0] != c.want {
			t.Errorf("%s: %d, want %d", c.name, got[0], c.want)
		}
	}
}

// TruthIP against a sort of every candidate row, with repeated rows, whose
// inner products tie, ordered by row.
func TestTruthIP(t *testing.T) {
	data := SynthIP(400, 8, 6)
	copy(data.Row(17), data.Row(3))
	copy(data.Row(250), data.Row(3))
	test := SynthIP(20, 8, 7)
	copy(test.Row(0), data.Row(3))
	var rows []int32
	for r := range int32(data.Rows) {
		if r%3 != 1 {
			rows = append(rows, r)
		}
	}
	for _, workers := range []int{1, 3} {
		ids, ips := TruthIP(data, rows, test, 15, workers)
		for i := range test.Rows {
			all := slices.Clone(rows)
			ip := func(r int32) float64 { return vec.Dot(test.Row(i), data.Row(int(r))) }
			slices.SortStableFunc(all, func(a, b int32) int {
				switch {
				case ip(a) > ip(b):
					return -1
				case ip(a) < ip(b):
					return 1
				}
				return 0
			})
			for j := range 15 {
				if ids.Row(i)[j] != all[j] || ips.Row(i)[j] != ip(all[j]) {
					t.Fatalf("workers %d, query %d, rank %d: %d (%v), want %d (%v)", workers, i, j, ids.Row(i)[j], ips.Row(i)[j], all[j], ip(all[j]))
				}
			}
		}
	}
}

// A small runbook with ef above the slot count: every search step is
// exact, and the counts follow the steps and the repairs.
func TestRunRunbook(t *testing.T) {
	all := SynthIP(450, 16, 8)
	data := Matrix[float32]{Rows: 400, Cols: 16, Data: all.Data[:400*16]}
	test := Matrix[float32]{Rows: 50, Cols: 16, Data: all.Data[400*16:]}
	rb := Runbook{MaxPts: 300, Steps: []Step{
		{"insert", 0, 300}, {Op: "search"}, {"delete", 0, 100}, {"delete", 250, 300}, {Op: "search"},
		{"insert", 300, 400}, {"insert", 0, 50}, {Op: "search"},
	}}
	cfg := StreamConfig{Index: hnsw.Config{M: 8, EfConstruction: 64, Seed: 1}, K: 10, Ef: 1000, TruthK: 100, Workers: 2}
	steps, err := RunRunbook(rb, data, test, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Repairs at the share 0.1 run at the 30th, 57th, 82nd, 104th, 124th and
	// 142nd delete, so 8 of the 150 deleted nodes are left in the graph.
	want := []StreamStep{{Step: 2, Live: 300}, {Step: 5, Live: 150, Deleted: 8}, {Step: 8, Live: 300, Deleted: 8}}
	for i, s := range steps {
		if s.Step != want[i].Step || s.Live != want[i].Live || s.Deleted != want[i].Deleted || s.Recall != 1 || len(s.ResultsSHA256) != 64 {
			t.Errorf("search %d: %+v, want %+v and recall 1", i, s, want[i])
		}
	}
	if len(steps) != len(want) {
		t.Fatalf("%d search steps, want %d", len(steps), len(want))
	}
	again, err := RunRunbook(rb, data, test, cfg)
	if err != nil || !slices.Equal(steps, again) {
		t.Fatalf("a second run gave %+v, %v", again, err)
	}
	for name, bad := range map[string][]Step{
		"live row inserted":    {{"insert", 0, 10}, {"insert", 5, 15}},
		"row deleted not live": {{"insert", 0, 10}, {"delete", 10, 11}},
		"fewer live than k":    {{"insert", 0, 5}, {Op: "search"}},
	} {
		if _, err := RunRunbook(Runbook{MaxPts: 20, Steps: bad}, data, test, cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
