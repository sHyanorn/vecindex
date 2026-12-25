// Command oldstore writes a store with v0.11.1 of the module to the directory
// that it is given, and prints how many of its documents a search of the graph
// for themselves misses there. It made store/testdata/v0.11.1:
//
//	go run . DIR && gzip -9n DIR/save DIR/log.*
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

// Doc i of n is one of 20 texts, in one of many versions: a vector of 24 values
// that differs from the others of its text by up to 3/256 in each. Pruning removes
// every link to some of them.
const n = 1100

func doc(i int) store.Doc {
	v, r := make([]float32, 24), rand.New(rand.NewPCG(uint64(i), 1))
	text := rand.New(rand.NewPCG(uint64(i%20), 2))
	for j := range v {
		v[j] = float32(text.IntN(9) - 4)
		if i >= 20 { // the first version lies amid the others, as an original does
			v[j] += float32(r.IntN(7)-3) / 256
		}
	}
	return store.Doc{ID: fmt.Sprint("doc ", i), Text: fmt.Sprintf("text %d, version %d", i%20, i/20), Vector: v}
}

func main() {
	s, err := store.Open(os.Args[1], 24, hnsw.L2)
	if err != nil {
		log.Fatal(err)
	}
	var docs []store.Doc
	for i := range n {
		docs = append(docs, doc(i))
	}
	if err := s.Put(docs...); err != nil {
		log.Fatal(err)
	}
	s.SetEf(64) // below n/16, or a search scores all documents
	miss := 0
	for _, d := range docs {
		hits, err := s.Search(d.Vector, 1, nil)
		if err != nil {
			log.Fatal(err)
		}
		if len(hits) == 0 || hits[0].ID != d.ID {
			miss++
		}
	}
	fmt.Printf("a search for themselves misses %d of %d documents\n", miss, len(docs))
	if err := s.Close(); err != nil {
		log.Fatal(err)
	}
}
