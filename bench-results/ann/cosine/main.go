// Command cosine times two searches of the same graph against each other:
// one version of the library against another, by inner product and by L2, or
// Cosine over rows of any length against InnerProduct over the rows scaled
// to unit length. See README.md and run.sh.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"hash/crc32"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"time"

	"x/after/hnsw"
	"x/after/vec"
	before "x/before/hnsw"
)

const n, dim, nq, k, block = 100000, 384, 1000, 10, 50

// rows returns rows of 32 normal factors through a fixed random matrix, with
// noise, each of a length of its own, log-uniform over a factor of 7.4.
func rows(n int) []float32 {
	const latent = 32
	r := rand.New(rand.NewPCG(1, 1))
	w := make([]float32, latent*dim)
	for i := range w {
		w[i] = float32(r.NormFloat64())
	}
	out, z := make([]float32, n*dim), make([]float32, latent)
	for i := range n {
		for j := range z {
			z[j] = float32(r.NormFloat64())
		}
		l := float32(math.Exp(r.Float64()*2-1)) / 100
		row := out[i*dim : (i+1)*dim]
		for j, v := range z {
			for k := range row {
				row[k] += v * w[j*dim+k]
			}
		}
		for k := range row {
			row[k] = (row[k] + float32(r.NormFloat64())*2) * l
		}
	}
	return out
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

// graph returns WriteAligned's file of the graph over data, built once.
func graph(data []float32, metric hnsw.Metric) []byte {
	name := fmt.Sprintf("graph-%d", metric)
	if b, err := os.ReadFile(name); err == nil {
		return b
	}
	ix := must(hnsw.Build(data, dim, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: metric}))
	var f bytes.Buffer
	must(ix.WriteAligned(&f))
	must(0, os.WriteFile(name, f.Bytes(), 0o600))
	return f.Bytes()
}

// asCosine returns buf, an inner-product graph's file, as the Cosine graph
// with the same links over raw.
func asCosine(buf []byte, raw []float32) []byte {
	const magic, crc = len("vecindex-hnsw-3\n"), len("vecindex-hnsw-3\n") + 64
	b := append([]byte("vecindex-hnsw-4\n"), buf[magic:crc]...)
	h := crc32.NewIEEE()
	binary.Write(h, binary.LittleEndian, raw)
	b = binary.LittleEndian.AppendUint64(b, uint64(h.Sum32()))
	b = binary.LittleEndian.AppendUint64(b, uint64(hnsw.Cosine))
	return append(b, buf[crc+8:]...)
}

func open(raw, unit []float32) {
	buf := graph(unit[:n*dim], hnsw.InnerProduct)
	cos := asCosine(buf, raw[:n*dim])
	for range 5 {
		var ms runtime.MemStats
		heap := func() uint64 { runtime.GC(); runtime.ReadMemStats(&ms); return ms.HeapAlloc }
		t := time.Now()
		must(hnsw.View(buf, unit[:n*dim], dim))
		ip := time.Since(t)
		h := heap()
		t = time.Now()
		x := must(hnsw.View(cos, raw[:n*dim], dim))
		c := time.Since(t)
		fmt.Printf("View: inner product %.1f ms, cosine %.1f ms and %d bytes of heap\n", 1e3*ip.Seconds(), 1e3*c.Seconds(), heap()-h)
		runtime.KeepAlive(x)
	}
}

func main() {
	pair := flag.String("pair", "inner product", `"inner product" or "L2", before against after, or "cosine", inner product against cosine`)
	ef := flag.Int("ef", 124, "ef")
	rounds, reps := flag.Int("rounds", 5, "rounds"), flag.Int("reps", 10, "passes over the queries in a round")
	opening := flag.Bool("open", false, "time View instead")
	flag.Parse()
	raw := rows(n + nq)
	unit := slices.Clone(raw)
	must(0, vec.Normalize(unit, dim))
	if *opening {
		open(raw, unit)
		return
	}
	at := func(q []float32, i int) []float32 { return q[(n+i)*dim:][:dim] }
	data := unit[:n*dim]
	// Each index has a copy of the graph and of the rows, so that neither
	// finds in the cache what the other has loaded.
	var search [2]func(i int) []vec.Hit
	switch *pair {
	case "cosine":
		buf := graph(data, hnsw.InnerProduct)
		a := must(hnsw.View(slices.Clone(buf), slices.Clone(data), dim))
		b := must(hnsw.View(asCosine(buf, raw[:n*dim]), slices.Clone(raw[:n*dim]), dim))
		search[0] = func(i int) []vec.Hit { return a.Search(at(unit, i), k, *ef, nil) }
		search[1] = func(i int) []vec.Hit { return b.Search(at(raw, i), k, *ef, nil) }
	default:
		buf := graph(data, map[string]hnsw.Metric{"inner product": hnsw.InnerProduct, "L2": hnsw.L2}[*pair])
		a := must(before.View(slices.Clone(buf), slices.Clone(data), dim))
		b := must(hnsw.View(slices.Clone(buf), slices.Clone(data), dim))
		search[0] = func(i int) (out []vec.Hit) {
			for _, h := range a.Search(at(unit, i), k, *ef, nil) {
				out = append(out, vec.Hit(h))
			}
			return out
		}
		search[1] = func(i int) (out []vec.Hit) {
			for _, h := range b.Search(at(unit, i), k, *ef, nil) {
				out = append(out, h)
			}
			return out
		}
	}
	same, found := 0, 0
	ids, dots := make([]int32, n), make([]float32, n)
	for i := range ids {
		ids[i] = int32(i)
	}
	for i := range nq {
		a, b := search[0](i), search[1](i)
		if slices.Equal(a, b) {
			same++
		}
		vec.Dot32Rows(at(unit, i), data, ids, dots)
		top := vec.NewTop(k)
		for j, d := range dots {
			top.Push(vec.Hit{ID: int32(j), Score: float64(d)})
		}
		for _, h := range top.Hits() {
			if slices.ContainsFunc(b, func(g vec.Hit) bool { return g.ID == h.ID }) {
				found++
			}
		}
	}
	fmt.Printf("%s: ef %d, recall@%d %.4f, hits equal to the bit in %d of %d queries\n", *pair, *ef, k, float64(found)/(k*nq), same, nq)
	var ratios []float64
	for r := range *rounds {
		var sum [2]time.Duration
		for rep := range *reps {
			for b := range nq / block { // the two take turns on each block of queries
				for j := range 2 {
					v := (j + r + rep + b) % 2
					t := time.Now()
					for i := b * block; i < (b+1)*block; i++ {
						search[v](i)
					}
					sum[v] += time.Since(t)
				}
			}
		}
		qps := func(v int) float64 { return float64(nq**reps) / sum[v].Seconds() }
		ratios = append(ratios, qps(1)/qps(0))
		fmt.Printf("%s: round %d: %.0f and %.0f queries a second, ratio %.4f\n", *pair, r+1, qps(0), qps(1), ratios[r])
	}
	slices.Sort(ratios)
	fmt.Printf("%s: median ratio %.4f, from %.4f to %.4f\n", *pair, ratios[len(ratios)/2], ratios[0], ratios[len(ratios)-1])
}
