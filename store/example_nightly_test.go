package store_test

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

const values = 2 // of a vector

// build makes the store of a night. The directory gets its name once the store is
// whole, so a service does not find one that is still being filled.
func build(dir string, docs []store.Doc) error {
	making := dir + ".making"
	if err := os.RemoveAll(making); err != nil { // of a run that was stopped
		return err
	}
	s, err := store.Open(making, values, hnsw.Cosine)
	if err != nil {
		return err
	}
	for part := range slices.Chunk(docs, 1000) {
		if err := s.Put(part...); err != nil {
			return errors.Join(err, s.Close())
		}
	}
	if err := s.Close(); err != nil {
		return err
	}
	return os.Rename(making, dir)
}

// service answers from the store of the last night.
type service struct{ now atomic.Pointer[store.Store] }

// swap makes the service answer from the store in dir. The searches under way end in
// the old store, whose Close waits for them. If dir cannot be opened the old one
// stays. One goroutine calls swap.
func (v *service) swap(dir string) error {
	s, err := store.Open(dir, values, hnsw.Cosine)
	if err != nil {
		return err
	}
	if old := v.now.Swap(s); old != nil {
		return old.Close()
	}
	return nil
}

func (v *service) search(q []float32, k int, where map[string]string) ([]store.Hit, error) {
	for {
		s := v.now.Load()
		hits, err := s.Search(q, k, where)
		if errors.Is(err, os.ErrClosed) && s != v.now.Load() {
			continue // swap closed s before the search began
		}
		return hits, err
	}
}

// One program builds a store each night, and a service that goes on answering takes it
// in place of the old one. While it opens the new one both are in memory.
func Example_nightly() {
	root, err := os.MkdirTemp("", "nightly")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(root)
	var v service
	for night, text := range map[string]string{"night-2026-12-30": "old", "night-2026-12-31": "new"} {
		if err := build(filepath.Join(root, night), []store.Doc{{ID: "a", Text: text, Vector: []float32{1, 2}}}); err != nil {
			log.Fatal(err)
		}
	}

	// The service does this when it starts and then each minute.
	nights, err := filepath.Glob(filepath.Join(root, "night-????-??-??")) // in order
	if err != nil {
		log.Fatal(err)
	}
	for _, dir := range nights { // a service takes the last, if it is another than before
		if err := v.swap(dir); err != nil {
			log.Fatal(err)
		}
		hits, err := v.search([]float32{1, 2}, 1, nil)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(hits[0].Text)
	}
	if err := v.now.Load().Close(); err != nil {
		log.Fatal(err)
	}
	// Output:
	// old
	// new
}
