package ann

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// Runbook is a runbook of big-ann-benchmarks' NeurIPS'23 streaming track
// (neurips23/runbooks/ at commit 7a41a02, read by
// benchmark/streaming/load_runbook.py): numbered steps that insert or
// delete the rows start to end-1 of a dataset, each labelled by its row
// number, or search the queries.
type Runbook struct {
	MaxPts int // the most rows live at once, as the runbook states it
	Steps  []Step
}

// Step is one operation of a runbook.
type Step struct {
	Op         string // "insert", "delete" or "search"
	Start, End int    // the rows of an insert or a delete
}

// Inserts returns the number of rows the runbook inserts in all.
func (rb Runbook) Inserts() int {
	n := 0
	for _, s := range rb.Steps {
		if s.Op == "insert" {
			n += s.End - s.Start
		}
	}
	return n
}

// ParseRunbook reads the runbook of dataset name, whose rows number rows,
// from the YAML of the track's runbook files: a key per dataset holding
// max_pts, gt_url and steps 1, 2, ... indented by two spaces, each step's
// operation, start and end by four. It accepts that form only, and checks
// what load_runbook checks: an operation of insert, delete or search
// (replace is not supported), start and end for an insert or delete, start
// below rows and end at most rows, and max_pts. It also refuses a step
// after a missing number, which load_runbook drops, and an empty or
// reversed range.
func ParseRunbook(r io.Reader, name string, rows int) (Runbook, error) {
	type entry struct {
		fields map[string]string
		line   int
	}
	steps := map[int]*entry{}
	maxPts, found, in := -1, false, false
	var cur *entry
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(uncomment(sc.Text()), " \t\r")
		if line == "" {
			continue
		}
		body := strings.TrimLeft(line, " ")
		indent := len(line) - len(body)
		if body[0] == '\t' {
			return Runbook{}, fmt.Errorf("runbook line %d: indented with a tab", n)
		}
		if indent > 0 && !in {
			continue // another dataset's runbook
		}
		key, val, ok := strings.Cut(body, ":")
		if !ok {
			return Runbook{}, fmt.Errorf("runbook line %d: no key", n)
		}
		key, val = unquote(strings.TrimSpace(key)), unquote(strings.TrimSpace(val))
		switch indent {
		case 0:
			in, cur = key == name, nil
			if in && (found || val != "") {
				return Runbook{}, fmt.Errorf("runbook line %d: dataset %s repeated or not a map", n, name)
			}
			found = found || in
		case 2:
			cur = nil
			switch key {
			case "max_pts":
				v, err := strconv.Atoi(val)
				if err != nil || v < 0 || maxPts >= 0 {
					return Runbook{}, fmt.Errorf("runbook line %d: max_pts %q", n, val)
				}
				maxPts = v
			case "gt_url":
			default:
				i, err := strconv.Atoi(key)
				if err != nil || i < 1 || val != "" || steps[i] != nil {
					return Runbook{}, fmt.Errorf("runbook line %d: %q is not a new step number", n, key)
				}
				cur = &entry{fields: map[string]string{}, line: n}
				steps[i] = cur
			}
		case 4:
			if cur == nil {
				return Runbook{}, fmt.Errorf("runbook line %d: a field outside a step", n)
			}
			if _, ok := cur.fields[key]; ok || !slices.Contains([]string{"operation", "start", "end"}, key) {
				return Runbook{}, fmt.Errorf("runbook line %d: field %q repeated or not supported", n, key)
			}
			cur.fields[key] = val
		default:
			return Runbook{}, fmt.Errorf("runbook line %d: indented by %d spaces", n, indent)
		}
	}
	if err := sc.Err(); err != nil {
		return Runbook{}, err
	}
	if !found {
		return Runbook{}, fmt.Errorf("runbook: no dataset %s", name)
	}
	if maxPts < 0 {
		return Runbook{}, fmt.Errorf("runbook: dataset %s has no max_pts", name)
	}
	rb := Runbook{MaxPts: maxPts}
	for i := 1; i <= len(steps); i++ {
		e := steps[i]
		if e == nil {
			return Runbook{}, fmt.Errorf("runbook: step %d missing among %d steps", i, len(steps))
		}
		s := Step{Op: e.fields["operation"]}
		switch s.Op {
		case "search":
			if len(e.fields) != 1 {
				return Runbook{}, fmt.Errorf("runbook line %d: a search with a range", e.line)
			}
		case "insert", "delete":
			var err1, err2 error
			s.Start, err1 = strconv.Atoi(e.fields["start"])
			s.End, err2 = strconv.Atoi(e.fields["end"])
			if err1 != nil || err2 != nil || s.Start < 0 || s.Start >= s.End || s.End > rows {
				return Runbook{}, fmt.Errorf("runbook line %d: rows %q to %q of %d", e.line, e.fields["start"], e.fields["end"], rows)
			}
		default:
			return Runbook{}, fmt.Errorf("runbook line %d: operation %q not supported", e.line, s.Op)
		}
		rb.Steps = append(rb.Steps, s)
	}
	return rb, nil
}

// uncomment drops a comment: from a # at the start of the line or after a
// space or tab, outside quotes.
func uncomment(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return line[:i]
		}
	}
	return line
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

// SynthIP returns Synth's rows, each scaled by its own factor 1/2 + j/64,
// j uniform on 0 to 63 from a second PCG stream, so that the inner product
// ranks rows by their length as well as their angle. A factor has at most 7
// significant bits, so each product is exact in float64 and rounds once to
// float32: the rows are the same on every platform.
func SynthIP(rows, dim int, seed uint64) Matrix[float32] {
	m := Synth(rows, dim, seed)
	r := rand.NewPCG(seed, 3)
	for i := range rows {
		s := 0.5 + float64(r.Uint64()>>58)/64
		row := m.Row(i)
		for j := range row {
			row[j] = float32(float64(row[j]) * s)
		}
	}
	return m
}

// TruthIP returns, per query of test, the k rows among rows of data with
// the highest inner product with it, computed in float64 by vec.Dot in its
// fixed order, so the same on every platform; best first, ties to the lower
// row; and those inner products. workers goroutines share the queries.
func TruthIP(data Matrix[float32], rows []int32, test Matrix[float32], k, workers int) (Matrix[int32], Matrix[float64]) {
	k = min(k, len(rows))
	ids := Matrix[int32]{Rows: test.Rows, Cols: k, Data: make([]int32, test.Rows*k)}
	ips := Matrix[float64]{Rows: test.Rows, Cols: k, Data: make([]float64, test.Rows*k)}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range max(1, workers) {
		wg.Go(func() {
			h := make([]neighbor, 0, k)
			for i := int(next.Add(1) - 1); i < test.Rows; i = int(next.Add(1) - 1) {
				q := test.Row(i)
				h = h[:0]
				for _, r := range rows {
					// The negated inner product, so that nearer is smaller.
					c := neighbor{-vec.Dot(q, data.Row(int(r))), r}
					if len(h) < k {
						h = pushWorst(h, c)
					} else if worse(h[0], c) {
						h[0] = c
						siftDown(h)
					}
				}
				for j := len(h) - 1; j >= 0; j-- { // pop worst first into the last slot
					ids.Data[i*k+j], ips.Data[i*k+j] = h[0].id, -h[0].d
					h = popWorst(h)
				}
			}
		})
	}
	wg.Wait()
	return ids, ips
}

// TieTol is the track's tolerance for ties among the true distances.
const TieTol = 1e-6

// CountsTies returns per query how many distinct IDs of its first k in ids
// are among its true neighbors up to the k-th and those after the k-th
// whose distance differs from the k-th's by less than TieTol, the k-th's
// ties: compute_recall_with_distance_ties of big-ann-benchmarks'
// benchmark/plotting/metrics.py at 7a41a02, lines 15-40, which the
// streaming track scores each search step with. truth holds each query's
// true neighbors in order and dists their distances, or their inner
// products: only differences count. -1 in ids is no result.
func CountsTies(truth Matrix[int32], dists Matrix[float64], ids Matrix[int32], k int) []int {
	out := make([]int, ids.Rows)
	for i := range ids.Rows {
		t, d := truth.Row(i), dists.Row(i)
		end := len(t)
		if len(t) > k {
			for j := k; j < len(t); j++ {
				if !(math.Abs(d[k-1]-d[j]) < TieTol) {
					end = j
					break
				}
			}
		}
		run := ids.Row(i)[:k]
		for j, id := range run {
			if id >= 0 && !slices.Contains(run[:j], id) && slices.Contains(t[:end], id) {
				out[i]++
			}
		}
	}
	return out
}

// StreamConfig holds the parameters of a runbook's run.
type StreamConfig struct {
	Index   hnsw.Config // Workers sets the repairs' goroutines; inserts run one at a time
	K, Ef   int         // results per query, and the search's ef
	TruthK  int         // true neighbors per query, 100 in the track
	Workers int         // goroutines computing the true neighbors
	// Truth, if set, returns a search step's true neighbors among the live
	// rows, sorted, in place of TruthIP (ReadStepTruth).
	Truth func(step int, live []int32) (Matrix[int32], Matrix[float64], error)
}

// StreamStep is the outcome of a search step of a runbook.
type StreamStep struct {
	Step          int // the runbook's step number, from 1
	Live, Deleted int // live rows, and deleted nodes still in the graph
	Recall        float64
	ResultsSHA256 string // of the returned IDs, as IDsSHA256 computes it
}

// RunRunbook runs rb with a vecindex mutable index of max_pts × 1.25
// slots, which repairs at the share 0.1 (D021), row i labelled i, and at
// each search step searches every query of test, one at a time, and scores
// the k returned labels against the TruthK rows live then with the highest
// inner product, by CountsTies. The recall of a step is the mean count over
// k; the track reports the mean of the steps' recalls.
func RunRunbook(rb Runbook, data, test Matrix[float32], c StreamConfig) ([]StreamStep, error) {
	if data.Cols != test.Cols {
		return nil, fmt.Errorf("rows of %d values, queries of %d", data.Cols, test.Cols)
	}
	if c.K < 1 || c.TruthK < c.K {
		return nil, fmt.Errorf("k %d and %d true neighbors", c.K, c.TruthK)
	}
	m, err := hnsw.NewMutable(data.Cols, max(1, rb.MaxPts+rb.MaxPts/4), c.Index)
	if err != nil {
		return nil, err
	}
	live := make([]bool, data.Rows)
	ids := Matrix[int32]{Rows: test.Rows, Cols: c.K, Data: make([]int32, test.Rows*c.K)}
	var out []StreamStep
	for n, s := range rb.Steps {
		for r := s.Start; r < s.End; r++ {
			if s.Op == "insert" {
				err = m.Insert(int32(r), data.Row(r))
			} else {
				err = m.Delete(int32(r))
			}
			if err != nil {
				return nil, fmt.Errorf("step %d: %w", n+1, err)
			}
			live[r] = s.Op == "insert"
		}
		if s.Op != "search" {
			continue
		}
		var rows []int32
		for r, ok := range live {
			if ok {
				rows = append(rows, int32(r))
			}
		}
		if len(rows) < c.K {
			return nil, fmt.Errorf("step %d: %d rows live, fewer than k %d", n+1, len(rows), c.K)
		}
		for i := range test.Rows {
			row := ids.Row(i)
			hits := m.Search(test.Row(i), c.K, c.Ef, nil)
			for j := range row {
				row[j] = -1
				if j < len(hits) {
					row[j] = hits[j].ID
				}
			}
		}
		var truth Matrix[int32]
		var ips Matrix[float64]
		if c.Truth != nil {
			if truth, ips, err = c.Truth(n+1, rows); err != nil {
				return nil, fmt.Errorf("step %d: %w", n+1, err)
			}
		} else {
			truth, ips = TruthIP(data, rows, test, c.TruthK, c.Workers)
		}
		out = append(out, StreamStep{
			Step: n + 1, Live: m.Len(), Deleted: m.Deleted(),
			Recall:        Recall(CountsTies(truth, ips, ids, c.K), c.K),
			ResultsSHA256: IDsSHA256(ids),
		})
	}
	return out, nil
}
