// Command same makes the same inserts, replacements, deletes and repairs in any version,
// and prints the SHA-256 of the file and of the hits after every 2,000 of them, most amid
// a repair, and after a last Repair. Two versions that print the same make the same. Half
// of the rows are in groups of 200 near copies, so the lists do not lead to every row.
// Rows come one by one, and then again 200 at a time by InsertAll, without replacements.
// At the end 150 one-hot rows come in one call and go one by one, in an index and in what
// its file loads as: that is where the repairs of D121 stop elsewhere.
package main

import (
	"bytes"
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

func file(m *hnsw.Mutable) []byte {
	var b bytes.Buffer
	_, err := m.WriteTo(&b)
	check(err)
	return b.Bytes()
}

func oneHot() {
	const n, dim = 150, 128
	rows, labels := make([]float32, n*dim), make([]int32, n)
	for l := range n {
		rows[l*dim+l%dim] = float32(1 + l/dim)
		labels[l] = int32(l)
	}
	m, err := hnsw.NewMutable(dim, n, hnsw.Config{M: 8, EfConstruction: 100, Seed: 1, Workers: 4, Metric: hnsw.L2})
	check(err)
	check(m.InsertAll(labels, rows))
	g, err := hnsw.ReadMutable(bytes.NewReader(file(m)), 4)
	check(err)
	for l := 0; ; l++ {
		fmt.Printf("one-hot rows, %d deletes: %d deleted left, file %x, and once loaded %d, %x\n", l, m.Deleted(), sha(file(m)), g.Deleted(), sha(file(g)))
		if l == n {
			return
		}
		check(m.Delete(labels[l]))
		check(g.Delete(labels[l]))
	}
}

func sha(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:6]
}

func main() {
	defer oneHot()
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
		for _, coded := range []bool{false, true} {
			for _, size := range []int{1, 200} {
				m, err := hnsw.NewMutable(dim, live*3/2, hnsw.Config{M: 8, EfConstruction: 64, Seed: 1, Workers: 4, Metric: metric, Bytes: coded})
				check(err)
				tell := func(when string) {
					check(m.Check())
					hits := sha256.New()
					for _, q := range queries {
						for _, ef := range []int{10, 100} {
							h, err := m.Search(q, 10, ef, nil)
							check(err)
							fmt.Fprint(hits, h)
						}
					}
					fmt.Printf("metric %d, bytes %v, %d at a time, %s: %d rows and %d deleted, file %x, hits %x\n", metric, coded, size, when, m.Len(), m.Deleted(), sha(file(m)), hits.Sum(nil)[:6])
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
