// Command versions writes stores and indexes with one version of vecindex, and reads
// them with another (versions.sh).
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

const n, dim = 2000, 32

var (
	config = hnsw.Config{M: 16, EfConstruction: 100, Seed: 1, Metric: hnsw.L2}
	rows   = func() []float32 {
		r := rand.New(rand.NewPCG(1, 1))
		v := make([]float32, n*dim)
		for i := range v {
			v[i] = r.Float32() - 0.5
		}
		return v
	}()
)

func row(i int) []float32 { return rows[i*dim:][:dim] }

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// write makes a store and the files of an Index and a Mutable in dir, whose names begin
// with kind.
func write(dir, kind string, cfg hnsw.Config, open func(string, int, hnsw.Metric) (*store.Store, error)) {
	s := must(open(dir+"/"+kind+"-store", dim, hnsw.L2))
	docs := make([]store.Doc, n)
	for i := range docs {
		docs[i] = store.Doc{ID: fmt.Sprint(i), Vector: row(i)}
	}
	// All documents are in save, and those after that in a log.
	err := errors.Join(s.Put(docs[:n-10]...), s.Close())
	s = must(open(dir+"/"+kind+"-store", dim, hnsw.L2))
	for _, d := range docs[n-10:] {
		err = errors.Join(err, s.Put(d))
	}
	if err != nil {
		panic(err)
	}
	x := must(hnsw.Build(rows, dim, cfg))
	m := must(hnsw.NewMutableFrom(x, n, cfg))
	var index, mutable bytes.Buffer
	must(x.WriteAligned(&index))
	must(m.WriteTo(&mutable))
	must(0, errors.Join(os.WriteFile(dir+"/"+kind+"-index", index.Bytes(), 0o644), os.WriteFile(dir+"/"+kind+"-mutable", mutable.Bytes(), 0o644)))
}

// read opens what is in dir as this version does with float32, and says what it finds.
func read(dir string) {
	say := func(what string, found int, err error) {
		if err != nil {
			fmt.Printf("\t%s: %s\n", what, strings.ReplaceAll(err.Error(), dir, "DIR"))
		} else {
			fmt.Printf("\t%s: %d of %d rows are there and find themselves\n", what, found, n)
		}
	}
	for _, kind := range []string{"float32", "bytes"} {
		if _, err := os.Stat(dir + "/" + kind + "-store"); err != nil {
			continue
		}
		found := 0
		s, err := store.Open(dir+"/"+kind+"-store", dim, hnsw.L2)
		if err == nil {
			for i := range n {
				d, _ := s.Get(fmt.Sprint(i))
				if hits := must(s.Search(row(i), 1, nil)); slices.Equal(d.Vector, row(i)) && hits[0].ID == d.ID {
					found++
				}
			}
			s.Close()
		}
		say(kind+" store by Open", found, err)
		found = 0
		x, err := hnsw.View(must(os.ReadFile(dir+"/"+kind+"-index")), rows, dim)
		for i := 0; err == nil && i < n; i++ {
			if x.Search(row(i), 1, 100, nil)[0].ID == int32(i) {
				found++
			}
		}
		say(kind+" Index by View", found, err)
		found = 0
		m, err := hnsw.ReadMutable(bytes.NewReader(must(os.ReadFile(dir+"/"+kind+"-mutable"))), 1)
		for i := 0; err == nil && i < n; i++ {
			if m.Search(row(i), 1, 100, nil)[0].ID == int32(i) {
				found++
			}
		}
		say(kind+" Mutable by ReadMutable", found, err)
	}
}

func main() {
	if os.Args[1] == "read" {
		read(os.Args[2])
		return
	}
	write(os.Args[2], "float32", config, store.Open)
	writeBytes(os.Args[2])
}
