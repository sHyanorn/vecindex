// Command service keeps documents in a hnsw.Mutable behind HTTP: string IDs
// and each document's customer beside the index, search within one customer,
// and every confirmed write kept through a crash. It is an example to copy,
// for one process per directory.
//
//	go run ./examples/service -dir data -dim 3
//	curl -X PUT localhost:8080/docs/a -d '{"customer": "acme", "vector": [1, 2, 3]}'
//	curl localhost:8080/search -d '{"customer": "acme", "vector": [1, 2, 2], "k": 10}'
//	curl -X DELETE localhost:8080/docs/a
//
// The directory holds two files. index is the last save: the documents as a
// line of JSON, then the index. log holds the writes since then, one a line,
// each synced to the disk before it is confirmed and replayed at start.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"unicode/utf8"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// doc is what the service keeps of a document beside its row in the index.
type doc struct {
	Customer string `json:"customer"`
	Label    int32  `json:"label"` // of its row; a replaced document gets a new one
}

// entry is a line of the log: a document put or deleted.
type entry struct {
	ID       string    `json:"id"`
	Delete   bool      `json:"delete,omitempty"`
	Customer string    `json:"customer,omitempty"`
	Vector   []float32 `json:"vector,omitempty"` // as the client sent it
}

type hit struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"` // cosine
}

type store struct {
	dir       string
	saveEvery int // writes in the log that start a save

	wmu    sync.Mutex // held by a write and by the save it may start
	index  *hnsw.Mutable
	log    *os.File
	logged int   // writes in the log
	next   int32 // where the search for an unused label starts

	mu     sync.RWMutex       // held to change the maps, read-held by a whole search
	docs   map[string]doc     // by ID
	ids    map[int32]string   // by label
	labels map[string][]int32 // by customer, increasing, as SearchFiltered takes them
}

// open loads the last save in dir, if there is one, and replays the log.
func open(dir string, dim, saveEvery int) (*store, error) {
	s := &store{dir: dir, saveEvery: saveEvery, docs: map[string]doc{}, ids: map[int32]string{}, labels: map[string][]int32{}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	// Workers are a repair's: the Delete that starts one holds the writes
	// until it ends.
	cfg := hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0)}
	f, err := os.Open(filepath.Join(dir, "index"))
	if errors.Is(err, fs.ErrNotExist) {
		s.index, err = hnsw.NewMutable(dim, 64, cfg) // apply gives it more slots
	} else if err == nil {
		defer f.Close()
		err = s.load(f, cfg.Workers)
	}
	if err != nil {
		return nil, err
	}
	if s.index.Dim() != dim {
		return nil, fmt.Errorf("the index in %s has rows of %d values, not %d", dir, s.index.Dim(), dim)
	}
	if s.log, err = os.OpenFile(filepath.Join(dir, "log"), os.O_RDWR|os.O_CREATE, 0o600); err != nil {
		return nil, err
	}
	if err := s.replay(); err != nil {
		return nil, err
	}
	return s, syncDir(dir)
}

func (s *store) load(f *os.File, workers int) error {
	docs := json.NewDecoder(f)
	if err := docs.Decode(&s.docs); err != nil {
		return err
	}
	// The decoder has read on: the index starts after the line's end.
	if _, err := f.Seek(docs.InputOffset()+1, io.SeekStart); err != nil {
		return err
	}
	for id, d := range s.docs {
		s.ids[d.Label] = id
		s.labels[d.Customer] = append(s.labels[d.Customer], d.Label)
	}
	for _, l := range s.labels {
		slices.Sort(l)
	}
	var err error
	s.index, err = hnsw.ReadMutable(f, workers)
	return err
}

// replay applies the log's entries. The last save holds them already if the
// process stopped before it emptied the log: replayed in order, they end in
// the same documents. A last line cut short was never confirmed and is
// dropped.
func (s *store) replay() error {
	lines, end := bufio.NewReader(s.log), int64(0)
	for {
		line, err := lines.ReadBytes('\n')
		if err == io.EOF {
			return s.cutLog(end)
		}
		var e entry
		if err == nil {
			err = json.Unmarshal(line, &e)
		}
		if err == nil {
			err = s.apply(e)
		}
		if err != nil {
			return fmt.Errorf("log, after byte %d: %w", end, err)
		}
		end += int64(len(line))
		s.logged++
	}
}

// cutLog cuts the log to its first n bytes and moves its offset there.
func (s *store) cutLog(n int64) error {
	if err := s.log.Truncate(n); err != nil {
		return err
	}
	if _, err := s.log.Seek(n, io.SeekStart); err != nil {
		return err
	}
	return s.log.Sync()
}

// write applies e, logs it and returns once the log is on the disk: only
// then may the client be told that the write is done.
func (s *store) write(e entry) error {
	if !utf8.ValidString(e.ID) {
		return errors.New("the ID is not UTF-8") // JSON would change it
	}
	line, err := json.Marshal(e) // before apply scales e.Vector
	if err != nil {
		return err
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	if err := s.apply(e); err != nil {
		return err
	}
	if _, err = s.log.Write(append(line, '\n')); err == nil {
		err = s.log.Sync()
	}
	if err != nil {
		// What the log holds now is unknown. A restart reads it back.
		log.Fatalf("log: %v", err)
	}
	if s.logged++; s.logged >= s.saveEvery {
		if err := s.save(); err != nil {
			log.Printf("save: %v; the log keeps the writes", err)
		}
	}
	return nil
}

// apply changes the index and the maps. A search meanwhile finds a replaced
// document once, by its old vector or by its new one.
func (s *store) apply(e entry) error {
	d := doc{Customer: e.Customer}
	if !e.Delete {
		if err := vec.Normalize(e.Vector, len(e.Vector)); err != nil {
			return err
		}
		if n := s.index.Cap(); s.index.Len()+s.index.Deleted() == n {
			if err := s.index.Grow(n + n/2); err != nil {
				return err
			}
		}
		for s.ids[s.next] != "" {
			s.next = (s.next + 1) & math.MaxInt32
		}
		d.Label = s.next
		if err := s.index.Insert(d.Label, e.Vector); err != nil {
			return err
		}
	}
	s.mu.Lock()
	old, replaced := s.docs[e.ID]
	if replaced {
		l := s.labels[old.Customer]
		i, _ := slices.BinarySearch(l, old.Label)
		s.labels[old.Customer] = slices.Delete(l, i, i+1)
		delete(s.ids, old.Label)
		delete(s.docs, e.ID)
	}
	if !e.Delete {
		l := s.labels[d.Customer]
		i, _ := slices.BinarySearch(l, d.Label)
		s.labels[d.Customer] = slices.Insert(l, i, d.Label)
		s.ids[d.Label] = e.ID
		s.docs[e.ID] = d
	}
	s.mu.Unlock()
	if replaced {
		return s.index.Delete(old.Label)
	}
	return nil
}

// save writes the documents and the index to a new file, renames it over
// the last save and empties the log. Writes wait for it, searches do not.
func (s *store) save() error {
	s.logged = 0 // after a failed save, try again saveEvery writes later
	f, err := os.Create(filepath.Join(s.dir, "index.tmp"))
	if err != nil {
		return err
	}
	if err = json.NewEncoder(f).Encode(s.docs); err == nil {
		_, err = s.index.WriteTo(f)
	}
	if err == nil {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), filepath.Join(s.dir, "index")); err != nil {
		return err
	}
	// The rename must be on the disk before the log is emptied.
	if err := syncDir(s.dir); err != nil {
		return err
	}
	if err := s.cutLog(0); err != nil {
		log.Fatalf("log: %v", err)
	}
	return nil
}

// syncDir syncs a directory's entries to the disk, so that a file made or
// renamed in it is found after a power cut. Windows has no such call.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// search returns customer's k documents nearest to q by cosine. It scores
// each of them, so the result is exact, while the customer has at most
// sqrt(n*ef*M) of the n documents: with ef 100 and M 16, 12,649 of 100,000.
func (s *store) search(customer string, q []float32, k int) ([]hit, error) {
	if len(q) != s.index.Dim() {
		return nil, fmt.Errorf("query of %d values, rows of %d", len(q), s.index.Dim())
	}
	if err := vec.Normalize(q, len(q)); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	hits := []hit{}
	for _, h := range s.index.SearchFiltered(q, min(k, 100), 100, s.labels[customer]) {
		hits = append(hits, hit{s.ids[h.ID], h.Score})
	}
	return hits, nil
}

func (s *store) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /docs/{id}", func(w http.ResponseWriter, r *http.Request) {
		var e entry
		err := decode(w, r, &e)
		if err == nil {
			err = s.write(entry{ID: r.PathValue("id"), Customer: e.Customer, Vector: e.Vector})
		}
		reply(w, nil, err)
	})
	mux.HandleFunc("DELETE /docs/{id}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, s.write(entry{ID: r.PathValue("id"), Delete: true}))
	})
	mux.HandleFunc("POST /search", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Customer string    `json:"customer"`
			Vector   []float32 `json:"vector"`
			K        int       `json:"k"`
		}
		var hits []hit
		err := decode(w, r, &q)
		if err == nil {
			hits, err = s.search(q.Customer, q.Vector, q.K)
		}
		reply(w, hits, err)
	})
	return mux
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v)
}

// reply answers with err, with v as JSON, or with no content where v is nil.
func reply(w http.ResponseWriter, v any, err error) {
	switch {
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
	case v == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dir := flag.String("dir", "data", "directory of the files")
	dim := flag.Int("dim", 384, "values per vector")
	saveEvery := flag.Int("save-every", 10000, "save after this many writes")
	flag.Parse()
	s, err := open(*dir, *dim, *saveEvery)
	if err != nil {
		log.Fatal(err)
	}
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%d documents, listening on %s", len(s.docs), l.Addr())
	log.Fatal(http.Serve(l, s.handler()))
}
