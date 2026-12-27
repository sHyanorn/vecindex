// Command slots replaces rows of a Mutable that has little room, and tells how often an
// insert found no free slot and did all of a repair, and the longest insert. Its argument,
// if any, is a part of the name of the rows.
package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/sHyanorn/vecindex/bench/ann"
	"github.com/sHyanorn/vecindex/hnsw"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	hot := make([]float32, 6000*6000) // where the lists lead to hardly any row
	for i := range 6000 {
		hot[i*6000+i] = 1
	}
	fmt.Println("rows\tslots for each row\tdeletes and then as many inserts\twhole repairs\tlongest insert or InsertAll, ms")
	for _, room := range []float64{1.12, 1.15, 1.18, 1.2, 1.25} {
		replace("60000 random", ann.Synth(90000, 128, 1).Data, 128, 60000, room, 1)
		replace("60000 random", ann.Synth(90000, 128, 1).Data, 128, 60000, room, 1000)
	}
	for _, room := range []float64{1.25, 1.3, 1.4, 1.5} {
		replace("3000 one-hot", hot, 6000, 3000, room, 1)
		replace("3000 one-hot", hot, 6000, 3000, room, 50)
	}
}

// replace fills an index with n of the rows and puts the others in place of random ones.
func replace(name string, rows []float32, dim, n int, room float64, batch int) {
	if len(os.Args) > 1 && !strings.Contains(name, os.Args[1]) {
		return
	}
	labels := make([]int32, len(rows)/dim)
	for i := range labels {
		labels[i] = int32(i)
	}
	m, err := hnsw.NewMutable(dim, int(float64(n)*room), hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 4})
	check(errors.Join(err, m.InsertAll(labels[:n], rows[:n*dim])))
	order := rand.New(rand.NewPCG(1, 1)).Perm(n)
	whole, longest := 0, time.Duration(0)
	for k := 0; n+k < len(labels); k += batch {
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
	fmt.Printf("%s\t%.2f\t%d\t%d\t%.1f\n", name, room, batch, whole, float64(longest.Microseconds())/1000)
}
