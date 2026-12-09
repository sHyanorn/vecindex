package ann

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var s3Builds = []S3Build{
	{"B0", "a000000000000000000000000000000000000000", "sha-of-b0", "f000000000000000000000000000000000000000"},
	{"B1", "b111111111111111111111111111111111111111", "sha-of-b1", "f000000000000000000000000000000000000000"},
	{"B2", "c222222222222222222222222222222222222222", "sha-of-b2", "f000000000000000000000000000000000000000"},
}

var s3Datasets = []string{"d1", "d2"}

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
	return Judge(recs, Points(recs, Valid(recs)), s3Builds, s3Datasets)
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

// shortD2 makes B0's passes at d2 after the first not valid, so that no
// point of d2 counts in that slot.
func shortD2(recs []Record) []Record {
	recs = slices.Clone(recs)
	for i, r := range recs {
		if r.Dataset == "d2" && r.Version == s3Builds[0].Commit && r.Rep > 1 {
			recs[i].SentinelNS = []int64{1200000}
		}
	}
	return recs
}

// inSlot returns the records of d2 moved to slot.
func inSlot(recs []Record, slot string) []Record {
	var out []Record
	for _, r := range recs {
		if r.Dataset == "d2" {
			r.Slot = slot
			out = append(out, r)
		}
	}
	return out
}

// Rule 4 as amended: a short dataset waits for a second slot; after it, the
// dataset counts if half its points over both slots do and rejects the change
// otherwise. A dataset that has not run keeps the change pending.
func TestJudgeRule4(t *testing.T) {
	short := shortD2(s3Fixture())
	c := judge(t, short)
	if c[0].Status != "pending" || !slices.Equal(c[0].Short, []string{"d2"}) || !slices.Equal(c[0].Again, []string{"d2"}) || c[1].Status != "pending" {
		t.Errorf("short before its second slot: %s %s", c[0].Summary(), c[1].Summary())
	}
	c = judge(t, append(slices.Clone(short), inSlot(s3Fixture(), "S3-C")...))
	if c[0].Status != "accepted" || len(c[0].Short) != 0 {
		t.Errorf("half counted after its second slot: %s", c[0].Summary())
	}
	c = judge(t, append(slices.Clone(short), inSlot(shortD2(s3Fixture()), "S3-C")...))
	if c[0].Status != "rejected" || !strings.Contains(c[0].Reason, "d2 short") || len(c[0].Again) != 0 || !math.IsNaN(c[0].Datasets[1].R) || c[1].Status != "rejected" {
		t.Errorf("no counted point after its second slot: %s %s", c[0].Summary(), c[1].Summary())
	}
	recs := s3Fixture()
	if err := SplitBuilds(recs, s3Builds); err != nil {
		t.Fatal(err)
	}
	c = Judge(recs, Points(recs, Valid(recs)), s3Builds, []string{"d1", "d2", "d3"})
	if c[0].Status != "pending" || c[0].Reason != "d3 not run" || !strings.Contains(c[0].Summary(), "d3 none (each at least 1.00: no)") {
		t.Errorf("a dataset not run: %s", c[0].Summary())
	}
}

func TestSentinelMedians(t *testing.T) {
	recs := s3Fixture()
	if err := SplitBuilds(recs, s3Builds); err != nil {
		t.Fatal(err)
	}
	got := SentinelMedians(recs, s3Builds)
	want := "S3-A Go sentinel median: B0 1.0000 ms, B1 1.0000 ms, B2 1.0000 ms, all Go passes 1.0000 ms\n" +
		"S3-B Go sentinel median: B0 1.0000 ms, B1 1.0000 ms, B2 1.0000 ms, all Go passes 1.0000 ms\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for i, r := range recs {
		if r.Slot == "S3-A" && r.Impl == s3Builds[0].Impl() {
			recs[i].SentinelNS = []int64{900000}
		}
	}
	if got := SentinelMedians(recs, s3Builds); !strings.HasPrefix(got, "S3-A Go sentinel median: B0 0.9000 ms, B1 1.0000 ms") {
		t.Errorf("B0 at 0.9 ms: %q", got)
	}
}

func TestBuildsAndVersions(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "builds.tsv")
		os.WriteFile(p, []byte(s), 0o644)
		return p
	}
	got, err := ReadBuilds(write("B0\ta0\tx\tf\nB1\tb1\ty\tf\n"))
	if err != nil || !slices.Equal(got, []S3Build{{"B0", "a0", "x", "f"}, {"B1", "b1", "y", "f"}}) {
		t.Errorf("builds %v, %v", got, err)
	}
	for _, bad := range []string{"B0\ta0\tx\tf\n", "B0\ta0\tx\tf\nB1\tb1\ty\n", "B0\ta0\tx\tf\nB1\ta0\ty\tf\n",
		"B0\ta0\tx\tf\nB0\tb1\ty\tf\n", "B0\ta0\tx\tf\nB1\tb1\ty\tg\n"} {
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
// their outcomes; a slot's own tables have the changes without outcomes.
func TestS3Golden(t *testing.T) {
	recs := s3Fixture()
	if err := SplitBuilds(recs, s3Builds); err != nil {
		t.Fatal(err)
	}
	points := Points(recs, Valid(recs))
	changes := Judge(recs, points, s3Builds, s3Datasets)
	got := Tables(points) + S3Tables(s3Builds, changes, true)
	if slot := S3Tables(s3Builds, changes, false); strings.Contains(slot, "Outcome") || !strings.Contains(slot, "| d2 | S3-B | 16 | 20 |") {
		t.Errorf("a slot's tables: %s", slot)
	}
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

// TestS3SlotOrder runs bench/s3-slot.sh with DRY=1 for slots A and B and
// checks the order of the processes in repetitions 1 to 3 (D018, amended
// 2026-12-09): at each dataset and M every repetition runs hnswlib, B0, B1
// and B2 once each; each unit takes another place in each repetition; no unit
// runs directly after the same unit twice, so B2 follows B1, B1 follows B2,
// B1 follows B0 and B0 follows B1 at most once each; and no build runs beside
// hnswlib in all three.
func TestS3SlotOrder(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the slot script runs under Linux")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	w := t.TempDir()
	if err := os.Symlink(root, filepath.Join(w, "src")); err != nil {
		t.Fatal(err)
	}
	var tsv strings.Builder
	for _, d := range []string{"bin", "s3"} {
		if err := os.Mkdir(filepath.Join(w, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range s3Builds {
		bin := []byte("annbench of " + b.Label)
		if err := os.WriteFile(filepath.Join(w, "bin", "annbench-"+b.Label), bin, 0o755); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&tsv, "%s\t%s\t%x\t%s\n", b.Label, b.Commit, sha256.Sum256(bin), b.Bench)
	}
	if err := os.WriteFile(filepath.Join(w, "s3", "builds.tsv"), []byte(tsv.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	units := []string{"B0", "B1", "B2", "hnswlib"}
	line := regexp.MustCompile(`^\S+ (\S+) (\S+) M (\d+) rep ([123]) ef \S+$`) // a single-query process
	for slot, groups := range map[string]int{"A": 2, "B": 4} {
		cmd := exec.Command("bash", filepath.Join(w, "src", "bench", "s3-slot.sh"), "run")
		cmd.Env = append(os.Environ(), "W="+w, "DATA="+w+"/data", "GRAPHS="+w+"/graphs", "PY=python3",
			"SLOT="+slot, "SETS=", "CAP=", "CPU=2", "DRY=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("slot %s: %v\n%s", slot, err, out)
		}
		orders := map[string]*[3][]string{} // dataset and M: the units of each repetition in order
		for _, l := range strings.Split(string(out), "\n") {
			f := line.FindStringSubmatch(l)
			if f == nil {
				continue
			}
			k := f[2] + " M " + f[3]
			if orders[k] == nil {
				orders[k] = &[3][]string{}
			}
			rep := int(f[4][0] - '1')
			orders[k][rep] = append(orders[k][rep], f[1])
		}
		if len(orders) != groups {
			t.Fatalf("slot %s: %d pairs of dataset and M, want %d\n%s", slot, len(orders), groups, out)
		}
		for k, o := range orders {
			after, beside := map[string]int{}, map[string]int{}
			for _, u := range units {
				places := map[int]bool{}
				for rep := range 3 {
					places[slices.Index(o[rep], u)] = true
				}
				if len(places) != 3 {
					t.Errorf("slot %s %s: %s takes %d places in 3 repetitions: %v", slot, k, u, len(places), *o)
				}
			}
			for rep := range 3 {
				if s := slices.Sorted(slices.Values(o[rep])); !slices.Equal(s, units) {
					t.Errorf("slot %s %s rep %d: %v is no order of %v", slot, k, rep+1, o[rep], units)
				}
				for j := 1; j < len(o[rep]); j++ {
					a, b := o[rep][j-1], o[rep][j]
					after[a+" then "+b]++
					if a == "hnswlib" {
						beside[b]++
					} else if b == "hnswlib" {
						beside[a]++
					}
				}
			}
			for p, n := range after {
				if n > 1 {
					t.Errorf("slot %s %s: %s in %d repetitions: %v", slot, k, p, n, *o)
				}
			}
			for b, n := range beside {
				if n == 3 {
					t.Errorf("slot %s %s: %s beside hnswlib in all 3 repetitions: %v", slot, k, b, *o)
				}
			}
		}
	}
}
