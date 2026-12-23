# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/sHyanorn/vecindex.svg)](https://pkg.go.dev/github.com/sHyanorn/vecindex)

vecindex finds the vectors nearest to a query inside a Go program, without a server. It builds an HNSW graph ([Malkov and Yashunin](https://arxiv.org/abs/1603.09320)) over float32 vectors and searches it by cosine, inner product, Euclidean distance or a distance you compute. It uses no cgo, and its one dependency is `golang.org/x/sys`.

- **Speed.** One thread answers 0.76 to 1.11 times as many queries per second as hnswlib at the same recall ([numbers](#speed-and-recall)).
- **Changes while it serves.** You insert and delete rows while searches run.
- **Filters.** A search within a few allowed rows, such as one customer's, is exact.
- **Files.** You save an index and load it without building it again, or search it in a mapped file.
- **Repeatable results.** A build on one goroutine gives the same graph, file and hits every time, to the bit, on amd64 and arm64.

Take it if your program is in Go and its vectors fit on one machine. If comparing the query with every row is fast enough, do that: it is exact, and `vec.Dot32Rows` does it. If you need a server, replicas or queries over other fields, take a vector database.

## Install

v0.9.0 and later need Go 1.26 or later, earlier versions Go 1.27.3.

```bash
go get github.com/sHyanorn/vecindex/hnsw@latest
```

The examples on this page need v0.9.0 or later, or the main branch: `go get github.com/sHyanorn/vecindex/hnsw@main`.

## Build and search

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

`Cosine` keeps your rows as they are and adds 4 bytes a row. It refuses a row of zeros. It searches 4% slower than `InnerProduct` ([record](bench-results/ann/cosine)). To avoid that, scale rows and queries with `vec.Normalize` and use `InnerProduct`.

## Inserts and deletes

An `Index` never changes. A `Mutable` takes inserts and deletes under labels you choose.

```go
rows, q := []float32{2, 0, 0.8, 0.6, 0, 5, -1, 0}, []float32{2, 1}
m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0), Metric: hnsw.Cosine})
if err != nil {
	log.Fatal(err)
}
for i := range 4 {
	if err := m.Insert(int32(10+i), rows[2*i:2*i+2]); err != nil {
		log.Fatal(err)
	}
}
if err := m.Delete(11); err != nil {
	log.Fatal(err)
}
for _, h := range m.Search(q, 2, 100, nil) {
	fmt.Printf("label %d, cosine %.2f\n", h.ID, h.Score)
}
fmt.Printf("%d live, %d deleted, %d slots\n", m.Len(), m.Deleted(), m.Cap())
// label 10, cosine 0.89
// label 12, cosine 0.45
// 3 live, 0 deleted, 8 slots
```

- A `Mutable` copies each row. Labels are int32.
- `NewMutable` allocates all its slots at once. An insert into a full index is an error, and `Grow` adds slots.
- `NewMutableFrom` turns a built index into a `Mutable`. For 100,000 rows of 100 values that took 0.07 to 0.13 s, where an `Insert` per row took 53 to 70 s.
- Searches run during inserts. Writes run one at a time.
- Deleted rows stay in the graph until they are a tenth of it. The `Delete` that reaches this share repairs the graph, and all writes wait for it: 1.0 to 1.2 s with `Workers: 4` and 3.4 to 3.8 s with one, on 100,000 rows of 384 values ([record](bench-results/ann/mutable-load)). Searches go on meanwhile.

[The reference](docs/REFERENCE.md#mutable) lists every method and says who waits for whom.

## Save and load

| Type | Save | Load | The file holds |
|---|---|---|---|
| `Index` | `WriteAligned` | `View` | the graph; you keep the rows |
| `Mutable` | `WriteTo` | `ReadMutable` | the graph and the rows |

- `View` searches the file's bytes in place, so a mapped file is not read into the heap. It returns an error if the rows are not the ones the graph was built over. It has no checksum of the graph itself, and [most changed bits](docs/REFERENCE.md#files) go unseen. Keep a checksum of the file yourself if it is copied or stored where it can be damaged.
- `ReadMutable` returns an error if the file was cut, extended or changed in any byte.
- Never save over the old file: a crash partway loses both. Write a temporary file, sync it, and rename it over the old one, as `save` in [example_test.go](hnsw/example_test.go) does.
- A crash loses the writes after the last save, unless you log them.

## A service to copy

[examples/service](examples/service/main.go) puts a `Mutable` behind HTTP. It adds string IDs, a text for each document and a filter by customer. It logs each write before it confirms it, so a killed process comes back with every confirmed write. You can run it without cloning this repository:

```bash
go run github.com/sHyanorn/vecindex/examples/service@latest -dir . -dim 3
curl localhost:8080/write -d '{"id": "a", "customer": "acme", "text": "red shoes", "vector": [1, 2, 3]}'
curl localhost:8080/search -d '{"customer": "acme", "vector": [1, 2, 2], "k": 10}'
curl localhost:8080/read -d '{"id": "a"}'
```

`text` and `/read` need v0.10.0 or later. The vector of a text comes from an embedding model, the same one for the documents and the queries. In Python, `SentenceTransformer("all-MiniLM-L6-v2").encode(text)` returns 384 values, as many as a new index takes without `-dim`.

## Speed and recall

Queries per second on one thread, vecindex / hnswlib v0.9.0, and their ratio:

| Dataset | Rows | At recall@10 0.90 | At recall@10 0.95 |
|---|---|---|---|
| glove-100-angular | 1,183,514 | 3016 / 3032, 0.99 | 1164 / 1168, 1.00 |
| nytimes-256-angular | 289,761 | 3934 / 3751, 1.05 | 1435 / 1288, 1.11 |
| yandex-200-cosine | 1,000,000 | 6059 / 5864, 1.03 | 3148 / 4137, 0.76 |

The machine is a laptop with an Intel Core Ultra 7 256V, under WSL 2. hnswlib is called from Python and its times include the calls, one per query, or one for all queries where that was faster: 4137. vecindex is v0.4.0. In nytimes 40,793 rows are copies of others, so its row does not describe v0.10.0, which [finds more](bench-results/ann/copies/README.md#nytimes) at the same `ef`. [BENCHMARKS.md](docs/BENCHMARKS.md) has the protocol, every point, the curves, and faiss and coder/hnsw.

Recall@10 on FiQA's 57,638 documents (BGE-base-en-v1.5) is 0.9265 at `ef` 40 and 0.9921 at `ef` 200, measured by [retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0.

## Limits

- `Search` and `SearchFiltered` panic if the query's length is not the index's `Dim()`. Check vectors from your clients first.
- `SearchFiltered` panics if the allowed IDs are not increasing.
- A query with a NaN or infinite value is not refused: its hits score NaN or infinite. Under `Cosine` the hits of a query of zeros score NaN too.
- `Build` and `Insert` refuse a row with a NaN or infinite value.
- Equal rows, such as templates, empty texts or rows loaded twice, are all found and hide no others, however many there are. An index that v0.9.0 or earlier built can miss rows if one occurs more than `M` times. If it does or you do not know, [repair or rebuild it, and save it](docs/REFERENCE.md#equal-rows).
- Some rows are never found, because pruning can remove every link to a node: a few in 10,000 in most sets, many of a large group of [nearly equal rows](docs/REFERENCE.md#equal-rows), and by `InnerProduct` many rows much shorter than the others. `Reachable` and `Unreachable` [count them](docs/REFERENCE.md#rows-never-found).
- Truncating a mapped file while `View` uses it can crash the process.
- `View` needs a little-endian CPU.
- `Index.WriteTo` and `Read` are an older format for inner product only. `Read` does not check that the rows are the right ones.
- v0.8.0 and earlier refuse the files of `Cosine` and `L2` indexes.

## Links

- [Reference](docs/REFERENCE.md): every method, file formats, concurrency, memory and measured costs
- Go documentation of the last release: [hnsw](https://pkg.go.dev/github.com/sHyanorn/vecindex/hnsw), [vec](https://pkg.go.dev/github.com/sHyanorn/vecindex/vec)
- [Changelog](CHANGELOG.md), [benchmarks](docs/BENCHMARKS.md), [design decisions](docs/DECISIONS.md)
- [License](LICENSE)
