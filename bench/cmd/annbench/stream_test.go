package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/bench/ann"
)

// The commands on CI's synthetic runbook: stream with truth files gives the
// lines ci-stream pins at ef 40 and writes each step's IDs; stream-score
// gives the same recalls from those IDs; stream-ops writes the steps;
// stream -static scores the last search step.
func TestStreamCommands(t *testing.T) {
	const rb = "../../runbooks/synth-ip.yaml"
	dir, work := t.TempDir(), t.TempDir()
	all := ann.SynthIP(ciStreamRows+ciStreamQueries, ciStreamDim, 1)
	split := ciStreamRows * ciStreamDim
	if err := ann.WriteMatrix(filepath.Join(dir, "train.f32"), ann.Matrix[float32]{Rows: ciStreamRows, Cols: ciStreamDim, Data: all.Data[:split]}); err != nil {
		t.Fatal(err)
	}
	if err := ann.WriteMatrix(filepath.Join(dir, "test.f32"), ann.Matrix[float32]{Rows: ciStreamQueries, Cols: ciStreamDim, Data: all.Data[split:]}); err != nil {
		t.Fatal(err)
	}
	common := []string{"-runbook", rb, "-name", "synth-ip", "-dir", dir}
	truth, ids := filepath.Join(work, "truth"), filepath.Join(work, "ids")
	run := func(cmd func([]string) error, args ...string) []string {
		t.Helper()
		out := filepath.Join(work, "out.tsv")
		if err := cmd(append(append(slices.Clone(common), args...), "-out", out)); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
	if err := streamTruth(append(slices.Clone(common), "-workers", "2", "-out", truth)); err != nil {
		t.Fatal(err)
	}
	streamed := run(stream, "-truth", truth, "-ids", ids, "-workers", "2")
	pinned, err := os.ReadFile("../../../bench-results/ann/ci-stream.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(string(pinned), "\n") {
		if strings.HasPrefix(l, "16\t200\t40\t") {
			want = append(want, l)
		}
	}
	if streamed[0] != streamHeader+"\telapsed_s" || len(streamed) != len(want)+1 || len(want) != 20 {
		t.Fatalf("stream wrote %d lines under %q; ci-stream.tsv has %d at ef 40", len(streamed)-1, streamed[0], len(want))
	}
	for i, l := range streamed[1:] {
		if got := l[:strings.LastIndexByte(l, '\t')]; got != want[i] {
			t.Errorf("stream line %d: %q, ci-stream.tsv %q", i+1, got, want[i])
		}
	}
	scored := run(streamScore, "-truth", truth, "-ids", ids, "-label", "vecindex")
	if len(scored) != len(want)+1 {
		t.Fatalf("stream-score wrote %d lines", len(scored)-1)
	}
	for i, l := range scored[1:] {
		f, w := strings.Split(l, "\t"), strings.Split(want[i], "\t")
		if !slices.Equal(f[1:], []string{w[3], w[4], w[6], w[7]}) {
			t.Errorf("stream-score line %d: %q, want step, live, recall and hash of %q", i+1, l, want[i])
		}
	}
	ops := run(streamOps)
	if len(ops) != 1+52 || ops[1] != "1\tinsert\t0\t500" || ops[len(ops)-1] != "52\tsearch\t0\t0" {
		t.Errorf("stream-ops: %d lines, first %q, last %q", len(ops)-1, ops[1], ops[len(ops)-1])
	}
	static := run(stream, "-truth", truth, "-static")
	f := strings.Split(static[len(static)-1], "\t")
	if r, err := strconv.ParseFloat(f[6], 64); len(static) != 2 || f[3] != "52" || f[4] != "4000" || f[5] != "0" || err != nil || r < 0.9 {
		t.Errorf("stream -static: %q", static)
	}
}

// The streaming and cycle commands score by inner product, so each refuses
// a euclidean set and names its space, where it would rank the rows by the
// wrong distance (D029).
func TestInnerProductCommandsRefuseEuclidean(t *testing.T) {
	const rb = "../../runbooks/synth-ip.yaml"
	dir, work := t.TempDir(), t.TempDir()
	all := ann.Uniform(ciStreamRows+ciStreamQueries, ciStreamDim, 1)
	split := ciStreamRows * ciStreamDim
	if err := ann.WriteMatrix(filepath.Join(dir, "train.f32"), ann.Matrix[float32]{Rows: ciStreamRows, Cols: ciStreamDim, Data: all.Data[:split]}); err != nil {
		t.Fatal(err)
	}
	if err := ann.WriteMatrix(filepath.Join(dir, "test.f32"), ann.Matrix[float32]{Rows: ciStreamQueries, Cols: ciStreamDim, Data: all.Data[split:]}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "space"), []byte("euclidean\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	common := func(name string, args ...string) []string {
		return append([]string{"-runbook", rb, "-name", "synth-ip", "-dir", dir, "-out", filepath.Join(work, name)}, args...)
	}
	cycleArgs := []string{"-dir", dir, "-rows", "2000", "-work", work}
	for name, c := range map[string]struct {
		cmd  func([]string) error
		args []string
	}{
		"stream-truth": {streamTruth, common("truth", "-workers", "2")},
		"stream":       {stream, common("stream.tsv", "-workers", "2")},
		"stream-ops":   {streamOps, common("ops.tsv")},
		"stream-score": {streamScore, common("score.tsv", "-truth", work, "-ids", work, "-label", "x")},
		"cycle": {cycle, append(slices.Clone(cycleArgs), "-rounds", "1", "-frac", "0.05", "-k", "10", "-truth-k", "10", "-ef", "100",
			"-workers", "2", "-m", "8", "-efc", "64", "-out", filepath.Join(work, "cycle.tsv"))},
		"cycle-score": {cycleScore, append(slices.Clone(cycleArgs), "-ids", filepath.Join(work, "ids.i32"))},
	} {
		if err := c.cmd(c.args); err == nil || !strings.Contains(err.Error(), "space euclidean") {
			t.Errorf("%s on a euclidean set: %v, want an error naming its space", name, err)
		}
	}
}
