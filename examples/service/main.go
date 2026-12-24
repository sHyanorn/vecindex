// Command service puts a store of documents behind HTTP, each with the
// customer it belongs to: an example to copy.
//
//	go run github.com/sHyanorn/vecindex/examples/service@latest -dir data -dim 3
//	curl localhost:8080/write -d '{"id": "a", "customer": "acme", "text": "red shoes", "vector": [1, 2, 3]}'
//	curl localhost:8080/search -d '{"customer": "acme", "vector": [1, 2, 2], "k": 10}'
//	curl localhost:8080/read -d '{"id": "a"}'
//	curl localhost:8080/write -d '{"id": "a", "delete": true}'
//
// The vector of a text comes from an embedding model, the same one for the
// documents and the queries. In Python,
// SentenceTransformer("all-MiniLM-L6-v2").encode(text) returns 384 values, as
// many as a store takes without -dim.
//
// IDs are one space for all customers: a write of customer B under an ID of
// customer A replaces A's document. Whoever reaches the address may read and
// write everything.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"syscall"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

type document struct {
	ID, Customer, Text string
	Vector             []float32
	Delete             bool `json:",omitempty"`
}

type query struct {
	Customer string
	Vector   []float32
	K        int
}

type hit struct {
	ID, Text string
	Cosine   float64
}

var errMissing = errors.New("no document has this ID")

var stopping atomic.Bool // a closed store has no documents

func write(s *store.Store, d document) (string, error) {
	if d.Customer == "" && !d.Delete {
		return "", errors.New("a document needs a customer")
	}
	var err error
	if d.Delete {
		err = s.Delete(d.ID)
	} else {
		err = s.Put(store.Doc{ID: d.ID, Text: d.Text, Fields: map[string]string{"customer": d.Customer}, Vector: d.Vector})
	}
	return "done", err
}

func read(s *store.Store, q struct{ ID string }) (document, error) {
	d, ok := s.Get(q.ID)
	if !ok && stopping.Load() {
		return document{}, os.ErrClosed
	}
	if !ok {
		return document{}, errMissing
	}
	return document{ID: d.ID, Customer: d.Fields["customer"], Text: d.Text, Vector: d.Vector}, nil
}

func search(s *store.Store, q query) ([]hit, error) {
	if q.Customer == "" {
		return nil, errors.New("a search needs a customer")
	}
	if q.K > 100 {
		return nil, errors.New("k is above 100")
	}
	found, err := s.Search(q.Vector, q.K, map[string]string{"customer": q.Customer})
	hits := make([]hit, len(found))
	for i, h := range found {
		hits[i] = hit{h.ID, h.Text, h.Score}
	}
	return hits, err
}

// handle answers a JSON document with what do returns for it.
func handle[In, Out any](s *store.Store, do func(*store.Store, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		var out Out
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		d.DisallowUnknownFields() // or a delete with "delet" would be taken for a put
		err := d.Decode(&in)
		if err == nil {
			if _, end := d.Token(); end != io.EOF { // or a second write would be dropped
				err = errors.New("the body goes on after the first JSON document")
			}
		}
		if err == nil {
			out, err = do(s, in)
		}
		switch {
		case err == nil:
			json.NewEncoder(w).Encode(out)
		case err == errMissing:
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, os.ErrClosed): // the service is stopping
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
		case errors.Is(err, syscall.ENOSPC): // the store takes writes again once there is space
			http.Error(w, err.Error(), http.StatusInsufficientStorage)
		case errors.As(err, new(*os.PathError)): // the store takes writes again after a restart
			log.Print(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		default:
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
	}
}

// refuseOld ends the service if dir has documents of v0.10.0 or earlier, whose
// files log and index begin with a CRC-32 and a JSON object.
func refuseOld(dir string) {
	for _, name := range []string{"log", "index"} {
		path, _ := filepath.Abs(filepath.Join(dir, name))
		f, _ := os.Open(path)
		b := make([]byte, 9)
		f.Read(b)
		f.Close()
		if regexp.MustCompile(`^[0-9a-f]{8}\{`).Match(b) {
			log.Fatalf("%s has documents of v0.10.0 or earlier: CHANGELOG.md tells how to move them, under 0.11.1", path)
		}
	}
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dir := flag.String("dir", "", "directory of the store (default \"data\")")
	dim := flag.Int("dim", 384, "values per vector")
	flag.Parse()
	if *dir == "" {
		*dir = "data"
		refuseOld(".") // the default up to v0.10.0
	}
	refuseOld(*dir)
	s, err := store.Open(*dir, *dim, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("POST /write", handle(s, write))
	http.Handle("POST /read", handle(s, read))
	http.Handle("POST /search", handle(s, search))
	path, _ := filepath.Abs(*dir)
	log.Printf("%d documents in %s, listening on %s", s.Len(), path, l.Addr())
	go http.Serve(l, nil)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	stopping.Store(true)
	if err := s.Close(); err != nil { // after a kill the next start takes longer
		log.Fatal(err)
	}
}
