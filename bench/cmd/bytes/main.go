// Command bytes measures vectors of one byte a value (docs/DECISIONS.md D071).
//
// A dataset directory holds train.f32 and test.f32, which py/bytes_rows.py
// writes.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

const usage = `usage: bytes <command> [flags]

commands:
  scan     the recall of each form of code, by a scan of all rows
  misfits  the same on rows that were changed to fit badly
  truth    write each query's tenth best score for py/bytes_duel.py

and over graphs (graph.go):
  build, buildtime, recall, open, serve, cold

and without the tag prototype:
  fill     the time to fill a store with float32 and with bytes
  outliers the recall where one value of each row is far larger than the others
  exact    the recall of an exact search by bytes, and with more hits scored again`

var commands = map[string]func([]string) error{"scan": scanSets, "misfits": misfits, "truth": truthFile}

func main() {
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := commands[os.Args[1]](os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "bytes "+os.Args[1]+":", err)
		os.Exit(1)
	}
}

// set is a dataset and the metric its user would take.
type set struct {
	name       string
	metric     hnsw.Metric
	rows, test ann.Matrix[float32]
}

var metrics = map[string]hnsw.Metric{"ip": hnsw.InnerProduct, "l2": hnsw.L2, "cosine": hnsw.Cosine}

// load reads the set of dir, given as "metric:dir".
func load(arg string) (s set, err error) {
	metric, dir, ok := strings.Cut(arg, ":")
	m, known := metrics[metric]
	if !ok || !known {
		return s, fmt.Errorf("set %q, want ip:DIR, l2:DIR or cosine:DIR", arg)
	}
	s = set{name: dir[strings.LastIndexByte(dir, '/')+1:], metric: m}
	if s.rows, err = ann.MapMatrix[float32](dir + "/train.f32"); err != nil {
		return s, err
	}
	s.test, err = ann.ReadMatrix[float32](dir + "/test.f32")
	return s, err
}
