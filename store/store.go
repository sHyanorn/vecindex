// Package store keeps documents on disk and finds those whose vectors are
// nearest to a query, all of them or those with given fields:
//
//	s, err := store.Open("data", 384, hnsw.Cosine)
//	...
//	defer s.Close()
//	err = s.Put(store.Doc{ID: "faq-12", Text: text, Fields: map[string]string{"customer": "a"}, Vector: v})
//	hits, err := s.Search(q, 10, map[string]string{"customer": "a"})
//
// The caller makes the vectors, those of the documents and of the queries
// with the same model.
//
// A write that returned nil is there after the process is killed at any
// moment, and one that did not is there whole or not at all. The store saves
// itself in the background.
//
// Texts and vectors are held in memory: with 100,000 documents of 384 values
// and up to 500 characters a process in use has 700 to 780 MB, 320 MB of them
// for the documents and the index. OpenBytes holds the vectors in less. A
// directory belongs to one process at a time.
//
// To back a directory up, copy it and open the copy once. If a file was gone
// before it could be copied, or Open refuses the copy, as happens when a save
// ends meanwhile, copy again. Restore the copy into an empty directory: Open may
// refuse one laid over other files.
package store

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// Doc is a document. The store copies its fields and its vector.
type Doc struct {
	ID     string            // not empty
	Text   string            // may be empty
	Fields map[string]string // what Search and All filter by
	Vector []float32         // finite values, and by hnsw.Cosine not all zero
}

// Hit is a document that a search found. By hnsw.Cosine its Score is the
// cosine with the query, by hnsw.InnerProduct the inner product, and by
// hnsw.L2 minus the squared distance: a higher one is always better.
type Hit struct {
	ID     string
	Text   string
	Fields map[string]string
	Score  float64
}

// Store holds the documents of a directory. Its methods may be called from any
// number of goroutines at once.
type Store struct {
	dir    string   // for messages only: it may come to name another directory
	root   *os.Root // the directory, through which each file is reached
	dim    int
	metric hnsw.Metric
	bytes  bool // the index has its vectors in one byte a value
	index  *hnsw.Mutable
	ef     atomic.Int64
	hidden atomic.Pointer[map[int32]bool] // the labels in the index that searches leave out: not yet in the maps, or no longer
	lock   io.Closer

	wmu     sync.Mutex // held by a write, and guards these
	log     *os.File   // where writes go
	head    head       // of log
	end     span       // of log, up to the last write
	logged  int        // writes since the last save began
	next    int32      // the next label to try
	err     error      // why no more writes are taken
	saving  bool
	saved   *sync.Cond // on wmu, when saving ends
	saveErr error      // of the last save

	// gate is read-held by a whole search, and held while a document that a
	// search may have found is taken out. It is taken before mu.
	gate sync.RWMutex
	// mu guards the maps. They are nil once the store is closed.
	mu     sync.RWMutex
	ids    map[string]*entry
	labels map[int32]*entry
	lists  map[field][]int32 // increasing labels
}

// entry is a document without its vector, which the index has under label. It
// never changes.
type entry struct {
	Doc
	label int32
}

// field is what the documents of a list have in common. The zero field is that
// of the list of all documents.
type field struct {
	name, value string
	set         bool
}

func fields(m map[string]string) []field {
	var fs []field
	for name, value := range m {
		fs = append(fs, field{name, value, true})
	}
	return fs
}

const (
	links   = 16  // hnsw.Config.M
	putRows = 128 // documents that go into the index at once, a round of hnsw's InsertAll
)

var saveEvery = 1000 // writes at least, fewer in tests

var errClosed = fmt.Errorf("store: %w", os.ErrClosed)

// Open opens the store in dir and makes it if there is none. It takes vectors
// of dim values and ranks them by metric: hnsw.Cosine for the embeddings of
// most text models. It is an error if dir is empty, if the store has another
// dim or metric, if it is open already, in this process or another, if a file
// is damaged, if save, the log after it or a log between two others is missing,
// and if a log does not follow the file before it. There is more than one log
// while a save runs, after a kill amid it and after a save that failed. If the
// newest of them is missing, Open does not notice, and the writes in it are gone.
//
// The store keeps to this directory if it is moved, or if dir is relative and
// the process changes its own.
//
// After a Close Open takes 1 s for 100,000 documents of 384 values. After a
// kill it also inserts the documents written since the last save again, each in
// 0.4 to 1.2 ms there, and those of a large Put on all cores. That is up to 1,000 of them, or a tenth of the store if
// that is more, and still more after a larger Put or a save that failed.
func Open(dir string, dim int, metric hnsw.Metric) (*Store, error) {
	return openStore(dir, dim, metric, false)
}

// OpenBytes is Open for a store that keeps its vectors in one byte a value (hnsw.Config.Bytes).
// Measure on your own vectors first. With most it finds a little less, and with some
// much less, such as those of OpenAI's ada-002 and of CLIP. A process with 200,000
// documents of 768 values and no texts has 504 MB in use, where it is 1,518 MB with Open.
//
// Get and All return the values that the bytes stand for, the same from the Put on, and
// the scores are those of these. If you need your vectors again, keep them elsewhere. A
// store is of one kind for good: Open and OpenBytes each refuse the other's.
func OpenBytes(dir string, dim int, metric hnsw.Metric) (*Store, error) {
	return openStore(dir, dim, metric, true)
}

func openStore(dir string, dim int, metric hnsw.Metric, bytes bool) (*Store, error) {
	if dim < 1 || metric > hnsw.Cosine {
		return nil, fmt.Errorf("store: opened for %d values by metric %d", dim, metric)
	}
	if dir == "" { // to filepath.Abs the working directory
		return nil, errors.New("store: opened with an empty path")
	}
	dir, err := filepath.Abs(dir)
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	lock, err := openLock(root)
	if err != nil {
		root.Close()
		return nil, fmt.Errorf("store: %s cannot be locked; is it open already, in this process or another? Its file lock stays when it is closed, and deleting that does not help: %w", dir, err)
	}
	s := &Store{dir: dir, root: root, dim: dim, metric: metric, bytes: bytes, lock: lock,
		ids: map[string]*entry{}, labels: map[int32]*entry{}, lists: map[field][]int32{}}
	s.saved = sync.NewCond(&s.wmu)
	s.ef.Store(200)
	if err := s.load(); err != nil {
		s.log.Close()
		lock.Close()
		root.Close()
		return nil, fmt.Errorf("store: %w", err)
	}
	return s, nil
}

// Close waits for a save under way, makes one if more than a hundredth of the
// documents were written since the last, and closes the files. It returns the
// error of the last save, if that failed: the log has the writes all the same.
// A closed store takes no writes or searches and holds no documents. Closing
// it again does nothing.
func (s *Store) Close() error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if s.err == errClosed {
		return nil
	}
	ok := s.err == nil
	s.err = errClosed
	for s.saving {
		s.saved.Wait()
	}
	if ok && s.logged > len(s.ids)/100 {
		s.save()
	}
	for s.saving {
		s.saved.Wait()
	}
	s.gate.Lock()
	defer s.gate.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids, s.labels, s.lists = nil, nil, nil
	return errors.Join(s.saveErr, s.log.Close(), s.lock.Close(), s.root.Close())
}

// Put writes documents, each in place of the one with its ID, if there is one.
// They are on the disk when it returns, after one sync for all of them. An
// error that names a document means that none was written: an empty ID or one
// given twice, or a vector that the store does not take. Searches find up
// to 128 of the documents at a time, and of a document either the old one or the
// new one. A document is replaced as a whole: with a new text goes the vector of
// that text. A Put of many documents works on all cores. It holds a copy of
// all of them in memory and other writes wait for it, so put a few thousand at a
// time.
//
// If the disk or a quota is full, errors.Is finds syscall.ENOSPC in the error,
// on Windows too. Nothing was written then, and the store takes writes again
// once there is space. After another error of the disk it takes none until the
// directory is opened again.
func (s *Store) Put(docs ...Doc) error {
	seen := make(map[string]bool, len(docs))
	for i, d := range docs {
		if d.ID == "" {
			return fmt.Errorf("store: document %d of the Put has no ID", i)
		}
		if seen[d.ID] {
			return fmt.Errorf("store: document %q is twice in one Put", d.ID)
		}
		seen[d.ID] = true
		if err := s.check(d.Vector); err != nil {
			return fmt.Errorf("store: document %q: %w", d.ID, err)
		}
	}
	return s.write(record{Docs: docs})
}

// Delete removes the documents with these IDs, with one sync. An ID that the
// store does not have is no error.
func (s *Store) Delete(ids ...string) error {
	return s.write(record{Deleted: ids})
}

// Get returns a copy of a document, and false if the store does not have it.
func (s *Store) Get(id string) (Doc, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e := s.ids[id]
	if e == nil {
		return Doc{}, false
	}
	d := e.Doc
	d.Fields = maps.Clone(d.Fields)
	d.Vector, _ = s.index.Vector(e.label) // a label in the maps is in the index
	return d, true
}

// Search returns the k documents whose vectors are nearest to q, best first,
// of those that have every field of where with the same value. A document
// without the field does not match "". If where is nil or empty, all documents
// count: a service that keeps several customers' documents must not forget it.
//
// The result is exact while few documents match, up to about 18,000 of 100,000
// at the default ef, and in a store of up to 3,200 documents. Above that a
// search can miss some of the nearest (SetEf). With OpenBytes it is exact by the
// scores of the bytes, and can miss some of the nearest by the vectors that were put,
// however few the documents are. It returns fewer than k hits if
// fewer documents match.
//
// It returns an error that errors.Is finds to be os.ErrClosed once the store is
// closed. Every other error is the fault of who made the search: k below 1, or a
// query of another length than the store's vectors, with a NaN or an infinite
// value, longer than 1e18, or by Cosine of zeros.
func (s *Store) Search(q []float32, k int, where map[string]string) ([]Hit, error) {
	if k < 1 {
		return nil, fmt.Errorf("store: a search for %d documents", k)
	}
	s.gate.RLock()
	defer s.gate.RUnlock()
	s.mu.RLock()
	open, allowed := s.ids != nil, s.matching(where)
	s.mu.RUnlock()
	if !open {
		return nil, errClosed
	}
	ef := max(int(s.ef.Load()), k)
	var found []vec.Hit
	var err error
	if len(where) == 0 && len(allowed)/links > ef { // or SearchFiltered would score all
		found, err = s.index.Search(q, k, ef, func(label int32) bool {
			h := s.hidden.Load()
			return h != nil && (*h)[label]
		})
	} else {
		found, err = s.index.SearchFiltered(q, k, ef, allowed)
	}
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	hits := make([]Hit, len(found))
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i, h := range found {
		d := s.labels[h.ID].Doc
		hits[i] = Hit{d.ID, d.Text, maps.Clone(d.Fields), h.Score}
	}
	return hits, nil
}

// All yields a copy of each document that matches where, as Search takes it,
// in no particular order. It takes the IDs when the loop begins and reads each
// document when it comes to it, so the loop may write to the store. A document
// that is gone by then, or no longer matches, is left out.
//
// To count the documents of a customer and to delete them with one sync:
//
//	var ids []string
//	for d := range s.All(map[string]string{"customer": "a"}) {
//		ids = append(ids, d.ID)
//	}
//	fmt.Println(len(ids))
//	err := s.Delete(ids...)
func (s *Store) All(where map[string]string) iter.Seq[Doc] {
	return func(yield func(Doc) bool) {
		s.mu.RLock()
		var ids []string
		for _, label := range s.matching(where) {
			ids = append(ids, s.labels[label].ID)
		}
		s.mu.RUnlock()
		for _, id := range ids {
			d, ok := s.Get(id)
			for name, value := range where {
				v, has := d.Fields[name]
				ok = ok && has && v == value
			}
			if ok && !yield(d) {
				return
			}
		}
	}
}

// Len returns the number of documents.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.ids)
}

// SetEf sets how many candidates a search keeps, 200 unless set. An ef below 1
// stands for these 200. A larger ef finds more of the nearest documents and
// takes longer. The store does not save it.
func (s *Store) SetEf(ef int) {
	if ef < 1 {
		ef = 200
	}
	s.ef.Store(int64(ef))
}

// matching returns the labels of the documents that match where, in increasing
// order. The caller holds mu, and does not change them.
func (s *Store) matching(where map[string]string) []int32 {
	if len(where) == 0 {
		return s.lists[field{}]
	}
	var lists [][]int32
	for _, f := range fields(where) {
		lists = append(lists, s.lists[f])
	}
	slices.SortFunc(lists, func(a, b []int32) int { return len(a) - len(b) })
	both := lists[0]
	for _, list := range lists[1:] {
		a, i := both, 0
		both = nil
		for _, label := range a {
			for i < len(list) && list[i] < label {
				i++
			}
			if i < len(list) && list[i] == label {
				both = append(both, label)
			}
		}
	}
	return both
}

// check returns an error for a vector whose scores could be wrong or NaN.
func (s *Store) check(v []float32) error {
	if len(v) != s.dim {
		return fmt.Errorf("a vector of %d values, the store takes %d", len(v), s.dim)
	}
	n := math.Sqrt(vec.Dot(v, v))
	if !(n <= 1e18) {
		return errors.New("a vector with a NaN, an infinite value or a length above 1e18")
	}
	if s.metric == hnsw.Cosine && n < 1e-18 {
		return errors.New("a vector of zeros, which has no cosine")
	}
	return nil
}

// write logs a write, and then changes the index and the maps.
func (s *Store) write(r record) error {
	if len(r.Docs)+len(r.Deleted) == 0 {
		return nil
	}
	b, err := encode(r)
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if s.err != nil {
		return s.err
	}
	if err := writeLog(s.log, b, s.end.Len); err != nil {
		return s.cutBack(err)
	}
	s.end = s.end.add(b)
	if s.err = s.apply(r.Docs, r.Deleted); s.err != nil {
		return s.err
	}
	if !s.saving && s.logged >= max(saveEvery, len(s.ids)/10) {
		s.save()
	}
	return nil
}

// cutBack takes a write that failed with err out of the log. After an error
// other than a full disk what the log holds is not known, and the store takes
// no more writes. A full disk leaves what was synced before, up to end.
func (s *Store) cutBack(err error) error {
	if !full(err) {
		s.fail(err)
		return s.err
	}
	step("cuts the log")
	if cut := errors.Join(s.log.Truncate(s.end.Len), s.log.Sync()); cut != nil {
		// Without ENOSPC, by which callers know that the store goes on.
		s.fail(&os.PathError{Op: "cut", Path: s.log.Name(), Err: fmt.Errorf("%v, after %v", cut, err)})
		return s.err
	}
	return fmt.Errorf("store: nothing was written: %w: %w", syscall.ENOSPC, err)
}

func (s *Store) fail(err error) {
	s.err = fmt.Errorf("store: the log failed, so no write is taken until the directory is opened again: %w", err)
}

// apply changes the index and the maps. The caller holds wmu.
func (s *Store) apply(docs []Doc, deleted []string) error {
	s.logged += len(docs) + len(deleted)
	for len(docs) > 0 {
		for s.labels[s.next] != nil {
			s.next = (s.next + 1) & math.MaxInt32
		}
		var labels []int32 // that follow each other
		var rows []float32
		for _, d := range docs[:min(putRows, len(docs))] {
			label := s.next + int32(len(labels))
			if label < 0 || s.labels[label] != nil {
				break
			}
			labels, rows = append(labels, label), append(rows, d.Vector...)
		}
		if n, used := s.index.Cap(), s.index.Len()+s.index.Deleted(); used+len(labels) > n {
			added := 0 // of all documents left, those that replace none
			for _, d := range docs {
				if s.ids[d.ID] == nil {
					added++
				}
			}
			if err := s.index.Grow(max(n+n/4, used+len(labels), used+added)); err != nil {
				return err
			}
		}
		s.hide(labels)
		if err := s.index.InsertAll(labels, rows); err != nil {
			return err
		}
		var olds, news []*entry
		for i, d := range docs[:len(labels)] {
			if old := s.ids[d.ID]; old != nil {
				olds = append(olds, old)
			}
			news = append(news, &entry{Doc{ID: d.ID, Text: d.Text, Fields: maps.Clone(d.Fields)}, labels[i]})
		}
		if err := s.swap(olds, news); err != nil {
			return err
		}
		s.next = labels[len(labels)-1]
		docs = docs[len(labels):]
	}
	for ids := range slices.Chunk(deleted, putRows) {
		var olds []*entry
		for _, id := range ids {
			if old := s.ids[id]; old != nil && !slices.Contains(olds, old) {
				olds = append(olds, old)
			}
		}
		if err := s.swap(olds, nil); err != nil {
			return err
		}
	}
	return nil
}

// hide makes searches leave out labels and no others.
func (s *Store) hide(labels []int32) {
	h := make(map[int32]bool, len(labels))
	for _, label := range labels {
		h[label] = true
	}
	s.hidden.Store(&h)
}

// swap takes olds out and puts news in for all searches at once. The index deletes the
// labels of olds afterwards, while searches run, since that is when it repairs itself.
func (s *Store) swap(olds, news []*entry) error {
	if len(olds) > 0 {
		// A search under way may have a label of olds: wait for it. A search
		// that begins now waits too.
		s.gate.Lock()
	}
	var gone []int32
	in := map[field][]int32{}
	for _, e := range olds {
		gone = append(gone, e.label)
		for _, f := range append(fields(e.Fields), field{}) {
			in[f] = append(in[f], e.label)
		}
	}
	s.mu.Lock()
	for _, e := range olds {
		delete(s.ids, e.ID)
		delete(s.labels, e.label)
	}
	for f, labels := range in {
		if s.lists[f] = without(s.lists[f], labels); len(s.lists[f]) == 0 {
			delete(s.lists, f)
		}
	}
	for _, e := range news {
		s.link(e)
	}
	s.mu.Unlock()
	s.hide(gone)
	if len(olds) > 0 {
		s.gate.Unlock()
	}
	for _, label := range gone {
		if err := s.index.Delete(label); err != nil {
			return err
		}
	}
	s.hide(nil)
	return nil
}

// without takes labels, which are in list, out of it in place.
func without(list, labels []int32) []int32 {
	slices.Sort(labels)
	at, _ := slices.BinarySearch(list, labels[0])
	from := at + 1
	for _, label := range labels[1:] {
		to, _ := slices.BinarySearch(list, label)
		at += copy(list[at:], list[from:to])
		from = to + 1
	}
	return append(list[:at], list[from:]...)
}

// link puts e into the maps. The caller holds mu.
func (s *Store) link(e *entry) {
	s.ids[e.ID], s.labels[e.label] = e, e
	for _, f := range append(fields(e.Fields), field{}) {
		list := s.lists[f]
		if n := len(list); n > 0 && list[n-1] > e.label { // once the labels have wrapped around
			i, _ := slices.BinarySearch(list, e.label)
			list = slices.Clone(list) // a search may read it
			s.lists[f] = slices.Insert(list, i, e.label)
		} else {
			s.lists[f] = append(list, e.label)
		}
	}
}
