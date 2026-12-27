// Command slots replaces half of the rows of a Mutable that has little room, and tells how
// often an insert found no free slot and did all of a repair, and the longest insert.
package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

const n, dim = 60000, 128

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	rows := ann.Synth(n+n/2, dim, 1).Data
	labels := make([]int32, n+n/2)
	for i := range labels {
		labels[i] = int32(i)
	}
	order := rand.New(rand.NewPCG(1, 1)).Perm(n)
	fmt.Println("slots for each row\tdeletes and then as many inserts\twhole repairs\tlongest insert or InsertAll, ms")
	for _, room := range []float64{1.12, 1.15, 1.18, 1.2, 1.25} {
		for _, batch := range []int{1, 1000} {
			m, err := hnsw.NewMutable(dim, int(n*room), hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 4})
			check(errors.Join(err, m.InsertAll(labels[:n], rows[:n*dim])))
			whole, longest := 0, time.Duration(0)
			for k := 0; k < n/2; k += batch {
				for _, l := range order[k : k+batch] {
					check(m.Delete(int32(l)))
				}
				deleted, start := m.Deleted(), time.Now()
				if batch == 1 {
					check(m.Insert(int32(n+k), rows[(n+k)*dim:][:dim]))
				} else {
					check(m.InsertAll(labels[n+k:][:batch], rows[(n+k)*dim:][:batch*dim]))
				}
				longest = max(longest, time.Since(start))
				if m.Deleted() < deleted { // no row comes twice, so only a repair takes deleted rows out
					whole++
				}
			}
			fmt.Printf("%.2f\t%d\t%d\t%.1f\n", room, batch, whole, float64(longest.Microseconds())/1000)
		}
	}
}
