//go:build linux

package hnsw

import (
	"bytes"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestViewMappedFile views a graph file mapped read-only, as a server maps
// it: any write into the mapping would crash the test.
func TestViewMappedFile(t *testing.T) {
	ix, data, queries := hashGraph(t)
	var file bytes.Buffer
	if _, err := ix.WriteAligned(&file); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "graph")
	if err := os.WriteFile(path, file.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	buf, err := syscall.Mmap(int(f.Fd()), 0, file.Len(), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(buf)
	v, err := View(buf, data, hashDim)
	if err != nil {
		t.Fatal(err)
	}
	sameGraph(t, ix, v)
	sameHits(t, ix, v, queries)
}

// TestMutableFromMappedFile makes a Mutable of as many slots as rows from a
// graph viewed in a read-only mapping and then unmaps the file, so that any
// read of it would crash the test: the Mutable gives the built graph's
// hits and takes deletes, a repair and inserts into the freed slots, and
// the view gave the built graph's hits after the Mutable was made.
func TestMutableFromMappedFile(t *testing.T) {
	ix, data, queries := hashGraph(t)
	var file bytes.Buffer
	if _, err := ix.WriteAligned(&file); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "graph")
	if err := os.WriteFile(path, file.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	buf, err := syscall.Mmap(int(f.Fd()), 0, file.Len(), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	v, err := View(buf, data, hashDim)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMutableFrom(v, hashRows, Config{M: 16, EfConstruction: 200, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	sameHits(t, ix, v, queries)
	if err := syscall.Munmap(buf); err != nil {
		t.Fatal(err)
	}
	sameHitsFrom(t, ix, m, queries)
	for i := range int32(100) {
		if err := m.Delete(i); err != nil {
			t.Fatal(err)
		}
	}
	m.Repair()
	for i := range 10 {
		if err := m.Insert(int32(hashRows+i), queries[i*hashDim:(i+1)*hashDim]); err != nil {
			t.Fatal(err)
		}
	}
	if m.Deleted() != 0 || m.Len() != hashRows-90 || len(m.free) != 90 {
		t.Fatalf("%d deleted, %d live, %d free slots", m.Deleted(), m.Len(), len(m.free))
	}
	if err := m.Check(); err != nil {
		t.Fatal(err)
	}
}
