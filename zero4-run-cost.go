package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
)

// costs builds each set without the row by each variant in turn and says what changes.
func costs() {
	type v struct{ variant, floor int }
	for seed := 1; seed <= *seeds; seed++ {
		for _, kind := range strings.Split(*data, ",") {
			ds := strings.Split(*dims, ",")
			if kind == "cohere" || kind == "centered" {
				ds = []string{"768"}
			}
			for _, d := range ds {
				var dim int
				fmt.Sscan(d, &dim)
				n := *n0
				if dim == 768 {
					n = min(n, 10000)
				}
				s := load(kind, dim, n, uint64(seed))
				labels := make([]int32, n)
				for i := range labels {
					labels[i] = int32(i)
				}
				var base [][]int32
				for _, v := range []v{{0, 0}, {4, 2}, {4, 4}, {4, 8}, {4, 16}, {1, 0}, {2, 0}, {3, 0}, {0, 0}} {
					hnsw.Variant, hnsw.Floor = v.variant, v.floor
					x, err := hnsw.NewMutable(dim, n, hnsw.Config{M: *m, EfConstruction: *efc, Seed: uint64(seed), Workers: 1, Metric: hnsw.L2})
					if err != nil {
						panic(err)
					}
					t := time.Now()
					for a := 0; a < n; a += 1000 {
						if err := x.InsertAll(labels[a:a+1000], s.rows[a*dim:(a+1000)*dim]); err != nil {
							panic(err)
						}
					}
					took := time.Since(t).Seconds()
					l := x.Lists()
					if base == nil {
						base = l
					}
					other := 0
					for i := range l {
						if !slices.Equal(l[i], base[i]) {
							other++
						}
					}
					nd, nb := x.Counts()
					_, _, mean, _ := x.Shape(0)
					fmt.Printf("v=%d floor=%d data=%s dim=%d seed=%d build_s=%.3f build_dists=%.1f links=%.3f other=%.3f%%\n", v.variant, v.floor, kind, dim, seed, took, float64(nd+nb)/float64(n), mean, 100*float64(other)/float64(n))
				}
			}
		}
	}
}

func dumps() {
	for _, c := range []struct {
		kind, sit string
		dim       int
	}{{"even", "none", 64}, {"even", "first", 64}, {"centered", "none", 768}, {"centered", "first", 768}, {"cohere", "none", 768}, {"cohere", "mean", 768}} {
		n := 20000
		if c.dim == 768 {
			n = 10000
		}
		s, _ := load(c.kind, c.dim, n, 1).with(c.sit)
		for name, v := range map[string][]float32{"rows": s.rows, "queries": s.queries} {
			b := make([]byte, 0, 4*len(v))
			b, err := binary.Append(b, binary.LittleEndian, v)
			if err == nil {
				err = os.WriteFile(fmt.Sprintf("%s/%s-%d-%s-%s.f32", *dump, c.kind, c.dim, c.sit, name), b, 0o644)
			}
			if err != nil {
				panic(err)
			}
		}
	}
}
