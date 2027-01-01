// zv build|search set none|int8 M efs: zvec through its official Go SDK
package main

import (
	"os"
	"strconv"
	"time"

	zvec "github.com/zvec-ai/zvec-go"
	. "gobench/common"
)

func main() {
	root := os.Getenv("S")
	cmd, set, kind, m := os.Args[1], os.Args[2], os.Args[3], Must(strconv.Atoi(os.Args[4]))
	s, train := Load(root, set, true)
	lib := "zvec-" + kind + "-M" + os.Args[4]
	path := root + "/idx/" + set + "-" + lib
	base := Status("VmRSS")
	c := zvec.NewConfigData()
	Check(c.SetQueryThreadCount(1))
	Check(c.SetOptimizeThreadCount(4))
	Check(zvec.Initialize(c))
	metric := zvec.MetricTypeL2
	if set == "cohere" {
		metric = zvec.MetricTypeIP
	}
	t0 := time.Now()
	if cmd == "build" {
		data := F32(train)
		Check(os.RemoveAll(path))
		sch := zvec.NewCollectionSchema("t")
		f := zvec.NewFieldSchema("v", zvec.DataTypeVectorFP32, false, uint32(s.Dim))
		p := Must(zvec.NewHNSWIndexParams(metric, m, 200))
		if kind == "int8" {
			Check(p.SetQuantizeType(zvec.QuantizeTypeInt8))
		}
		Check(f.SetIndexParams(p))
		Check(sch.AddField(f))
		t0 = time.Now()
		col := Must(zvec.CreateAndOpen(path, sch, nil))
		n := len(data) / s.Dim
		for a := 0; a < n; a += 1000 {
			var docs []*zvec.Doc
			for i := a; i < min(n, a+1000); i++ {
				d := zvec.NewDoc()
				d.SetPK(strconv.Itoa(i))
				Check(d.AddVectorFP32Field("v", data[i*s.Dim:(i+1)*s.Dim]))
				docs = append(docs, d)
			}
			Must(col.Insert(docs))
			for _, d := range docs {
				d.Destroy()
			}
		}
		load := time.Since(t0).Seconds()
		Check(col.Optimize())
		Emit(map[string]any{"set": set, "lib": lib, "load_s": load, "build_s": time.Since(t0).Seconds(), "peak_mb": Status("VmHWM")})
		Check(col.Close())
		return
	}
	col := Must(zvec.Open(path, nil))
	open := time.Since(t0).Seconds()
	rss := Status("VmRSS") - base
	if len(os.Args) > 6 {
		MinTime = time.Duration(Must(strconv.Atoi(os.Args[6]))) * time.Millisecond
	}
	refine := kind == "int8" && os.Getenv("REFINE") != ""
	if refine {
		lib += "-refine"
	}
	Sweep(s, lib, Ints(os.Args[5]), []int{1, 4}, func(ef, i int) []int32 {
		q := zvec.NewSearchQuery()
		defer q.Destroy()
		Check(q.SetFieldName("v"))
		Check(q.SetQueryVector(s.At(i)))
		Check(q.SetTopK(10))
		p := zvec.NewHNSWQueryParams(ef, 0, false, refine)
		Check(q.SetHNSWParams(p))
		docs := Must(col.Query(q))
		out := make([]int32, len(docs))
		for j, d := range docs {
			out[j] = int32(Must(strconv.Atoi(d.GetPK())))
		}
		zvec.FreeDocs(docs)
		return out
	})
	Emit(map[string]any{"set": set, "lib": lib, "open_s": open, "mem_open_mb": rss, "mem_after_mb": Status("VmRSS") - base})
	Check(col.Close())
}
