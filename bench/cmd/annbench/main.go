// Command annbench runs the ANN benchmark of docs/BENCHMARKS.md for the Go
// implementations and makes its tables and curves.
//
// A dataset directory holds matrix files: train.f32 and test.f32, the rows
// and queries, of unit length for an angular set; truth-ids.i32 and
// truth-dist.f64, the exact neighbors of each query; and, for a downloaded
// set, file-ids.i32, the neighbors the file gives, and space, the set's
// distance, angular or euclidean (py/convert.py writes both; a directory
// without space is angular).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
)

// commit is the vecindex commit under test, set with
// -ldflags "-X main.commit=<sha>" where the build has no VCS information,
// as in a git archive copy.
var commit string

const usage = `usage: annbench <command> [flags]

commands:
  synth      write a synthetic dataset
  truth      compute the exact neighbors of a dataset's queries
  check      check a downloaded dataset's own neighbors against truth
  build      build a Go implementation's graph on one goroutine
  search     run passes over the queries and append their records
  report     check records and write tables and curves
  fetch      download a dataset and check its SHA-256
  machine    print the machine record
  ci         the CI check: vecindex's recalls on a synthetic set, angular or euclidean
  stream     run a streaming runbook with vecindex's mutable index, or build on its last live rows
  stream-truth  compute each search step's true neighbors of a runbook once, for stream -truth
  stream-ops  write a runbook's steps for py/stream.py
  stream-score  score another runner's IDs from a runbook
  ci-stream  the CI check: the recall of each search step of a synthetic runbook
  cycle      run the cycle test of deletes and inserts with vecindex's mutable index
  cycle-score  score another runner's IDs from the cycle test`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cmds := map[string]func([]string) error{
		"synth": synth, "truth": truth, "check": check, "build": build, "search": search,
		"report": report, "fetch": fetch, "machine": machine, "ci": ci,
		"stream": stream, "stream-truth": streamTruth, "stream-ops": streamOps, "stream-score": streamScore, "ci-stream": ciStream, "cycle": cycle, "cycle-score": cycleScore,
	}
	run, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "annbench "+os.Args[1]+":", err)
		if errors.As(err, new(checkFailed)) {
			os.Exit(4)
		}
		os.Exit(1)
	}
}

// checkFailed is a pass that searched another graph or returned other IDs
// than its untimed pass: a bug, not noise. annbench exits with status 4 on
// it, and S3's slot script does not resume the slot.
type checkFailed struct{ error }

func synth(args []string) error {
	fs := flag.NewFlagSet("synth", flag.ExitOnError)
	dir := fs.String("dir", "", "dataset directory to write")
	n := fs.Int("n", 1000000, "rows")
	q := fs.Int("q", 10000, "queries")
	dim := fs.Int("dim", 100, "dimension")
	seed := fs.Uint64("seed", 1, "PCG seed")
	fs.Parse(args)
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	all := ann.Synth(*n+*q, *dim, *seed)
	train := ann.Matrix[float32]{Rows: *n, Cols: *dim, Data: all.Data[:*n**dim]}
	test := ann.Matrix[float32]{Rows: *q, Cols: *dim, Data: all.Data[*n**dim:]}
	if err := ann.WriteMatrix(filepath.Join(*dir, "train.f32"), train); err != nil {
		return err
	}
	return ann.WriteMatrix(filepath.Join(*dir, "test.f32"), test)
}

// angularOnly returns an error unless the dataset directory's space is
// angular: the streaming and cycle commands score by inner product only.
func angularOnly(dir string) error {
	space, err := ann.ReadSpace(dir)
	if err == nil && space.Name != ann.Angular.Name {
		err = fmt.Errorf("%s: space %s: the streaming and cycle commands score by inner product and take angular sets only", dir, space.Name)
	}
	return err
}

// loadSet maps the rows and reads the queries of a dataset directory and
// checks both as its space wants them, unit rows for an angular set, which
// also maps every page of the rows.
func loadSet(dir string) (train, test ann.Matrix[float32], space ann.Space, err error) {
	if space, err = ann.ReadSpace(dir); err != nil {
		return
	}
	if train, err = ann.MapMatrix[float32](filepath.Join(dir, "train.f32")); err != nil {
		return
	}
	if test, err = ann.ReadMatrix[float32](filepath.Join(dir, "test.f32")); err != nil {
		return
	}
	if train.Cols != test.Cols {
		err = fmt.Errorf("train has %d columns, test %d", train.Cols, test.Cols)
		return
	}
	if err = space.Check(train); err != nil {
		err = fmt.Errorf("train: %w", err)
		return
	}
	if err = space.Check(test); err != nil {
		err = fmt.Errorf("test: %w", err)
	}
	return
}

func truth(args []string) error {
	fs := flag.NewFlagSet("truth", flag.ExitOnError)
	dir := fs.String("dir", "", "dataset directory")
	k := fs.Int("k", 100, "neighbors per query")
	workers := fs.Int("workers", 4, "goroutines")
	fs.Parse(args)
	runtime.GOMAXPROCS(*workers)
	train, test, space, err := loadSet(*dir)
	if err != nil {
		return err
	}
	ids, ds := ann.Truth(train, test, *k, *workers, space.Dist)
	if err := ann.WriteMatrix(filepath.Join(*dir, "truth-ids.i32"), ids); err != nil {
		return err
	}
	return ann.WriteMatrix(filepath.Join(*dir, "truth-dist.f64"), ds)
}

// check counts, per query, the file's own first k neighbors within the
// k-th recomputed distance plus ann.Epsilon; every query must count k.
func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	dir := fs.String("dir", "", "dataset directory")
	k := fs.Int("k", 10, "neighbors checked per query")
	fs.Parse(args)
	train, test, space, err := loadSet(*dir)
	if err != nil {
		return err
	}
	td, err := ann.ReadMatrix[float64](filepath.Join(*dir, "truth-dist.f64"))
	if err != nil {
		return err
	}
	fileIDs, err := ann.ReadMatrix[int32](filepath.Join(*dir, "file-ids.i32"))
	if err != nil {
		return err
	}
	bad := 0
	for i, c := range ann.Counts(train, test, td, fileIDs, *k, space.Dist) {
		if c != *k {
			if bad < 10 {
				fmt.Printf("query %d: %d of the file's top %d within the recomputed distance\n", i, c, *k)
			}
			bad++
		}
	}
	fmt.Printf("%d of %d queries: the file's top %d all within the %d-th recomputed distance plus %g\n", test.Rows-bad, test.Rows, *k, *k, ann.Epsilon)
	if bad > 0 {
		return fmt.Errorf("%d queries fail", bad)
	}
	return nil
}

func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	impl := fs.String("impl", ann.Vecindex, "vecindex or coder-hnsw")
	dir := fs.String("dir", "", "dataset directory")
	m := fs.Int("m", 16, "M")
	efc := fs.Int("efc", 500, "efConstruction")
	graph := fs.String("graph", "", "graph file to write")
	fs.Parse(args)
	runtime.GOMAXPROCS(1)
	train, _, space, err := loadSet(*dir)
	if err != nil {
		return err
	}
	t0 := time.Now()
	sum, err := ann.Build(*impl, train, *m, *efc, space, *graph)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"impl": *impl, "version": version(*impl), "m": *m, "ef_construction": *efc, "rows": train.Rows,
		"graph": *graph, "graph_sha256": sum, "seconds": time.Since(t0).Seconds(), "end": ann.Now(),
	})
}

func search(args []string) error {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	impl := fs.String("impl", ann.Vecindex, "vecindex or coder-hnsw")
	dataset := fs.String("dataset", "", "dataset name for the records")
	dir := fs.String("dir", "", "dataset directory")
	graph := fs.String("graph", "", "graph file")
	m := fs.Int("m", 16, "M the graph was built with")
	efc := fs.Int("efc", 500, "efConstruction the graph was built with")
	efs := fs.String("ef", "10,20,40,80,120,200,400,600,800", "ef values, one pass each, in this order")
	k := fs.Int("k", 10, "neighbors per query")
	rep := fs.Int("rep", 0, "repetition number; 0 for the untimed pass")
	slot := fs.String("slot", "", "name of the timed slot; sentinels are compared within a slot")
	minPass := fs.Duration("min-pass", ann.MinPass, "least time of a pass's timed calls; the query set runs again, whole, until they add up to it")
	preheat := fs.Duration("preheat", ann.MinPreheat, "least time of untimed search with the first ef after loading, before the first pass")
	out := fs.String("out", "", "records file to append to")
	dump := fs.String("dump", "", "write each pass's IDs and per-query counts to <dump>.ef<ef>.ids.i32 and .counts.i32")
	expect := fs.String("expect", "", "directory of untimed records: stop, with exit status 4, after a timed pass whose graph or, for a deterministic implementation, IDs differ from the untimed pass's")
	fs.Parse(args)
	runtime.GOMAXPROCS(1)
	var efList []int
	for _, e := range strings.Split(*efs, ",") {
		ef, err := strconv.Atoi(e)
		if err != nil {
			return fmt.Errorf("ef %q: %w", e, err)
		}
		efList = append(efList, ef)
	}
	train, test, space, err := loadSet(*dir)
	if err != nil {
		return err
	}
	td, err := ann.ReadMatrix[float64](filepath.Join(*dir, "truth-dist.f64"))
	if err != nil {
		return err
	}
	if td.Cols < *k {
		return fmt.Errorf("truth holds %d neighbors per query, want at least %d", td.Cols, *k)
	}
	var untimed []ann.Record
	if *expect != "" {
		if untimed, err = ann.ReadRecords(*expect); err != nil {
			return err
		}
	}
	sum, err := ann.FileSHA256(*graph)
	if err != nil {
		return err
	}
	s, err := ann.Load(*impl, train, *graph)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	runs, ns := ann.Preheat(s, test, *k, efList[0], *preheat)
	for _, ef := range efList {
		r := ann.Record{
			Lang: "go", Slot: *slot, Impl: *impl, Version: version(*impl), Dataset: *dataset, M: *m, EfC: *efc, Ef: ef, K: *k,
			Mode: "single", Timed: *rep > 0, Rep: *rep, Deterministic: ann.Deterministic(*impl), Graph: sum,
			PreheatNS: ns, PreheatRuns: runs, CPUs: ann.AllowedCPUs(), Start: ann.Now(),
		}
		p := ann.RunPass(s, test, *k, ef, *minPass)
		if r.Deterministic && p.Differ > 0 {
			return checkFailed{fmt.Errorf("%s ef %d: %d calls after the first run returned other IDs than the first run", *impl, ef, p.Differ)}
		}
		counts := ann.Counts(train, test, td, p.IDs, *k, space.Dist)
		r.Fill(p, ann.Recall(counts, *k))
		if *dump != "" {
			if err := dumpPass(fmt.Sprintf("%s.ef%d", *dump, ef), p.IDs, counts); err != nil {
				return err
			}
		}
		r.End = ann.Now()
		if err := enc.Encode(r); err != nil {
			return err
		}
		fmt.Printf("%s %s M %d ef %d rep %d: recall %.4f, %.0f QPS, %d runs\n", *dataset, *impl, *m, ef, *rep, r.Recall, r.QPS, r.Repeats)
		// After the record is written, so that a pass that differs stays on file.
		if *expect != "" && r.Timed {
			if errs := ann.CheckResults(append(untimed, r)); len(errs) > 0 {
				return checkFailed{errors.Join(errs...)}
			}
		}
	}
	return f.Close()
}

func dumpPass(prefix string, ids ann.Matrix[int32], counts []int) error {
	if err := ann.WriteMatrix(prefix+".ids.i32", ids); err != nil {
		return err
	}
	c := ann.Matrix[int32]{Rows: len(counts), Cols: 1, Data: make([]int32, len(counts))}
	for i, n := range counts {
		c.Data[i] = int32(n)
	}
	return ann.WriteMatrix(prefix+".counts.i32", c)
}

// version names the implementation's code: vecindex's commit, or the
// module version of coder/hnsw.
func version(impl string) string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	if impl == ann.Coder {
		for _, d := range bi.Deps {
			if d.Path == "github.com/coder/hnsw" {
				return d.Version
			}
		}
	}
	c, modified := commit, ""
	for _, s := range bi.Settings {
		switch {
		case s.Key == "vcs.revision" && c == "":
			c = s.Value
		case s.Key == "vcs.modified" && s.Value == "true":
			modified = "+modified"
		}
	}
	if c == "" {
		return "unknown"
	}
	return c + modified
}

func report(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	in := fs.String("in", "", "directories of .jsonl records, separated by commas")
	out := fs.String("out", "", "directory for tables.md and the curves")
	buildsFile := fs.String("builds", "", "S3's builds file (D018): vecindex's timed passes are split by build and each build's points set against the one before")
	outcome := fs.Bool("outcome", false, "with -builds, over all of S3's slots: print and write the outcome of D018's rule and the Go sentinel medians per build")
	fs.Parse(args)
	if *outcome && *buildsFile == "" {
		return errors.New("-outcome needs -builds")
	}
	var recs []ann.Record
	for _, dir := range strings.Split(*in, ",") {
		r, err := ann.ReadRecords(dir)
		if err != nil {
			return err
		}
		recs = append(recs, r...)
	}
	if errs := ann.CheckResults(recs); len(errs) > 0 {
		return checkFailed{errors.Join(errs...)}
	}
	var builds []ann.S3Build
	if *buildsFile != "" {
		var err error
		if builds, err = ann.ReadBuilds(*buildsFile); err != nil {
			return err
		}
		if err := ann.SplitBuilds(recs, builds); err != nil {
			return err
		}
	}
	if err := ann.OneVersion(recs); err != nil {
		return err
	}
	valid := ann.Valid(recs)
	timed, ok := 0, 0
	for i, r := range recs {
		if r.Timed {
			timed++
			if valid[i] {
				ok++
			}
		}
	}
	fmt.Printf("%d of %d timed passes valid (mean sentinel within %.0f%% of their language's median)\n", ok, timed, 100*ann.SentinelTol)
	points := ann.Points(recs, valid)
	sections := ann.Sections(points)
	for _, s := range sections {
		for _, p := range s.Of(points) {
			fmt.Printf("%s %s %s M %d ef %d: %d valid passes, QPS spread %.1f%%\n", s.Name, p.Impl, p.Mode, p.M, p.Ef, p.Passes, 100*(p.QPSMax/p.QPSMin-1))
		}
	}
	tables := ann.Tables(points)
	if builds != nil {
		changes := ann.Judge(recs, points, builds, ann.S3Datasets)
		if *outcome {
			fmt.Print(ann.SentinelMedians(recs, builds))
			var again []string
			for _, c := range changes {
				fmt.Println(c.Summary())
				if c.Status == "pending" {
					for _, ds := range c.Again {
						if !slices.Contains(again, ds) {
							again = append(again, ds)
						}
					}
				}
			}
			if len(again) > 0 {
				fmt.Println("Rule 4 reruns:", strings.Join(again, " "))
			}
		}
		tables += ann.S3Tables(builds, changes, *outcome)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, "tables.md"), []byte(tables), 0o644); err != nil {
		return err
	}
	for _, s := range sections {
		if err := os.WriteFile(filepath.Join(*out, s.Base+".svg"), []byte(ann.SVG(s.Of(points), s.Dataset)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func fetch(args []string) error {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	name := fs.String("name", "", "dataset name")
	dir := fs.String("dir", "", "directory for the .hdf5 file")
	sums := fs.String("sums", "data.sha256", "checksum file")
	record := fs.Bool("record", false, "on a first download, append the SHA-256 found to the checksum file")
	fs.Parse(args)
	i := slices.IndexFunc(ann.Datasets, func(d ann.Dataset) bool { return d.Name == *name })
	if i < 0 {
		return fmt.Errorf("unknown dataset %q", *name)
	}
	known, err := ann.ReadSums(*sums)
	if err != nil {
		return err
	}
	file := *name + ".hdf5"
	want := known[file]
	if want == "" && !*record {
		return fmt.Errorf("%s has no SHA-256 for %s; run with -record on its first download", *sums, file)
	}
	got, err := ann.Fetch(ann.Datasets[i], *dir, want)
	if err != nil {
		return err
	}
	fmt.Printf("%s  %s\n", got, file)
	if want != "" {
		return nil
	}
	f, err := os.OpenFile(*sums, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "%s  %s\n", got, file); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
