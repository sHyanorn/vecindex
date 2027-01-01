// Command files saves indexes after many deletes and inserts, at rest and amid a repair, or
// opens and changes those of another version: files write DIR, files read DIR, files back DIR.
// store.go does the same with a store, for the versions that have one.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const n, dim = 5000, 16

var stores = func(what, dir string) {}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func row(l int32) []float32 {
	r := rand.New(rand.NewPCG(uint64(l), 1))
	v := make([]float32, dim)
	for i := range v {
		v[i] = float32(r.NormFloat64())
	}
	return v
}

func save(m *hnsw.Mutable, name string) {
	var b bytes.Buffer
	_, err := m.WriteTo(&b)
	check(errors.Join(err, os.WriteFile(name, b.Bytes(), 0o600)))
}

// found takes what Search returns, which is hits alone before 0.16.0.
func found(r ...any) []vec.Hit { return r[0].([]vec.Hit) }

// replace gives the rows from label first on, k of them, the labels from n later on.
func replace(m *hnsw.Mutable, first, k int32) {
	for l := first; l < first+k; l++ {
		check(errors.Join(m.Delete(l), m.Insert(l+n, row(l+n))))
	}
}

func main() {
	what, dir := os.Args[1], os.Args[2]
	for _, metric := range []hnsw.Metric{hnsw.InnerProduct, hnsw.L2, hnsw.Cosine} {
		for _, when := range []string{"at rest", "amid a repair"} {
			name := filepath.Join(dir, fmt.Sprintf("%d %s", metric, when))
			if what == "write" {
				m, err := hnsw.NewMutable(dim, n+n/4, hnsw.Config{M: 8, EfConstruction: 100, Metric: metric, Seed: 1, Workers: 4})
				check(err)
				for l := range int32(n) {
					check(m.Insert(l, row(l)))
				}
				replace(m, 0, 4*n)
				if when == "at rest" {
					m.Repair()
				} else {
					replace(m, 4*n, 20)
				}
				save(m, name)
				continue
			}
			if what == "back" {
				name += ".back"
			}
			b, err := os.ReadFile(name)
			check(err)
			m, err := hnsw.ReadMutable(bytes.NewReader(b), 4)
			check(err)
			check(m.Check())
			if m.Len() != n {
				panic(fmt.Sprintf("%s: %d rows", name, m.Len()))
			}
			missed, labels := 0, m.Labels()
			for _, l := range labels {
				if h := found(m.Search(row(l), 1, 100, nil)); metric != hnsw.InnerProduct && h[0].ID != l {
					missed++
				}
			}
			fmt.Printf("metric %d, %s: %d rows, %d deleted, %d not found at ef 100\n", metric, when, m.Len(), m.Deleted(), missed)
			if what == "read" {
				replace(m, labels[0], n/2)
				m.Repair()
				check(m.Check())
				save(m, name+".back")
			}
		}
	}
	stores(what, filepath.Join(dir, "store"))
}
