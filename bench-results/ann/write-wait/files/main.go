// Command files saves indexes and a store amid repairs, or opens and changes those of
// another version: files write DIR, files read DIR or files back DIR.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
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

// put replaces the documents of write number from up to to, one in each Put, or all of
// the store's at once. Write w is of document w%docs.
func put(s *store.Store, from, to int) {
	var all []store.Doc
	for w := from; w < to; w++ {
		all = append(all, store.Doc{ID: fmt.Sprint(w % docs), Vector: row(int32(w))})
		if to-from < docs || len(all) == docs {
			check(s.Put(all...))
			all = nil
		}
	}
}

// sure opens the store in dir and looks at each document as it is after so many writes.
func sure(dir string, writes int) *store.Store {
	s, err := store.Open(dir, dim, hnsw.L2)
	check(err)
	for w := writes - docs; w < writes; w++ {
		if d, ok := s.Get(fmt.Sprint(w % docs)); !ok || !slices.Equal(d.Vector, row(int32(w))) {
			panic(fmt.Sprintf("%s: document %d is not that of write %d", dir, w%docs, w))
		}
	}
	missed := 0
	for w := writes - 1000; w < writes; w++ {
		hits, err := s.Search(row(int32(w)), 1, nil)
		check(err)
		if hits[0].Score != 0 {
			missed++
		}
	}
	fmt.Printf("a store of %d documents opened and right, and %d of 1000 searches miss the document that they are for\n", s.Len(), missed)
	return s
}

// A repair of 20,000 documents begins with each 2,222 replaced and takes some 850 more,
// and a save begins after each 2,000. So the eighth one falls amid the seventh repair.
const docs, replaced = 20000, 16100

func main() {
	dir := os.Args[2]
	switch os.Args[1] {
	case "write":
		s, err := store.Open(filepath.Join(dir, "store"), dim, hnsw.L2)
		check(err)
		put(s, 0, docs)
		put(s, docs, docs+replaced)
		time.Sleep(time.Second) // for the save; then the process ends as by a kill
	case "read":
		s := sure(filepath.Join(dir, "store"), docs+replaced)
		put(s, docs+replaced, docs+replaced+3000)
		check(s.Close())
	case "back":
		check(sure(filepath.Join(dir, "store"), docs+replaced+3000).Close())
	}
	if os.Args[1] == "write" {
		// A repair takes the 100 deletes after the one by which a tenth of the nodes is deleted.
		for seed := range uint64(20) {
			m, err := hnsw.NewMutable(dim, n+500, hnsw.Config{M: 8, EfConstruction: 60, Metric: hnsw.L2, Seed: seed, Workers: 4})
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
	for i, name := range names {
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
			if i%2 == 0 { // the other half is saved with rows deleted
				m.Repair()
			}
			check(m.Check())
			save(m, name+".back")
		}
	}
	fmt.Printf("%d files opened and right, and %d of %d searches miss the row that they are for\n", len(names), missed, rows)
}
