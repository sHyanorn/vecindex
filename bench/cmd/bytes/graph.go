//go:build prototype

package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/sHyanorn/vecindex/bench/codes"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// These commands need prototype.patch, which gives hnsw rows of one byte a
// value; run.sh applies it to a copy of the repository.
func init() {
	hnsw.DotCodes, hnsw.DotCodesRows = codes.Dot, codes.DotRows
	commands["build"], commands["recall"], commands["buildtime"], commands["open"], commands["serve"], commands["cold"] = build, recall, buildTime, open, serve, cold
}

func config(m int, metric hnsw.Metric, link string) hnsw.Config {
	hnsw.NoOffset = link == "row"
	return hnsw.Config{M: m, EfConstruction: 200, Seed: 1, Workers: 1, Metric: metric, Bytes: link != "float32"}
}

// build writes a graph linked by float32, by bytes or by bytes without an
// offset (row), built on one goroutine.
func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	link := fs.String("link", "float32", "float32, byte or row")
	m := fs.Int("m", 16, "M")
	out := fs.String("out", "", "file")
	fs.Parse(args)
	s, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	began := time.Now()
	x, err := hnsw.Build(s.rows.Data, s.rows.Cols, config(*m, s.metric, *link))
	if err != nil {
		return err
	}
	took := time.Since(began)
	var b bytes.Buffer
	if _, err := x.WriteAligned(&b); err != nil {
		return err
	}
	fmt.Printf("%s\t%s\t%d\t%.1f s\n", s.name, *link, *m, took.Seconds())
	return os.WriteFile(*out, b.Bytes(), 0o644)
}

// buildTime builds the first n rows by float32 and by bytes in turns.
func buildTime(args []string) error {
	fs := flag.NewFlagSet("buildtime", flag.ExitOnError)
	n := fs.Int("n", 50_000, "rows")
	rounds := fs.Int("rounds", 5, "rounds")
	fs.Parse(args)
	for _, arg := range fs.Args() {
		s, err := load(arg)
		if err != nil {
			return err
		}
		rows := slices.Clone(s.rows.Data[:min(*n, s.rows.Rows)*s.rows.Cols])
		var ratios, floats []float64
		for range *rounds {
			var t [2]float64
			for i, link := range []string{"float32", "byte"} {
				runtime.GC()
				began := time.Now()
				if _, err := hnsw.Build(rows, s.rows.Cols, config(16, s.metric, link)); err != nil {
					return err
				}
				t[i] = time.Since(began).Seconds()
			}
			ratios, floats = append(ratios, t[1]/t[0]), append(floats, t[0])
		}
		slices.Sort(ratios)
		slices.Sort(floats)
		mid := len(ratios) / 2
		fmt.Printf("%s\t%d rows\tfloat32 %.1f s\tbytes over float32 %.3f (%.3f to %.3f)\n", s.name, len(rows)/s.rows.Cols, floats[mid], ratios[mid], ratios[0], ratios[len(ratios)-1])
	}
	return nil
}

// graphs reads the graph in file over the float32 rows and, unless bytes is
// false, over coded ones.
func graphs(s set, file string, coded bool) (*hnsw.Index, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if !coded {
		return hnsw.View(b, s.rows.Data, s.rows.Cols)
	}
	return hnsw.ViewCodes(b, hnsw.Codes(s.rows.Data, s.rows.Cols, s.metric), s.rows.Cols)
}

// recall prints the recall of searches by float32, by bytes over the graph
// linked by float32 and by bytes over that linked by bytes; the latter also
// with the best scored again by float32.
func recall(args []string) error {
	fs := flag.NewFlagSet("recall", flag.ExitOnError)
	byFloat := fs.String("float32", "", "graph linked by float32")
	byByte := fs.String("byte", "", "graph linked by bytes")
	form := fs.String("form", "byte", "byte, row for codes without an offset, or dim, for which no graph is linked by bytes")
	fs.Parse(args)
	s, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	truth := s.nearest()
	fmt.Println("set\tform\tlinked by\tsearched by\tef\trecall\tagain 10\tagain 20\tagain 30\tagain 50\tagain 100\tagain 200")
	if *form == "dim" {
		x, err := graphs(s, *byFloat, false)
		if err != nil {
			return err
		}
		score := s.byDim()
		s.recalls("dim\tfloat32\tdim", truth, true, func(q []float32, ef int) []vec.Hit { return x.SearchFunc(score(q), ef, nil) })
		return nil
	}
	config(16, s.metric, *form)
	for _, g := range []struct {
		linked, file, searched string
	}{{"float32", *byFloat, "float32"}, {"float32", *byFloat, *form}, {*form, *byByte, *form}} {
		x, err := graphs(s, g.file, g.searched != "float32")
		if err != nil {
			return err
		}
		s.recalls(*form+"\t"+g.linked+"\t"+g.searched, truth, g.searched != "float32", func(q []float32, ef int) []vec.Hit { return x.Search(q, ef, ef, nil) })
	}
	return nil
}

// recalls prints a line for each ef.
func (s set) recalls(how string, truth []float64, coded bool, search func(q []float32, ef int) []vec.Hit) {
	for _, ef := range []int{10, 20, 40, 80, 120, 200, 400, 800} {
		fmt.Printf("%s\t%s\t%d", s.name, how, ef)
		hits := make([][]vec.Hit, s.test.Rows)
		for i := range hits {
			hits[i] = search(s.test.Row(i), ef)
		}
		fmt.Printf("\t%.4f", s.recall(hits, truth))
		if coded {
			for _, r := range depths {
				again := make([][]vec.Hit, len(hits))
				for i, h := range hits {
					again[i] = s.again(s.test.Row(i), slices.Clone(h[:min(r, len(h))]), func(id int32) []float32 { return s.rows.Row(int(id)) })
				}
				fmt.Printf("\t%.4f", s.recall(again, truth))
			}
		}
		fmt.Println()
	}
}

// byDim codes the rows by dim, as scan does, and returns what makes the
// distances of a query in float32 to them.
func (s set) byDim() func(q []float32) func(int32) float32 {
	dim, rows := s.rows.Cols, slices.Clone(s.rows.Data)
	if s.metric == hnsw.Cosine {
		if err := vec.Normalize(rows, dim); err != nil {
			panic(err)
		}
	}
	code := forms[slices.IndexFunc(forms, func(f form) bool { return f.name == "dim" })].fit(rows, dim)
	inv := make([]float32, s.rows.Rows)
	for i := range inv {
		x := rows[i*dim:][:dim]
		code(x)
		inv[i] = float32(1 / math.Sqrt(vec.Dot(x, x)))
	}
	return func(q []float32) func(int32) float32 {
		return func(i int32) float32 {
			x := rows[int(i)*dim:][:dim]
			switch s.metric {
			case hnsw.L2:
				return vec.L2Sq32(q, x)
			case hnsw.Cosine:
				return -vec.Dot32(q, x) * inv[i]
			}
			return -vec.Dot32(q, x)
		}
	}
}

func (s set) recall(hits [][]vec.Hit, truth []float64) float64 {
	found := 0
	for i, h := range hits {
		within := 0
		for _, x := range h[:min(k, len(h))] {
			if s.exact(i, x.ID) >= truth[i] {
				within++
			}
		}
		found += within
	}
	return float64(found) / float64(k*len(hits))
}

// again scores hits by float32 and sorts them.
func (s set) again(q []float32, hits []vec.Hit, row func(int32) []float32) []vec.Hit {
	for i, h := range hits {
		x := row(h.ID)
		switch s.metric {
		case hnsw.L2:
			hits[i].Score = -float64(vec.L2Sq32(q, x))
		case hnsw.Cosine:
			hits[i].Score = float64(vec.Dot32(q, x)) / math.Sqrt(float64(vec.Dot32(x, x)))
		default:
			hits[i].Score = float64(vec.Dot32(q, x))
		}
	}
	slices.SortFunc(hits, func(a, b vec.Hit) int {
		if better(a, b) {
			return -1
		}
		return 1
	})
	return hits
}

// open reads a graph and its rows from files, as float32 or as bytes, and
// prints what the process has resident, before and after 1,000 searches.
func open(args []string) error {
	fs := flag.NewFlagSet("open", flag.ExitOnError)
	file := fs.String("graph", "", "graph")
	coded := fs.String("codes", "", "file of the coded rows, written if it is not there; none for float32")
	fs.Parse(args)
	s, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	dim := s.rows.Cols
	var x *hnsw.Index
	if *coded != "" {
		if _, err := os.Stat(*coded); err != nil {
			c := hnsw.Codes(s.rows.Data, dim, s.metric)
			return os.WriteFile(*coded, unsafe.Slice((*byte)(unsafe.Pointer(&c[0])), len(c)), 0o644)
		}
	}
	g, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	what := "float32"
	if *coded != "" {
		what = "byte"
		b, err := os.ReadFile(*coded)
		if err != nil {
			return err
		}
		if x, err = hnsw.ViewCodes(g, unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b)), dim); err != nil {
			return err
		}
	} else {
		rows := slices.Clone(s.rows.Data)
		if x, err = hnsw.View(g, rows, dim); err != nil {
			return err
		}
	}
	if err := unmap(s); err != nil {
		return err
	}
	debug.FreeOSMemory()
	opened := resident()
	for i := range s.test.Rows {
		x.Search(s.test.Row(i), k, 200, nil)
	}
	debug.FreeOSMemory()
	fmt.Printf("%s\t%s\t%.0f MB\t%.0f MB after 1,000 searches\n", s.name, what, opened, resident())
	runtime.KeepAlive(x)
	return nil
}

// unmap gives back the mapped rows.
func unmap(s set) error {
	const header = 24 // the mapping begins with it
	start := (*byte)(unsafe.Add(unsafe.Pointer(&s.rows.Data[0]), -header))
	return syscall.Madvise(unsafe.Slice(start, header+4*len(s.rows.Data)), syscall.MADV_DONTNEED)
}

// resident is the memory of the process in MB of 10^6 bytes.
func resident() float64 {
	b, _ := os.ReadFile("/proc/self/statm")
	var size, pages int
	fmt.Sscan(string(b), &size, &pages)
	return float64(pages*os.Getpagesize()) / 1e6
}

// serve answers lines "graph again source ef" on standard input with the
// nanoseconds that a pass over all queries on one thread took and its recall:
// graph float32 or byte, again how many hits are scored again by float32, and
// source mmap or read, both from the page cache.
func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	byFloat := fs.String("float32", "", "graph linked by float32")
	byByte := fs.String("byte", "", "graph linked by bytes")
	fs.Parse(args)
	s, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	config(16, s.metric, "byte")
	truth := s.nearest()
	x := map[string]*hnsw.Index{}
	if x["float32"], err = graphs(s, *byFloat, false); err != nil {
		return err
	}
	if x["byte"], err = graphs(s, *byByte, true); err != nil {
		return err
	}
	_, dir, _ := strings.Cut(fs.Arg(0), ":")
	f, err := os.Open(dir + "/train.f32")
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	debug.SetGCPercent(-1)
	rows := map[string]func(int32) []float32{"mmap": func(id int32) []float32 { return s.rows.Row(int(id)) }, "read": fromFile(f, s.rows.Cols)}
	fmt.Println("ready")
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var graph, source string
		var again, ef int
		if _, err := fmt.Sscan(in.Text(), &graph, &again, &source, &ef); err != nil {
			return err
		}
		runtime.GC()
		hits := make([][]vec.Hit, s.test.Rows)
		began := time.Now()
		for i := range hits {
			hits[i] = x[graph].Search(s.test.Row(i), max(k, again), ef, nil)
			if again > 0 {
				hits[i] = s.again(s.test.Row(i), hits[i], rows[source])[:k]
			}
		}
		took := time.Since(began)
		fmt.Println(took.Nanoseconds(), s.recall(hits, truth))
	}
	return in.Err()
}

func fromFile(f *os.File, dim int) func(int32) []float32 {
	row := make([]float32, dim)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&row[0])), 4*dim)
	return func(id int32) []float32 {
		if _, err := f.ReadAt(b, 24+int64(id)*int64(4*dim)); err != nil {
			panic(err)
		}
		return row
	}
}

// cold times queries whose best hits are scored again from a file that is not
// in the page cache at the start, by read or by mmap. It needs root.
func cold(args []string) error {
	fs := flag.NewFlagSet("cold", flag.ExitOnError)
	file := fs.String("byte", "", "graph linked by bytes")
	again := fs.Int("again", 20, "hits scored again")
	fs.Parse(args)
	s, err := load(fs.Arg(0))
	if err != nil {
		return err
	}
	config(16, s.metric, "byte")
	x, err := graphs(s, *file, true)
	if err != nil {
		return err
	}
	_, dir, _ := strings.Cut(fs.Arg(0), ":")
	order := rand.New(rand.NewPCG(1, 1)).Perm(s.test.Rows)
	for round := range 3 {
		for i, source := range []string{"none", "read", "mmap"} {
			if err := unmap(s); err != nil {
				return err
			}
			if err := os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0); err != nil {
				return err
			}
			f, err := os.Open(dir + "/train.f32")
			if err != nil {
				return err
			}
			row := fromFile(f, s.rows.Cols)
			if source == "mmap" {
				row = func(id int32) []float32 { return s.rows.Row(int(id)) }
			}
			var each []float64
			for _, j := range order[(3*round+i)*100:][:100] { // other queries each time
				q := s.test.Row(j)
				began := time.Now()
				hits := x.Search(q, *again, 200, nil)
				if source != "none" {
					s.again(q, hits, row)
				}
				each = append(each, float64(time.Since(began).Microseconds())/1000)
			}
			f.Close()
			slices.Sort(each)
			fmt.Printf("%s\tround %d\t%d again by %s\tmedian %.2f ms\t95th of 100 %.2f ms\n", s.name, round, *again, source, each[50], each[95])
		}
	}
	return nil
}
