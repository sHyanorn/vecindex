package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

// stream runs a runbook over a dataset directory's train.f32 rows and
// test.f32 queries with vecindex's mutable index, or with -static builds
// statically on the rows live at the last search step (D022). It writes a
// line per search step as the step ends, with the index's time so far,
// and prints the mean recall, the times and the peak resident memory.
func stream(args []string) error {
	fs := flag.NewFlagSet("stream", flag.ExitOnError)
	runbook := fs.String("runbook", "", "runbook YAML file")
	name := fs.String("name", "", "dataset key in the runbook")
	dir := fs.String("dir", "", "dataset directory")
	m := fs.Int("m", 16, "M")
	efc := fs.Int("efc", 200, "efConstruction")
	ef := fs.Int("ef", 40, "search ef")
	k := fs.Int("k", 10, "results per query")
	truthK := fs.Int("truth-k", 100, "true neighbors per query")
	workers := fs.Int("workers", 4, "goroutines computing the true neighbors and running repairs")
	truth := fs.String("truth", "", "directory of the true neighbors stream-truth wrote; empty computes them in the run")
	static := fs.Bool("static", false, "build on one goroutine over the rows live at the last search step and score that step")
	idsDir := fs.String("ids", "", "directory to write each search step's IDs to, as step<N>.i32")
	out := fs.String("out", "", "TSV file to write")
	fs.Parse(args)
	if *runbook == "" || *name == "" || *dir == "" || *out == "" {
		return errors.New("-runbook, -name, -dir and -out are required")
	}
	if err := angularOnly(*dir); err != nil {
		return err
	}
	data, err := ann.ReadMatrix[float32](filepath.Join(*dir, "train.f32"))
	if err != nil {
		return err
	}
	test, err := ann.ReadMatrix[float32](filepath.Join(*dir, "test.f32"))
	if err != nil {
		return err
	}
	rb, err := readRunbook(*runbook, *name, data.Rows)
	if err != nil {
		return err
	}
	if *idsDir != "" {
		if err := os.MkdirAll(*idsDir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(streamHeader + "\telapsed_s\n"); err != nil {
		return err
	}
	start := time.Now()
	cfg := ann.StreamConfig{Index: hnsw.Config{M: *m, EfConstruction: *efc, Seed: 1, Workers: *workers}, K: *k, Ef: *ef, TruthK: *truthK, Workers: *workers}
	if *truth != "" {
		cfg.Truth = func(step int, live []int32) (ann.Matrix[int32], ann.Matrix[float64], error) {
			return ann.ReadStepTruth(*truth, step, live, test.Rows, *truthK)
		}
	}
	var elapsed time.Duration
	cfg.Step = func(s ann.StreamStep, e time.Duration, ids ann.Matrix[int32]) error {
		elapsed = e
		if *idsDir != "" {
			if err := ann.WriteMatrix(filepath.Join(*idsDir, fmt.Sprintf("step%d.i32", s.Step)), ids); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(f, "%s\t%.3f\n", streamLine(cfg.Index, *ef, s), e.Seconds())
		return err
	}
	var steps []ann.StreamStep
	if *static {
		cfg.Index.Workers = 1
		var s ann.StreamStep
		s, err = ann.RunStatic(rb, data, test, cfg)
		steps = []ann.StreamStep{s}
	} else {
		steps, err = ann.RunRunbook(rb, data, test, cfg)
	}
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if len(steps) == 0 {
		return errors.New("the runbook has no search step")
	}
	mean := 0.0
	for _, s := range steps {
		mean += s.Recall
	}
	last := steps[len(steps)-1]
	fmt.Printf("%d search steps, mean recall@%d %.4f, step %d %.4f, index time %s, run %s, peak resident memory (VmHWM) %s bytes\n",
		len(steps), *k, mean/float64(len(steps)), last.Step, last.Recall, elapsed.Round(time.Second), time.Since(start).Round(time.Second), peakRSS())
	return nil
}

// streamOps writes a runbook's steps as lines of step, operation, start
// and end, which py/stream.py runs.
func streamOps(args []string) error {
	fs := flag.NewFlagSet("stream-ops", flag.ExitOnError)
	runbook := fs.String("runbook", "", "runbook YAML file")
	name := fs.String("name", "", "dataset key in the runbook")
	dir := fs.String("dir", "", "dataset directory")
	out := fs.String("out", "", "TSV file to write")
	fs.Parse(args)
	if *runbook == "" || *name == "" || *dir == "" || *out == "" {
		return errors.New("-runbook, -name, -dir and -out are required")
	}
	if err := angularOnly(*dir); err != nil {
		return err
	}
	data, err := ann.MapMatrix[float32](filepath.Join(*dir, "train.f32"))
	if err != nil {
		return err
	}
	rb, err := readRunbook(*runbook, *name, data.Rows)
	if err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "step\toperation\tstart\tend\n")
	for n, s := range rb.Steps {
		fmt.Fprintf(&b, "%d\t%s\t%d\t%d\n", n+1, s.Op, s.Start, s.End)
	}
	return os.WriteFile(*out, []byte(b.String()), 0o644)
}

// streamScore scores the IDs another runner wrote at each search step of
// a runbook, as stream scores its own, and writes a line per step.
func streamScore(args []string) error {
	fs := flag.NewFlagSet("stream-score", flag.ExitOnError)
	runbook := fs.String("runbook", "", "runbook YAML file")
	name := fs.String("name", "", "dataset key in the runbook")
	dir := fs.String("dir", "", "dataset directory")
	truth := fs.String("truth", "", "directory of the true neighbors stream-truth wrote")
	idsDir := fs.String("ids", "", "directory of the IDs, step<N>.i32")
	label := fs.String("label", "", "name of the runner and its parameters, for the first column")
	k := fs.Int("k", 10, "results per query")
	truthK := fs.Int("truth-k", 100, "true neighbors per query")
	out := fs.String("out", "", "TSV file to write")
	fs.Parse(args)
	if *runbook == "" || *name == "" || *dir == "" || *truth == "" || *idsDir == "" || *label == "" || *out == "" {
		return errors.New("-runbook, -name, -dir, -truth, -ids, -label and -out are required")
	}
	if err := angularOnly(*dir); err != nil {
		return err
	}
	data, err := ann.MapMatrix[float32](filepath.Join(*dir, "train.f32"))
	if err != nil {
		return err
	}
	test, err := ann.MapMatrix[float32](filepath.Join(*dir, "test.f32"))
	if err != nil {
		return err
	}
	rb, err := readRunbook(*runbook, *name, data.Rows)
	if err != nil {
		return err
	}
	steps, err := ann.ScoreSteps(rb, data.Rows, *k,
		func(step int) (ann.Matrix[int32], error) {
			return ann.ReadMatrix[int32](filepath.Join(*idsDir, fmt.Sprintf("step%d.i32", step)))
		},
		func(step int, live []int32) (ann.Matrix[int32], ann.Matrix[float64], error) {
			return ann.ReadStepTruth(*truth, step, live, test.Rows, *truthK)
		})
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return errors.New("the runbook has no search step")
	}
	var b strings.Builder
	b.WriteString("runner\tstep\tlive\trecall\tresults_sha256\n")
	mean := 0.0
	for _, s := range steps {
		fmt.Fprintf(&b, "%s\t%d\t%d\t%.4f\t%s\n", *label, s.Step, s.Live, s.Recall, s.ResultsSHA256)
		mean += s.Recall
	}
	if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		return err
	}
	last := steps[len(steps)-1]
	fmt.Printf("%d search steps, mean recall@%d %.4f, step %d %.4f\n", len(steps), *k, mean/float64(len(steps)), last.Step, last.Recall)
	return nil
}

// streamTruth computes the true neighbors of each search step of a runbook
// once, as RunRunbook does (TruthIP over the rows live then), and writes
// them for stream -truth. A step whose files are there and check is
// skipped, so a stopped run resumes.
func streamTruth(args []string) error {
	fs := flag.NewFlagSet("stream-truth", flag.ExitOnError)
	runbook := fs.String("runbook", "", "runbook YAML file")
	name := fs.String("name", "", "dataset key in the runbook")
	dir := fs.String("dir", "", "dataset directory")
	truthK := fs.Int("truth-k", 100, "true neighbors per query")
	workers := fs.Int("workers", 4, "goroutines")
	out := fs.String("out", "", "directory to write")
	fs.Parse(args)
	if *runbook == "" || *name == "" || *dir == "" || *out == "" {
		return errors.New("-runbook, -name, -dir and -out are required")
	}
	if err := angularOnly(*dir); err != nil {
		return err
	}
	data, err := ann.MapMatrix[float32](filepath.Join(*dir, "train.f32"))
	if err != nil {
		return err
	}
	test, err := ann.ReadMatrix[float32](filepath.Join(*dir, "test.f32"))
	if err != nil {
		return err
	}
	rb, err := readRunbook(*runbook, *name, data.Rows)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for step, live := range ann.SearchStates(rb, data.Rows) {
		if _, _, err := ann.ReadStepTruth(*out, step, live, test.Rows, *truthK); err == nil {
			continue
		}
		start := time.Now()
		ids, ips := ann.TruthIP(data, live, test, *truthK, *workers)
		if err := ann.WriteStepTruth(*out, step, ids, ips); err != nil {
			return err
		}
		fmt.Printf("step %d: %d live, %s\n", step, len(live), time.Since(start).Round(time.Second))
	}
	return nil
}

func readRunbook(path, name string, rows int) (ann.Runbook, error) {
	f, err := os.Open(path)
	if err != nil {
		return ann.Runbook{}, err
	}
	defer f.Close()
	return ann.ParseRunbook(f, name, rows)
}

const streamHeader = "m\tef_construction\tef\tstep\tlive\tdeleted\trecall\tresults_sha256"

// streamLine is a search step's line, without its end.
func streamLine(cfg hnsw.Config, ef int, s ann.StreamStep) string {
	return fmt.Sprintf("%d\t%d\t%d\t%d\t%d\t%d\t%.4f\t%s", cfg.M, cfg.EfConstruction, ef, s.Step, s.Live, s.Deleted, s.Recall, s.ResultsSHA256)
}

// streamTSV writes a line per search step of each run; run i searched at
// efs[i].
func streamTSV(cfg hnsw.Config, efs []int, runs [][]ann.StreamStep) string {
	var b strings.Builder
	b.WriteString(streamHeader + "\n")
	for i, steps := range runs {
		for _, s := range steps {
			b.WriteString(streamLine(cfg, efs[i], s) + "\n")
		}
	}
	return b.String()
}

// peakRSS returns the VmHWM line of /proc/self/status in bytes, or
// "unknown" where there is none.
func peakRSS() string {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return "unknown"
	}
	for l := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(l, "VmHWM:"); ok {
			kb, err := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "kB")), 10, 64)
			if err == nil {
				return strconv.FormatInt(kb*1024, 10)
			}
		}
	}
	return "unknown"
}

// CI's synthetic runbook, runbooks/synth-ip.yaml, over SynthIP's rows and
// queries, which are the same on every platform.
const ciStreamRows, ciStreamQueries, ciStreamDim = 10000, 200, 32

var ciStreamEfs = []int{10, 40}

// ciStream writes the recall of every search step of the synthetic runbook
// and the hash of the returned IDs, at M 16 and two efs; CI requires the
// file to equal the committed one.
func ciStream(args []string) error {
	fs := flag.NewFlagSet("ci-stream", flag.ExitOnError)
	out := fs.String("out", "", "TSV file to write")
	runbook := fs.String("runbook", "runbooks/synth-ip.yaml", "runbook YAML file")
	fs.Parse(args)
	if *out == "" {
		return errors.New("-out is required")
	}
	runtime.GOMAXPROCS(2)
	all := ann.SynthIP(ciStreamRows+ciStreamQueries, ciStreamDim, 1)
	data := ann.Matrix[float32]{Rows: ciStreamRows, Cols: ciStreamDim, Data: all.Data[:ciStreamRows*ciStreamDim]}
	test := ann.Matrix[float32]{Rows: ciStreamQueries, Cols: ciStreamDim, Data: all.Data[ciStreamRows*ciStreamDim:]}
	rb, err := readRunbook(*runbook, "synth-ip", data.Rows)
	if err != nil {
		return err
	}
	cfg := ann.StreamConfig{Index: hnsw.Config{M: 16, EfConstruction: 200, Seed: 1}, K: 10, TruthK: 100, Workers: 2}
	var runs [][]ann.StreamStep
	for _, ef := range ciStreamEfs {
		cfg.Ef = ef
		steps, err := ann.RunRunbook(rb, data, test, cfg)
		if err != nil {
			return err
		}
		runs = append(runs, steps)
	}
	return os.WriteFile(*out, []byte(streamTSV(cfg.Index, ciStreamEfs, runs)), 0o644)
}
