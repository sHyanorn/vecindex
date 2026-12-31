package store_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
)

// embed returns the vector of each text by a model that Ollama runs on this machine.
func embed(texts ...string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": "all-minilm", "input": texts})
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: time.Minute} // the first request loads the model
	r, err := client.Post("http://localhost:11434/api/embed", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	var answer struct {
		Embeddings [][]float32
		Error      string
	}
	if err := json.NewDecoder(r.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("ollama: %s: %w", r.Status, err)
	}
	if len(answer.Embeddings) != len(texts) {
		return nil, fmt.Errorf("ollama: %s, %d vectors for %d texts: %s", r.Status, len(answer.Embeddings), len(texts), answer.Error)
	}
	return answer.Embeddings, nil
}

// The vectors come from Ollama, after `ollama pull all-minilm`, a model of 384 values.
func Example_ollama() {
	s, err := store.Open("texts", 384, hnsw.Cosine)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	texts := []string{"How to pay an invoice", "Where to park a car", "Opening hours of the shop"}
	vectors, err := embed(texts...)
	if err != nil {
		log.Fatal(err)
	}
	docs := make([]store.Doc, len(texts))
	for i, text := range texts {
		docs[i] = store.Doc{ID: fmt.Sprint("text-", i), Text: text, Vector: vectors[i]}
	}
	if err := s.Put(docs...); err != nil {
		log.Fatal(err)
	}
	q, err := embed("I want to settle my bill")
	if err != nil {
		log.Fatal(err)
	}
	hits, err := s.Search(q[0], 1, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(hits[0].Text)
}
