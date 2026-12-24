// Command far checks the row kernels on data beyond 2 and 4 GB: a mapping
// without memory behind it, in which only a few rows are written.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"unsafe"

	"amd/lib/both/vec"
	"golang.org/x/sys/unix"
)

func main() {
	const dim, size = 200, 9 << 30
	m, err := unix.Mmap(-1, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE|unix.MAP_NORESERVE)
	if err != nil {
		log.Fatal(err)
	}
	data := unsafe.Slice((*float32)(unsafe.Pointer(&m[0])), size/4)
	rows := len(data) / dim
	r := rand.New(rand.NewPCG(1, 1))
	q := make([]float32, dim)
	for i := range q {
		q[i] = r.Float32() - 0.5
	}
	var ids []int32
	for i := range 2000 {
		id := r.IntN(rows)
		if i == 0 {
			id = rows - 1
		}
		ids = append(ids, int32(id))
		for j := range dim {
			data[id*dim+j] = r.Float32() - 0.5
		}
	}
	for name, k := range map[string]vec.Kernels{"AVX512": vec.AVX512, "AVX2": vec.AVX2} {
		out, bad := make([]float32, len(ids)), 0
		k.DotRows(q, data, ids, out, 6<<10)
		for i, id := range ids {
			if math.Float32bits(out[i]) != math.Float32bits(vec.Go.Dot(q, data[int(id)*dim:][:dim])) || out[i] == 0 {
				bad++
			}
		}
		k.L2Rows(q, data, ids, out, 6<<10)
		for i, id := range ids {
			if math.Float32bits(out[i]) != math.Float32bits(vec.Go.L2(q, data[int(id)*dim:][:dim])) {
				bad++
			}
		}
		fmt.Println(name, "over", size>>30, "GB:", bad, "of", 2*len(ids), "differ")
	}
}
