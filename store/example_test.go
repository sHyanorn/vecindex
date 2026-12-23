package store_test

import (
	"fmt"
	"log"
	"os"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

// inTemp makes an example run in a directory of its own, and returns what ends
// that.
func inTemp() func() {
	dir, err := os.MkdirTemp("", "store")
	if err == nil {
		err = os.Chdir(dir)
	}
	if err != nil {
		log.Fatal(err)
	}
	return func() {
		os.Chdir(os.TempDir())
		os.RemoveAll(dir)
	}
}

func Example() {
	defer inTemp()()
	s, err := store.Open("data", 2, hnsw.Cosine) // a directory, for vectors of 2 values
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	err = s.Put(
		store.Doc{ID: "faq-1", Text: "How to pay", Fields: map[string]string{"customer": "a"}, Vector: []float32{2, 0}},
		store.Doc{ID: "faq-2", Text: "Where to pay", Fields: map[string]string{"customer": "a"}, Vector: []float32{0.8, 0.6}},
		store.Doc{ID: "faq-3", Text: "Who pays", Fields: map[string]string{"customer": "b"}, Vector: []float32{2, 1}},
	)
	if err != nil {
		log.Fatal(err)
	}
	hits, err := s.Search([]float32{2, 1}, 10, map[string]string{"customer": "a"}) // nil searches all documents
	if err != nil {
		log.Fatal(err)
	}
	for _, h := range hits {
		fmt.Printf("%s, cosine %.2f: %s\n", h.ID, h.Score, h.Text)
	}
	// Output:
	// faq-2, cosine 0.98: Where to pay
	// faq-1, cosine 0.89: How to pay
}

// How many documents a customer has, and how to delete them. A loop over All is
// also the way to put every document again with the vectors of another model.
func ExampleStore_All() {
	defer inTemp()()
	s, err := store.Open("data", 2, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	for i, customer := range []string{"a", "b", "a"} {
		if err := s.Put(store.Doc{ID: fmt.Sprint(i), Fields: map[string]string{"customer": customer}, Vector: []float32{1, 1}}); err != nil {
			log.Fatal(err)
		}
	}
	var ids []string
	for d := range s.All(map[string]string{"customer": "a"}) {
		ids = append(ids, d.ID)
	}
	if err := s.Delete(ids...); err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(ids), "deleted,", s.Len(), "left")
	// Output: 2 deleted, 1 left
}
