# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)

Approximate nearest neighbor search in Go: an HNSW graph (Malkov and Yashunin, arXiv:1603.09320) searched by float32 inner product, or by a distance the caller gives, such as one over int8 or binary codes of the rows.

- **Float32 search and the `WriteTo` file format kept bit for bit since v0.1.0.** A hash test checks this on one configuration: a graph over 5,000 fixed vectors, the SHA-256 of its file and of the hits of 100 queries in six search settings, against values taken with the code of [recserve](https://github.com/sHyanorn/recserve) that the module started from. CI runs it on amd64, with and without AVX2, and on arm64.
- **Dot-product kernels equal their fixed-order definitions to the bit**, in Go and in AVX2 and FMA assembly, for lengths 0 to 300 and under fuzzing; `Dot32Rows` equals `Dot32` on every row; the int8 kernel equals the exact sum wrapped into int32.
- **Recall@10 of 0.9265 at ef 40 and 0.9921 at ef 200** against exact search on FiQA's 57,638 documents (Pyserini's BGE-base-en-v1.5 vectors, one graph), measured by [retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0 (its D038 and D040). With int8 codes steering the search and every candidate rescored exactly, it is 0.9259 and 0.9921.
- **0.76 to 1.11 times hnswlib's queries per second at recall@10 0.90 and 0.95, on one thread, at 8c689cc.** vecindex's QPS over hnswlib v0.9.0's, with the range over the passes: glove-100-angular 0.99 (0.98 to 1.01) at 0.90 and 1.00 (0.97 to 1.01) at 0.95, nytimes-256-angular 1.05 (1.04 to 1.06) and 1.11 (1.07 to 1.14), yandex-200-cosine 1.03 (1.00 to 1.06) and 0.76 (0.75 to 0.77), the latter against hnswlib's pass of all queries in one call; v0.3.0's search, timed in the same slots, ran at 0.63 to 0.87 times. An Intel Core Ultra 7 256V laptop under WSL 2; tables and curves in [Speed](#speed).
- **Searches a graph in place, such as from a file the caller maps into memory.** `View` serves a graph written by `WriteAligned` without copying it into the heap and, in the hash test's six search settings, returns the same hits as the graph it was written from, also from a file mapped read-only on Linux.

```mermaid
flowchart LR
    rows[("float32 rows<br>kept by the caller")]
    build["Build<br>HNSW graph"]
    ix["index"]
    file["WriteTo, Read<br>pinned format"]
    mapped["WriteAligned, View<br>searched in place"]
    search["Search<br>inner product, vec.Dot32"]
    func["SearchFunc<br>caller's distance, such as int8 or binary codes"]
    rows --> build --> ix
    ix <--> file
    ix <--> mapped
    ix --> search & func
```

## Use

```bash
go get github.com/sHyanorn/vecindex
```

```go
data := []float32{ // node i is row i
	1, 0,
	0.8, 0.6,
	0, 1,
	-1, 0,
}
ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
if err != nil {
	log.Fatal(err)
}
var file bytes.Buffer
if _, err := ix.WriteTo(&file); err != nil {
	log.Fatal(err)
}
ix, err = hnsw.Read(&file, data, 2)
if err != nil {
	log.Fatal(err)
}
skip := func(id int32) bool { return id == 0 }
for _, h := range ix.Search([]float32{1, 0}, 2, 100, skip) {
	fmt.Printf("node %d, inner product %.1f\n", h.ID, h.Score)
}
// node 1, inner product 0.8
// node 2, inner product 0.0
```

The example is `hnsw/example_test.go`, so `go test` checks its output. `Search` returns the best k of the nodes it finds, by inner product, ties to the lower ID. `ef` is the size of the result list of the layer-0 search, raised to k if it is smaller: a larger ef is slower and finds more of the true neighbors. A skip function keeps nodes out of the results but not out of the traversal. A built index is safe for concurrent searches.

`WriteAligned` writes the same graph in a second format, which `View` uses in place: the index's arrays are the bytes of the buffer, so a file mapped into memory, for example with `syscall.Mmap`, serves searches without being read into the heap. The buffer must start at a multiple of 4, as a mapped file does, and stay mapped and unchanged while the index is in use; a mapped file truncated meanwhile can crash the process, so replace a file by writing a new one and renaming it. `View` checks the graph as `Read` does, reading its levels, offsets and every list before it returns. A viewed graph writes the same `WriteTo` file and returns the same hits as the graph it was written from, also from a file mapped read-only on Linux (`hnsw/aligned_test.go`, `hnsw/mmap_test.go`).

`SearchFunc` searches the graph with a distance the caller gives, such as one computed from codes of the rows, and returns up to ef nodes it finds, nearest by that distance first, each scored −dist; `vec` has an int8 code (`FitInt8`, `Encode`, `Query`, `DotInt8`, D009) and a binary one (`SignBits`, `Hamming`, D010). With ef at least the node count, `SearchFunc` returns every node reachable on layer 0 from where its layer-0 search starts and not skipped, whatever the distance, as long as it returns no NaN; `StronglyConnected` tells when that is every node for any start (D011).

## What the tests pin

`hnsw/hash_test.go` builds a graph over 5,000 fixed vectors of 50 values with M 16, efConstruction 200, seed 1 and one goroutine. It checks the SHA-256 of the input (those vectors and 100 more used as queries), of `WriteTo`'s output, and of the hits of the 100 queries at ef 10, 50, 100 and 400, at ef 100 with odd IDs skipped, and at ef 10 with only the IDs divisible by 100 kept. The values were taken with recserve's code at 35a47a2. They hold with `vec.Dot32` in AVX2 assembly and in Go on amd64, and on arm64. The tests of `vec` check that `Dot` and `Dot32` equal their definitions to the bit, in Go and, on CPUs with AVX2 and FMA, in assembly, for lengths 0 to 300, and under `go test -fuzz` on random lengths and values. `DotInt8`'s Go code and assembly equal the exact sum wrapped into int32 (D009), and `SearchFunc` with −`Dot32` as its distance returns what `Search` returns in the six cases of the hash test (D011). docs/DECISIONS.md D006 gives the reasons for each choice.

## Tests and benchmarks

```bash
go test -race ./...
GODEBUG=cpu.avx2=off go test ./...   # vec's Go kernels in place of the amd64 assembly
go test -run '^$' -bench . -benchmem ./vec
test -z "$(gofmt -l .)" && go vet ./...
```

CI runs gofmt, go vet and the race tests on amd64 and arm64, the tests once more on amd64 with AVX2 off, and each benchmark once.

## Speed

Recall@10 against queries per second on one thread pinned to one vCPU, beside hnswlib v0.9.0, measured by `bench/` (D012) under docs/BENCHMARKS.md's protocol; that file lists every point, and S1's slots with faiss and coder/hnsw. S3's two timed slots, on 2026-12-09, ran three builds: vecindex-B0, 30ece5f, whose `hnsw` and `vec` equal v0.3.0's; B1, b49d6a7, with batched distances and row prefetch (D016); B2, 8c689cc, which adds a prefetch of the next candidate's list (D017). Both changes were accepted under a rule fixed before the first timed pass (D018): median QPS ratio 1.155 for B1 over B0, 1.094 for B2 over B1. glove-100-angular ran in one slot, nytimes-256-angular and yandex-200-cosine in a second; figures are compared within one dataset and slot only.

QPS at recall r is an implementation's largest QPS, over M 16 and 32 and ef 10 to 800, at a recall of at least r. hnswlib's times include the cost of a call from Python. "batch" marks its pass of all queries in one call, used where valid and more than 3% faster than its single-query passes.

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 3032 (single, M 32, ef 120) | 1168 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B0 | 2291 (single, M 32, ef 120) | 831 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 3016 (single, M 32, ef 120) | 1164 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 0.99 (0.98 to 1.01) | 1.00 (0.97 to 1.01) |
| nytimes-256-angular | hnswlib | 3751 (single, M 16, ef 120) | 1288 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B0 | 3034 (single, M 16, ef 120) | 1124 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B2 | 3934 (single, M 16, ef 120) | 1435 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.05 (1.04 to 1.06) | 1.11 (1.07 to 1.14) |
| yandex-200-cosine | hnswlib | 5864 (single, M 16, ef 80) | 4137 (batch, M 32, ef 80) |
| yandex-200-cosine | vecindex-B0 | 4968 (single, M 16, ef 80) | 2587 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 | 6059 (single, M 16, ef 80) | 3148 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 / hnswlib | 1.03 (1.00 to 1.06) | 0.76 (0.75 to 0.77) |

![Recall@10 against QPS on glove-100-angular](bench-results/ann/s3/report/glove-100-angular.svg)

![Recall@10 against QPS on nytimes-256-angular](bench-results/ann/s3/report/nytimes-256-angular.svg)

![Recall@10 against QPS on yandex-200-cosine](bench-results/ann/s3/report/yandex-200-cosine.svg)

The rows come from S3's tables in docs/BENCHMARKS.md, which CI regenerates from the records with the curves.

Data: GloVe (Pennington, Socher and Manning, 2014), PDDL; New York Times articles from the UCI Machine Learning Repository's Bag of Words data (Newman, 2008), CC BY 4.0, as ann-benchmarks' nytimes-256-angular; Yandex Text-to-Image, via VIBE, CC BY 4.0.

## Limits

- No insertion or deletion after `Build`; a changed set of vectors needs a new build.
- Only a one-goroutine build is reproducible. A build with `Workers` above 1 can give a different graph each time.
- Pruning can remove every link to a node, so a few nodes may be unreachable on layer 0 and never returned: 3 of 3,000 in one of the tests' data sets, built with M 4. Many identical vectors make this much worse: most copies of a vector may never be found.
- Similarity is the inner product. For cosine, scale the vectors to unit length first.
- The file holds the graph without the vectors, and `Read` and `View` need the rows the graph was built over: they check their count and dimension, not their values. `Build`, `Read` and `View` keep the caller's slice without copying it. `WriteTo`'s file starts with the bytes `recserve-hnsw-1\n`, kept because the format is pinned; `WriteAligned`'s starts with `vecindex-hnsw-2\n`. `View` needs a little-endian CPU.
- Input is not validated further: `Search` returns nil for an empty graph or k <= 0 and otherwise panics on a query whose dimension is not the graph's, and NaN values are not rejected.
- `vec.Matrix.TopK` searches IDs 1 and up, because recserve reserves row 0.
- Search speed is measured on one laptop under WSL 2, an Intel Core Ultra 7 256V, on one thread, on three datasets at M 16 and 32, in S3's two timed slots of 2026-12-09; the figures do not carry to other CPUs. CI runs each Go benchmark once.
- A batch pass is one call, which D015's minimum of 10 s per pass does not cover: S3's ran 0.04 to 28.7 s, the one in the headline 0.24 s.
- In the benchmark, vecindex searches a read-only file mapping of the rows, hnswlib and faiss their heap; the effect is not measured.
