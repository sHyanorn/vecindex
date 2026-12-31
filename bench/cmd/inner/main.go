// Command inner measures what a graph by inner product misses, and the ways around it
// (bench-results/ann/inner). The records there are by its form before Search returned an
// error (D087), which v0.12.0 builds with too.
//
// A set is a directory with train.f32 and test.f32, which py/inner_rows.py writes.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const usage = `usage: inner truth DIR
       inner build FORM DIR GRAPH
       inner recall FORM DIR GRAPH
       inner scan DIR
       inner duel ROUNDS DIR FORM=GRAPH...

truth writes truth.f64, each query's tenth best inner product, which recall and
py/inner.py read. FORM is ip, the rows as they are by InnerProduct, or l2 or cosine,
the rows with one more value by that metric. scan is recall for a scan of all rows in
float32. duel times the forms and a scan in turns.`

const (
	k     = 10
	timed = 200 // queries of a pass of duel
)

var efs = []int{80, 200, 400, 2560}

type set struct {
	name       string
	rows, test ann.Matrix[float32]
}

func load(dir string) (s set, err error) {
	s.name = filepath.Base(dir)
	if s.rows, err = ann.ReadMatrix[float32](dir + "/train.f32"); err != nil {
		return s, err
	}
	s.test, err = ann.ReadMatrix[float32](dir + "/test.f32")
	return s, err
}

// as returns the rows and queries in a form, and its metric.
func (s set) as(form string) (rows, test ann.Matrix[float32], metric hnsw.Metric, err error) {
	switch form {
	case "ip":
		return s.rows, s.test, hnsw.InnerProduct, nil
	case "l2":
		metric = hnsw.L2
	case "cosine":
		metric = hnsw.Cosine
	default:
		return rows, test, metric, fmt.Errorf("unknown form %q", form)
	}
	return level(s.rows), widen(s.test), metric, nil
}

// widen returns the rows of m with a 0 after each.
func widen(m ann.Matrix[float32]) ann.Matrix[float32] {
	out := ann.Matrix[float32]{Rows: m.Rows, Cols: m.Cols + 1, Data: make([]float32, m.Rows*(m.Cols+1))}
	for i := range m.Rows {
		copy(out.Row(i), m.Row(i))
	}
	return out
}

// level returns the rows x of m with sqrt(max² - |x|²) after each, max the largest
// length. All have that length then, so by L2 and by Cosine a query with a 0 after it
// ranks them as by the inner product.
func level(m ann.Matrix[float32]) ann.Matrix[float32] {
	most := 0.0
	for i := range m.Rows {
		most = max(most, vec.Dot(m.Row(i), m.Row(i)))
	}
	out := widen(m)
	for i := range m.Rows {
		out.Row(i)[m.Cols] = float32(math.Sqrt(most - vec.Dot(m.Row(i), m.Row(i))))
	}
	return out
}

// recall is the share of the k best rows that hits have. A hit counts if its inner
// product is at least the k-th best.
func (s set) recall(hits [][]vec.Hit, truth []float64) float64 {
	found := 0
	for i, h := range hits {
		for _, x := range h {
			if vec.Dot(s.test.Row(i), s.rows.Row(int(x.ID))) >= truth[i] {
				found++
			}
		}
	}
	return float64(found) / float64(k*len(hits))
}

// kth returns each query's k-th best inner product.
func (s set) kth() []float64 {
	out := make([]float64, s.test.Rows)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(out); i = int(next.Add(1)) - 1 {
				top := vec.NewTop(k)
				for r := range s.rows.Rows {
					top.Push(vec.Hit{ID: int32(r), Score: vec.Dot(s.test.Row(i), s.rows.Row(r))})
				}
				out[i] = top.Hits()[k-1].Score
			}
		})
	}
	wg.Wait()
	return out
}

// buffers returns the ids of all rows and room for the scores of a block, for scan.
func (s set) buffers() (ids []int32, scores []float32) {
	ids = make([]int32, s.rows.Rows)
	for i := range ids {
		ids[i] = int32(i)
	}
	return ids, make([]float32, 1024)
}

// scan compares q with every row, a block at a time.
func scan(q, rows []float32, ids []int32, scores []float32) []vec.Hit {
	top := vec.NewTop(k)
	for len(ids) > 0 {
		block := ids[:min(len(ids), len(scores))]
		vec.Dot32Rows(q, rows, block, scores)
		for j, id := range block {
			top.Push(vec.Hit{ID: id, Score: float64(scores[j])})
		}
		ids = ids[len(block):]
	}
	return top.Hits()
}

func build(form, dir, file string) error {
	s, err := load(dir)
	if err != nil {
		return err
	}
	rows, _, metric, err := s.as(form)
	if err != nil {
		return err
	}
	began := time.Now()
	x, err := hnsw.Build(rows.Data, rows.Cols, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: metric})
	if err != nil {
		return err
	}
	fmt.Printf("%s\t%s\t%.0f s\n", s.name, form, time.Since(began).Seconds())
	var b bytes.Buffer
	if _, err := x.WriteAligned(&b); err != nil {
		return err
	}
	return os.WriteFile(file, b.Bytes(), 0o644)
}

func view(file string, rows ann.Matrix[float32]) (*hnsw.Index, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return hnsw.View(b, rows.Data, rows.Cols)
}

// known loads a set and its file of truth.
func known(dir string) (set, []float64, error) {
	s, err := load(dir)
	if err != nil {
		return s, nil, err
	}
	truth, err := ann.ReadMatrix[float64](dir + "/truth.f64")
	return s, truth.Data, err
}

func scanned(dir string) error {
	s, truth, err := known(dir)
	if err != nil {
		return err
	}
	ids, scores := s.buffers()
	hits := make([][]vec.Hit, s.test.Rows)
	for i := range hits {
		hits[i] = scan(s.test.Row(i), s.rows.Data, ids, scores)
	}
	fmt.Printf("%s\tscan\t\t%.4f\n", s.name, s.recall(hits, truth))
	return nil
}

func recall(form, dir, file string) error {
	s, truth, err := known(dir)
	if err != nil {
		return err
	}
	rows, test, _, err := s.as(form)
	if err != nil {
		return err
	}
	x, err := view(file, rows)
	if err != nil {
		return err
	}
	for _, ef := range efs {
		hits := make([][]vec.Hit, test.Rows)
		for i := range hits {
			if hits[i], err = x.Search(test.Row(i), k, ef, nil); err != nil {
				return err
			}
		}
		fmt.Printf("%s\t%s\t%d\t%.4f\n", s.name, form, ef, s.recall(hits, truth))
	}
	return nil
}

// duel prints for each form and ef, and for a scan, the milliseconds of each round.
func duel(rounds int, dir string, graphs []string) error {
	s, err := load(dir)
	if err != nil {
		return err
	}
	type runner struct {
		name   string
		search func(i int)
		took   []float64
	}
	ids, scores := s.buffers()
	all := []*runner{{name: "scan\t", search: func(i int) { scan(s.test.Row(i), s.rows.Data, ids, scores) }}}
	for _, g := range graphs {
		form, file, _ := strings.Cut(g, "=")
		rows, test, _, err := s.as(form)
		if err != nil {
			return err
		}
		x, err := view(file, rows)
		if err != nil {
			return err
		}
		for _, ef := range efs {
			all = append(all, &runner{name: fmt.Sprintf("%s\t%d", form, ef), search: func(i int) { x.Search(test.Row(i), k, ef, nil) }})
		}
	}
	runtime.LockOSThread()
	debug.SetGCPercent(-1)
	for range rounds {
		order := slices.Clone(all)
		rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for _, r := range order {
			runtime.GC()
			began := time.Now()
			for i := range timed {
				r.search(i)
			}
			r.took = append(r.took, time.Since(began).Seconds()*1000)
		}
	}
	for _, r := range all {
		fmt.Printf("%s\t%s", s.name, r.name)
		for _, t := range r.took {
			fmt.Printf("\t%.1f", t)
		}
		fmt.Println()
	}
	return nil
}

func run(args []string) error {
	switch {
	case len(args) == 2 && args[0] == "truth":
		s, err := load(args[1])
		if err != nil {
			return err
		}
		return ann.WriteMatrix(args[1]+"/truth.f64", ann.Matrix[float64]{Rows: s.test.Rows, Cols: 1, Data: s.kth()})
	case len(args) == 4 && args[0] == "build":
		return build(args[1], args[2], args[3])
	case len(args) == 4 && args[0] == "recall":
		return recall(args[1], args[2], args[3])
	case len(args) == 2 && args[0] == "scan":
		return scanned(args[1])
	case len(args) > 3 && args[0] == "duel":
		rounds, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		return duel(rounds, args[2], args[3:])
	}
	return errors.New(usage)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
