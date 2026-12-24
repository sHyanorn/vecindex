// Command why follows every link of a build with one group of near copies and
// tells which rule removed the last link to each row that is lost. It needs the
// library with trace.diff.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"slices"

	"x/lib/hnsw"
)

// loss is how a node lost its last link on layer 0.
type loss struct {
	during, from, by int32 // the node being inserted, the node that dropped the link, and the kept one closer to it, -1 if the list was full
}

func main() {
	single := flag.Int("single", 200, "rows in no group")
	size := flag.Int("size", 60, "rows of the group")
	groups := flag.Int("groups", 1, "groups")
	dim := flag.Int("dim", 64, "values of a row")
	m := flag.Int("m", 16, "links of a node")
	efc := flag.Int("efc", 200, "efConstruction")
	each := flag.Bool("each", false, "print each lost row")
	flag.Parse()
	r := rand.New(rand.NewSource(7))
	type one struct {
		v     []float32
		group int
		first bool // the row the others of its group are moved from
	}
	var all []one
	vector := func(from []float32, s float64) []float32 {
		v := make([]float32, *dim)
		for i := range v {
			v[i] = float32(r.NormFloat64() * s)
			if from != nil {
				v[i] += from[i]
			}
		}
		return v
	}
	for range *single {
		all = append(all, one{vector(nil, 1), -1, false})
	}
	for g := range *groups {
		v := vector(nil, 1)
		all = append(all, one{v, g, true})
		for range *size - 1 {
			all = append(all, one{vector(v, .001), g, false})
		}
	}
	r.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	var data []float32
	for _, o := range all {
		data = append(data, o.v...)
	}
	in, last, out := make([]map[int32]bool, len(all)), make([]loss, len(all)), make([]int, len(all))
	for i := range in {
		in[i] = map[int32]bool{}
	}
	now := int32(0)
	hnsw.Trace = func(layer int, e, j, by int32, added bool) {
		if layer > 0 {
			return
		}
		if len(in[e]) == 0 && added && e > now {
			now = e // a node's own list comes first
		}
		if e == now && added {
			out[e]++
		}
		if added {
			in[j][e] = true
			return
		}
		delete(in[j], e)
		if len(in[j]) == 0 {
			last[j] = loss{now, e, by}
		}
	}
	x, err := hnsw.Build(data, *dim, hnsw.Config{M: *m, EfConstruction: *efc, Seed: 1, Workers: 1, Metric: hnsw.L2})
	if err != nil {
		log.Fatal(err)
	}
	found := make([]bool, len(all))
	for i := range 20 {
		for _, h := range x.Search(data[i**dim:(i+1)**dim], len(all), len(all), nil) {
			found[h.ID] = true
		}
	}
	first := make([]int32, *groups)
	for i, o := range all {
		if o.first {
			first[o.group] = int32(i)
		}
	}
	var lost, single0, own, full, closerTo, byFirst, fromFirst, linked, after, outs int
	for i := range all {
		if found[i] {
			continue
		}
		lost++
		g := all[i].group
		if g < 0 {
			single0++
			continue
		}
		outs += out[i]
		if int32(i) > first[g] {
			after++
		}
		if len(in[i]) > 0 {
			linked++
			if *each {
				fmt.Printf("row %d: has links, all from lost rows: %v\n", i, keys(in[i]))
			}
			continue
		}
		l := last[i]
		when := fmt.Sprintf("by the insert of row %d", l.during)
		if l.during == int32(i) {
			own++
			when = "by its own insert, so it never had one"
		}
		why := "the list was full of nearer rows"
		if l.by >= 0 {
			closerTo++
			why = fmt.Sprintf("row %d, which it kept, is closer to it", l.by)
			if l.by == first[g] {
				byFirst++
			}
		} else {
			full++
		}
		if l.from == first[g] {
			fromFirst++
		}
		if *each {
			fmt.Printf("row %d: links to %d rows; the last link to it, from row %d%s, went %s: %s\n", i, out[i], l.from, map[bool]string{true: " (the first of the group)"}[l.from == first[g]], when, why)
		}
	}
	fmt.Printf("%d rows, %d groups of %d, M %d: %d lost, %d of them in no group\n", len(all), *groups, *size, *m, lost, single0)
	fmt.Printf("of the lost rows of groups: %d were inserted after the row that the group is moved from; they link to %.1f rows on average\n", after, float64(outs)/math.Max(1, float64(lost-single0)))
	fmt.Printf("%d have links, all from lost rows; of the others the last link was refused or removed\n", linked)
	fmt.Printf("  by their own insert: %d, by a later one: %d\n", own, full+closerTo-own)
	fmt.Printf("  since the list was full of nearer rows: %d, since a kept row is closer: %d (the group's first row: %d)\n", full, closerTo, byFirst)
	fmt.Printf("  from the group's first row: %d\n", fromFirst)
	if *each {
		fmt.Printf("the group's first row is row %d\n", first[0])
	}
}

func keys(m map[int32]bool) (k []int32) {
	for i := range m {
		k = append(k, i)
	}
	slices.Sort(k)
	return k
}
