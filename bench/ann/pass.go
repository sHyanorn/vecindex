package ann

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"strings"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// Record is one pass over a query set, one JSON line in a results file. The
// Python runner (py/annbench.py) writes the same fields.
type Record struct {
	Lang          string  `json:"lang"` // go or python: sentinels are compared within a language and slot
	Slot          string  `json:"slot"` // the timed slot, named by the run's script
	Impl          string  `json:"impl"`
	Version       string  `json:"version"`
	Dataset       string  `json:"dataset"`
	M             int     `json:"m"`
	EfC           int     `json:"ef_construction"`
	Ef            int     `json:"ef"`
	K             int     `json:"k"`
	Mode          string  `json:"mode"` // single: one call per query; batch: one call for all
	Timed         bool    `json:"timed"`
	Rep           int     `json:"rep"`
	Deterministic bool    `json:"deterministic"`
	Graph         string  `json:"graph_sha256"`
	Queries       int     `json:"queries"`
	Repeats       int     `json:"repeats"` // runs of the query set in the pass; recall and IDs are the first run's
	Warmup        int     `json:"warmup"`
	PreheatNS     int64   `json:"preheat_ns"`      // the process's untimed search before its first pass
	PreheatRuns   int     `json:"preheat_repeats"` // runs of the query set in it
	TotalNS       int64   `json:"total_ns"`
	QPS           float64 `json:"qps"`
	P50NS         int64   `json:"p50_ns"`
	P99NS         int64   `json:"p99_ns"`
	Recall        float64 `json:"recall"`
	Results       string  `json:"results_sha256"` // returned IDs, int32 little-endian, k per query, -1 for none
	SentinelNS    []int64 `json:"sentinel_ns"`
	SentinelGC    []bool  `json:"sentinel_gc,omitempty"` // Go: a GC cycle ended during the sentinel
	GCCycles      int     `json:"gc_cycles,omitempty"`   // Go: GC cycles ended during the timed queries and sentinels
	CPUs          string  `json:"cpus"`                  // the process's allowed CPUs (taskset)
	Start         string  `json:"start"`
	End           string  `json:"end"`
}

// Warmup is the number of queries run before a pass and not timed: the
// first ones of the query set, from its start again if it has fewer.
const Warmup = 1000

// MinPass is the least time the timed calls of a pass add up to: the pass
// runs the query set again, whole, until they do. A pass of a second or two
// let short disturbances, which its sentinels did not catch, move its QPS by
// more than 5% (D015).
const MinPass = 10 * time.Second

// MinPreheat is the least time a process searches the query set, untimed and
// whole, with its first ef after loading the index, before its first pass.
const MinPreheat = 30 * time.Second

// SentinelEvery is the number of queries between two sentinels; a pass
// runs one before its first query and one after its last as well.
const SentinelEvery = 500

// sentinelCalls fixes the sentinel's work; the pilot records its time.
const sentinelCalls = 75000

var sentinelRows = Synth(2, 512, 3)

// sentinelSink keeps the sentinel's sum alive.
var sentinelSink float32

var gcSample = []metrics.Sample{{Name: "/gc/cycles/total:gc-cycles"}}

// gcCycles returns the number of GC cycles ended so far.
func gcCycles() uint64 {
	metrics.Read(gcSample)
	return gcSample[0].Value.Uint64()
}

// Sentinel times a fixed loop of vec.Dot32 calls, vecindex's distance
// kernel without a graph's memory traffic, and returns nanoseconds.
func Sentinel() int64 {
	a, b := sentinelRows.Row(0), sentinelRows.Row(1)
	t0 := time.Now()
	var s float32
	for range sentinelCalls {
		s += vec.Dot32(a, b)
	}
	d := time.Since(t0).Nanoseconds()
	sentinelSink += s
	return d
}

// Pass is what RunPass measured.
type Pass struct {
	IDs        Matrix[int32] // k per query, -1 for none, from the first run
	TimesNS    []int64       // per call, run after run
	Repeats    int           // runs of the query set
	Differ     int           // calls of a later run whose IDs differ from the first run's
	SentinelNS []int64
	SentinelGC []bool // a GC cycle ended during the sentinel
	GCCycles   int
}

// sentinel runs one sentinel into p.
func (p *Pass) sentinel() {
	c := gcCycles()
	p.SentinelNS = append(p.SentinelNS, Sentinel())
	p.SentinelGC = append(p.SentinelGC, gcCycles() != c)
}

// RunPass runs Warmup untimed queries and a garbage collection, then every
// query of test, timing each call with the monotonic clock, and runs test
// again, whole, until the calls add up to least or more; a sentinel runs
// before the first call, every SentinelEvery calls and after the last. The
// IDs are the first run's; a later run's calls that return other IDs are
// counted in Differ. The GC cycles that the pass's own allocations cause
// run within it, as they do in use.
func RunPass(s Searcher, test Matrix[float32], k, ef int, least time.Duration) Pass {
	p := Pass{
		IDs:     Matrix[int32]{Rows: test.Rows, Cols: k, Data: make([]int32, test.Rows*k)},
		TimesNS: make([]int64, 0, test.Rows),
	}
	buf := make([]int32, 0, k)
	for i := range Warmup {
		buf = s.Search(test.Row(i%test.Rows), k, ef, buf[:0])
	}
	runtime.GC()
	c0 := gcCycles()
	p.sentinel()
	var total int64
	for p.Repeats == 0 || total < least.Nanoseconds() {
		for i := range test.Rows {
			if n := len(p.TimesNS); n > 0 && n%SentinelEvery == 0 {
				p.sentinel()
			}
			q := test.Row(i)
			t0 := time.Now()
			buf = s.Search(q, k, ef, buf[:0])
			d := time.Since(t0).Nanoseconds()
			p.TimesNS = append(p.TimesNS, d)
			total += d
			row := p.IDs.Row(i)
			if p.Repeats == 0 {
				n := copy(row, buf)
				for j := n; j < k; j++ {
					row[j] = -1
				}
			} else if !samePadded(row, buf) {
				p.Differ++
			}
		}
		p.Repeats++
	}
	p.sentinel()
	p.GCCycles = int(gcCycles() - c0)
	return p
}

// samePadded reports whether got, padded with -1 to the length of row, is row.
func samePadded(row, got []int32) bool {
	for j, id := range row {
		v := int32(-1)
		if j < len(got) {
			v = got[j]
		}
		if id != v {
			return false
		}
	}
	return true
}

// Preheat searches every query of test with ef, untimed, and runs test again,
// whole, until least or more has passed. It returns the runs and their time.
func Preheat(s Searcher, test Matrix[float32], k, ef int, least time.Duration) (runs int, ns int64) {
	buf := make([]int32, 0, k)
	t0 := time.Now()
	for time.Since(t0) < least {
		for i := range test.Rows {
			buf = s.Search(test.Row(i), k, ef, buf[:0])
		}
		runs++
	}
	return runs, time.Since(t0).Nanoseconds()
}

// Fill sets r's timing and result fields from p.
func (r *Record) Fill(p Pass, recall float64) {
	r.Queries, r.Repeats = p.IDs.Rows, p.Repeats
	r.Warmup = Warmup
	r.TotalNS = 0
	for _, t := range p.TimesNS {
		r.TotalNS += t
	}
	r.QPS = float64(len(p.TimesNS)) / (float64(r.TotalNS) / 1e9)
	sorted := slices.Sorted(slices.Values(p.TimesNS))
	r.P50NS, r.P99NS = NearestRank(sorted, 50), NearestRank(sorted, 99)
	r.Recall = recall
	r.Results = IDsSHA256(p.IDs)
	r.SentinelNS, r.SentinelGC, r.GCCycles = p.SentinelNS, p.SentinelGC, p.GCCycles
}

// NearestRank returns the pct-th percentile of sorted values by the
// nearest-rank rule: the value at rank ⌈pct·n/100⌉, counted from 1.
func NearestRank(sorted []int64, pct int) int64 {
	r := (pct*len(sorted) + 99) / 100
	return sorted[max(r, 1)-1]
}

// IDsSHA256 hashes the IDs as int32 little-endian, row by row.
func IDsSHA256(ids Matrix[int32]) string {
	b := make([]byte, 0, 4*len(ids.Data))
	for _, id := range ids.Data {
		b = binary.LittleEndian.AppendUint32(b, uint32(id))
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// AllowedCPUs returns the Cpus_allowed_list line of /proc/self/status, or
// "" where there is none.
func AllowedCPUs() string {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return ""
	}
	for l := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(l, "Cpus_allowed_list:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// Now is the UTC time in RFC 3339 with seconds.
func Now() string { return time.Now().UTC().Format(time.RFC3339) }
