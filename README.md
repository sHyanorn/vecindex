# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/sHyanorn/vecindex.svg)](https://pkg.go.dev/github.com/sHyanorn/vecindex)

vecindex is a Go library that finds the vectors nearest to a query inside your program, without a server. It finds ten among 100,000 documents in about 1 ms on one core, and 0.9956 of the ten nearest on average. chromem-go, which compares the query with every document and so finds all, takes 59 to 62 ms on four ([record](bench-results/ann/store)). The main limit is that all vectors have to fit on one machine.

Package `store` keeps documents on disk: string IDs, texts, fields to filter by, and vectors. Package `hnsw` is the index alone, an HNSW graph ([Malkov and Yashunin](https://arxiv.org/abs/1603.09320)) over float32 rows under int32 labels. Both use no cgo, and their one dependency is `golang.org/x/sys`.

- **Speed on amd64.** On four public datasets one thread of v0.11.0 answered 0.80 to 1.61 times as many queries per second as the C++ library hnswlib, on a server without AVX-512. On a machine with it v0.12.0 ran at 1.17 to 1.66 times hnswlib's speed at the same settings ([figures](docs/BENCHMARKS.md#at-a-glance)).
- **Speed on arm64.** Over 1,000,000 rows of sift, on two machines with a Neoverse-N2, one thread of v0.13.0 answered 2.57 to 2.71 times as many queries as hnswlib and 1.29 to 1.34 times as many as FAISS, at recall 0.95 and 0.99 ([record](bench-results/ann/arm64/table.md)).
- **Changes while it serves.** You insert and delete rows while searches run.
- **Filters.** A search within a few allowed rows, such as one customer's, is exact.
- **Files.** Documents survive a kill at any moment. An index is loaded without building it again, or searched in a mapped file.
- **Repeatable results.** A build on one goroutine gives the same graph, file and hits, to the bit, on amd64 and arm64.

If comparing the query with every row is fast enough, do that with `vec.Dot32Rows`, which is exact and scores by the inner product: for the cosine scale rows and query with `vec.Normalize` first. The query has to have the length of a row, and nothing tells if it has not. If you need a server, replicas or filters by range, take a vector database.

## Install

In a module, with Go 1.26 or later:

```bash
go get github.com/sHyanorn/vecindex/store@latest
```

This page describes v0.16.0.

## Search documents

This goes into `main`, with the imports `fmt`, `log`, `github.com/sHyanorn/vecindex/hnsw` and `github.com/sHyanorn/vecindex/store`:

```go
s, err := store.Open("data", 2, hnsw.Cosine) // a directory, for vectors of 2 values
if err != nil {
	log.Fatal(err)
}
defer s.Close()
err = s.Put(
	store.Doc{ID: "faq-1", Text: "How to pay", Fields: map[string]string{"customer": "a"}, Vector: []float32{2, 0}},
	store.Doc{ID: "faq-2", Text: "Where to pay", Fields: map[string]string{"customer": "a"}, Vector: []float32{0.8, 0.6}},
	store.Doc{ID: "faq-3", Text: "Who pays", Fields: map[string]string{"customer": "b"}, Vector: []float32{2, 1}},
)
if err != nil {
	log.Fatal(err)
}
hits, err := s.Search([]float32{2, 1}, 10, map[string]string{"customer": "a"}) // nil searches all documents
if err != nil {
	log.Fatal(err)
}
for _, h := range hits {
	fmt.Printf("%s, cosine %.2f: %s\n", h.ID, h.Score, h.Text)
}
// faq-2, cosine 0.98: Where to pay
// faq-1, cosine 0.89: How to pay
```

- You make the vectors with an embedding model, the same one for documents and queries. [An example](docs/REFERENCE.md#in-a-service) asks Ollama for them.
- `Put` replaces the document that has the same ID. There are `Delete`, `Get` and `Len` too, and `All` yields the documents that have given fields.
- A write that returned nil is there after a kill. The store saves itself in the background.
- **To fill a store**, `Put` a thousand documents or more at a time, which works on all cores. 200,000 rows of 128 values take 17 to 18 s on 4 cores of an Intel Xeon at 2.1 GHz, and 54 to 60 s on one. Of 768 values they take 66 to 75 s on the 4 ([record](bench-results/ann/fill)).
- A search can miss a document. If that matters to you, [call `SetEf(1000)`](docs/REFERENCE.md#what-a-search-finds), which takes longer.
- **To save memory**, `store.OpenBytes` keeps the vectors in one byte a value. 200,000 documents of 768 values take 504 MB, and 1,518 with float32 ([record](bench-results/ann/bytes/release/fill.txt)). **[Measure on your own vectors first](docs/REFERENCE.md#one-byte-a-value)**: some lose more, such as 0.876 of the ten nearest for 0.915, and that cannot be seen from them. `Get` returns rounded values, so keep your vectors elsewhere.

## In a service

- [examples/service](examples/service/main.go) puts a store behind HTTP.
- **Errors.** `Search` refuses a query with too few or too many values, with a NaN or an infinite one, of a Euclidean length above 1e18, or by `Cosine` of zeros. Answer 400 to each error of a `Search` but `os.ErrClosed`, which `errors.Is` finds once a store is closed. A `Put` can also fail by a full disk.
- **A new index each night** goes into a store of its own, which the service takes while it answers. `Get`, `Len` and `All` of a closed store find nothing, without an error.
- **A category that is A or B** takes one search for each, merged by `Score`.

[The reference](docs/REFERENCE.md#in-a-service) leads to the code.

## Build and search an index

```go
data := []float32{ // node i is row i
	2, 0,
	0.8, 0.6,
	0, 5,
	-1, 0,
}
q := []float32{2, 1}
ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.Cosine})
if err != nil {
	log.Fatal(err)
}
var file bytes.Buffer
if _, err := ix.WriteAligned(&file); err != nil {
	log.Fatal(err)
}
ix, err = hnsw.View(file.Bytes(), data, 2) // checks the rows against the file's CRC-32
if err != nil {
	log.Fatal(err)
}
skip := func(id int32) bool { return id == 0 }
hits, err := ix.Search(q, 2, 100, skip)
if err != nil {
	log.Fatal(err)
}
for _, h := range hits {
	fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
}
// node 1, cosine 0.98
// node 2, cosine 0.45
allowed := []int32{1, 3} // increasing node IDs
hits, err = ix.SearchFiltered(q, 2, 100, allowed)
if err != nil {
	log.Fatal(err)
}
for _, h := range hits {
	fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
}
// node 1, cosine 0.98
// node 3, cosine -0.89
```

- Node i is row i. The index uses your slice, so leave it unchanged.
- `ef` is the number of candidates a search keeps. A larger one finds more of the true neighbors and takes longer.
- A hit is a `vec.Hit`. `skip` returns true for a node to leave out, the other way round than the filters of hnswlib and FAISS, and may be nil.
- `SearchFiltered` scores each allowed row while there are few, and searches the graph above [a limit](docs/REFERENCE.md#searchfiltered). IDs that do not increase, or are no nodes, are an error. You keep the list of each customer's rows, which `store` does for you.
- `Workers: runtime.GOMAXPROCS(0)` builds on every core. The graph can then differ from build to build.
- Any number of goroutines may search a built index at once.
- `SearchFunc` searches by a distance you compute, such as one over [int8 or binary codes](docs/REFERENCE.md#vec) of the rows.

## Which metric

`Config.Metric` chooses what a graph links and searches by.

| Metric | Take it for | Score of a hit |
|---|---|---|
| `Cosine` | embeddings compared by cosine, as most are, of any length | the cosine |
| `InnerProduct`, the zero value | vectors trained for the dot product, whose length is part of the score. For unit rows `Cosine` gives the same order, and [keeps finding them after many changes](docs/REFERENCE.md#what-a-search-finds) | the inner product |
| `L2` | vectors compared by Euclidean distance, such as SIFT descriptors | minus the squared distance |

A higher score is better. That of `L2` has the distance squared, where pgvector's `<->` takes the root.

On rows meant for the cosine `InnerProduct` ranks long ones too high: above, node 2 would come first.

A graph by `InnerProduct` can miss most of the best rows without an error. Compare its hits with a scan by `vec.Dot32Rows` on queries of your own, and if it misses many, [add a value to each row](docs/REFERENCE.md#a-graph-by-inner-product-that-misses). Over the attention keys of two language models it finds 0.08 and 0.27 of the ten best at `ef` 200, and hnswlib 0.07 and 0.24. Over passages by two text models trained for the dot product and the tracks of a recommender v0.12.0 finds 0.976 to 0.996 ([record](bench-results/ann/inner)).

`Cosine` keeps your rows as they are, adds 4 bytes a row and refuses a row of zeros. It searches 4% slower than `InnerProduct` over rows and queries scaled with `vec.Normalize`, which gives the same order ([record](bench-results/ann/cosine)).

## Inserts and deletes

An `Index` never changes. A `Mutable` takes inserts and deletes under labels you choose, and searches run meanwhile ([example](docs/REFERENCE.md#mutable)).

- `NewMutable` allocates all its slots at once and copies each row. An insert into a full index is an error, and `Grow` adds slots.
- `InsertAll` inserts many rows on several goroutines. `NewMutableFrom` turns a built index into a `Mutable`.
- Deleted rows keep their slots until [a repair](docs/REFERENCE.md#repairs), which goes on in parts with the deletes. Make 1.25 slots for each row that is to be live at a time, and 1.5 for one-hot rows and the like. With fewer an insert can wait for a whole repair. A `store` gets more by itself.

[The reference](docs/REFERENCE.md#mutable) lists every method and who waits for whom.

## Save and load

| Type | Save | Load | The file holds |
|---|---|---|---|
| `Index` | `hnsw.WriteFile(path, x.WriteAligned)` | `View` | the graph; you keep the rows |
| `Mutable` | `hnsw.WriteFile(path, m.WriteTo)` | `ReadMutable` | the graph and the rows |

- `WriteFile` leaves the old file whole until the new one is on the disk. A crash loses the writes after the last save, unless you log them, as `store` does.
- `View` searches the file's bytes in place, so a mapped file is not read into the heap. Rows that are not those of the graph are an error. [Most changed bits](docs/REFERENCE.md#files) of the graph go unseen, so keep a checksum of a file that can be damaged.
- `ReadMutable` returns an error if the file was cut, extended or changed in any byte.

## Limits

Those of `store` are [in the reference](docs/REFERENCE.md#store). In `hnsw`:

- `Build` and `Insert` refuse a row with a NaN or infinite value.
- Equal rows, such as templates, are all found and hide no others. An index that v0.9.0 or earlier built may [need a repair](docs/REFERENCE.md#equal-rows) for that.
- A group of [nearly equal rows](docs/REFERENCE.md#equal-rows) larger than `ef` can keep a search from the rows beside it, and from some of its own.
- Truncating a mapped file while `View` uses it can crash the process, and so can [unmapping it too early](docs/REFERENCE.md#files).
- `View` needs a little-endian CPU.

## Links

- [Reference](docs/REFERENCE.md): every method, file formats, concurrency, memory and costs
- Go documentation of the last release: [store](https://pkg.go.dev/github.com/sHyanorn/vecindex/store), [hnsw](https://pkg.go.dev/github.com/sHyanorn/vecindex/hnsw), [vec](https://pkg.go.dev/github.com/sHyanorn/vecindex/vec)
- [Changelog](CHANGELOG.md), [benchmarks](docs/BENCHMARKS.md), [design decisions](docs/DECISIONS.md), [license](LICENSE)
