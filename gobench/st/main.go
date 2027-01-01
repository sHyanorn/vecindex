// st vecindex|vecindex-bytes|vecgo set n batch writes: fills a store on disk, then replaces documents beside two searchers
package main

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/hupe1980/vecgo"
	"github.com/sHyanorn/vecindex/hnsw"
	"github.com/sHyanorn/vecindex/store"
	. "gobench/common"
)

func main() {
	root := os.Getenv("S")
	lib, set := os.Args[1], os.Args[2]
	n, batch, writes := Must(strconv.Atoi(os.Args[3])), Must(strconv.Atoi(os.Args[4])), Must(strconv.Atoi(os.Args[5]))
	s, train := Load(root, set, lib == "vecgo")
	data := F32(train)
	row := func(i int) []float32 { return data[i*s.Dim : (i+1)*s.Dim] }
	dir := Must(os.MkdirTemp(root+"/work", lib))
	defer os.RemoveAll(dir)
	t0 := time.Now()
	fill := func(m map[string]any) {
		m["lib"], m["set"], m["n"], m["batch"], m["fill_s"], m["rss_mb"], m["hwm_mb"] = lib, set, n, batch, time.Since(t0).Seconds(), Status("VmRSS")-float64(len(data))/262144, Status("VmHWM")-float64(len(data))/262144
		Emit(m)
	}
	recall := func(search func(i int) []int32) float64 { // of 1,000 queries, against a scan of the rows put
		got := make([][]int32, 200)
		want := make([][]int32, 200)
		var wg sync.WaitGroup
		for w := range 4 {
			wg.Go(func() {
				for i := w; i < 200; i += 4 {
					got[i], want[i] = search(i), Scan(data[:n*s.Dim], s.Dim, s.At(i), set == "sift")
				}
			})
		}
		wg.Wait()
		h := 0
		for i := range got {
			for _, a := range got[i] {
				for _, b := range want[i] {
					if a == b {
						h++
					}
				}
			}
		}
		return float64(h) / 2000
	}
	switch lib {
	case "vecindex", "vecindex-bytes":
		open := store.Open
		if lib != "vecindex" {
			open = store.OpenBytes
		}
		metric := hnsw.L2
		if set == "cohere" {
			metric = hnsw.Cosine
		}
		t0 = time.Now()
		db := Must(open(dir, s.Dim, metric))
		for a := 0; a < n; a += batch {
			var d []store.Doc
			for i := a; i < min(n, a+batch); i++ {
				d = append(d, store.Doc{ID: strconv.Itoa(i), Vector: row(i)})
			}
			Check(db.Put(d...))
		}
		fill(map[string]any{})
		Emit(map[string]any{"recall_default": recall(func(i int) []int32 {
			var o []int32
			for _, h := range Must(db.Search(s.At(i), 10, nil)) {
				o = append(o, int32(Must(strconv.Atoi(h.ID))))
			}
			return o
		})})
		if writes > 0 {
			Mixed(lib, n, writes, 2, func(i int) { Must(db.Search(s.At(i%s.N()), 10, nil)) },
				func(doc, r int) { Check(db.Put(store.Doc{ID: strconv.Itoa(doc), Vector: row(r)})) })
		}
		t := time.Now()
		Check(db.Close())
		c := time.Since(t).Seconds()
		t = time.Now()
		db = Must(open(dir, s.Dim, metric))
		Emit(map[string]any{"close_s": c, "reopen_s": time.Since(t).Seconds(), "docs": db.Len()})
		Check(db.Close())
	case "vecgo":
		ctx := context.Background()
		t0 = time.Now()
		db := Must(vecgo.Open(ctx, vecgo.Local(dir), vecgo.Create(s.Dim, vecgo.MetricL2), vecgo.WithMemoryLimit(0)))
		var ids []vecgo.ID
		back := map[vecgo.ID]int32{}
		for a := 0; a < n; a += batch {
			var v [][]float32
			for i := a; i < min(n, a+batch); i++ {
				v = append(v, row(i))
			}
			ids = append(ids, Must(db.BatchInsert(ctx, v, nil, nil))...)
			Check(db.Commit(ctx))
		}
		fill(map[string]any{"segments": db.Stats().SegmentCount})
		for i, id := range ids {
			back[id] = int32(i)
		}
		var st vecgo.QueryStats
		Must(db.Search(ctx, s.At(0), 10, vecgo.WithStats(&st)))
		Emit(map[string]any{"explain": st.Explain(), "recall_default": recall(func(i int) []int32 {
			var o []int32
			for _, h := range Must(db.Search(ctx, s.At(i), 10, vecgo.WithoutData())) {
				o = append(o, back[h.ID])
			}
			return o
		})})
		if writes > 0 {
			Mixed(lib, n, writes, 2, func(i int) { Must(db.Search(ctx, s.At(i%s.N()), 10, vecgo.WithoutData())) },
				func(doc, r int) { ids[doc] = Must(db.Replace(ctx, ids[doc], row(r), nil, nil)); Check(db.Commit(ctx)) })
		}
		t := time.Now()
		Check(db.Close())
		c := time.Since(t).Seconds()
		t = time.Now()
		db = Must(vecgo.Open(ctx, vecgo.Local(dir)))
		Emit(map[string]any{"close_s": c, "reopen_s": time.Since(t).Seconds(), "docs": db.Stats().RowCount})
		Check(db.Close())
	}
}
