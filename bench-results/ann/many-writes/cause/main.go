// cause counts for D115 what a store that lived long has lost, and which step of a repair
// takes it. It needs a copy of the code with lab.diff in lab, and gen.go of the directory above:
//
//	cause cross LIVED NEW           upper layers of one graph over layer 0 of the other. LIVED is
//	                                a store, and NEW the file of a new index of its rows, made if
//	                                it is not there
//	cause cycle NEW RULE ROUNDS     rounds that delete a tenth of the rows, repair and insert them
//	                                again. NEW can be a number of rows, for a new index of these
//	cause draws METRIC SET ROUNDS N DRAWS
//	                                so many synthetic sets of N rows, unit ones or of different
//	                                lengths, by rules 0 and 1. With 0 rounds a fifth is deleted and
//	                                nothing inserted
//
// RULE is one of lab.diff's: 0 now, 1 keep, 2 first, 3 alpha 1.2, 4 pass on. 1:4:3 is rule 1, and
// rows with at most 4 links to them get 3.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	"github.com/sHyanorn/vecindex/vec"
)

func die(err error) {
	if err != nil {
		fmt.Println("ERROR", err)
		os.Exit(1)
	}
}

func parallel(n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				f(i)
			}
		})
	}
	wg.Wait()
}

func number(s string) int {
	n, err := strconv.Atoi(s)
	die(err)
	return n
}

func rule(s string) {
	p := strings.Split(s, ":")
	if hnsw.Rule = number(p[0]); len(p) == 3 {
		hnsw.Few, hnsw.Give = number(p[1]), number(p[2])
	}
}

// truth is a set of unit rows by label and queries with the score of their tenth row.
type truth struct {
	dim    int
	flat   []float32
	at     map[int32]int32
	gone   []bool
	qs     [][]float32
	tenth  []float32
	labels []int32
}

func (t *truth) row(l int32) []float32 { return t.flat[int(t.at[l])*t.dim:][:t.dim] }

func (t *truth) count() {
	t.tenth = make([]float32, len(t.qs))
	ids := make([]int32, len(t.labels))
	for i := range ids {
		ids[i] = int32(i)
	}
	parallel(len(t.qs), func(i int) {
		d := make([]float32, len(ids))
		vec.Dot32Rows(t.qs[i], t.flat, ids, d)
		for k := range d {
			if t.gone != nil && t.gone[k] {
				d[k] = -9
			}
		}
		slices.Sort(d)
		t.tenth[i] = d[len(d)-10]
	})
}

// score returns recall@10, the distances of a search and how many queries find fewer than five.
func (t *truth) score(search func(q []float32) []vec.Hit) (recall float64, distances, astray int64) {
	var right, few atomic.Int64
	hnsw.Distances.Store(0)
	parallel(len(t.qs), func(i int) {
		k := 0
		for _, h := range search(t.qs[i]) {
			if vec.Dot32(t.qs[i], t.row(h.ID)) >= t.tenth[i]-2e-6 {
				k++
			}
		}
		if right.Add(int64(k)); k < 5 {
			few.Add(1)
		}
	})
	n := int64(len(t.qs))
	return float64(right.Load()) / float64(n) / 10, hnsw.Distances.Load() / n, few.Load()
}

func truthOf(m *hnsw.Mutable, queries int) *truth {
	t := &truth{dim: dim, at: map[int32]int32{}, labels: m.Labels()}
	t.flat = make([]float32, len(t.labels)*dim)
	for k, l := range t.labels {
		t.at[l] = int32(k)
	}
	parallel(len(t.labels), func(k int) {
		v, err := m.Vector(t.labels[k])
		die(err)
		copy(t.flat[k*dim:], v)
	})
	die(vec.Normalize(t.flat, dim))
	r := rand.New(rand.NewPCG(77, 3))
	for range queries {
		q := make([]float32, dim)
		gen(1<<24+r.Uint32N(1<<24), 1+r.Uint32N(20), q)
		die(vec.Normalize(q, dim))
		t.qs = append(t.qs, q)
	}
	t.count()
	return t
}

func read(name string) *hnsw.Mutable {
	f, err := os.Open(name)
	die(err)
	defer f.Close()
	m, err := hnsw.ReadMutable(f, runtime.GOMAXPROCS(0))
	die(err)
	return m
}

func insert(m *hnsw.Mutable, labels []int32, row func(l int32) []float32) {
	for part := range slices.Chunk(labels, 128) {
		var rows []float32
		for _, l := range part {
			rows = append(rows, row(l)...)
		}
		die(m.InsertAll(part, rows))
	}
}

func newIndex(d, n int, metric hnsw.Metric, seed uint64) *hnsw.Mutable {
	m, err := hnsw.NewMutable(d, n, hnsw.Config{M: 16, EfConstruction: 200, Seed: seed, Workers: runtime.GOMAXPROCS(0), Metric: metric})
	die(err)
	return m
}

func links(m *hnsw.Mutable) string {
	all := m.Links()
	long := 0
	for _, d := range all {
		if d > 0.5 {
			long++
		}
	}
	return fmt.Sprintf("%d links, %d longer than 0.5", len(all), long)
}

func cross(dir, name string) {
	s, err := store.Open(dir, dim, hnsw.Cosine)
	die(err)
	lived := s.Index()
	if _, err := os.Stat(name); errors.Is(err, fs.ErrNotExist) {
		labels := lived.Labels()
		rand.New(rand.NewPCG(5, 5)).Shuffle(len(labels), func(i, j int) { labels[i], labels[j] = labels[j], labels[i] })
		m := newIndex(dim, len(labels), hnsw.Cosine, 0)
		insert(m, labels, func(l int32) []float32 {
			v, err := lived.Vector(l)
			die(err)
			return v
		})
		f, err := os.Create(name)
		die(err)
		_, err = m.WriteTo(f)
		die(errors.Join(err, f.Close()))
	}
	fresh, t := read(name), truthOf(lived, 6000)
	fmt.Printf("%d rows\nlived: %s\nnew: %s\n", len(t.labels), links(lived), links(fresh))
	for _, c := range []struct {
		name         string
		above, below *hnsw.Mutable
	}{{"lived, whole", lived, lived}, {"lived layer 0 under the new layers above", fresh, lived}, {"new layer 0 under the lived layers above", lived, fresh}, {"new, whole", fresh, fresh}} {
		fmt.Printf("%-42s", c.name)
		for _, ef := range []int{20, 50, 200} {
			recall, _, astray := t.score(func(q []float32) []vec.Hit { return c.below.SearchFrom(q, c.above.Land(q), 10, ef) })
			fmt.Printf("  ef %d: %.4f, %d astray", ef, recall, astray)
		}
		fmt.Println()
	}
}

func cycle(from, by string, rounds int) {
	rule(by)
	var m *hnsw.Mutable
	if n, err := strconv.Atoi(from); err == nil {
		m = newIndex(dim, n+n/4, hnsw.Cosine, 1)
		labels := make([]int32, n)
		for i := range labels {
			labels[i] = int32(i)
		}
		insert(m, labels, func(l int32) []float32 {
			v := make([]float32, dim)
			gen(uint32(l), 1, v)
			return v
		})
	} else {
		m = read(from)
	}
	m.SetRepairShare(0)
	t := truthOf(m, 3000)
	look := func(name string) {
		out := fmt.Sprintf("rule %-5s %-9s", by, name)
		for _, ef := range []int{20, 50, 200} {
			recall, distances, astray := t.score(func(q []float32) []vec.Hit {
				hits, err := m.Search(q, 10, ef, nil)
				die(err)
				return hits
			})
			out += fmt.Sprintf("  ef %d: %.4f, %d distances, %d astray", ef, recall, distances, astray)
		}
		var missed atomic.Int64
		parallel(len(t.labels), func(k int) {
			v := t.flat[k*dim:][:dim]
			hits, err := m.Search(v, 1, 200, nil)
			die(err)
			if vec.Dot32(v, t.row(hits[0].ID)) < 0.99 { // near copies do not count
				missed.Add(1)
			}
		})
		fmt.Printf("%s  not found %d  %s\n", out, missed.Load(), links(m))
	}
	raw := make([]float32, len(t.flat)) // the rows as they came, of any length
	for k, l := range t.labels {
		v, err := m.Vector(l)
		die(err)
		copy(raw[k*dim:], v)
	}
	look("new")
	r := rand.New(rand.NewPCG(1, 9))
	for k := 1; k <= rounds; k++ {
		var some []int32
		for _, i := range r.Perm(len(t.labels))[:len(t.labels)/10] {
			some = append(some, t.labels[i])
			die(m.Delete(t.labels[i]))
		}
		m.Repair()
		insert(m, some, func(l int32) []float32 { return raw[int(t.at[l])*dim:][:dim] })
		if k == rounds || k%10 == 0 {
			look(fmt.Sprintf("round %d", k))
		}
	}
	die(m.Check())
	for k, name := range []string{"inserts give, and take back at once", "full lists drop at an insert", "go with a deleted node at one end", "repairs give", "repairs drop between nodes that stay"} {
		fmt.Printf("    %-40s %9d, longer than 0.5 %8d\n", name, hnsw.All[k].Load(), hnsw.Long[k].Load())
	}
	if hnsw.Few > 0 {
		fmt.Printf("    %d rows got %d links\n", hnsw.Gave.Load(), hnsw.Took.Load())
	}
}

func draws(metric hnsw.Metric, set string, rounds, n, sets int) {
	const d, queries = 32, 2000
	made := map[string]func(rows, dim int, seed uint64) ann.Matrix[float32]{"unit": ann.Synth, "lengths": ann.SynthIP}[set]
	efs := []int{10, 20, 40, 80}
	for hnsw.Rule = hnsw.Now; hnsw.Rule <= hnsw.Keep; hnsw.Rule++ {
		recalls, distances := make([]float64, len(efs)), make([]int64, len(efs))
		for draw := range uint64(sets) {
			all := made(n+queries, d, 7+draw).Data
			t := &truth{dim: d, flat: all[:n*d], at: map[int32]int32{}}
			for i := range int32(n) {
				t.labels, t.at[i] = append(t.labels, i), i
			}
			for i := range queries {
				t.qs = append(t.qs, all[(n+i)*d:][:d])
			}
			m, r := newIndex(d, n+n/4, metric, 1+draw), rand.New(rand.NewPCG(draw, 4))
			insert(m, t.labels, t.row)
			again := func(some []int32) {
				for part := range slices.Chunk(some, 128) {
					for _, l := range part {
						die(m.Delete(l))
					}
					if t.gone == nil {
						insert(m, part, t.row)
					}
				}
			}
			perm := func(k int) (some []int32) {
				for _, i := range r.Perm(n)[:k] {
					some = append(some, int32(i))
				}
				return some
			}
			for range rounds {
				again(perm(n / 10))
			}
			if rounds == 0 {
				some := perm(n / 5)
				t.gone = make([]bool, n)
				for _, l := range some {
					t.gone[l] = true
				}
				again(some)
				m.Repair()
			}
			t.count()
			for e, ef := range efs {
				recall, dist, _ := t.score(func(q []float32) []vec.Hit {
					hits, err := m.Search(q, 10, ef, nil)
					die(err)
					return hits
				})
				recalls[e], distances[e] = recalls[e]+recall/float64(sets), distances[e]+dist
			}
		}
		fmt.Printf("metric %d, %s, %d rounds, %d draws of %d rows, rule %d:", metric, set, rounds, sets, n, hnsw.Rule)
		for e, ef := range efs {
			fmt.Printf("  ef %d: %.4f, %d distances", ef, recalls[e], distances[e]/int64(sets))
		}
		fmt.Println()
	}
}

func main() {
	switch a := os.Args[1:]; a[0] {
	case "cross":
		cross(a[1], a[2])
	case "cycle":
		cycle(a[1], a[2], number(a[3]))
	case "draws":
		draws(hnsw.Metric(number(a[1])), a[2], number(a[3]), number(a[4]), number(a[5]))
	}
}
