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
// slots. Every round must pass Check (cycle runs it), leave no live node
// unreachable, and hold at most a ninth more nodes than live ones and those
// deleted during a round of the repair (D077), and recall@10 at ef 40 after the last round may lose at
// most 0.005 against the static build after 20 rounds of 5% and at most
// 0.02 after 5 rounds of 50%. Before D021's amendment of 2026-12-20 the 5%
// cycle ended at 0.8626 against 0.8799 after the build. Since it, the
// cycles end 0.0397 and 0.0409 above the build, as the graph holds more
// links. Since repairs go on in parts (D077) the 5% cycle ends 0.0376
// above. They must end at least 0.036 and 0.03 above it: with a repair
// filling lists up to their capacity the 5% cycle ends 0.0341 above, and
// with rows in freed slots selecting M neighbors 0.0048 below.
// On the rows of seed 11 the amended code ends the cycles 0.0404 and
// 0.0391 above the build (bench-results/ann/reinsert).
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
		loss   float64 // most the last round may lose against the build
		gain   float64 // least it must gain over the build
	}{{"0.05", 20, 0.005, 0.036}, {"0.5", 5, 0.02, 0.03}} {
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
			if (round == c.rounds && (recall < base-c.loss || recall < base+c.gain)) || unreachable != 0 || float64(slots) > rows/0.9+rows/10 {
				t.Errorf("%s round %d: recall@10 %.4f after %.4f at the build, %d unreachable, %d nodes in the graph", c.frac, round, recall, base, unreachable, slots)
			}
		}
		if repairs == 0 {
			t.Errorf("%s: no repair ran", c.frac)
		}
		t.Logf("%s:\n%s", c.frac, b)
	}
}
