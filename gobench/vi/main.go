// vi build|search set f32|bytes M efs
package main

import (
	"cmp"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"time"

	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/vec"
	. "gobench/common"
)

func main() {
	root := os.Getenv("S")
	efc := 200
	if e := os.Getenv("EFC"); e != "" {
		efc = Must(strconv.Atoi(e))
	}
	cmd, set, kind, m := os.Args[1], os.Args[2], os.Args[3], Must(strconv.Atoi(os.Args[4]))
	s, train := Load(root, set, kind == "ip")
	metric := hnsw.L2
	if set == "cohere" {
		metric = hnsw.Cosine
	}
	if kind == "ip" {
		metric = hnsw.InnerProduct
	}
	lib := "vecindex-" + kind + "-M" + os.Args[4]
	rerank := kind == "bytesrr" // as the reference advises: 20 hits, scored again by the float32 rows
	path := root + "/idx/" + set + "-vecindex-" + map[bool]string{true: "bytes", false: kind}[rerank] + "-M" + os.Args[4] + os.Getenv("EFC")
	base := Status("VmRSS")
	t0 := time.Now()
	if cmd == "build" {
		data := F32(train)
		t0 = time.Now()
		ix := Must(hnsw.Build(data, s.Dim, hnsw.Config{M: m, EfConstruction: efc, Seed: 1, Workers: 4, Metric: metric, Bytes: kind == "bytes"}))
		d := time.Since(t0).Seconds()
		Check(hnsw.WriteFile(path, ix.WriteAligned))
		Emit(map[string]any{"set": set, "lib": lib, "build_s": d, "peak_mb": Status("VmHWM"), "file_mb": float64(Must(os.Stat(path)).Size()) / 1e6})
		return
	}
	var data []float32
	if kind != "bytes" && kind != "bytesrr" {
		data = F32(train)
	}
	ix := Must(hnsw.View(Must(os.ReadFile(path)), data, s.Dim))
	if rerank {
		data = F32(train)
	}
	q := make([][]float32, s.N())
	for i := range q {
		q[i] = append([]float32(nil), s.At(i)...)
		if metric == hnsw.Cosine {
			Check(vec.Normalize(q[i], s.Dim))
		}
	}
	open := time.Since(t0).Seconds()
	debug.FreeOSMemory()
	rss := Status("VmRSS") - base
	if len(os.Args) > 6 {
		MinTime = time.Duration(Must(strconv.Atoi(os.Args[6]))) * time.Millisecond
	}
	Sweep(s, lib, Ints(os.Args[5]), []int{1, 4}, func(ef, i int) []int32 {
		k := 10
		if rerank {
			k = 20
		}
		hits, err := ix.Search(s.At(i), k, ef, nil)
		Check(err)
		if rerank {
			for j, h := range hits {
				r := data[int(h.ID)*s.Dim : (int(h.ID)+1)*s.Dim]
				if metric == hnsw.L2 {
					hits[j].Score = -float64(vec.L2Sq32(q[i], r))
				} else {
					hits[j].Score = float64(vec.Dot32(q[i], r)) / math.Sqrt(float64(vec.Dot32(r, r)))
				}
			}
			slices.SortFunc(hits, func(a, b vec.Hit) int { return cmp.Compare(b.Score, a.Score) })
			hits = hits[:min(10, len(hits))]
		}
		out := make([]int32, len(hits))
		for j, h := range hits {
			out[j] = h.ID
		}
		return out
	})
	Emit(map[string]any{"set": set, "lib": lib, "open_s": open, "mem_open_mb": rss, "mem_after_mb": Status("VmRSS") - base})
	runtime.KeepAlive(data)
}
