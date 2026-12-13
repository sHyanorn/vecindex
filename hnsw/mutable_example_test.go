package hnsw_test

import (
	"fmt"
	"log"

	"github.com/sHyanorn/vecindex/hnsw"
)

// Insert four rows under labels of the caller's, delete one and search:
// the deleted label is not returned. One node in four deleted passes the
// repair share, so the delete also repaired the graph and freed the slot.
func ExampleMutable() {
	m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range []struct {
		label int32
		row   []float32
	}{{10, []float32{1, 0}}, {11, []float32{0.8, 0.6}}, {12, []float32{0, 1}}, {13, []float32{-1, 0}}} {
		if err := m.Insert(r.label, r.row); err != nil {
			log.Fatal(err)
		}
	}
	if err := m.Delete(11); err != nil {
		log.Fatal(err)
	}
	for _, h := range m.Search([]float32{1, 0}, 2, 100, nil) {
		fmt.Printf("label %d, inner product %.1f\n", h.ID, h.Score)
	}
	fmt.Printf("%d live, %d deleted, %d slots\n", m.Len(), m.Deleted(), m.Cap())
	// Output:
	// label 10, inner product 1.0
	// label 12, inner product 0.0
	// 3 live, 0 deleted, 8 slots
}
