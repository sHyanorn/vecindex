// Command duel times five copies of hnsw and vec in turn (PLAN.md).
//
//	duel graph DIR KIND MB   builds the graph of a set with v0.11.0 into DIR
//	duel run DIR LAUNCH ROUNDS RAW   runs all cases, appends every pass to RAW
//
// It holds the first of $VERSIONS against the others, by default those of
// PLAN.md. $CASES is a regular expression for the cases to run, each written
// as its name, a space and its size.
package main

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

type (
	search  func(q []float32, ef int, sum *check)
	variant struct {
		dotRows, l2Rows func(q, data []float32, ids []int32, out []float32)
		dot, l2         func(a, b []float32) float32
		dotInt8         func(c []int8, v []int16) int32
		build           func(rows []float32, dim int, l2 bool, workers int, w io.Writer) error
		view            func(file []byte, rows []float32, dim int) (search, error)
		mutable         func(rows []float32, dim, slots int, l2 bool) (search, error)
	}
)

// check is a checksum of hits, IDs and score bits.
type check struct{ sum uint32 }

func (c *check) add(id int32, score float64) {
	var b [12]byte
	binary.LittleEndian.PutUint32(b[:], uint32(id))
	binary.LittleEndian.PutUint64(b[4:], math.Float64bits(score))
	c.sum = crc32.Update(c.sum, crc32.IEEETable, b[:])
}

var (
	variants = map[string]variant{}
	versions = strings.Fields(cmp.Or(os.Getenv("VERSIONS"), "v0110 control avx512 prefetch both"))
	base     = versions[0]
	names    = versions[1:]
	cases    = regexp.MustCompile(os.Getenv("CASES"))
)

func wanted(name string, size int) bool { return cases.MatchString(fmt.Sprint(name, " ", size)) }

const (
	mb      = 1e6
	queries = 1000
	ef      = 80
)

var sizes = []int{5, 100, 320}

func dimOf(l2 bool) int {
	if l2 {
		return 128
	}
	return 200
}

// rowsOf returns n rows of dim values near a random subspace of 24
// dimensions, of unit length for the inner product. stream 0 has the rows,
// stream 1 the queries.
func rowsOf(n, dim int, l2 bool, stream uint64) []float32 {
	const inner = 24
	basis := make([]float32, inner*dim)
	r := rand.New(rand.NewPCG(7, 7))
	for i := range basis {
		basis[i] = float32(r.NormFloat64())
	}
	out := make([]float32, n*dim)
	const chunk = 1000
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for {
				c := int(next.Add(1)) - 1
				if c*chunk >= n {
					return
				}
				r := rand.New(rand.NewPCG(stream, uint64(c)))
				for i := c * chunk; i < min(n, (c+1)*chunk); i++ {
					row := out[i*dim : (i+1)*dim]
					for k := range inner {
						z := float32(r.NormFloat64())
						for j, b := range basis[k*dim : (k+1)*dim] {
							row[j] += z * b
						}
					}
					var norm float64
					for j := range row {
						row[j] += float32(r.NormFloat64())
						norm += float64(row[j]) * float64(row[j])
					}
					if !l2 {
						for j := range row {
							row[j] /= float32(math.Sqrt(norm))
						}
					}
				}
			}
		})
	}
	wg.Wait()
	return out
}

func rowCount(size, dim int) int { return size * mb / (4 * dim) }

func kind(l2 bool) string {
	if l2 {
		return "l2"
	}
	return "ip"
}

func graphPath(dir string, l2 bool, size int) string {
	return filepath.Join(dir, fmt.Sprintf("%s-%d.graph", kind(l2), size))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	must(err)
	return n
}

func main() {
	if len(os.Args) == 5 && os.Args[1] == "graph" {
		l2, size := os.Args[3] == "l2", atoi(os.Args[4])
		dim := dimOf(l2)
		rows := rowsOf(rowCount(size, dim), dim, l2, 0)
		path := graphPath(os.Args[2], l2, size)
		f, err := os.Create(path + ".tmp")
		must(err)
		start := time.Now()
		must(variants[base].build(rows, dim, l2, runtime.NumCPU(), f))
		must(f.Close())
		must(os.Rename(path+".tmp", path))
		fmt.Printf("graph\t%s\t%d MB\t%d rows\t%.0f s\n", kind(l2), size, len(rows)/dim, time.Since(start).Seconds())
		return
	}
	if len(os.Args) != 6 || os.Args[1] != "run" {
		log.Fatal("usage: duel graph DIR ip|l2 MB, or duel run DIR LAUNCH ROUNDS RAW")
	}
	raw, err := os.OpenFile(os.Args[5], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	defer raw.Close()
	debug.SetGCPercent(-1)
	b := &bench{launch: os.Args[3], rounds: atoi(os.Args[4]), raw: bufio.NewWriter(raw)}
	defer b.raw.Flush()
	b.all(os.Args[2])
}

type bench struct {
	launch string
	rounds int
	raw    *bufio.Writer
}

// duel runs the rounds of one case: pass(name) runs the work of one pass with
// the variant's code. After one untimed round come the timed ones.
func (b *bench) duel(name string, size, rounds int, pass func(variant string)) {
	if !wanted(name, size) {
		return
	}
	runtime.GC()
	timed := func(v string) float64 {
		start := time.Now()
		pass(v)
		return float64(time.Since(start).Nanoseconds())
	}
	ratios := map[string][]float64{}
	for r := -1; r < rounds; r++ {
		first := timed(base)
		before := first
		for i := range names {
			v := names[i]
			if r%2 != 0 { // the order turns round, as neighbors in time may differ
				v = names[len(names)-1-i]
			}
			t := timed(v)
			after := timed(base)
			if r >= 0 {
				ratios[v] = append(ratios[v], (before+after)/2/t)
				fmt.Fprintf(b.raw, "%s\t%d\t%s\t%d\t%s\t%.0f\t%.0f\t%.0f\n", name, size, b.launch, r, v, before, t, after)
			}
			before = after
		}
	}
	fmt.Printf("%s\t%d", name, size)
	for _, v := range names {
		q := ratios[v]
		slices.Sort(q)
		fmt.Printf("\t%s %.3f (%.2f to %.2f)", v, median(q), q[0], q[len(q)-1])
	}
	fmt.Println()
}

func median(s []float64) float64 {
	n := len(s)
	return (s[(n-1)/2] + s[n/2]) / 2
}

// reps returns how often to run f, which the base's code runs in, for a pass
// of 30 ms.
func reps(f func()) int {
	n := 1
	for {
		start := time.Now()
		for range n {
			f()
		}
		if d := time.Since(start); d > 10*time.Millisecond {
			return max(1, int(float64(n)*float64(30*time.Millisecond)/float64(d)))
		}
		n *= 2
	}
}

// pin keeps the calling thread on one CPU.
func pin() {
	runtime.LockOSThread()
	var set unix.CPUSet
	set.Set(runtime.NumCPU() - 1)
	must(unix.SchedSetaffinity(0, &set))
}

func (b *bench) all(dir string) {
	pin()
	for _, l2 := range []bool{false, true} {
		for _, size := range sizes {
			b.graph(dir, l2, size)
		}
	}
	b.mutable()
	b.builds()
	b.kernels()
}

func (b *bench) searches(name string, size int, s map[string]search, qs []float32, dim int) {
	sums := map[string]uint32{}
	b.duel(name, size, b.rounds, func(v string) {
		var sum check
		for i := 0; i < len(qs); i += dim {
			s[v](qs[i:i+dim], ef, &sum)
		}
		sums[v] = sum.sum
	})
	same(name, size, sums)
}

// same checks that all variants returned the same hits.
func same(name string, size int, sums map[string]uint32) {
	for v, sum := range sums {
		if sum != sums[base] {
			log.Fatalf("DIFFERENT HITS: %s %d: %s %08x, %s %08x", name, size, v, sum, base, sums[base])
		}
	}
	fmt.Printf("%s\t%d\tthe hits of all %d are the same, %08x\n", name, size, len(sums), sums[base])
}

func (b *bench) graph(dir string, l2 bool, size int) {
	if !wanted("search-"+kind(l2), size) {
		return
	}
	file, err := os.ReadFile(graphPath(dir, l2, size))
	if err != nil {
		fmt.Printf("search-%s\t%d\tno graph\n", kind(l2), size)
		return
	}
	dim := dimOf(l2)
	rows := rowsOf(rowCount(size, dim), dim, l2, 0)
	qs := rowsOf(queries, dim, l2, 1)
	s := map[string]search{}
	for v, code := range variants {
		s[v], err = code.view(file, rows, dim)
		must(err)
	}
	b.searches("search-"+kind(l2), size, s, qs, dim)
	if size != sizes[2] {
		return
	}
	// Four searches at once, one on each CPU.
	b.duel("search-"+kind(l2)+"-all-cpus", size, b.rounds, func(v string) {
		var next atomic.Int64
		var wg sync.WaitGroup
		for range runtime.NumCPU() {
			wg.Go(func() {
				var sum check
				for i := int(next.Add(1)) - 1; i < queries; i = int(next.Add(1)) - 1 {
					s[v](qs[i*dim:(i+1)*dim], ef, &sum)
				}
			})
		}
		wg.Wait()
	})
}

func (b *bench) mutable() {
	const dim = 200
	for _, c := range []struct{ live, slots int }{
		{5000, 5000}, {5000, rowCount(sizes[1], dim)}, {5000, rowCount(sizes[2], dim)},
		{20000, 20000}, {20000, rowCount(sizes[2], dim)},
	} {
		name, size := fmt.Sprintf("mutable-%d-rows-slots-of", c.live), c.slots*dim*4/mb
		if !wanted(name, size) {
			continue
		}
		rows := rowsOf(c.live, dim, false, 0)
		qs := rowsOf(queries, dim, false, 1)
		s := map[string]search{}
		for v, code := range variants {
			var err error
			s[v], err = code.mutable(rows, dim, c.slots, false)
			must(err)
		}
		b.searches(name, size, s, qs, dim)
	}
}

func (b *bench) builds() {
	for _, l2 := range []bool{false, true} {
		if !wanted("build-"+kind(l2), 5) {
			continue
		}
		dim := dimOf(l2)
		rows := rowsOf(rowCount(5, dim), dim, l2, 0)
		sums := map[string]uint32{}
		b.duel("build-"+kind(l2), 5, max(1, b.rounds/5), func(v string) {
			w := crc32.NewIEEE()
			must(variants[v].build(rows, dim, l2, 1, w))
			sums[v] = w.Sum32()
		})
		same("build-"+kind(l2), 5, sums)
	}
}

func (b *bench) kernels() {
	data := make([]float32, sizes[2]*mb/4)
	r := rand.New(rand.NewPCG(3, 3))
	for i := range data {
		data[i] = r.Float32() - 0.5
	}
	var sink float32
	for _, size := range sizes {
		part := data[:size*mb/4]
		for _, c := range []struct {
			dim int
			l2  bool
		}{{128, true}, {200, false}, {384, false}, {768, false}, {1536, false}} {
			rows := len(part) / c.dim
			q := data[c.dim/2:][:c.dim]
			of := func(v string) func(q, data []float32, ids []int32, out []float32) {
				if c.l2 {
					return variants[v].l2Rows
				}
				return variants[v].dotRows
			}
			// 16 random ids a call, others in each pass.
			const call = 16
			ids := make([]int32, call<<16)
			for i := range ids {
				ids[i] = int32(r.IntN(rows))
			}
			out := make([]float32, max(rows, call))
			at := 0
			step := func(f func(q, data []float32, ids []int32, out []float32)) {
				f(q, part, ids[at:at+call], out)
				if at += call; at == len(ids) {
					at = 0
				}
				sink += out[0]
			}
			base := of(base)
			n := reps(func() { step(base) })
			b.duel(fmt.Sprintf("rows-random-%s-%d", kind(c.l2), c.dim), size, b.rounds, func(v string) {
				f := of(v)
				for range n {
					step(f)
				}
			})
			if c.dim != 200 && c.dim != 768 {
				continue
			}
			all := make([]int32, rows)
			for i := range all {
				all[i] = int32(i)
			}
			n = reps(func() { base(q, part, all, out) })
			b.duel(fmt.Sprintf("rows-in-order-%s-%d", kind(c.l2), c.dim), size, b.rounds, func(v string) {
				f := of(v)
				for range n {
					f(q, part, all, out)
				}
				sink += out[0]
			})
		}
	}
	for _, dim := range []int{50, 100, 200, 768} {
		p, q := data[:dim], data[1<<20:][:dim]
		for _, l2 := range []bool{false, true} {
			of := func(v string) func(a, b []float32) float32 {
				if l2 {
					return variants[v].l2
				}
				return variants[v].dot
			}
			base := of(base)
			n := reps(func() { sink += base(p, q) })
			b.duel(fmt.Sprintf("pair-%s-%d", kind(l2), dim), 0, b.rounds, func(v string) {
				f := of(v)
				for range n {
					sink += f(p, q)
				}
			})
		}
	}
	codes := make([]int8, sizes[1]*mb)
	for i := range codes {
		codes[i] = int8(r.Uint32())
	}
	var isink int32
	for _, dim := range []int{200, 768} {
		q := make([]int16, dim)
		for i := range q {
			q[i] = int16(r.IntN(4000) - 2000)
		}
		for _, size := range []int{0, sizes[1]} { // one row in the cache, random rows of 100 MB
			rows := max(1, size*mb/dim)
			ids := make([]int, 1<<18)
			for i := range ids {
				ids[i] = r.IntN(rows) * dim
			}
			at := 0
			step := func(f func(c []int8, v []int16) int32) {
				isink += f(codes[ids[at]:][:dim], q)
				at = (at + 1) & (len(ids) - 1)
			}
			base := variants[base].dotInt8
			n := reps(func() { step(base) })
			b.duel(fmt.Sprintf("DotInt8-%d", dim), size, b.rounds, func(v string) {
				f := variants[v].dotInt8
				for range n {
					step(f)
				}
			})
		}
	}
	if sink == 1.5 && isink == 7 {
		fmt.Println()
	}
}
