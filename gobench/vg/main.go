// vg build|search set none|sq8|int4|pq x efs: vecgo, with its graph segments (L2 only, so cohere goes in at unit length)
package main

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/hupe1980/vecgo"
	. "gobench/common"
)

func main() {
	root := os.Getenv("S")
	cmd, set, kind := os.Args[1], os.Args[2], os.Args[3]
	s, train := Load(root, set, true)
	lib := "vecgo-" + kind
	path := root + "/idx/" + set + "-" + lib
	ctx := context.Background()
	opts := []vecgo.Option{vecgo.WithMemoryLimit(0), vecgo.WithCompactionThreshold(1 << 30)}
	if kind == "int4" {
		opts = append(opts, vecgo.WithQuantization(vecgo.QuantizationTypeINT4))
	}
	base := Status("VmRSS")
	t0 := time.Now()
	if cmd == "build" {
		data := F32(train)
		if len(os.Args) > 4 {
			data = data[:Must(strconv.Atoi(os.Args[4]))*s.Dim]
		}
		Check(os.RemoveAll(path))
		t0 = time.Now()
		db := Must(vecgo.Open(ctx, vecgo.Local(path), append(opts, vecgo.Create(s.Dim, vecgo.MetricL2))...))
		n := len(data) / s.Dim
		for a := 0; a < n; a += 1000 {
			var v [][]float32
			for i := a; i < min(n, a+1000); i++ {
				v = append(v, data[i*s.Dim:(i+1)*s.Dim])
			}
			Must(db.BatchInsertDeferred(ctx, v, nil, nil))
		}
		Check(db.Commit(ctx))
		load := time.Since(t0).Seconds()
		var ids []vecgo.SegmentID
		for _, g := range db.SegmentInfo() {
			ids = append(ids, g.ID)
		}
		Check(db.Compact(ids, 1))
		Emit(map[string]any{"set": set, "lib": lib, "n": n, "load_s": load, "segments": len(ids), "build_s": time.Since(t0).Seconds(), "peak_mb": Status("VmHWM"), "file_mb": float64(db.Stats().DiskUsageBytes) / 1e6, "info": db.DebugInfo()})
		Check(db.Close())
		return
	}
	db := Must(vecgo.Open(ctx, vecgo.Local(path), opts...))
	open := time.Since(t0).Seconds()
	rss := Status("VmRSS") - base
	if len(os.Args) > 5 {
		MinTime = time.Duration(Must(strconv.Atoi(os.Args[5]))) * time.Millisecond
	}
	Sweep(s, lib, Ints(os.Args[4]), []int{1, 4}, func(ef, i int) []int32 {
		hits := Must(db.Search(ctx, s.At(i), 10, vecgo.WithNProbes(ef), vecgo.WithoutData()))
		out := make([]int32, len(hits))
		for j, h := range hits {
			out[j] = int32(h.ID) - 1
		}
		return out
	})
	var st vecgo.QueryStats
	Must(db.Search(ctx, s.At(0), 10, vecgo.WithStats(&st)))
	Emit(map[string]any{"set": set, "lib": lib, "open_s": open, "mem_open_mb": rss, "mem_after_mb": Status("VmRSS") - base, "explain": st.Explain()})
}
