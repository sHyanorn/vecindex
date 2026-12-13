package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

// cycle runs FreshDiskANN's cycle test (arXiv:2105.09613v1, section 4.3)
// with vecindex's mutable index: a static build over the first rows of a
// dataset, then rounds that each delete a share of the rows and insert
// them again under the same labels. After the build and after each round
// it writes the recall@k of the test queries at each ef, the live nodes a
// search cannot reach, the slots in use and the repairs run (D021). The
// rows each round deletes come from a PCG stream and are written to a
// schedule file, which the Python runner's cycle reads too.
func cycle(args []string) error {
	fs := flag.NewFlagSet("cycle", flag.ExitOnError)
	dir := fs.String("dir", "", "dataset directory")
	rows := fs.Int("rows", 100000, "rows of train.f32 used, from the first")
	frac := fs.Float64("frac", 0.05, "share of the rows deleted and inserted again in each round")
	rounds := fs.Int("rounds", 20, "rounds")
	seed := fs.Uint64("seed", 1, "seed of the rows each round deletes")
	variant := fs.String("variant", "repair", "repair, exclude (repair, and deleted nodes kept out of new nodes' neighbors), fill (repair, lists filled to capacity) or none")
	share := fs.Float64("share", 0.1, "repair share")
	m := fs.Int("m", 16, "M")
	efc := fs.Int("efc", 200, "efConstruction")
	efList := fs.String("ef", "40,100", "search efs, comma-separated")
	k := fs.Int("k", 10, "results per query")
	truthK := fs.Int("truth-k", 100, "true neighbors per query")
	workers := fs.Int("workers", 4, "goroutines of the truth, the repairs and the searches")
	work := fs.String("work", "", "directory of the schedule and the truth, made once and reused")
	out := fs.String("out", "", "TSV file to write")
	fs.Parse(args)
	if *dir == "" || *work == "" || *out == "" {
		return errors.New("-dir, -work and -out are required")
	}
	if *variant != "repair" && *variant != "exclude" && *variant != "fill" && *variant != "none" {
		return fmt.Errorf("unknown variant %q", *variant)
	}
	efs, err := parseInts(*efList)
	if err != nil {
		return err
	}
	data, test, err := cycleData(*dir, *rows)
	if err != nil {
		return err
	}
	count := int(*frac * float64(*rows))
	if count < 1 || count > *rows || *rounds < 1 || *k < 1 || *k > *truthK {
		return fmt.Errorf("frac %g of %d rows, %d rounds, k %d and truth-k %d do not make a test", *frac, *rows, *rounds, *k, *truthK)
	}
	sched, err := cycleSchedule(*work, *rows, count, *rounds, *seed)
	if err != nil {
		return err
	}
	truth, dists, err := cycleTruth(*work, data, test, *truthK, *workers)
	if err != nil {
		return err
	}
	capacity := *rows + *rows/4
	if *variant == "none" {
		capacity = *rows + *rounds*count
	}
	ix, err := hnsw.NewMutable(data.Cols, capacity, hnsw.Config{M: *m, EfConstruction: *efc, Seed: 1, Workers: *workers})
	if err != nil {
		return err
	}
	switch *variant {
	case "none":
		ix.SetRepairShare(0)
	case "exclude":
		ix.SetExcludeDeleted(true)
		ix.SetRepairShare(*share)
	case "fill":
		ix.SetRepairFill(true)
		fallthrough
	default:
		ix.SetRepairShare(*share)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "variant\tshare\tround\tlive\tdeleted\tslots\trepairs\trepair_s\tround_s\tunreachable")
	for _, ef := range efs {
		fmt.Fprintf(&b, "\trecall@ef%d", ef)
	}
	b.WriteString("\n")
	shareCol := strconv.FormatFloat(*share, 'g', -1, 64)
	if *variant == "none" {
		shareCol = "0"
	}
	record := func(round, repairs int, repairT, roundT time.Duration) error {
		if err := ix.Check(); err != nil {
			return fmt.Errorf("round %d: %w", round, err)
		}
		var line strings.Builder
		fmt.Fprintf(&line, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%.3f\t%.3f\t%d", *variant, shareCol, round, ix.Len(), ix.Deleted(),
			ix.Len()+ix.Deleted(), repairs, repairT.Seconds(), roundT.Seconds(), ix.Unreachable())
		for _, ef := range efs {
			ids := cycleSearch(ix, test, *k, ef, *workers)
			fmt.Fprintf(&line, "\t%.4f", recallOf(ann.CountsTies(truth, dists, ids, *k), *k))
		}
		line.WriteString("\n")
		fmt.Print(line.String())
		b.WriteString(line.String())
		return os.WriteFile(*out, []byte(b.String()), 0o644)
	}
	start := time.Now()
	for i := range *rows {
		if err := ix.Insert(int32(i), data.Row(i)); err != nil {
			return err
		}
	}
	if err := record(0, 0, 0, time.Since(start)); err != nil {
		return err
	}
	for r := 1; r <= *rounds; r++ {
		labels := sched.Row(r - 1)
		repairs, repairT := 0, time.Duration(0)
		start := time.Now()
		// A delete or an insert that leaves fewer deleted nodes than it
		// found plus its own ran a repair; its time is the repair's.
		for _, l := range labels {
			before, t := ix.Deleted(), time.Now()
			if err := ix.Delete(l); err != nil {
				return err
			}
			if d := time.Since(t); ix.Deleted() <= before {
				repairs, repairT = repairs+1, repairT+d
			}
		}
		for _, l := range labels {
			before, t := ix.Deleted(), time.Now()
			if err := ix.Insert(l, data.Row(int(l))); err != nil {
				return err
			}
			if d := time.Since(t); ix.Deleted() < before {
				repairs, repairT = repairs+1, repairT+d
			}
		}
		if err := record(r, repairs, repairT, time.Since(start)); err != nil {
			return err
		}
	}
	return nil
}

// cycleScore scores another runner's IDs from the cycle test: per ef a
// matrix file of rounds+1 blocks of one row per test query, the build's
// first.
func cycleScore(args []string) error {
	fs := flag.NewFlagSet("cycle-score", flag.ExitOnError)
	dir := fs.String("dir", "", "dataset directory")
	rows := fs.Int("rows", 100000, "rows of train.f32 used, from the first")
	work := fs.String("work", "", "directory of the truth made by cycle")
	idsList := fs.String("ids", "", "IDs matrix files, one per ef, comma-separated")
	k := fs.Int("k", 10, "results per query")
	truthK := fs.Int("truth-k", 100, "true neighbors per query")
	fs.Parse(args)
	if *dir == "" || *work == "" || *idsList == "" {
		return errors.New("-dir, -work and -ids are required")
	}
	data, test, err := cycleData(*dir, *rows)
	if err != nil {
		return err
	}
	truth, dists, err := cycleTruth(*work, data, test, *truthK, 1)
	if err != nil {
		return err
	}
	var cols [][]float64
	for _, p := range strings.Split(*idsList, ",") {
		ids, err := ann.ReadMatrix[int32](p)
		if err != nil {
			return err
		}
		if ids.Cols != *k || ids.Rows%test.Rows != 0 {
			return fmt.Errorf("%s: %d×%d IDs do not hold blocks of %d queries by %d", p, ids.Rows, ids.Cols, test.Rows, *k)
		}
		var col []float64
		for off := 0; off < ids.Rows; off += test.Rows {
			block := ann.Matrix[int32]{Rows: test.Rows, Cols: *k, Data: ids.Data[off**k : (off+test.Rows)**k]}
			col = append(col, recallOf(ann.CountsTies(truth, dists, block, *k), *k))
		}
		if len(cols) > 0 && len(col) != len(cols[0]) {
			return fmt.Errorf("%s: %d rounds, the first file %d", p, len(col), len(cols[0]))
		}
		cols = append(cols, col)
	}
	fmt.Print("round")
	for _, p := range strings.Split(*idsList, ",") {
		fmt.Printf("\t%s", filepath.Base(p))
	}
	fmt.Println()
	for r := range cols[0] {
		fmt.Print(r)
		for _, c := range cols {
			fmt.Printf("\t%.4f", c[r])
		}
		fmt.Println()
	}
	return nil
}

func parseInts(s string) ([]int, error) {
	var out []int
	for _, f := range strings.Split(s, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || v < 1 {
			return nil, fmt.Errorf("bad value %q", f)
		}
		out = append(out, v)
	}
	return out, nil
}

func recallOf(counts []int, k int) float64 {
	sum := 0
	for _, c := range counts {
		sum += c
	}
	return float64(sum) / float64(len(counts)*k)
}

// cycleData reads the first rows of a dataset's train.f32 and its test.f32.
func cycleData(dir string, rows int) (ann.Matrix[float32], ann.Matrix[float32], error) {
	data, err := ann.ReadMatrix[float32](filepath.Join(dir, "train.f32"))
	if err != nil {
		return data, data, err
	}
	if rows < 1 || rows > data.Rows {
		return data, data, fmt.Errorf("%d rows asked of %d", rows, data.Rows)
	}
	data = ann.Matrix[float32]{Rows: rows, Cols: data.Cols, Data: data.Data[:rows*data.Cols]}
	test, err := ann.ReadMatrix[float32](filepath.Join(dir, "test.f32"))
	return data, test, err
}

// cycleSchedule returns the labels each round deletes, in order: count of
// the rows drawn without replacement from a PCG stream per round, read from
// the work directory if made before.
func cycleSchedule(work string, rows, count, rounds int, seed uint64) (ann.Matrix[int32], error) {
	path := filepath.Join(work, fmt.Sprintf("schedule-%d-%d-%d-%d.i32", rows, count, rounds, seed))
	if s, err := ann.ReadMatrix[int32](path); err == nil {
		return s, nil
	}
	r := rand.New(rand.NewPCG(seed, 0x5eed))
	s := ann.Matrix[int32]{Rows: rounds, Cols: count, Data: make([]int32, 0, rounds*count)}
	for range rounds {
		for _, l := range r.Perm(rows)[:count] {
			s.Data = append(s.Data, int32(l))
		}
	}
	return s, ann.WriteMatrix(path, s)
}

// cycleTruth returns every query's true neighbors among the rows, which are
// all live at the end of every round, read from the work directory if made
// before.
func cycleTruth(work string, data, test ann.Matrix[float32], k, workers int) (ann.Matrix[int32], ann.Matrix[float64], error) {
	base := filepath.Join(work, fmt.Sprintf("truth-%d-%d", data.Rows, k))
	ids, err1 := ann.ReadMatrix[int32](base + ".i32")
	dists, err2 := ann.ReadMatrix[float64](base + ".f64")
	if err1 == nil && err2 == nil && ids.Rows == test.Rows && ids.Cols == k {
		return ids, dists, nil
	}
	all := make([]int32, data.Rows)
	for i := range all {
		all[i] = int32(i)
	}
	ids, dists = ann.TruthIP(data, all, test, k, workers)
	if err := ann.WriteMatrix(base+".i32", ids); err != nil {
		return ids, dists, err
	}
	return ids, dists, ann.WriteMatrix(base+".f64", dists)
}

// cycleSearch searches every test query, on workers goroutines.
func cycleSearch(ix *hnsw.Mutable, test ann.Matrix[float32], k, ef, workers int) ann.Matrix[int32] {
	ids := ann.Matrix[int32]{Rows: test.Rows, Cols: k, Data: make([]int32, test.Rows*k)}
	for i := range ids.Data {
		ids.Data[i] = -1
	}
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for q := w; q < test.Rows; q += workers {
				for j, h := range ix.Search(test.Row(q), k, ef, nil) {
					ids.Data[q*k+j] = h.ID
				}
			}
		})
	}
	wg.Wait()
	return ids
}
