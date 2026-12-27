# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/sHyanorn/vecindex.svg)](https://pkg.go.dev/github.com/sHyanorn/vecindex)

vecindex is a Go library that finds the vectors nearest to a query inside your program, without a server. On four public datasets one thread of v0.11.0 answered 0.80 to 1.61 times as many queries per second as the C++ library hnswlib, at recall 0.90 and 0.95 on a server without AVX-512. The main limit is that it runs on one machine, and all vectors have to fit there.

It builds an HNSW graph ([Malkov and Yashunin](https://arxiv.org/abs/1603.09320)) over float32 vectors. It searches by cosine, inner product, Euclidean distance or a distance you compute. It uses no cgo, and its one dependency is `golang.org/x/sys`.

Package `store` keeps documents on disk: string IDs, texts, fields to filter by, and vectors. Package `hnsw` is the index alone, over rows under int32 labels.

- **Speed.** At the same settings one thread of v0.11.0 was 1.05 to 1.15 times as fast as hnswlib on two servers, by the median of each dataset. On a third machine it ran at 0.86 to 1.11 times hnswlib's speed, and v0.12.0 at 1.17 to 1.66 times. v0.12.0 uses AVX-512, as hnswlib does on two of the four datasets ([numbers](#speed-and-recall)). v0.13.0 adds assembly for arm64, such as Apple's M chips and Graviton: on two machines with a Neoverse-N2 one thread answered 2.57 to 2.71 times as many queries as hnswlib and 1.29 to 1.34 times as many as FAISS ([record](bench-results/ann/arm64)).
- **Changes while it serves.** You insert and delete rows while searches run.
- **Filters.** A search within a few allowed rows, such as one customer's, is exact.
- **Files.** Documents survive a kill at any moment. An index is loaded without building it again, or searched in a mapped file.
- **Repeatable results.** A build on one goroutine gives the same graph, file and hits every time, to the bit, on amd64 and arm64.

Take it if your program is in Go. If comparing the query with every row is fast enough, do that: it is exact, and `vec.Dot32Rows` does it. If you need a server, replicas or filters by range, take a vector database.

## Install

In a module of yours (`go mod init`), with Go 1.26 or later:

```bash
go get github.com/sHyanorn/vecindex/store@latest
```

This page describes v0.12.0.

## Search documents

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

- You make the vectors with an embedding model, the same one for the documents and the queries. In Python, `SentenceTransformer("all-MiniLM-L6-v2").encode(text)` returns 384 values.
- `Put` replaces the document that has the same ID. There are `Delete`, `Get`, `All` and `Len` too.
- A write that returned nil is there after a kill. The store saves itself in the background.
- On 100,000 documents of 384 values a search takes 0.9 to 1.0 ms and finds 0.9956 of the ten nearest. chromem-go v0.7.0, which compares the query with every document, takes 59 to 62 ms and finds all. It loads them in 1.8 to 1.9 s, and `store` in 24 to 27 s, where v0.12.0 takes 44 to 47 s and v0.11.1 46 to 48 s ([record](bench-results/ann/store)).
- **To fill a store**, `Put` a thousand documents or more at a time. That works on all cores: 200,000 rows of 128 values take 17 to 18 s on 4 cores, where one core takes 54 to 60 s ([record](bench-results/ann/fill)).
- The times of these two points are of one machine with 4 cores of an Intel Xeon at 2.1 GHz (family 6, model 207). Others on this page are of other machines.
- **To save memory**, `store.OpenBytes` keeps the vectors in one byte a value. With 200,000 documents of 768 values a process in use has 504 MB, where it is 1,518 MB with float32 ([record](bench-results/ann/bytes/release/fill.txt)). It finds a little less: 0.986 of the ten nearest for 0.995 on such vectors. **Do not take it for vectors of which one value is far larger than the others**, such as those of CLIP: it finds much less there. [Measure the loss on your own vectors](docs/REFERENCE.md#one-byte-a-value) first. `Get` then returns the rounded values, so keep your vectors elsewhere if you need them again.
- [examples/service](examples/service/main.go) puts a store behind HTTP. [The reference](docs/REFERENCE.md#store) has the files, the waits and the limits.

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
for _, h := range ix.Search(q, 2, 100, skip) {
	fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
}
// node 1, cosine 0.98
// node 2, cosine 0.45
allowed := []int32{1, 3} // increasing node IDs
for _, h := range ix.SearchFiltered(q, 2, 100, allowed) {
	fmt.Printf("node %d, cosine %.2f\n", h.ID, h.Score)
}
// node 1, cosine 0.98
// node 3, cosine -0.89
```

- Node i is row i. The index uses your slice without copying it, so leave the slice unchanged.
- `ef` is the number of candidates a search keeps. A larger `ef` finds more of the true neighbors and takes longer.
- `skip` leaves nodes out of the results. It may be nil.
- `SearchFiltered` scores each allowed row while there are few, and searches the graph above [a limit](docs/REFERENCE.md#searchfiltered).
- `Workers: runtime.GOMAXPROCS(0)` builds on every core. The graph can then differ from build to build.
- Any number of goroutines may search a built index at once.
- `SearchFunc` searches by a distance you compute, such as one over [int8 or binary codes](docs/REFERENCE.md#vec) of the rows.

## Which metric

`Config.Metric` chooses what a graph links and searches by.

| Metric | Take it for | Score of a hit |
|---|---|---|
| `Cosine` | embeddings compared by cosine, as most are, of any length | the cosine |
| `InnerProduct`, the zero value | vectors trained for the dot product, whose length is part of the score, and unit rows | the inner product |
| `L2` | vectors compared by Euclidean distance, such as SIFT descriptors | minus the squared distance |

A higher score is better under each metric.

`InnerProduct` does not check lengths. On rows meant for the cosine it ranks long ones too high: above, node 2 would come first.

A graph by `InnerProduct` can miss most of the best rows without an error, so compare its hits with a scan by `vec.Dot32Rows` on queries of your own, and [add a value to each row](docs/REFERENCE.md#a-graph-by-inner-product-that-misses) if it does. Over the attention keys of two language models it finds 0.08 and 0.27 of the ten best at `ef` 200, and hnswlib 0.07 and 0.24. Over passages by two text models trained for the dot product, and over the tracks of a recommender, it finds 0.976 to 0.996 ([record](bench-results/ann/inner)).

`Cosine` keeps your rows as they are and adds 4 bytes a row. It refuses a row of zeros. It searches 4% slower than `InnerProduct` ([record](bench-results/ann/cosine)). To avoid that, scale rows and queries with `vec.Normalize` and use `InnerProduct`.

## Inserts and deletes

An `Index` never changes. A `Mutable` takes inserts and deletes under labels you choose ([example](docs/REFERENCE.md#mutable)).

- A `Mutable` copies each row. Labels are int32.
- `NewMutable` allocates all its slots at once. An insert into a full index is an error, and `Grow` adds slots.
- `NewMutableFrom` turns a built index into a `Mutable`, in about 0.1 s for 100,000 rows of 100 values, where an `Insert` per row took 53 to 70 s.
- Searches run during inserts. Writes run one at a time.
- Deleted rows stay in the graph until they are a tenth of it. From then on every eighth `Delete` does a part of a repair that takes them out, so that no write waits for all of it while there is a free slot. An insert that finds none does all of the repair: 0.8 s with 60,000 rows of 128 values. So make 1.25 slots for each row that is to be live at a time, and 1.5 for one-hot rows and the like ([record](bench-results/ann/write-wait/slots.txt)). Package `store` gets more slots by itself. Searches go on.

[The reference](docs/REFERENCE.md#mutable) lists every method and says who waits for whom.

## Save and load

| Type | Save | Load | The file holds |
|---|---|---|---|
| `Index` | `WriteAligned` | `View` | the graph; you keep the rows |
| `Mutable` | `WriteTo` | `ReadMutable` | the graph and the rows |

- `View` searches the file's bytes in place, so a mapped file is not read into the heap. It returns an error if the rows are not the ones the graph was built over. [Most changed bits](docs/REFERENCE.md#files) of the graph go unseen, so keep a checksum of a file that can be damaged.
- `ReadMutable` returns an error if the file was cut, extended or changed in any byte.
- Never save over the old file: a crash partway loses both. Write a temporary file, sync it, and rename it over the old one, as `save` in [example_test.go](hnsw/example_test.go) does.
- A crash loses the writes after the last save, unless you log them, as `store` does.

## Speed and recall

Queries per second on one thread, vecindex v0.11.0 / hnswlib v0.9.0, and their ratio:

| Dataset | Rows | At recall@10 0.90 | At recall@10 0.95 |
|---|---|---|---|
| sift-128-euclidean, by `L2` | 1,000,000 | 11377 / 11272, 1.01 | 6917 / 6509, 1.06 |
| glove-100-angular | 1,183,514 | void, passes too far apart | 870 / 852, 1.02 |
| yandex-200-cosine | 1,000,000 | 4795 / 4696, 1.02 | 2669 / 3316, 0.80 |
| nytimes-256-angular | 289,761 | 4413 / 2735, 1.61 | 1045 / 986, 1.06 |

This is a rented server with an AMD EPYC 7713, a CPU without AVX-512. On a second one, with an AMD EPYC 9655P and AVX-512, the ratios are 1.17 and 1.14 on sift and 1.09 and 1.05 on glove. hnswlib used AVX-512 on sift there, and has no such code for the 100 values of glove. It also uses it for 256, 384, 768 and 1,536 values, which were not timed there. v0.11.0 runs on AVX2 alone.

[BENCHMARKS.md](docs/BENCHMARKS.md#s4-v0110-on-two-rented-servers) has the protocol, every point and the curves.

What to know about these numbers:

- A figure is the fastest measured setting that reaches the recall. A library that just misses it is read at the next, slower one. The 0.80 and the 1.61 come from that: one library missed by less than 0.002.
- Two comparisons were added after the results were seen. At the same settings the datasets' medians are 1.05 to 1.12 times hnswlib's speed on the first server, and 1.07 and 1.15 on the second. The other is weaker evidence: a third machine with AVX-512 that other programs shared, at one setting per dataset ([record](bench-results/ann/avx512)). The ratios there:

  | | sift | glove | yandex | nytimes |
  |---|---|---|---|---|
  | v0.11.0 | 1.11 | 0.99 | 1.05 | 0.86 |
  | v0.12.0 | 1.66 | 1.30 | 1.37 | 1.17 |

- hnswlib is called from Python with one query per call, or with all in one call where that was more than 3% faster.
- p99 was 1.3 to 1.8 times hnswlib's on sift, glove and yandex on the first server, by the median of each dataset. It was no higher on nytimes and on the second server. [The cause is not found](docs/BENCHMARKS.md#slowest-searches).
- On nytimes v0.11.0 runs at 0.92 of v0.4.0's speed at recall 0.95, and at 1.37 at 0.90.

## Limits

Those of `store` are [in the reference](docs/REFERENCE.md#store). In `hnsw`:

- `Search` and `SearchFiltered` panic if the query's length is not the index's `Dim()`. Check vectors from your clients first.
- `SearchFiltered` panics if the allowed IDs are not increasing.
- A query with a NaN or infinite value is not refused: its hits score NaN or infinite. Under `Cosine` the hits of a query of zeros score NaN too.
- `Build` and `Insert` refuse a row with a NaN or infinite value.
- Equal rows, such as templates, empty texts or rows loaded twice, are all found and hide no others, however many there are. An index that v0.9.0 or earlier built can miss rows if one occurs more than `M` times. If it does or you do not know, [repair or rebuild it, and save it](docs/REFERENCE.md#equal-rows).
- A group of [nearly equal rows](docs/REFERENCE.md#equal-rows) larger than `ef` can keep a search from the rows beside it, and from some of its own.
- Truncating a mapped file while `View` uses it can crash the process.
- `View` needs a little-endian CPU.

## Links

- [Reference](docs/REFERENCE.md): every method, file formats, concurrency, memory and measured costs
- Go documentation of the last release: [store](https://pkg.go.dev/github.com/sHyanorn/vecindex/store), [hnsw](https://pkg.go.dev/github.com/sHyanorn/vecindex/hnsw), [vec](https://pkg.go.dev/github.com/sHyanorn/vecindex/vec)
- [Changelog](CHANGELOG.md), [benchmarks](docs/BENCHMARKS.md), [design decisions](docs/DECISIONS.md)
- [License](LICENSE)
