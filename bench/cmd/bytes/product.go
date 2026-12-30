//go:build !prototype

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	"github.com/sHyanorn/vecindex/vec"
)

// recodes says that bytes can search a graph that float32 linked.
const recodes = false

func init() {
	commands["fill"], commands["held"], commands["outliers"], commands["exact"] = fill, held, outliers, exact
}

// fill times how long a new store takes to take the first rows of a set, 1,000 in each
// Put, with float32 and with bytes in turns, and prints what the two directories hold.
func fill(args []string) error {
	fs := flag.NewFlagSet("fill", flag.ExitOnError)
	n := fs.Int("n", 200_000, "rows")
	rounds := fs.Int("rounds", 5, "rounds")
	fs.Parse(args)
	for _, arg := range fs.Args() {
		s, err := load(arg)
		if err != nil {
			return err
		}
		docs := make([]store.Doc, min(*n, s.rows.Rows))
		for i := range docs {
			docs[i] = store.Doc{ID: strconv.Itoa(i), Vector: slices.Clone(s.rows.Row(i))}
		}
		var ratios, floats []float64
		for round := range *rounds {
			var t, size [2]float64
			for k := range 2 {
				kind := (round + k) % 2
				dir, err := os.MkdirTemp("", "fill")
				if err != nil {
					return err
				}
				defer os.RemoveAll(dir)
				began := time.Now()
				st, err := []func(string, int, hnsw.Metric) (*store.Store, error){store.Open, store.OpenBytes}[kind](dir, s.rows.Cols, s.metric)
				if err != nil {
					return err
				}
				for part := range slices.Chunk(docs, 1000) {
					if err := st.Put(part...); err != nil {
						return err
					}
				}
				t[kind] = time.Since(began).Seconds()
				if err := st.Close(); err != nil {
					return err
				}
				files, _ := os.ReadDir(dir)
				for _, f := range files {
					if info, err := f.Info(); err == nil {
						size[kind] += float64(info.Size()) / 1e6
					}
				}
				if round == *rounds-1 {
					out, err := exec.Command(os.Args[0], "held", dir, arg, strconv.Itoa(kind)).Output()
					if err != nil {
						return err
					}
					fmt.Print(string(out))
				}
				os.RemoveAll(dir)
			}
			ratios, floats = append(ratios, t[1]/t[0]), append(floats, t[0])
			fmt.Printf("%s\tround %d\tfloat32 %.1f s, %.0f MB on the disk\tbytes %.1f s, %.0f MB\n", s.name, round, t[0], size[0], t[1], size[1])
		}
		slices.Sort(ratios)
		slices.Sort(floats)
		mid := len(ratios) / 2
		fmt.Printf("%s\t%d rows\tfloat32 %.1f s\tbytes over float32 %.3f (%.3f to %.3f)\n", s.name, len(docs), floats[mid], ratios[mid], ratios[0], ratios[len(ratios)-1])
	}
	return nil
}

// config links by float32 or by bytes.
func config(m int, metric hnsw.Metric, link string) hnsw.Config {
	return hnsw.Config{M: m, EfConstruction: 200, Seed: 1, Workers: 1, Metric: metric, Bytes: link != "float32"}
}

// viewCoded returns the index in b, which holds its rows.
func viewCoded(s set, b []byte) (*hnsw.Index, error) { return hnsw.View(b, nil, s.rows.Cols) }

// openCoded reads such an index.
func openCoded(s set, graph, _ string) (*hnsw.Index, error) {
	b, err := os.ReadFile(graph)
	if err != nil {
		return nil, err
	}
	return viewCoded(s, b)
}

// held opens the store in a directory that fill made of a set and prints what the
// process has resident then, and after a tenth of the documents was put again beside
// searches.
func held(args []string) error {
	s, err := load(args[1])
	if err != nil {
		return err
	}
	name, open := "float32", store.Open
	if args[2] == "1" {
		name, open = "bytes", store.OpenBytes
	}
	before := resident()
	st, err := open(args[0], s.rows.Cols, s.metric)
	if err != nil {
		return err
	}
	opened, n := resident()-before, st.Len()
	for i := 0; i < n/10; i += 100 {
		docs := make([]store.Doc, 100)
		for k := range docs {
			docs[k] = store.Doc{ID: strconv.Itoa(i + k), Vector: slices.Clone(s.rows.Row(i + k))}
		}
		if err := st.Put(docs...); err != nil {
			return err
		}
		if _, err := st.Search(s.test.Row(i/100%s.test.Rows), k, nil); err != nil {
			return err
		}
	}
	if err := unmap(s); err != nil {
		return err
	}
	fmt.Printf("%s\t%s store of %d documents\t%.0f MB once open\t%.0f MB in use\n", s.name, name, n, opened, resident()-before)
	return st.Close()
}

// outliers makes the first value of each row and query so many times as large as the
// largest of the others, and prints how many of the ten nearest an exact search finds
// with float32 and with bytes among the first 100,000 rows.
func outliers(args []string) error {
	fmt.Println("set\tmetric\tfirst value over the largest other\tshare of the squared length\tfloat32\tbytes")
	for _, arg := range args {
		for _, times := range []float32{0, 1, 2, 5, 10, 30, 100} { // 0 leaves the set as it is
			for metric, name := range []string{"ip", "l2", "cosine"} {
				s, err := load(arg)
				if err != nil {
					return err
				}
				n, dim := min(100_000, s.rows.Rows), s.rows.Cols
				s.metric = hnsw.Metric(metric)
				s.rows = ann.Matrix[float32]{Rows: n, Cols: dim, Data: slices.Clone(s.rows.Data[:n*dim])}
				var first, all float64
				for _, m := range []ann.Matrix[float32]{s.rows, s.test} {
					for i := range m.Rows {
						row := m.Row(i)
						if times > 0 {
							row[0] = times * largest(row[1:])
						}
						first += float64(row[0]) * float64(row[0])
						all += vec.Dot(row, row)
					}
				}
				truth := s.nearest()
				var found [2]float64
				for k, bytes := range []bool{false, true} {
					hits, err := s.scanned(bytes, 10)
					if err != nil {
						return err
					}
					found[k] = s.recall(hits, truth)
				}
				fmt.Printf("%s\t%s\t%g\t%.3f\t%.4f\t%.4f\n", s.name, name, times, first/all, found[0], found[1])
			}
		}
	}
	return nil
}

// scanned returns the r best rows for each query, by float32 or by bytes, of all rows.
func (s set) scanned(bytes bool, r int) ([][]vec.Hit, error) {
	// The graph is of no use: with ef at the number of rows SearchFiltered scores each.
	x, err := hnsw.Build(s.rows.Data, s.rows.Cols, hnsw.Config{M: 2, EfConstruction: 1, Workers: runtime.GOMAXPROCS(0), Metric: s.metric, Bytes: bytes})
	if err != nil {
		return nil, err
	}
	ids, hits := make([]int32, s.rows.Rows), make([][]vec.Hit, s.test.Rows)
	for i := range ids {
		ids[i] = int32(i)
	}
	for i := range hits {
		hits[i] = found(x.SearchFiltered(s.test.Row(i), r, len(ids), ids))
	}
	return hits, nil
}

// exact prints how many of the ten nearest an exact search by bytes finds, among the
// first 3,000 rows and among all, and how many are among the 20, 50 and 100 best by
// bytes, of which float32 then picks ten.
func exact(args []string) error {
	fmt.Println("set\trows\t10\t20\t50\t100")
	for _, arg := range args {
		s, err := load(arg)
		if err != nil {
			return err
		}
		for _, n := range []int{3000, s.rows.Rows} {
			s := s
			s.rows = ann.Matrix[float32]{Rows: n, Cols: s.rows.Cols, Data: s.rows.Data[:n*s.rows.Cols]}
			truth := s.nearest()
			hits, err := s.scanned(true, 100)
			if err != nil {
				return err
			}
			fmt.Printf("%s\t%d\t%.4f", s.name, n, s.recall(hits, truth))
			for _, r := range []int{20, 50, 100} {
				again := make([][]vec.Hit, len(hits))
				for i, h := range hits {
					again[i] = s.again(s.test.Row(i), slices.Clone(h[:r]), func(id int32) []float32 { return s.rows.Row(int(id)) })
				}
				fmt.Printf("\t%.4f", s.recall(again, truth))
			}
			fmt.Println()
		}
	}
	return nil
}
