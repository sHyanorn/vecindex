package store_test

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"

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

// How much a store in one byte a value misses, on your own vectors. A few hundred
// queries and some 10,000 documents tell.
func ExampleOpenBytes() {
	defer inTemp()()
	const dim = 64
	r := rand.New(rand.NewPCG(1, 1))
	vector := func() []float32 { // in place of one of yours
		v := make([]float32, dim)
		for i := range v {
			v[i] = r.Float32() - 0.5
		}
		return v
	}
	docs := make([]store.Doc, 3000) // take all of yours, or as many as you can
	for i := range docs {
		docs[i] = store.Doc{ID: fmt.Sprint(i), Vector: vector()}
	}
	floats, err := store.Open("floats", dim, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	defer floats.Close()
	bytes, err := store.OpenBytes("bytes", dim, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	defer bytes.Close()
	if err := errors.Join(floats.Put(docs...), bytes.Put(docs...)); err != nil {
		log.Fatal(err)
	}
	same := 0
	for range 200 {
		q := vector() // and one of your queries
		want, err := floats.Search(q, 10, nil)
		got, berr := bytes.Search(q, 10, nil)
		if err := errors.Join(err, berr); err != nil {
			log.Fatal(err)
		}
		in := map[string]bool{}
		for _, h := range want {
			in[h.ID] = true
		}
		for _, h := range got {
			if in[h.ID] {
				same++
			}
		}
	}
	fmt.Printf("%.3f of the ten best are the same\n", float64(same)/2000)
	// Output: 0.987 of the ten best are the same
}

// The best of those in one of several categories: a search for each, merged. The
// result is that of one search that could ask for either.
func ExampleStore_Search() {
	defer inTemp()()
	s, err := store.Open("data", 2, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	for i, category := range []string{"tents", "lamps", "shoes", "tents"} {
		if err := s.Put(store.Doc{ID: fmt.Sprint(category, i), Fields: map[string]string{"category": category}, Vector: []float32{1, float32(i)}}); err != nil {
			log.Fatal(err)
		}
	}
	const k = 2
	var hits []store.Hit
	for _, category := range []string{"tents", "lamps"} {
		some, err := s.Search([]float32{1, 2}, k, map[string]string{"category": category})
		if err != nil {
			log.Fatal(err)
		}
		hits = append(hits, some...)
	}
	slices.SortFunc(hits, func(a, b store.Hit) int { return cmp.Compare(b.Score, a.Score) })
	for _, h := range hits[:min(k, len(hits))] {
		fmt.Println(h.ID)
	}
	// Output:
	// tents3
	// lamps1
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
