// Zrows builds the rows of a file by L2 and counts what searches miss: zrows NAME DIM HASROW
package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
)

func file(name string) []float32 {
	b, err := os.ReadFile("S/rows/" + name + ".f32")
	if err != nil {
		panic(err)
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}

func main() {
	var dim, special int
	fmt.Sscan(os.Args[2], &dim)
	fmt.Sscan(os.Args[3], &special) // rows at the front that do not count
	rows, queries := file(os.Args[1]+"-rows"), file(os.Args[1]+"-queries")
	n := len(rows) / dim
	x, err := hnsw.Build(rows, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.L2})
	if err != nil {
		panic(err)
	}
	s := os.Args[1]
	for _, ef := range []int{50, 200, 1000} {
		miss := 0
		for l := special; l < n; l++ {
			if x.Search(rows[l*dim:][:dim], 1, ef, nil)[0].Score != 0 {
				miss++
			}
		}
		s += fmt.Sprintf(" self%d %.2f%%", ef, 100*float64(miss)/float64(n-special))
	}
	for _, ef := range []int{50, 200} {
		good := 0
		all := make([]float32, n-special)
		for k := 0; k < len(queries); k += dim {
			q := queries[k:][:dim]
			for i := range all {
				all[i] = -vec.L2Sq32(q, rows[(i+special)*dim:][:dim])
			}
			slices.Sort(all)
			hs := x.Search(q, 11, ef, nil)
			hs = slices.DeleteFunc(hs, func(h vec.Hit) bool { return int(h.ID) < special })
			for _, h := range hs[:min(10, len(hs))] {
				if h.Score >= float64(all[len(all)-10]) {
					good++
				}
			}
		}
		s += fmt.Sprintf(" recall%d %.4f", ef, float64(good)/float64(10*len(queries)/dim))
	}
	fmt.Println(s)
}
