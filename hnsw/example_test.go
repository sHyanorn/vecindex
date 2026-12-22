package hnsw_test

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

// Scale four vectors and a query to unit length, build a graph over the
// vectors, save it, view it over the same rows, which View checks against
// the file, and search it, leaving node 0 out; then search only nodes 1 and
// 3. Without vec.Normalize node 2, the longest vector, would come before
// node 1, the nearest by cosine.
func Example() {
	data := []float32{ // node i is row i
		2, 0,
		0.8, 0.6,
		0, 5,
		-1, 0,
	}
	q := []float32{2, 1}
	if err := errors.Join(vec.Normalize(data, 2), vec.Normalize(q, 2)); err != nil {
		log.Fatal(err)
	}
	ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
	if err != nil {
		log.Fatal(err)
	}
	var file bytes.Buffer
	if _, err := ix.WriteAligned(&file); err != nil {
		log.Fatal(err)
	}
	ix, err = hnsw.View(file.Bytes(), data, 2) // checks the rows against the file's CRC-32
	if err != nil {
		log.Fatal(err)
	}
	skip := func(id int32) bool { return id == 0 }
	for _, h := range ix.Search(q, 2, 100, skip) {
		fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
	}
	allowed := []int32{1, 3} // increasing node IDs
	for _, h := range ix.SearchFiltered(q, 2, 100, allowed) {
		fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
	}
	// Output:
	// node 1, cosine 0.98
	// node 2, cosine 0.45
	// node 1, cosine 0.98
	// node 3, cosine -0.89
}

// Build a graph by Euclidean distance and search it: each hit's score is
// minus its squared distance from the query. By inner product node 3 would
// come first.
func Example_l2() {
	data := []float32{
		0, 0,
		3, 4,
		1, 1,
		10, 0,
	}
	ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.L2})
	if err != nil {
		log.Fatal(err)
	}
	for _, h := range ix.Search([]float32{2, 2}, 3, 100, nil) {
		fmt.Printf("node %d, squared distance %.0f\n", h.ID, -h.Score)
	}
	// Output:
	// node 2, squared distance 2
	// node 1, squared distance 5
	// node 0, squared distance 8
}

// Insert four rows, scaled to unit length, under labels of the caller's,
// delete one and search: the deleted label is not returned. One node in
// four deleted passes the repair share, so the delete also repaired the
// graph, on Workers goroutines, and freed the slot.
func ExampleMutable() {
	rows, q := []float32{2, 0, 0.8, 0.6, 0, 5, -1, 0}, []float32{2, 1}
	if err := errors.Join(vec.Normalize(rows, 2), vec.Normalize(q, 2)); err != nil {
		log.Fatal(err)
	}
	m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0)})
	if err != nil {
		log.Fatal(err)
	}
	for i := range 4 {
		if err := m.Insert(int32(10+i), rows[2*i:2*i+2]); err != nil {
			log.Fatal(err)
		}
	}
	if err := m.Delete(11); err != nil {
		log.Fatal(err)
	}
	for _, h := range m.Search(q, 2, 100, nil) {
		fmt.Printf("label %d, cosine %.2f\n", h.ID, h.Score)
	}
	fmt.Printf("%d live, %d deleted, %d slots\n", m.Len(), m.Deleted(), m.Cap())
	// Output:
	// label 10, cosine 0.89
	// label 12, cosine 0.45
	// 3 live, 0 deleted, 8 slots
}

// Save an index after each insert, each time over the file of the last
// save, and load the last one. save writes a new file and renames it over
// the old one, so a crash leaves one of the two whole.
func ExampleMutable_WriteTo() {
	dir, err := os.MkdirTemp("", "vecindex")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "index")
	m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1})
	if err != nil {
		log.Fatal(err)
	}
	for label, row := range [][]float32{{1, 0}, {0.8, 0.6}, {0, 1}} {
		if err := m.Insert(int32(label), row); err != nil {
			log.Fatal(err)
		}
		if err := save(m, path); err != nil {
			log.Fatal(err)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	m, err = hnsw.ReadMutable(f, 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(m.Len(), "labels")
	// Output: 3 labels
}

// save writes m to a temporary file in path's directory, syncs it to the
// disk, closes it and renames it over path.
func save(m *hnsw.Mutable, path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	_, err = m.WriteTo(f)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
