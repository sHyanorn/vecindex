// Command duel times three copies of the library in turns in one process: the code
// before, the same once more for the noise, and the code after. run.sh makes the copies
// and the packages before, again and after, each from version.go.txt.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"duel/after"
	"duel/again"
	"duel/before"
)

type index interface {
	Search(q []float32, ef int) float64
	SearchFunc(dist func(int32) float32, ef int) float64
}

// figure is something to time: run does a part of it with a version and returns what
// came out, which has to be the same for all.
type figure struct {
	name  string
	parts int
	run   [3]func(part int) float64
}

// matrix reads the first rows of a file of bench/py/bytes_rows.py.
func matrix(path string, rows int) ([]float32, int) {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	n, dim := *(*uint64)(unsafe.Pointer(&b[8])), *(*uint64)(unsafe.Pointer(&b[16]))
	return unsafe.Slice((*float32)(unsafe.Pointer(&b[24])), int(n*dim))[:min(rows, int(n))*int(dim)], int(dim)
}

// square returns rows of two values, uniform in a square.
func square(rows int) []float32 {
	r, out := rand.New(rand.NewPCG(1, 2)), make([]float32, 2*rows)
	for i := range out {
		out[i] = r.Float32()
	}
	return out
}

func views(path string, rows []float32, dim, metric int, inBytes bool) [3]index {
	file, err := os.ReadFile(path)
	if err != nil {
		file = before.File(rows, dim, metric, inBytes)
		if err := os.WriteFile(path, file, 0o644); err != nil {
			panic(err)
		}
	}
	if inBytes {
		rows = nil
	}
	return [3]index{before.View(file, rows, dim), again.View(file, rows, dim), after.View(file, rows, dim)}
}

const batch = 50 // queries

func searches(name string, x [3]index, queries []float32, dim int, one func(x index, q []float32) float64) figure {
	f := figure{name: name, parts: len(queries) / dim / batch}
	for v := range x {
		f.run[v] = func(part int) (sum float64) {
			for q := range slices.Chunk(queries[part*batch*dim:][:batch*dim], dim) {
				sum += one(x[v], q)
			}
			return sum
		}
	}
	return f
}

// usage: duel METRIC:DIR ROWS ROUNDS GRAPHS FIGURES, or 2 in place of METRIC:DIR
func main() {
	set, graphs := os.Args[1], os.Args[4]
	n, _ := strconv.Atoi(os.Args[2])
	rounds, _ := strconv.Atoi(os.Args[3])
	only := regexp.MustCompile(os.Args[5])
	var figures []figure
	if set == "2" {
		rows, queries := square(n), square(n + 10000)[2*n:]
		for _, ef := range []int{10, 80} {
			figures = append(figures, searches(fmt.Sprintf("2 values	own distance, ef %d", ef), views(graphs+"/2", rows, 2, 1, false), queries, 2, func(x index, q []float32) float64 {
				return x.SearchFunc(func(i int32) float32 {
					a, b := rows[2*i]-q[0], rows[2*i+1]-q[1]
					return a*a + b*b
				}, ef)
			}))
		}
	} else {
		metric, dir, _ := strings.Cut(set, ":")
		by := map[string]int{"ip": 0, "l2": 1, "cosine": 2}[metric]
		name := dir[strings.LastIndexByte(dir, '/')+1:]
		rows, dim := matrix(dir+"/train.f32", n)
		queries, _ := matrix(dir+"/test.f32", 1000)
		for _, kind := range []string{"float32", "bytes"} {
			if !slices.ContainsFunc([]string{"	search " + kind + ", ef 10", "	search " + kind + ", ef 80", "	own distance, ef 80"}, func(f string) bool { return only.MatchString(name + f) }) {
				continue // and do not make the graph
			}
			x := views(graphs+"/"+name+"-"+kind, rows, dim, by, kind == "bytes")
			for _, ef := range []int{10, 80} {
				figures = append(figures, searches(fmt.Sprintf("%s	search %s, ef %d", name, kind, ef), x, queries, dim, func(x index, q []float32) float64 { return x.Search(q, ef) }))
			}
			if kind == "float32" && by == 1 {
				figures = append(figures, searches(name+"	own distance, ef 80", x, queries, dim, func(x index, q []float32) float64 {
					return x.SearchFunc(func(i int32) float32 { return before.Distance(q, rows[int(i)*dim:][:dim]) }, 80)
				}))
			}
		}
		few := func(part int) []float32 { return rows[part*1000*dim:][:1000*dim] }
		for _, kind := range []string{"float32", "bytes"} {
			figures = append(figures, figure{name + "	build " + kind, 4, [3]func(int) float64{
				func(p int) float64 { return before.Build(few(p), dim, by, kind == "bytes") },
				func(p int) float64 { return again.Build(few(p), dim, by, kind == "bytes") },
				func(p int) float64 { return after.Build(few(p), dim, by, kind == "bytes") }}})
		}
		figures = append(figures, figure{name + "	insert", 4, [3]func(int) float64{
			func(p int) float64 { return before.Inserts(few(p), dim, by) },
			func(p int) float64 { return again.Inserts(few(p), dim, by) },
			func(p int) float64 { return after.Inserts(few(p), dim, by) }}})
	}
	r := rand.New(rand.NewPCG(1, 1))
	for _, f := range figures {
		if !only.MatchString(f.name) {
			continue
		}
		var old, noise, ratio []float64
		for range rounds {
			var sum [3]float64
			for part := range f.parts {
				var least, got [3]float64
				for range 3 { // the least of three, since other work comes in between
					for _, v := range r.Perm(3) {
						start := time.Now()
						got[v] = f.run[v](part)
						if took := time.Since(start).Seconds(); least[v] == 0 || took < least[v] {
							least[v] = took
						}
					}
				}
				if got[0] != got[1] || got[0] != got[2] {
					panic(fmt.Sprint(f.name, ": different results: ", got))
				}
				for v := range sum {
					sum[v] += least[v]
				}
			}
			old, noise, ratio = append(old, sum[0]*1000), append(noise, sum[1]/sum[0]), append(ratio, sum[2]/sum[0])
		}
		fmt.Printf("%s	%.1f	%s	%s\n", f.name, median(old), spread(ratio), spread(noise))
	}
}

func median(x []float64) float64 {
	slices.Sort(x)
	return (x[len(x)/2] + x[(len(x)-1)/2]) / 2
}

func spread(x []float64) string {
	return fmt.Sprintf("%.3f	%.3f to %.3f", median(x), x[0], x[len(x)-1])
}
