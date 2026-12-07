package ann

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"
	"time"
)

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// busy spends at least d per call and returns the first k rows.
type busy struct{ d time.Duration }

func (b busy) Search(q []float32, k, ef int, out []int32) []int32 {
	for t0 := time.Now(); time.Since(t0) < b.d; {
	}
	for i := range k {
		out = append(out, int32(i))
	}
	return out
}

// TestTimingLowerBound: an adapter that busy-waits 100 µs per query shows
// at least 100 µs per query in every timing field. A lower bound holds on a
// loaded machine too.
func TestTimingLowerBound(t *testing.T) {
	_, test := split(Synth(1210, 4, 1), 10)
	p := RunPass(busy{100 * time.Microsecond}, test, 3, 10, 0)
	var r Record
	r.Fill(p, 1)
	if r.Queries != 1200 || r.Repeats != 1 || r.Warmup != Warmup {
		t.Fatalf("queries %d, runs %d, warmup %d", r.Queries, r.Repeats, r.Warmup)
	}
	if mean := r.TotalNS / int64(r.Queries); mean < 100_000 || r.P50NS < 100_000 || r.P99NS < 100_000 {
		t.Errorf("mean %d ns, p50 %d, p99 %d; want each at least 100,000", mean, r.P50NS, r.P99NS)
	}
	if r.QPS > 10_000 {
		t.Errorf("%.0f QPS, want at most 10,000", r.QPS)
	}
	// Sentinels before query 0, at 500 and 1000, and after the last.
	if len(r.SentinelNS) != 4 {
		t.Errorf("%d sentinels, want 4", len(r.SentinelNS))
	}
	t.Logf("sentinel %v ns", r.SentinelNS)
}

func TestRunPassPadsAndHashes(t *testing.T) {
	_, test := split(Synth(4, 4, 1), 2)
	p := RunPass(busy{}, test, 3, 10, 0)
	want := []int32{0, 1, 2, 0, 1, 2}
	if !slices.Equal(p.IDs.Data, want) {
		t.Errorf("IDs %v, want %v", p.IDs.Data, want)
	}
	// int32 little-endian, row by row.
	b := []byte{0, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0}
	if got := IDsSHA256(p.IDs); got != sha256Hex(b) {
		t.Errorf("IDs hash %s, want %s", got, sha256Hex(b))
	}
	short := RunPass(searchFunc(func(q []float32, k, ef int, out []int32) []int32 { return append(out, 7) }), test, 3, 10, 0)
	if !slices.Equal(short.IDs.Data, []int32{7, -1, -1, 7, -1, -1}) {
		t.Errorf("short results %v", short.IDs.Data)
	}
}

type searchFunc func(q []float32, k, ef int, out []int32) []int32

func (f searchFunc) Search(q []float32, k, ef int, out []int32) []int32 { return f(q, k, ef, out) }

// TestFill: two queries run twice, four calls of 1 ms, are 1,000 QPS.
func TestFill(t *testing.T) {
	var r Record
	r.Fill(Pass{IDs: Matrix[int32]{Rows: 2, Cols: 1, Data: []int32{0, 1}}, TimesNS: []int64{1_000_000, 1_000_000, 1_000_000, 1_000_000}, Repeats: 2}, 0.5)
	if r.QPS != 1000 || r.TotalNS != 4_000_000 || r.Queries != 2 || r.Repeats != 2 || r.P50NS != 1_000_000 || r.Recall != 0.5 {
		t.Errorf("%+v", r)
	}
}

// TestRunPassRepeats: a pass runs the query set, whole, until its calls add
// up to the least time, and stops at the first run that reaches it; the
// sentinels count calls across runs.
func TestRunPassRepeats(t *testing.T) {
	_, test := split(Synth(310, 4, 1), 10)
	const least = 50 * time.Millisecond
	p := RunPass(busy{10 * time.Microsecond}, test, 3, 10, least)
	if p.Repeats < 2 || len(p.TimesNS) != p.Repeats*test.Rows {
		t.Fatalf("%d runs, %d calls of %d queries; want at least 2 runs of every query", p.Repeats, len(p.TimesNS), test.Rows)
	}
	var total, before int64
	for i, d := range p.TimesNS {
		total += d
		if i < (p.Repeats-1)*test.Rows {
			before += d
		}
	}
	if total < least.Nanoseconds() || before >= least.Nanoseconds() {
		t.Errorf("calls %d ns, without the last run %d ns; want the last run to cross %d", total, before, least.Nanoseconds())
	}
	if want := 2 + (len(p.TimesNS)-1)/SentinelEvery; len(p.SentinelNS) != want {
		t.Errorf("%d sentinels over %d calls, want %d", len(p.SentinelNS), len(p.TimesNS), want)
	}
	if p.Differ != 0 {
		t.Errorf("%d calls differ, want 0", p.Differ)
	}
}

// TestRunPassDiffer: calls of a later run that return other IDs are counted;
// the IDs are the first run's.
func TestRunPassDiffer(t *testing.T) {
	_, test := split(Synth(20, 4, 1), 10)
	calls := 0
	s := searchFunc(func(q []float32, k, ef int, out []int32) []int32 {
		for t0 := time.Now(); time.Since(t0) < 10*time.Microsecond; {
		}
		calls++
		return append(out, int32(calls))
	})
	p := RunPass(s, test, 2, 10, time.Millisecond)
	if p.Repeats < 2 || p.Differ != (p.Repeats-1)*test.Rows {
		t.Errorf("%d runs, %d calls differ; want at least 2 runs and every call after the first run", p.Repeats, p.Differ)
	}
	if first := int32(Warmup + 1); p.IDs.Data[0] != first || p.IDs.Data[1] != -1 {
		t.Errorf("first IDs %v, want [%d -1]", p.IDs.Data[:2], first)
	}
}

// TestPreheat: whole runs of the query set until the least time has passed;
// none for 0.
func TestPreheat(t *testing.T) {
	_, test := split(Synth(20, 4, 1), 10)
	calls := 0
	s := searchFunc(func(q []float32, k, ef int, out []int32) []int32 {
		for t0 := time.Now(); time.Since(t0) < 10*time.Microsecond; {
		}
		calls++
		return out
	})
	runs, ns := Preheat(s, test, 3, 10, 2*time.Millisecond)
	if runs < 1 || calls != runs*test.Rows || ns < (2*time.Millisecond).Nanoseconds() {
		t.Errorf("%d runs, %d calls, %d ns; want whole runs of %d queries over at least 2 ms", runs, calls, ns, test.Rows)
	}
	if runs, _ := Preheat(s, test, 3, 10, 0); runs != 0 {
		t.Errorf("%d runs for 0, want 0", runs)
	}
}

func TestNearestRank(t *testing.T) {
	v := make([]int64, 100)
	for i := range v {
		v[i] = int64(i + 1)
	}
	if NearestRank(v, 50) != 50 || NearestRank(v, 99) != 99 {
		t.Errorf("1..100: p50 %d, p99 %d", NearestRank(v, 50), NearestRank(v, 99))
	}
	v = v[:10] // ranks ⌈5⌉ = 5 and ⌈9.9⌉ = 10
	if NearestRank(v, 50) != 5 || NearestRank(v, 99) != 10 {
		t.Errorf("1..10: p50 %d, p99 %d", NearestRank(v, 50), NearestRank(v, 99))
	}
	if NearestRank(v[:1], 99) != 1 {
		t.Error("one value")
	}
}
