// Command same makes the same inserts, replacements, deletes and repairs in any version,
// and prints the SHA-256 of the file and of the hits after every 2,000 of them, most amid
// a repair, and after a last Repair. Two versions that print the same make the same. Half
// of the rows are in groups of 200 near copies, so the lists do not lead to every row.
// Rows come one by one, and then again 200 at a time by InsertAll, without replacements.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"

	"github.com/sHyanorn/vecindex/hnsw"
)

const dim, live, steps = 32, 4000, 16000

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	var of [][dim]float32
	for range live / 400 * 4 {
		var v [dim]float32
		for j := range v {
			v[j] = float32(r.NormFloat64())
		}
		of = append(of, v)
	}
	row := func() []float32 {
		v, g := make([]float32, dim), r.IntN(2*len(of))
		for j := range v {
			if v[j] = float32(r.NormFloat64()); g < len(of) {
				v[j] = of[g][j] + .001*v[j]
			}
		}
		return v
	}
	queries := make([][]float32, 300)
	for i := range queries {
		queries[i] = row()
	}
	for _, metric := range []hnsw.Metric{hnsw.L2, hnsw.Cosine, hnsw.InnerProduct} {
		for _, bytes := range []bool{false, true} {
			for _, size := range []int{1, 200} {
				m, err := hnsw.NewMutable(dim, live*3/2, hnsw.Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 4, Metric: metric, Bytes: bytes})
				check(err)
				tell := func(when string) {
					check(m.Check())
					file, hits := sha256.New(), sha256.New()
					_, err := m.WriteTo(file)
					check(err)
					for _, q := range queries {
						for _, ef := range []int{10, 100} {
							h, err := m.Search(q, 10, ef, nil)
							check(err)
							fmt.Fprint(hits, h)
						}
					}
					fmt.Printf("metric %d, bytes %v, %d at a time, %s: %d rows and %d deleted, file %x, hits %x\n", metric, bytes, size, when, m.Len(), m.Deleted(), file.Sum(nil)[:6], hits.Sum(nil)[:6])
				}
				r := rand.New(rand.NewPCG(3, 4))
				var labels []int32
				next := int32(0)
				for step := 0; step < steps; step += size {
					var gone, come []int32
					for range size {
						k := r.IntN(10)
						if len(labels) < live/2 || k < 2 && len(labels) < live {
							come = append(come, next)
							next++
							continue
						}
						at := r.IntN(len(labels))
						l := labels[at]
						labels[at] = labels[len(labels)-1]
						labels = labels[:len(labels)-1]
						gone = append(gone, l)
						if k < 8 && size == 1 { // the same label with another row
							come = append(come, l)
						}
					}
					var rows []float32
					for range come {
						rows = append(rows, row()...)
					}
					for _, l := range gone {
						check(m.Delete(l))
					}
					if size == 1 && len(come) == 1 {
						check(m.Insert(come[0], rows))
					} else {
						check(m.InsertAll(come, rows))
					}
					labels = append(labels, come...)
					if (step+size)%2000 == 0 {
						tell(fmt.Sprintf("step %d", step+size))
					}
				}
				m.Repair()
				tell("after Repair")
			}
		}
	}
}
