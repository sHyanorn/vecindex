// Command files saves indexes amid repairs, or opens and changes those of another
// version: files write DIR, files read DIR or files back DIR.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

const n, dim = 3000, 16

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

func open(name string) *hnsw.Mutable {
	b, err := os.ReadFile(name)
	check(err)
	m, err := hnsw.ReadMutable(bytes.NewReader(b), 4)
	if err != nil {
		panic(name + ": " + err.Error())
	}
	check(m.Check())
	return m
}

func main() {
	dir := os.Args[2]
	if os.Args[1] == "write" {
		// A repair takes the 100 deletes after the one by which a tenth of the nodes is deleted.
		for seed := range uint64(20) {
			m, err := hnsw.NewMutable(dim, n+500, hnsw.Config{M: 8, EfConstruction: 60, Seed: seed, Workers: 4})
			check(err)
			for l := range int32(n) {
				check(m.Insert(l, row(l)))
			}
			for k, i := range rand.New(rand.NewPCG(seed, 2)).Perm(n)[:n/7] {
				check(errors.Join(m.Delete(int32(i)), m.Insert(int32(n+k), row(int32(n+k)))))
				if k%8 == 3 && m.Deleted() > 0 {
					check(m.Check())
					save(m, filepath.Join(dir, fmt.Sprintf("%02d-%03d", seed, k)))
				}
			}
		}
		return
	}
	names, err := filepath.Glob(filepath.Join(dir, "*[0-9]"))
	check(err)
	rows, missed := 0, 0
	for _, name := range names {
		if os.Args[1] == "back" {
			name += ".back"
		}
		m := open(name)
		if m.Len() != n {
			panic(fmt.Sprintf("%s: %d rows", name, m.Len()))
		}
		labels := m.Labels()
		for _, l := range labels[:300] {
			rows++
			if !slices.ContainsFunc(m.Search(row(l), 10, 100, nil), func(h vec.Hit) bool { return h.ID == l }) {
				missed++
			}
		}
		if os.Args[1] == "read" {
			for _, l := range labels[:400] {
				check(errors.Join(m.Delete(l), m.Insert(l+100000, row(l+100000))))
			}
			m.Repair()
			check(m.Check())
			save(m, name+".back")
		}
	}
	fmt.Printf("%d files opened and right, and %d of %d searches miss the row that they are for\n", len(names), missed, rows)
}
