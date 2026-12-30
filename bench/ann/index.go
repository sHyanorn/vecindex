package ann

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"os"

	coder "github.com/coder/hnsw"
	"github.com/sHyanorn/vecindex/hnsw"
)

// Searcher is an index under test.
type Searcher interface {
	// Search appends to out the IDs of the k rows it finds nearest to q,
	// nearest first, searching with ef.
	Search(q []float32, k, ef int, out []int32) []int32
}

// Go implementations and their build settings (docs/DECISIONS.md D014).
const (
	Vecindex = "vecindex"
	Coder    = "coder-hnsw"
)

// Deterministic reports whether impl returns the same IDs for the same
// query and graph on every call. coder/hnsw starts each layer's search at
// the node Go's map iteration yields first, which varies from call to call.
func Deterministic(impl string) bool { return impl != Coder }

type vecindexSearcher struct{ ix *hnsw.Index }

func (s vecindexSearcher) Search(q []float32, k, ef int, out []int32) []int32 {
	hits, err := s.ix.Search(q, k, ef, nil)
	if err != nil {
		panic(err)
	}
	for _, h := range hits {
		out = append(out, h.ID)
	}
	return out
}

type coderSearcher struct{ g *coder.Graph[int32] }

func (s coderSearcher) Search(q []float32, k, ef int, out []int32) []int32 {
	s.g.EfSearch = ef
	for _, n := range s.g.Search(q, k) {
		out = append(out, n.Key)
	}
	return out
}

// Build builds impl's graph over train for space on one goroutine and
// writes it to path; it returns the file's SHA-256. vecindex writes an
// angular graph with WriteTo, as before L2, and a euclidean one, which
// WriteTo cannot hold, with WriteAligned.
func Build(impl string, train Matrix[float32], m, efc int, space Space, path string) (string, error) {
	var write func(io.Writer) error
	switch impl {
	case Vecindex:
		ix, err := hnsw.Build(train.Data, train.Cols, hnsw.Config{M: m, EfConstruction: efc, Seed: 1, Workers: 1, Metric: space.Metric})
		if err != nil {
			return "", err
		}
		write = func(w io.Writer) error { _, err := ix.WriteTo(w); return err }
		if space.Metric != hnsw.InnerProduct {
			write = func(w io.Writer) error { _, err := ix.WriteAligned(w); return err }
		}
	case Coder:
		g := coder.NewGraph[int32]()
		g.M, g.EfSearch, g.Rng = m, efc, rand.New(rand.NewSource(1))
		if space.Metric == hnsw.L2 {
			g.Distance = coder.EuclideanDistance
		}
		for i := range train.Rows {
			g.Add(coder.MakeNode(int32(i), train.Row(i)))
		}
		write = g.Export
	default:
		return "", fmt.Errorf("unknown Go implementation %q", impl)
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(f, h), 1<<20)
	if err := write(w); err != nil {
		f.Close()
		return "", err
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), f.Close()
}

// Load reads impl's graph from path; vecindex's needs the rows it was built
// over, coder/hnsw's file holds them. A vecindex file written by
// WriteAligned, which records its metric, is viewed in memory.
func Load(impl string, train Matrix[float32], path string) (Searcher, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	switch impl {
	case Vecindex:
		read := func() (*hnsw.Index, error) { return hnsw.Read(r, train.Data, train.Cols) }
		if magic, _ := r.Peek(len("vecindex-hnsw-")); string(magic) == "vecindex-hnsw-" {
			read = func() (*hnsw.Index, error) {
				b, err := io.ReadAll(r)
				if err != nil {
					return nil, err
				}
				return hnsw.View(b, train.Data, train.Cols)
			}
		}
		ix, err := read()
		if err != nil {
			return nil, err
		}
		return vecindexSearcher{ix}, nil
	case Coder:
		g := coder.NewGraph[int32]()
		if err := g.Import(r); err != nil {
			return nil, err
		}
		if g.Len() != train.Rows {
			return nil, fmt.Errorf("%s holds %d nodes, want %d", path, g.Len(), train.Rows)
		}
		return coderSearcher{g}, nil
	}
	return nil, fmt.Errorf("unknown Go implementation %q", impl)
}

// FileSHA256 returns the SHA-256 of the file at path.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
