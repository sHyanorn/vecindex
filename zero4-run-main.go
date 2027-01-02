// What one row of zeros, a short one or the mean does to a graph.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const S = "S/"

var (
	data  = flag.String("data", "clusters,even", "")
	dims  = flag.String("dims", "64,192,768", "")
	sits  = flag.String("sit", "none,first,middle,last,short,mean", "")
	ways  = flag.String("way", "all,one", "")
	mets  = flag.String("metric", "l2", "")
	seeds = flag.Int("seeds", 3, "")
	n0    = flag.Int("rows", 20000, "")
	m     = flag.Int("m", 16, "")
	efc   = flag.Int("efc", 200, "")
	procs = flag.Int("p", 4, "")
	out   = flag.String("out", "", "")
	cost  = flag.Bool("cost", false, "build without the row by each variant in turn, one at a time")
	dump  = flag.String("dump", "", "directory for the rows and queries as f32, for other libraries")
)

type set struct {
	rows, queries []float32
	dim           int
}

func unit(v []float32) {
	n := 0.
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	for i := range v {
		v[i] = float32(float64(v[i]) / math.Sqrt(n))
	}
}

func file(name string) []float32 {
	b, err := os.ReadFile(S + "dl/" + name)
	if err != nil {
		panic(err)
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}

func load(kind string, dim, n int, seed uint64) set {
	r := rand.New(rand.NewPCG(seed, 99))
	gauss := func() []float32 {
		v := make([]float32, dim)
		for i := range v {
			v[i] = float32(r.NormFloat64())
		}
		unit(v)
		return v
	}
	s := set{dim: dim}
	switch kind {
	case "even":
		for range n {
			s.rows = append(s.rows, gauss()...)
		}
		for range 500 {
			s.queries = append(s.queries, gauss()...)
		}
	case "clusters": // cosine 0.6 to 0.9 within one of 20 to 500 rows, about 0.15 between
		g := gauss()
		var centers [][]float32
		var with []float64
		var of []int
		for len(of) < n {
			c := gauss()
			for i := range c {
				c[i] = float32(math.Sqrt(.15)*float64(g[i]) + math.Sqrt(.85)*float64(c[i]))
			}
			unit(c)
			for range int(20 * math.Pow(25, r.Float64())) {
				of = append(of, len(centers))
			}
			centers, with = append(centers, c), append(with, .6+.3*r.Float64())
		}
		of = of[:n]
		r.Shuffle(n, func(i, j int) { of[i], of[j] = of[j], of[i] })
		row := func(k int) []float32 {
			v := gauss()
			for i := range v {
				v[i] = float32(math.Sqrt(with[k])*float64(centers[k][i]) + math.Sqrt(1-with[k])*float64(v[i]))
			}
			unit(v)
			return v
		}
		for _, k := range of {
			s.rows = append(s.rows, row(k)...)
		}
		for range 500 {
			s.queries = append(s.queries, row(of[r.IntN(n)])...)
		}
	default:
		s.rows, s.queries = file("cohere/base.f32"), file("cohere/query.f32")[:500*dim]
		s.rows = s.rows[:min(len(s.rows), n*dim)]
		for _, v := range [][]float32{s.rows, s.queries} {
			for i := 0; i < len(v); i += dim {
				unit(v[i:][:dim])
			}
		}
		n := len(s.rows) / dim
		if kind == "centered" { // less the mean of the rows, and to unit length again
			mean := make([]float64, dim)
			for i, x := range s.rows {
				mean[i%dim] += float64(x) / float64(n)
			}
			for _, v := range [][]float32{s.rows, s.queries} {
				for i := range v {
					v[i] -= float32(mean[i%dim])
				}
				for i := 0; i < len(v); i += dim {
					unit(v[i:][:dim])
				}
			}
		}
		r.Shuffle(n, func(i, j int) {
			for k := range dim {
				s.rows[i*dim+k], s.rows[j*dim+k] = s.rows[j*dim+k], s.rows[i*dim+k]
			}
		})
	}
	return s
}

// with returns s with the row of the situation, and its place or -1.
func (s set) with(sit string) (set, int) {
	n, v := len(s.rows)/s.dim, make([]float32, s.dim)
	at := 0
	switch sit {
	case "none":
		return s, -1
	case "middle":
		at = n / 2
	case "at10":
		at = 10
	case "at100":
		at = 100
	case "at1000":
		at = 1000
	case "last":
		at = n
	case "short":
		for i := range v {
			v[i] = float32(math.Cos(float64(i)*2.4 + 1))
		}
		unit(v)
		for i := range v {
			v[i] *= .1
		}
	case "mean":
		sum := make([]float64, s.dim)
		for i, x := range s.rows {
			sum[i%s.dim] += float64(x)
		}
		for i := range v {
			v[i] = float32(sum[i] / float64(n))
		}
	}
	s.rows = slices.Concat(s.rows[:at*s.dim], v, s.rows[at*s.dim:])
	return s, at
}

func score(metric hnsw.Metric, a, b []float32) float64 {
	if metric == hnsw.L2 {
		return -float64(vec.L2Sq32(a, b))
	}
	d := float64(vec.Dot32(a, b))
	if metric == hnsw.Cosine {
		d /= math.Sqrt(vec.Dot(a, a) * vec.Dot(b, b))
	}
	return d
}

func run(kind string, dim int, sit, way, met string, seed uint64) string {
	n := *n0
	if dim == 768 {
		n = min(n, 10000)
	}
	metric := map[string]hnsw.Metric{"l2": hnsw.L2, "ip": hnsw.InnerProduct, "cos": hnsw.Cosine}[met]
	s, at := load(kind, dim, n, seed).with(sit)
	tol := 0.
	if metric == hnsw.Cosine {
		tol = 5e-7 // the rows are scaled before the product
	}
	n = len(s.rows) / dim
	x, err := hnsw.NewMutable(dim, n, hnsw.Config{M: *m, EfConstruction: *efc, Seed: seed, Workers: 1, Metric: metric})
	if err != nil {
		panic(err)
	}
	step := map[string]int{"all": 1000, "one": 1}[way]
	labels := make([]int32, n)
	for i := range labels {
		labels[i] = int32(i)
	}
	t := time.Now()
	for a := 0; a < n; a += step {
		b := min(n, a+step)
		if err := x.InsertAll(labels[a:b], s.rows[a*dim:b*dim]); err != nil {
			panic(err)
		}
	}
	took := time.Since(t)
	if sit == "healed" { // the row of zeros came first and goes again
		if err := x.Delete(int32(at)); err != nil {
			panic(err)
		}
		x.Repair()
	}
	nd, nb := x.Counts()
	cut, lost, mean, to := x.Shape(int32(at))
	res := fmt.Sprintf("build_s=%.2f build_dists=%.0f cut=%v unled=%d links=%.1f to_it=%d", took.Seconds(), float64(nd+nb)/float64(n), cut, lost, mean, to)
	for _, ef := range []int{50, 200, 1000} {
		every := 1
		if ef == 1000 {
			every = 4
		}
		miss, of := 0, 0
		c0, _ := x.Counts()
		for i := 0; i < n; i += every {
			if i == at {
				continue
			}
			q := s.rows[i*dim:][:dim]
			hs, err := x.Search(q, 1, ef, nil)
			if err != nil {
				panic(err)
			}
			if of++; len(hs) == 0 || hs[0].Score < score(metric, q, q)-tol {
				miss++
			}
		}
		c1, _ := x.Counts()
		res += fmt.Sprintf(" self%d=%.4f self%d_d=%.0f", ef, 100*float64(miss)/float64(of), ef, float64(c1-c0)/float64(of))
	}
	var truth []float64
	all := make([]float64, n)
	for k := range 500 {
		for i := range n {
			if all[i] = score(metric, s.queries[k*dim:][:dim], s.rows[i*dim:][:dim]); i == at { // what counts is the other rows
				all[i] = math.Inf(-1)
			}
		}
		slices.Sort(all)
		truth = append(truth, all[n-10])
	}
	for _, ef := range []int{50, 200} {
		good := 0
		c0, _ := x.Counts()
		for k := range 500 {
			hs, err := x.Search(s.queries[k*dim:][:dim], 11, ef, nil)
			if err != nil {
				panic(err)
			}
			hs = slices.DeleteFunc(hs, func(h vec.Hit) bool { return int(h.ID) == at })
			for _, h := range hs[:min(10, len(hs))] {
				if h.Score >= truth[k]-tol {
					good++
				}
			}
		}
		c1, _ := x.Counts()
		res += fmt.Sprintf(" recall%d=%.4f recall%d_d=%.0f", ef, float64(good)/5000, ef, float64(c1-c0)/500)
	}
	return res
}

func main() {
	flag.IntVar(&hnsw.Variant, "v", 0, "")
	flag.IntVar(&hnsw.Floor, "floor", 0, "")
	flag.Parse()
	if *cost {
		costs()
		return
	}
	if *dump != "" {
		dumps()
		return
	}
	old, _ := os.ReadFile(*out)
	f := os.Stdout
	if *out != "" {
		var err error
		if f, err = os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err != nil {
			panic(err)
		}
	}
	type job struct {
		key string
		f   func() string
	}
	var jobs []job
	for seed := 1; seed <= *seeds; seed++ {
		for _, kind := range strings.Split(*data, ",") {
			ds := strings.Split(*dims, ",")
			if d := map[string]string{"cohere": "768", "centered": "768"}[kind]; d != "" {
				ds = []string{d}
			}
			for _, d := range ds {
				var dim int
				fmt.Sscan(d, &dim)
				for _, met := range strings.Split(*mets, ",") {
					for _, way := range strings.Split(*ways, ",") {
						for _, sit := range strings.Split(*sits, ",") {
							key := fmt.Sprintf("v=%d floor=%d m=%d efc=%d data=%s dim=%d metric=%s way=%s sit=%s seed=%d ", hnsw.Variant, hnsw.Floor, *m, *efc, kind, dim, met, way, sit, seed)
							if !strings.Contains(string(old), key) {
								jobs = append(jobs, job{key, func() string { return run(kind, dim, sit, way, met, uint64(seed)) }})
							}
						}
					}
				}
			}
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	next := 0
	for range *procs {
		wg.Go(func() {
			for {
				mu.Lock()
				k := next
				next++
				mu.Unlock()
				if k >= len(jobs) {
					return
				}
				r := jobs[k].f()
				mu.Lock()
				fmt.Fprintln(f, jobs[k].key+r)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
}
