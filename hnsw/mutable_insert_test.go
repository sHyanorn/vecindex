package hnsw

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/sHyanorn/vecindex/vec"
)

// An Insert parked after it has taken its slot, copied its row and made its
// label live, and before it links the row: searches and the methods that
// read labels and rows return meanwhile, searches through the graph return
// what they returned before the insert, the exact scan of SearchFiltered
// finds the new row, and a save, Check and Unreachable wait for the insert.
func TestInsertLinksWhileSearchesRun(t *testing.T) {
	const n, dim = 600, 8
	all := hashVectors(n+1, dim)
	q := all[n*dim:] // the row inserted while the others search, and their query
	m, err := NewMutable(dim, n+1, Config{M: 6, EfConstruction: 32, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	every := make([]int32, n+1) // above the filtered search's limit: it searches the graph
	for i := range int32(n) {
		if err := m.Insert(i, all[int(i)*dim:(int(i)+1)*dim]); err != nil {
			t.Fatal(err)
		}
		every[i] = i
	}
	every[n] = n
	few := []int32{1, 2, 3, n} // below the limit: it scores each row
	if lv, top := int(m.x.levels[n]), m.x.top; lv > top {
		t.Fatalf("slot %d has level %d, above the top level %d", n, lv, top)
	}
	hits, graph, scan := m.Search(q, 10, 40, nil), m.SearchFiltered(q, 10, 40, every), m.SearchFiltered(q, 10, 40, few)
	parked, release, inserted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	m.beforeLink = func() {
		close(parked)
		<-release
	}
	go func() { inserted <- m.Insert(n, q) }()
	<-parked
	wantScan := append([]vec.Hit{{ID: n, Score: float64(vec.Dot32(q, q))}}, scan...)
	calls := []struct {
		name string
		run  func() error
	}{
		{"Search", func() error {
			if got := m.Search(q, 10, 40, nil); !sameBits(got, hits) {
				return fmt.Errorf("%v, before the insert %v", got, hits)
			}
			return nil
		}},
		{"SearchFiltered through the graph", func() error {
			if got := m.SearchFiltered(q, 10, 40, every); !sameBits(got, graph) {
				return fmt.Errorf("%v, before the insert %v", got, graph)
			}
			return nil
		}},
		{"SearchFiltered by scoring each row", func() error {
			if got := m.SearchFiltered(q, 10, 40, few); !sameBits(got, wantScan) {
				return fmt.Errorf("%v, want %v", got, wantScan)
			}
			return nil
		}},
		{"Len", func() error {
			if got := m.Len(); got != n+1 {
				return fmt.Errorf("%d, want %d", got, n+1)
			}
			return nil
		}},
		{"Labels", func() error {
			if got := m.Labels(); !slices.Equal(got, every) {
				return fmt.Errorf("%d labels ending %v", len(got), got[max(0, len(got)-3):])
			}
			return nil
		}},
		{"Vector", func() error {
			if got, err := m.Vector(n); err != nil || !slices.Equal(got, q) {
				return fmt.Errorf("%v, %v; want %v", got, err, q)
			}
			return nil
		}},
	}
	done := make([]chan error, len(calls))
	for j, c := range calls {
		done[j] = make(chan error, 1)
		go func() { done[j] <- c.run() }()
	}
	deadline := time.Now().Add(10 * time.Second)
	for j, c := range calls {
		select {
		case err := <-done[j]:
			if err != nil {
				t.Errorf("%s during the insert: %v", c.name, err)
			}
		case <-time.After(time.Until(deadline)):
			t.Errorf("%s has not returned after 10 s with an Insert parked before it links its row", c.name)
		}
	}
	// A save, Check and Unreachable read the whole graph, so they wait for
	// the insert.
	var file bytes.Buffer
	var unreachable int
	waits := []struct {
		name string
		run  func() error
	}{
		{"WriteTo", func() error { _, err := m.WriteTo(&file); return err }},
		{"Check", m.Check},
		{"Unreachable", func() error { unreachable = m.Unreachable(); return nil }},
	}
	waited := make([]chan error, len(waits))
	for j, w := range waits {
		waited[j] = make(chan error, 1)
		go func() { waited[j] <- w.run() }()
	}
	time.Sleep(100 * time.Millisecond)
	for j, w := range waits {
		select {
		case <-waited[j]:
			t.Errorf("%s returned while an Insert was linking its row", w.name)
			waited[j] <- nil
		default:
		}
	}
	close(release)
	if err := <-inserted; err != nil {
		t.Fatal(err)
	}
	var errs []error
	for j := range waits {
		errs = append(errs, <-waited[j])
	}
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file.Bytes(), saveMutable(t, m)) {
		t.Error("the file saved during the insert differs from the one saved after it")
	}
	if want := m.Unreachable(); unreachable != want {
		t.Errorf("Unreachable during the insert gave %d, after it %d", unreachable, want)
	}
}
