//go:build prototype

package main

import (
	"os"
	"unsafe"

	"github.com/sHyanorn/vecindex/bench/codes"
	"github.com/sHyanorn/vecindex/hnsw"
)

// recodes says that bytes can search a graph that float32 linked.
const recodes = true

func init() { hnsw.DotCodes, hnsw.DotCodesRows = codes.Dot, codes.DotRows }

// config links by float32, by bytes or by bytes without an offset (row).
func config(m int, metric hnsw.Metric, link string) hnsw.Config {
	hnsw.NoOffset = link == "row"
	return hnsw.Config{M: m, EfConstruction: 200, Seed: 1, Workers: 1, Metric: metric, Bytes: link != "float32"}
}

// viewCoded returns the graph in b over the rows of s, which it codes.
func viewCoded(s set, b []byte) (*hnsw.Index, error) {
	return hnsw.ViewCodes(b, hnsw.Codes(s.rows.Data, s.rows.Cols, s.metric), s.rows.Cols)
}

// openCoded reads a graph and its coded rows, or writes these and returns nil.
func openCoded(s set, graph, coded string) (*hnsw.Index, error) {
	b, err := os.ReadFile(coded)
	if err != nil {
		c := hnsw.Codes(s.rows.Data, s.rows.Cols, s.metric)
		return nil, os.WriteFile(coded, unsafe.Slice((*byte)(unsafe.Pointer(&c[0])), len(c)), 0o644)
	}
	g, err := os.ReadFile(graph)
	if err != nil {
		return nil, err
	}
	return hnsw.ViewCodes(g, unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b)), s.rows.Cols)
}
