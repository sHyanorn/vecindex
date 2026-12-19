package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sHyanorn/vecindex/bench/ann"
)

// CI's synthetic set: small enough for a CI runner, large enough that the
// recall at low ef is below 1.
const ciRows, ciQueries, ciDim = 10000, 200, 32

var ciEfs = []int{10, 20, 40, 80, 120, 200, 400, 600, 800}

// ci writes vecindex's recall and the hash of its returned IDs at every ef,
// for M 16 and 32, on a synthetic set made the same way on every platform:
// unit rows searched by inner product, or for -space euclidean the same
// values unscaled searched by L2; CI requires each file to equal the
// committed one.
func ci(args []string) error {
	fs := flag.NewFlagSet("ci", flag.ExitOnError)
	out := fs.String("out", "", "TSV file to write")
	name := fs.String("space", ann.Angular.Name, "angular or euclidean")
	fs.Parse(args)
	space, err := ann.ParseSpace(*name)
	if err != nil {
		return err
	}
	runtime.GOMAXPROCS(2)
	all := ann.Synth(ciRows+ciQueries, ciDim, 1)
	if space.Name == ann.Euclidean.Name {
		all = ann.Uniform(ciRows+ciQueries, ciDim, 1)
	}
	train := ann.Matrix[float32]{Rows: ciRows, Cols: ciDim, Data: all.Data[:ciRows*ciDim]}
	test := ann.Matrix[float32]{Rows: ciQueries, Cols: ciDim, Data: all.Data[ciRows*ciDim:]}
	_, td := ann.Truth(train, test, 10, 2, space.Dist)
	tmp, err := os.MkdirTemp("", "annbench-ci")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var b strings.Builder
	b.WriteString("impl\tm\tef_construction\tef\trecall\tresults_sha256\n")
	for _, m := range []int{16, 32} {
		graph := filepath.Join(tmp, fmt.Sprintf("vecindex-m%d", m))
		if _, err := ann.Build(ann.Vecindex, train, m, 500, space, graph); err != nil {
			return err
		}
		s, err := ann.Load(ann.Vecindex, train, graph)
		if err != nil {
			return err
		}
		for _, ef := range ciEfs {
			p := ann.RunPass(s, test, 10, ef, 0)
			r := ann.Recall(ann.Counts(train, test, td, p.IDs, 10, space.Dist), 10)
			fmt.Fprintf(&b, "%s\t%d\t%d\t%d\t%.4f\t%s\n", ann.Vecindex, m, 500, ef, r, ann.IDsSHA256(p.IDs))
		}
	}
	return os.WriteFile(*out, []byte(b.String()), 0o644)
}
