// Command service keeps documents in a hnsw.Mutable behind HTTP, with string
// IDs and each document's customer beside the index: an example to copy.
//
//	go run github.com/sHyanorn/vecindex/examples/service@latest -dir . -dim 3
//	curl localhost:8080/write -d '{"id": "a", "customer": "acme", "text": "red shoes", "vector": [1, 2, 3]}'
//	curl localhost:8080/search -d '{"customer": "acme", "vector": [1, 2, 2], "k": 10}'
//	curl localhost:8080/read -d '{"id": "a"}'
//	curl localhost:8080/write -d '{"id": "a", "delete": true}'
//
// The vector of a text comes from an embedding model, the same one for the
// documents and the queries. In Python,
// SentenceTransformer("all-MiniLM-L6-v2").encode(text) returns 384 values, as
// many as a new index takes without -dim.
//
// The file index is the last save: the documents on one line, then the
// index. The file log has a line per write since then. Lines carry a CRC-32,
// as the index does. A process holds the log for itself, so a second one on the
// same directory ends with an error. Back up both
// files together with the service stopped: files of two moments start without
// an error and give an older state.
//
// IDs are one space for all customers: a write of customer B under an ID of
// customer A replaces A's document.
//
// A copy needs vecindex v0.9.0 or later:
//
//	go get github.com/sHyanorn/vecindex/hnsw@latest
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"maps"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

var saveEvery = flag.Int("save-every", 10000, "save after this many writes")

// entry is a write: a document put, or deleted by its ID alone.
type entry struct {
	ID, Customer string
	Text         string `json:",omitempty"`
	Vector       []float32
	Delete       bool `json:",omitempty"`
}

type doc struct {
	Customer string
	Text     string `json:",omitempty"`
	Label    int32  // in the index; a replaced document gets a new one
}

type hit struct {
	ID, Text string
	Cosine   float64
}

var errMissing = errors.New("no document has this ID")

type store struct {
	dir    string
	wmu    sync.Mutex // held by a write and by the save it may start
	index  *hnsw.Mutable
	log    *os.File
	logged int   // writes in the log
	next   int32 // the next label to try

	mu        sync.RWMutex // held to change the maps, read-held by a whole search
	docs      map[string]doc
	customers map[string]map[int32]string // each customer's IDs by label
}

// must ends the program. A restart reads back every confirmed write.
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// open loads the last save in dir, if there is one, and replays the log. The
// save may hold the log's writes already: replayed in order, they end in the
// same documents.
func open(dir string, dim int) *store {
	s := &store{dir: dir, docs: map[string]doc{}, customers: map[string]map[int32]string{}}
	// Workers shorten a repair, for which the Delete that starts it holds the writes.
	cfg := hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: hnsw.Cosine}
	var err error
	s.log, err = openLog(filepath.Join(dir, "log")) // before the index, which another process could save meanwhile
	must(err)
	f, err := os.Open(filepath.Join(dir, "index"))
	if errors.Is(err, os.ErrNotExist) {
		s.index, err = hnsw.NewMutable(dim, 64, cfg) // apply gives it more slots
		must(err)
	} else {
		must(err)
		n, err := readLine(bufio.NewReader(f), &s.docs)
		must(err)
		_, err = f.Seek(n, io.SeekStart)
		must(err)
		s.index, err = hnsw.ReadMutable(f, cfg.Workers)
		must(errors.Join(err, f.Close()))
		for id, d := range s.docs {
			s.link(id, d)
		}
	}
	r, end := bufio.NewReader(s.log), int64(0)
	for {
		var e entry
		n, err := readLine(r, &e)
		if err == io.EOF { // a last line cut short was never confirmed
			must(errors.Join(s.cutLog(end), syncDir(dir)))
			return s
		}
		must(err)
		must(s.apply(e))
		end += n
		s.logged++
	}
}

// write returns once e is in the log on the disk: only then may the client
// be told that it is done.
func (s *store) write(e entry) error {
	if e.Customer == "" && !e.Delete {
		return errors.New("a document needs a customer")
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if err := s.apply(e); err != nil {
		return err
	}
	_, err := s.log.Write(appendLine(e))
	must(errors.Join(err, s.log.Sync()))
	if s.logged++; s.logged >= *saveEvery {
		if err := s.save(); err != nil {
			log.Printf("save: %v; the log keeps the writes", err)
		}
	}
	return nil
}

// apply changes the index and the maps. A search meanwhile finds a replaced
// document once, by its old vector or by its new one.
func (s *store) apply(e entry) error {
	if e.ID == "" {
		return errors.New("a write needs an ID")
	}
	if !e.Delete {
		for _, err := s.index.Vector(s.next); err == nil; _, err = s.index.Vector(s.next) {
			s.next = (s.next + 1) & math.MaxInt32 // past the labels in use
		}
		if n := s.index.Cap(); s.index.Len()+s.index.Deleted() == n {
			if err := s.index.Grow(n + n/2); err != nil {
				return err
			}
		}
		if err := s.index.Insert(s.next, e.Vector); err != nil {
			return err
		}
	}
	s.mu.Lock()
	old, replaced := s.docs[e.ID]
	if replaced {
		delete(s.docs, e.ID)
		delete(s.customers[old.Customer], old.Label)
	}
	if !e.Delete {
		s.link(e.ID, doc{e.Customer, e.Text, s.next})
	}
	s.mu.Unlock()
	if replaced {
		return s.index.Delete(old.Label)
	}
	return nil
}

func (s *store) link(id string, d doc) {
	if s.customers[d.Customer] == nil {
		s.customers[d.Customer] = map[int32]string{}
	}
	s.docs[id], s.customers[d.Customer][d.Label] = d, id
}

// save writes a new file, renames it over the last save and, once that is on
// the disk, empties the log. Writes wait until the whole index is on the disk,
// searches do not.
func (s *store) save() error {
	s.logged = 0 // a failed save is tried again saveEvery writes later
	f, err := os.Create(filepath.Join(s.dir, "index.tmp"))
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // of a failed save: left, it could fill the disk
	_, err = f.Write(appendLine(s.docs))
	_, ierr := s.index.WriteTo(f)
	if err := errors.Join(err, ierr, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := errors.Join(os.Rename(f.Name(), filepath.Join(s.dir, "index")), syncDir(s.dir)); err != nil {
		return err
	}
	must(s.cutLog(0))
	return nil
}

// cutLog cuts the log to n bytes, where the next write goes.
func (s *store) cutLog(n int64) error {
	_, err := s.log.Seek(n, io.SeekStart)
	return errors.Join(err, s.log.Truncate(n), s.log.Sync())
}

// syncDir puts the names of dir's files on the disk. Windows has no such call.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err == nil && runtime.GOOS != "windows" {
		err = d.Sync()
	}
	d.Close()
	return err
}

// appendLine returns v, which came from JSON, as a line of it after its CRC-32.
func appendLine(v any) []byte {
	b, _ := json.Marshal(v)
	return fmt.Appendf(nil, "%08x%s\n", crc32.ChecksumIEEE(b), b)
}

// readLine reads such a line into v and returns its length, or io.EOF where
// no whole line is left. One that ends in another byte than a newline was
// changed, not cut short.
func readLine(r *bufio.Reader, v any) (int64, error) {
	line, err := r.ReadBytes('\n')
	if len(line) == 0 {
		return 0, err
	}
	end := len(line) - 1
	b := line[min(8, end):end]
	if whole := fmt.Sprintf("%08x%s", crc32.ChecksumIEEE(b), b) == string(line[:end]); whole != (err == nil) {
		err = errors.New("a line of index or log does not match its CRC-32")
	}
	if err != nil {
		return 0, err
	}
	return int64(len(line)), json.Unmarshal(b, v)
}

// read returns a document as it was written.
func (s *store) read(id string) (entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.docs[id]
	if !ok {
		return entry{}, errMissing
	}
	v, err := s.index.Vector(d.Label)
	return entry{ID: id, Customer: d.Customer, Text: d.Text, Vector: v}, err
}

// search scores each of the customer's documents, so its result is exact, up
// to sqrt(n*ef*M) of all n: 12,649 of 100,000 (hnsw.Mutable.SearchFiltered).
func (s *store) search(customer string, q []float32, k int) ([]hit, error) {
	if customer == "" {
		return nil, errors.New("a search needs a customer")
	}
	if len(q) != s.index.Dim() {
		return nil, fmt.Errorf("query of %d values, index of %d", len(q), s.index.Dim())
	}
	if k < 1 || k > 100 {
		return nil, fmt.Errorf("k is %d, want 1 to 100", k)
	}
	if vec.Dot(q, q) == 0 {
		return nil, errors.New("a query of zeros has no cosine")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids, hits := s.customers[customer], []hit{}
	for _, h := range s.index.SearchFiltered(q, k, 100, slices.Sorted(maps.Keys(ids))) {
		id := ids[h.ID]
		hits = append(hits, hit{id, s.docs[id].Text, h.Score})
	}
	return hits, nil
}

func (s *store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields() // or a delete with "delet" would be taken for a put
	decode := func(v any) error {
		if err := d.Decode(v); err != nil {
			return err
		}
		if _, err := d.Token(); err != io.EOF { // or a second write would be dropped
			return errors.New("the body goes on after the first JSON document")
		}
		return nil
	}
	var reply any = "done"
	var err error
	switch r.URL.Path {
	case "/write":
		var e entry
		if err = decode(&e); err == nil {
			err = s.write(e)
		}
	case "/read":
		var q struct{ ID string }
		if err = decode(&q); err == nil {
			reply, err = s.read(q.ID)
		}
	case "/search":
		var q struct {
			Customer string
			Vector   []float32
			K        int
		}
		if err = decode(&q); err == nil {
			reply, err = s.search(q.Customer, q.Vector, q.K)
		}
	}
	if err != nil {
		status := http.StatusBadRequest
		if err == errMissing {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	json.NewEncoder(w).Encode(reply)
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dir := flag.String("dir", ".", "directory of the files")
	dim := flag.Int("dim", 384, "values per vector of a new index")
	flag.Parse()
	l, err := net.Listen("tcp", *addr)
	must(err)
	s := open(*dir, *dim)
	log.Printf("%d documents, listening on %s", len(s.docs), l.Addr())
	http.Handle("POST /write", s)
	http.Handle("POST /read", s)
	http.Handle("POST /search", s)
	must(http.Serve(l, nil))
}
