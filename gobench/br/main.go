// br: what vecindex does when it is misused. br writer dir | check dir confirmed | odd
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	. "gobench/common"
)

const dim = 32

func vecOf(id, version int) []float32 {
	r := rand.New(rand.NewPCG(uint64(version), uint64(id)))
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64())
	}
	return v
}
func doc(id, version int) store.Doc {
	return store.Doc{ID: strconv.Itoa(id), Text: strconv.Itoa(version), Fields: map[string]string{"m": strconv.Itoa(id % 7)}, Vector: vecOf(id, version)}
}

// op k of the writer: a pure function of k, so that the checker can make the same model.
func op(k int) (put []store.Doc, del []string) {
	r := rand.New(rand.NewPCG(99, uint64(k)))
	switch x := r.IntN(10); {
	case x < 2:
		for range 3 {
			del = append(del, strconv.Itoa(r.IntN(6000)))
		}
	case x < 4:
		a := r.IntN(6000)
		for i := range 300 {
			put = append(put, doc((a+i)%6000, k))
		}
	default:
		put = append(put, doc(r.IntN(6000), k))
	}
	return
}

func main() {
	switch os.Args[1] {
	case "writer": // prints k once op k is confirmed
		s := Must(store.Open(os.Args[2], dim, hnsw.Cosine))
		for k := Must(strconv.Atoi(os.Args[3])); ; k++ {
			p, d := op(k)
			if d != nil {
				Check(s.Delete(d...))
			} else {
				Check(s.Put(p...))
			}
			os.Stdout.WriteString(strconv.Itoa(k) + "\n")
		}
	case "check": // the store must be the model after op last, or after last+1
		last := Must(strconv.Atoi(os.Args[3]))
		s := Must(store.Open(os.Args[2], dim, hnsw.Cosine))
		ok := -1
		for _, n := range []int{last, last + 1} {
			model := map[string]string{}
			for k := 0; k <= n; k++ {
				p, d := op(k)
				for _, x := range p {
					model[x.ID] = x.Text
				}
				for _, x := range d {
					delete(model, x)
				}
			}
			same := len(model) == s.Len()
			for id, v := range model {
				d, found := s.Get(id)
				if same = same && found && d.Text == v; !same {
					break
				}
				i, w := Must(strconv.Atoi(id)), Must(strconv.Atoi(v))
				for j, x := range vecOf(i, w) {
					same = same && d.Vector[j] == x
				}
			}
			if same {
				ok = n
				// each document is found by its own vector with a filter that leaves few
				miss := 0
				c := 0
				for id, v := range model {
					if c++; c > 300 {
						break
					}
					i, w := Must(strconv.Atoi(id)), Must(strconv.Atoi(v))
					h := Must(s.Search(vecOf(i, w), 1, map[string]string{"m": strconv.Itoa(i % 7)}))
					if len(h) == 0 || h[0].ID != id {
						miss++
					}
				}
				if miss > 0 {
					fmt.Println("MISSED", miss)
				}
				break
			}
		}
		if ok < 0 {
			fmt.Println("LOST: neither", last, "nor", last+1, "len", s.Len())
			os.Exit(1)
		}
		fmt.Println(ok)
		Check(s.Close())
	case "odd":
		dir := Must(os.MkdirTemp(os.Getenv("S")+"/work", "odd"))
		defer os.RemoveAll(dir)
		say := func(what string, err any) { fmt.Printf("%-34s %v\n", what, err) }
		s := Must(store.Open(dir+"/a", 3, hnsw.Cosine))
		nan := float32(math.NaN())
		say("Put NaN", s.Put(store.Doc{ID: "a", Vector: []float32{1, nan, 2}}))
		say("Put 2 of 3 values", s.Put(store.Doc{ID: "a", Vector: []float32{1, 2}}))
		say("Put zeros", s.Put(store.Doc{ID: "a", Vector: []float32{0, 0, 0}}))
		say("Put no vector", s.Put(store.Doc{ID: "a"}))
		say("Put no ID", s.Put(store.Doc{Vector: []float32{1, 2, 3}}))
		say("Put an ID twice in one call", s.Put(store.Doc{ID: "a", Vector: []float32{1, 2, 3}}, store.Doc{ID: "a", Vector: []float32{1, 2, 3}}))
		say("Put an ID twice, two calls", []any{s.Put(store.Doc{ID: "a", Text: "1", Vector: []float32{1, 2, 3}}), s.Put(store.Doc{ID: "a", Text: "2", Vector: []float32{1, 2, 3}}), s.Len()})
		_, err := s.Search([]float32{1, nan, 2}, 1, nil)
		say("Search NaN", err)
		_, err = s.Search([]float32{1, 2}, 1, nil)
		say("Search 2 of 3 values", err)
		_, err = s.Search([]float32{1, 2, 3}, 0, nil)
		say("Search k 0", err)
		h, err := s.Search([]float32{1, 2, 3}, 5, map[string]string{"typo": "x"})
		say("Search by a field nobody has", []any{h, err})
		_, err = store.Open(dir+"/a", 3, hnsw.Cosine)
		say("Open twice in one process", err)
		Check(s.Close())
		_, err = store.Open(dir+"/a", 4, hnsw.Cosine)
		say("Open with another dim", err)
		_, err = store.Open(dir+"/a", 3, hnsw.L2)
		say("Open with another metric", err)
		_, err = store.OpenBytes(dir+"/a", 3, hnsw.Cosine)
		say("OpenBytes of a float32 store", err)
		_, err = hnsw.Build([]float32{1, nan}, 2, hnsw.Config{M: 16, EfConstruction: 200})
		say("hnsw.Build NaN", err)
		_, err = hnsw.Build([]float32{1, 2}, 2, hnsw.Config{})
		say("hnsw.Build with the zero Config", err)
		m := Must(hnsw.NewMutable(2, 2, hnsw.Config{M: 16, EfConstruction: 200}))
		say("Insert a label twice", []any{m.Insert(1, []float32{1, 2}), m.Insert(1, []float32{1, 2})})
		say("Insert 1 of 2 values", m.Insert(2, []float32{1}))
		Check(m.Insert(2, []float32{3, 4}))
		say("Insert into a full index", m.Insert(3, []float32{1, 9}))
		say("Delete an unknown label", m.Delete(77))
	case "full": // a store on a small disk
		s := Must(store.Open(os.Args[2], dim, hnsw.Cosine))
		k := 0
		var err error
		for ; err == nil; k++ {
			d := doc(k, k)
			d.Text = string(make([]byte, 2000))
			err = s.Put(d)
		}
		fmt.Println("after", k-1, "documents:", err)
		_, serr := s.Search(vecOf(1, 1), 1, nil)
		fmt.Println("search:", serr, "len", s.Len())
		fmt.Println("close:", s.Close())
		s2, err := store.Open(os.Args[2], dim, hnsw.Cosine)
		if err != nil {
			fmt.Println("reopen:", err)
			return
		}
		fmt.Println("reopened with", s2.Len())
		fmt.Println("close:", s2.Close())
	}
}
