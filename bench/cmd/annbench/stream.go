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
// test.f32 queries with vecindex's mutable index, writes the recall of
// each search step, and prints the mean recall and the peak resident
// memory.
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
	out := fs.String("out", "", "TSV file to write")
	fs.Parse(args)
	if *runbook == "" || *name == "" || *dir == "" || *out == "" {
		return errors.New("-runbook, -name, -dir and -out are required")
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
	start := time.Now()
	cfg := ann.StreamConfig{Index: hnsw.Config{M: *m, EfConstruction: *efc, Seed: 1, Workers: *workers}, K: *k, Ef: *ef, TruthK: *truthK, Workers: *workers}
	if *truth != "" {
		cfg.Truth = func(step int, live []int32) (ann.Matrix[int32], ann.Matrix[float64], error) {
			return ann.ReadStepTruth(*truth, step, live, test.Rows, *truthK)
		}
	}
	steps, err := ann.RunRunbook(rb, data, test, cfg)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, []byte(streamTSV(cfg.Index, []int{*ef}, [][]ann.StreamStep{steps})), 0o644); err != nil {
		return err
	}
	mean := 0.0
	for _, s := range steps {
		mean += s.Recall
	}
	fmt.Printf("%d search steps, mean recall@%d %.4f, %s, peak resident memory (VmHWM) %s bytes\n",
		len(steps), *k, mean/float64(max(1, len(steps))), time.Since(start).Round(time.Second), peakRSS())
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

// streamTSV writes a line per search step of each run; run i searched at
// efs[i].
func streamTSV(cfg hnsw.Config, efs []int, runs [][]ann.StreamStep) string {
	var b strings.Builder
	b.WriteString("m\tef_construction\tef\tstep\tlive\tdeleted\trecall\tresults_sha256\n")
	for i, steps := range runs {
		for _, s := range steps {
			fmt.Fprintf(&b, "%d\t%d\t%d\t%d\t%d\t%d\t%.4f\t%s\n", cfg.M, cfg.EfConstruction, efs[i], s.Step, s.Live, s.Deleted, s.Recall, s.ResultsSHA256)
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
