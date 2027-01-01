// sz set n batch writes: as st, for zvec through its Go SDK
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
	set := os.Args[1]
	n, batch, writes := Must(strconv.Atoi(os.Args[2])), Must(strconv.Atoi(os.Args[3])), Must(strconv.Atoi(os.Args[4]))
	s, train := Load(root, set, true)
	data := F32(train)
	dir := Must(os.MkdirTemp(root+"/work", "zvec"))
	defer os.RemoveAll(dir)
	Check(zvec.Initialize(nil))
	metric := zvec.MetricTypeL2
	if set == "cohere" {
		metric = zvec.MetricTypeIP
	}
	sch := zvec.NewCollectionSchema("t")
	f := zvec.NewFieldSchema("v", zvec.DataTypeVectorFP32, false, uint32(s.Dim))
	Check(f.SetIndexParams(Must(zvec.NewHNSWIndexParams(metric, 16, 200))))
	Check(sch.AddField(f))
	doc := func(id, row int) *zvec.Doc {
		d := zvec.NewDoc()
		d.SetPK(strconv.Itoa(id))
		Check(d.AddVectorFP32Field("v", data[row*s.Dim:(row+1)*s.Dim]))
		return d
	}
	t0 := time.Now()
	col := Must(zvec.CreateAndOpen(dir+"/c", sch, nil))
	for a := 0; a < n; a += batch {
		var docs []*zvec.Doc
		for i := a; i < min(n, a+batch); i++ {
			docs = append(docs, doc(i, i))
		}
		r := Must(col.Insert(docs))
		if r.ErrorCount != 0 {
			panic(r)
		}
		for _, d := range docs {
			d.Destroy()
		}
	}
	load := time.Since(t0).Seconds()
	Check(col.Optimize())
	Emit(map[string]any{"lib": "zvec", "set": set, "n": n, "batch": batch, "load_s": load, "fill_s": time.Since(t0).Seconds(), "rss_mb": Status("VmRSS") - float64(len(data))/262144})
	if writes > 0 {
		Mixed("zvec", n, writes, 2, func(i int) {
			q := zvec.NewSearchQuery()
			defer q.Destroy()
			Check(q.SetFieldName("v"))
			Check(q.SetQueryVector(s.At(i % s.N())))
			Check(q.SetTopK(10))
			p := zvec.NewHNSWQueryParams(200, 0, false, false)
			Check(q.SetHNSWParams(p))
			zvec.FreeDocs(Must(col.Query(q)))
		}, func(id, row int) {
			d := doc(id, row)
			Must(col.Upsert([]*zvec.Doc{d}))
			d.Destroy()
		})
	}
	Check(col.Close())
}
