package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/sHyanorn/vecindex/bench/ann"
)

// The cycle test of D021 on 20,000 synthetic unit rows of 32 values and
// 2,000 queries, `annbench synth -n 20000 -q 2000 -dim 32 -seed 7`: 20
// rounds of 5% and 5 rounds of 50%, repair at the share 0.1 on 25,000
// slots. Every round must pass Check (cycle runs it) and leave no live node
// unreachable. Deleting rows and inserting them again costs about 0.02 of
// recall@10 at ef 40 on these rows with or without repair, so the bound is
// on the last round: within 0.025 of the static build after 20 rounds of
// 5% (repair by the selection alone loses 0.034) and within 0.02 after 5
// rounds of 50%.
func TestCycle(t *testing.T) {
	const rows, queries = 20000, 2000
	dir := t.TempDir()
	all := ann.Synth(rows+queries, 32, 7)
	split := rows * all.Cols
	if err := ann.WriteMatrix(filepath.Join(dir, "train.f32"), ann.Matrix[float32]{Rows: rows, Cols: all.Cols, Data: all.Data[:split]}); err != nil {
		t.Fatal(err)
	}
	if err := ann.WriteMatrix(filepath.Join(dir, "test.f32"), ann.Matrix[float32]{Rows: queries, Cols: all.Cols, Data: all.Data[split:]}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		frac   string
		rounds int
		bound  float64 // of the last round's loss
	}{{"0.05", 20, 0.025}, {"0.5", 5, 0.02}} {
		out := filepath.Join(dir, "cycle-"+c.frac+".tsv")
		err := cycle([]string{"-dir", dir, "-rows", strconv.Itoa(rows), "-frac", c.frac, "-rounds", strconv.Itoa(c.rounds),
			"-share", "0.1", "-ef", "40", "-work", dir, "-out", out})
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) != c.rounds+2 {
			t.Fatalf("%s: %d lines, want %d rounds and the build", c.frac, len(lines)-1, c.rounds)
		}
		col := map[string]int{}
		for i, h := range strings.Split(lines[0], "\t") {
			col[h] = i
		}
		var base float64
		repairs := 0
		for _, l := range lines[1:] {
			f := strings.Split(l, "\t")
			var recall float64
			var round, slots, unreachable, rep int
			for name, p := range map[string]any{"round": &round, "slots": &slots, "unreachable": &unreachable, "repairs": &rep, "recall@ef40": &recall} {
				if _, err := fmt.Sscan(f[col[name]], p); err != nil {
					t.Fatalf("%s: column %s of %q: %v", c.frac, name, l, err)
				}
			}
			if round == 0 {
				base = recall
			}
			repairs += rep
			if (round == c.rounds && recall < base-c.bound) || unreachable != 0 || float64(slots) > rows/0.9+1 {
				t.Errorf("%s round %d: recall@10 %.4f after %.4f at the build, %d unreachable, %d nodes in the graph", c.frac, round, recall, base, unreachable, slots)
			}
		}
		if repairs == 0 {
			t.Errorf("%s: no repair ran", c.frac)
		}
		t.Logf("%s:\n%s", c.frac, b)
	}
}
