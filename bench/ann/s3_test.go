package ann

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var s3Builds = []S3Build{
	{"B0", "a000000000000000000000000000000000000000", "sha-of-b0"},
	{"B1", "b111111111111111111111111111111111111111", "sha-of-b1"},
	{"B2", "c222222222222222222222222222222222222222", "sha-of-b2"},
}

// s3Passes returns timed single-query passes of impl at one point, one per
// QPS; a negative QPS is a pass whose sentinel lies 20% off the slot's
// median, so it is not valid.
func s3Passes(slot, ds, impl, version string, ef int, qps ...float64) []Record {
	lang := "python"
	if impl == Vecindex {
		lang = "go"
	}
	var out []Record
	for i, q := range qps {
		sentinel := int64(1000000)
		if q < 0 {
			q, sentinel = -q, 1200000
		}
		out = append(out, Record{Lang: lang, Slot: slot, Impl: impl, Version: version, Dataset: ds, M: 16, Ef: ef, Mode: "single",
			Timed: true, Rep: i + 1, Deterministic: true, CPUs: "2", Recall: 0.9 + float64(ef)/2000, QPS: q,
			P50NS: int64(1e9 / q), P99NS: int64(3e9 / q), SentinelNS: []int64{sentinel}})
	}
	return out
}

// s3Fixture: d1 in slot S3-A at four ef, d2 in slot S3-B at two, B0 to B2
// and hnswlib. C1 has five counted points of six, median r 1.05, four
// separated, both datasets at 1.05: accepted. C2 has six, median r 1.0125:
// rejected.
func s3Fixture() []Record {
	var recs []Record
	b := func(slot, ds string, ef, build int, qps ...float64) {
		recs = append(recs, s3Passes(slot, ds, Vecindex, s3Builds[build].Commit, ef, qps...)...)
	}
	b("S3-A", "d1", 10, 0, 1000, 1010, 990)
	b("S3-A", "d1", 10, 1, 1100, 1110, 1090) // r 1.100, separated
	b("S3-A", "d1", 10, 2, 1130, 1100, 1120) // r 1.018, not separated: 1100 < 1110
	b("S3-A", "d1", 20, 0, 800, 810, 790)
	b("S3-A", "d1", 20, 1, 840, 850, 830) // r 1.050, separated
	b("S3-A", "d1", 20, 2, 850, 860, 850) // r 1.012, not separated: 850 = 850
	b("S3-A", "d1", 40, 0, 600, -610, -590)
	b("S3-A", "d1", 40, 1, 630, 640, 620) // one valid pass of B0: not counted
	b("S3-A", "d1", 40, 2, 650, 655, 645) // r 1.032, separated
	b("S3-A", "d1", 80, 0, 400, 405, 395)
	b("S3-A", "d1", 80, 1, 420, 425, 415) // r 1.050, separated
	b("S3-A", "d1", 80, 2, 410, 415, 405) // r 0.976
	b("S3-B", "d2", 10, 0, 500, 505, 495)
	b("S3-B", "d2", 10, 1, 540, 545, 535) // r 1.080, separated
	b("S3-B", "d2", 10, 2, 545, 550, 540) // r 1.009
	b("S3-B", "d2", 20, 0, 300, 303, 297)
	b("S3-B", "d2", 20, 1, 306, 309, 303) // r 1.020, not separated: 303 = 303
	b("S3-B", "d2", 20, 2, 310, 312, 308) // r 1.013
	recs = append(recs, s3Passes("S3-A", "d1", "hnswlib", "0.9.0", 40, 700, 710, 690)...)
	recs = append(recs, s3Passes("S3-B", "d2", "hnswlib", "0.9.0", 10, 600, 610, 590)...)
	return recs
}

// setQPS sets the QPS of build's passes at ds and ef, in their order; a
// negative QPS makes the pass not valid, as in s3Passes.
func setQPS(recs []Record, build int, ds string, ef int, qps ...float64) []Record {
	recs = slices.Clone(recs)
	k := 0
	for i, r := range recs {
		if r.Version == s3Builds[build].Commit && r.Dataset == ds && r.Ef == ef {
			recs[i].QPS = qps[k]
			if qps[k] < 0 {
				recs[i].QPS, recs[i].SentinelNS = -qps[k], []int64{1200000}
			}
			k++
		}
	}
	return recs
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-12 }

func judge(t *testing.T, recs []Record) []Change {
	t.Helper()
	recs = slices.Clone(recs)
	if err := SplitBuilds(recs, s3Builds); err != nil {
		t.Fatal(err)
	}
	if err := OneVersion(recs); err != nil {
		t.Fatal(err)
	}
	return Judge(recs, Points(recs, Valid(recs)), s3Builds)
}

func TestJudge(t *testing.T) {
	c := judge(t, s3Fixture())
	if len(c) != 2 {
		t.Fatalf("%d changes", len(c))
	}
	c1, c2 := c[0], c[1]
	if c1.Counted != 5 || len(c1.Points) != 6 || c1.Separated != 4 || !near(c1.MedianR, 1.05) || c1.Status != "accepted" {
		t.Errorf("C1: %s", c1.Summary())
	}
	if len(c1.Datasets) != 2 || c1.Datasets[0].Dataset != "d1" || !near(c1.Datasets[0].R, 1.05) || !near(c1.Datasets[1].R, 1.05) {
		t.Errorf("C1 per dataset %v", c1.Datasets)
	}
	if c2.Counted != 6 || c2.Separated != 1 || !near(c2.MedianR, (850.0/840+310.0/306)/2) || c2.Status != "rejected" || c2.Reason != "" {
		t.Errorf("C2: %s", c2.Summary())
	}
}

// Each clause of rule 3 rejects C1 alone, and C2 follows a rejected C1.
func TestJudgeRejects(t *testing.T) {
	f := s3Fixture()
	for name, c := range map[string]struct {
		recs                []Record
		counted, separated  int
		medianR, lowDataset float64
	}{
		// d2's one counted point at r 0.972: its median below 1.00.
		"dataset median": {setQPS(setQPS(f, 1, "d2", 10, 486, 490.5, 481.5), 1, "d2", 20, 306, -309, -303), 4, 3, 1.05, 0.972},
		// Every r 1.025 and separated: the median below 1.03.
		"median r": {setQPS(setQPS(setQPS(setQPS(setQPS(f, 1, "d1", 10, 1025, 1030, 1020), 1, "d1", 20, 820, 825, 815),
			1, "d1", 80, 410, 412, 408), 1, "d2", 10, 512.5, 515, 510), 1, "d2", 20, 307.5, 309, 306), 5, 5, 1.025, 1.025},
		// d1 at ef 80 no longer separated: three of five, under two thirds.
		"separated": {setQPS(f, 1, "d1", 80, 420, 425, 400), 5, 3, 1.05, 1.05},
	} {
		got := judge(t, c.recs)
		c1, low := got[0], math.Inf(1)
		for _, d := range c1.Datasets {
			low = min(low, d.R)
		}
		if c1.Status != "rejected" || c1.Counted != c.counted || c1.Separated != c.separated || !near(c1.MedianR, c.medianR) || !near(low, c.lowDataset) {
			t.Errorf("%s: %s", name, c1.Summary())
		}
		if got[1].Status != "rejected" || !strings.Contains(got[1].Reason, "C1") {
			t.Errorf("%s: %s", name, got[1].Summary())
		}
	}
}

// A dataset with under half its points counted waits for its slot once
// more; after a second slot it counts as it stands.
func TestJudgePending(t *testing.T) {
	recs := s3Fixture()
	for i, r := range recs {
		if r.Dataset == "d2" && r.Version == s3Builds[0].Commit && r.Rep > 1 {
			recs[i].SentinelNS = []int64{1200000}
		}
	}
	c := judge(t, recs)
	if c[0].Status != "pending" || !slices.Equal(c[0].Short, []string{"d2"}) || c[1].Status != "pending" {
		t.Errorf("one slot: %s %s", c[0].Summary(), c[1].Summary())
	}
	for _, r := range s3Fixture() {
		if r.Dataset == "d2" {
			r.Slot = "S3-C"
			recs = append(recs, r)
		}
	}
	c = judge(t, recs)
	if c[0].Status != "accepted" || len(c[0].Short) != 0 {
		t.Errorf("second slot: C1 %s %v", c[0].Status, c[0].Short)
	}
}

func TestBuildsAndVersions(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "builds.tsv")
		os.WriteFile(p, []byte(s), 0o644)
		return p
	}
	got, err := ReadBuilds(write("B0\ta0\tx\nB1\tb1\ty\n"))
	if err != nil || !slices.Equal(got, []S3Build{{"B0", "a0", "x"}, {"B1", "b1", "y"}}) {
		t.Errorf("builds %v, %v", got, err)
	}
	for _, bad := range []string{"B0\ta0\tx\n", "B0\ta0\tx\nB1\tb1\n", "B0\ta0\tx\nB1\ta0\ty\n", "B0\ta0\tx\nB0\tb1\ty\n"} {
		if _, err := ReadBuilds(write(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	recs := s3Fixture()
	if err := OneVersion(recs); err == nil {
		t.Error("three versions of vecindex pooled")
	}
	recs = append(recs, s3Passes("S3-A", "d1", Vecindex, "d333", 10, 1000)...)
	if err := SplitBuilds(recs, s3Builds); err == nil {
		t.Error("a version of no build accepted")
	}
}

func TestSectionsSplitSlots(t *testing.T) {
	points := []Point{{Slot: "S3-C", Dataset: "d"}, {Slot: "S3-A", Dataset: "d"}, {Slot: "S3-B", Dataset: "e"}}
	got := Sections(points)
	want := []Section{{"d", "S3-A", "d, slot S3-A", "d-S3-A"}, {"d", "S3-C", "d, slot S3-C", "d-S3-C"}, {"e", "S3-B", "e", "e"}}
	if !slices.Equal(got, want) {
		t.Errorf("sections %v, want %v", got, want)
	}
}

// TestS3Golden pins the tables of S3's fixture, the builds, both changes and
// their outcomes.
func TestS3Golden(t *testing.T) {
	recs := s3Fixture()
	if err := SplitBuilds(recs, s3Builds); err != nil {
		t.Fatal(err)
	}
	points := Points(recs, Valid(recs))
	got := Tables(points) + S3Tables(s3Builds, Judge(recs, points, s3Builds))
	path := filepath.Join("testdata", "s3-tables.md")
	if *update {
		os.WriteFile(path, []byte(got), 0o644)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Error("s3-tables.md differs from the golden file; run with -update after checking the change")
	}
}
