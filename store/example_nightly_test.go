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
type service struct {
	now atomic.Pointer[store.Store]
	dir string // of now; only update takes it
}

// update makes the service answer from the last night in root, if that is another than
// before. The searches under way end in the old store, whose Close waits for them. With
// an error the service goes on as it was. One goroutine calls update.
func (v *service) update(root string) error {
	nights, err := filepath.Glob(filepath.Join(root, "night-????-??-??")) // in order
	if err != nil {
		return err
	}
	if len(nights) == 0 {
		return fmt.Errorf("no night in %s", root)
	}
	dir := nights[len(nights)-1]
	if dir == v.dir {
		return nil
	}
	s, err := store.Open(dir, values, hnsw.Cosine)
	if err != nil {
		return err
	}
	if s.Len() == 0 { // Open makes a store where there is none
		return errors.Join(fmt.Errorf("no documents in %s", dir), s.Close())
	}
	old := v.now.Swap(s)
	v.dir = dir
	if old != nil {
		if err := old.Close(); err != nil {
			log.Print(err) // no error of update, since the new store answers already
		}
	}
	return nil
}

// search needs an update that went well before it. Get, Len and All need such a loop
// too, but a closed store gives them no error: Get finds no document, Len is 0 and All
// yields nothing. So they go again whenever v.now is another store after the call.
func (v *service) search(q []float32, k int, where map[string]string) ([]store.Hit, error) {
	for {
		s := v.now.Load()
		hits, err := s.Search(q, k, where)
		if errors.Is(err, os.ErrClosed) && s != v.now.Load() {
			continue // update closed s before the search began
		}
		return hits, err
	}
}

// One program builds a store each night, and a service that goes on answering takes it
// in place of the old one. While it opens the new one both are in memory. The old
// directories stay until you remove them.
func Example_nightly() {
	root, err := os.MkdirTemp("", "nightly")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(root)
	night := func(date, text string) { // the other program
		if err := build(filepath.Join(root, "night-"+date), []store.Doc{{ID: "a", Text: text, Vector: []float32{1, 2}}}); err != nil {
			log.Fatal(err)
		}
	}

	night("2026-12-30", "old")
	var v service
	if err := v.update(root); err != nil { // the service starts
		log.Fatal(err)
	}
	for minute := range 2 { // in a service: for range time.Tick(time.Minute)
		if minute == 1 {
			night("2026-12-31", "new")
		}
		if err := v.update(root); err != nil {
			log.Print(err) // the store of before goes on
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
