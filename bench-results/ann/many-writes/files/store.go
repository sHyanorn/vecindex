package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

func init() {
	stores = func(what, dir string) {
		if _, err := os.Stat(dir); what != "write" && err != nil {
			return // of a version without stores
		}
		s, err := store.Open(dir, dim, hnsw.Cosine)
		check(err)
		from := map[string]int32{"write": 0, "read": 3 * n, "back": 4 * n}[what]
		missed := 0
		for w := max(0, from-n); w < from; w++ {
			d, ok := s.Get(fmt.Sprint(w % n))
			if !ok || !slices.Equal(d.Vector, row(w)) {
				panic(fmt.Sprintf("document %d is not that of write %d", w%n, w))
			}
			hits, err := s.Search(row(w), 1, nil)
			check(err)
			if hits[0].ID != d.ID {
				missed++
			}
		}
		if what != "write" {
			fmt.Printf("a store: %d documents, each as written, %d not found\n", s.Len(), missed)
		}
		if what != "back" {
			var docs []store.Doc
			for w := from; w < map[string]int32{"write": 3 * n, "read": 4 * n}[what]; w++ {
				if docs = append(docs, store.Doc{ID: fmt.Sprint(w % n), Vector: row(w)}); len(docs) == 100 {
					check(s.Put(docs...))
					docs = nil
				}
			}
		}
		check(s.Close())
	}
}
