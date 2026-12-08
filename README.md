# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)

Approximate nearest neighbor search in Go: an HNSW graph (Malkov and Yashunin, arXiv:1603.09320) searched by float32 inner product, or by a distance the caller gives, such as one over int8 or binary codes of the rows.

- **Float32 search and the `WriteTo` file format kept bit for bit since v0.1.0.** A hash test checks this on one configuration: a graph over 5,000 fixed vectors, the SHA-256 of its file and of the hits of 100 queries in six search settings, against values taken with the code of [recserve](https://github.com/sHyanorn/recserve) that the module started from. CI runs it on amd64, with and without AVX2, and on arm64.
- **Dot-product kernels equal their fixed-order definitions to the bit**, in Go and in AVX2 and FMA assembly, for lengths 0 to 300 and under fuzzing; the int8 kernel equals the exact sum wrapped into int32.
- **Recall@10 of 0.9265 at ef 40 and 0.9921 at ef 200** against exact search on FiQA's 57,638 documents (Pyserini's BGE-base-en-v1.5 vectors, one graph), measured by [retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0 (its D038 and D040). With int8 codes steering the search and every candidate rescored exactly, it is 0.9259 and 0.9921.
- **0.66 to 0.85 times hnswlib's queries per second at recall@10 0.90 and 0.95, on one thread.** vecindex's QPS over hnswlib v0.9.0's, with the range over the valid timed passes: glove-100-angular 0.76 (0.74 to 0.78) at 0.90 and 0.73 (0.71 to 0.74) at 0.95, nytimes-256-angular 0.78 (0.77 to 0.79) and 0.84 (0.82 to 0.86), yandex-200-cosine 0.85 (0.84 to 0.87) and 0.66 (0.64 to 0.67). hnswlib is called from Python, one query per call, and its times include that call's cost, as in ann-benchmarks; on nytimes-256-angular at 0.90 its figure is its pass of all queries in one call, which ran 4.7% faster. One thread pinned to one vCPU of an Intel Core Ultra 7 256V laptop under WSL 2, M 16 and 32, efConstruction 500; tables and curves in [Speed](#speed).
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

Recall@10 against queries per second on one thread, beside hnswlib v0.9.0, faiss-cpu 1.16.0's HNSW and coder/hnsw at 36cab60, measured with the nested module `bench/` (D012) under the protocol of docs/BENCHMARKS.md, which was committed before the first timed pass, with later amendments recorded in D015, and lists every point, the points with fewer than three valid passes and the batch passes. vecindex was measured at 9fb226c, whose `hnsw` and `vec` packages equal v0.3.0's. Each process ran pinned to one vCPU of an Intel Core Ultra 7 256V laptop under WSL 2, on one thread. glove-100-angular ran in one timed slot, nytimes-256-angular and yandex-200-cosine in a second, and figures are compared within one dataset and slot only.

QPS at recall r is an implementation's largest QPS, over M 16 and 32 and ef 10 to 800, at a recall of at least r. hnswlib and faiss are called from Python, one query per call, and their times include that call's cost, as in ann-benchmarks. "batch" marks a Python comparator's pass of all queries in one call, which counts where it was valid and ran more than 3% faster than its single-query passes. coder/hnsw ran on nytimes-256-angular at M 16 only.

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | faiss | 2332 (single, M 32, ef 120) | 763 (single, M 32, ef 400) |
| glove-100-angular | hnswlib | 3026 (single, M 32, ef 120) | 1186 (single, M 16, ef 600) |
| glove-100-angular | vecindex | 2307 (single, M 32, ef 120) | 866 (single, M 16, ef 600) |
| glove-100-angular | vecindex / hnswlib | 0.76 (0.74 to 0.78) | 0.73 (0.71 to 0.74) |
| nytimes-256-angular | coder-hnsw | not reached | not reached |
| nytimes-256-angular | faiss | 2924 (batch, M 16, ef 120) | 1059 (batch, M 32, ef 200) |
| nytimes-256-angular | hnswlib | 3669 (batch, M 16, ef 120) | 1248 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex | 2879 (single, M 16, ef 120) | 1050 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex / hnswlib | 0.78 (0.77 to 0.79) | 0.84 (0.82 to 0.86) |
| yandex-200-cosine | faiss | 4044 (single, M 16, ef 80) | 2897 (single, M 16, ef 120) |
| yandex-200-cosine | hnswlib | 5497 (single, M 16, ef 80) | 3734 (single, M 32, ef 80) |
| yandex-200-cosine | vecindex | 4690 (single, M 16, ef 80) | 2459 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex / hnswlib | 0.85 (0.84 to 0.87) | 0.66 (0.64 to 0.67) |

![Recall@10 against QPS on glove-100-angular](bench-results/ann/slot-A/report/glove-100-angular.svg)

![Recall@10 against QPS on nytimes-256-angular](bench-results/ann/slot-B/report/nytimes-256-angular.svg)

![Recall@10 against QPS on yandex-200-cosine](bench-results/ann/slot-B/report/yandex-200-cosine.svg)

In `bench/`, `go run ./cmd/annbench report -in ../bench-results/ann/slot-A/rec -out ../bench-results/ann/slot-A/report` writes slot A's tables and curves from its records, as CI does for both slots.

Data: GloVe (Pennington, Socher and Manning, 2014), PDDL; New York Times articles from the UCI Machine Learning Repository's Bag of Words data (Newman, 2008), CC BY 4.0, as ann-benchmarks' nytimes-256-angular; Yandex Text-to-Image, via VIBE, CC BY 4.0.

## Limits

- No insertion or deletion after `Build`; a changed set of vectors needs a new build.
- Only a one-goroutine build is reproducible. A build with `Workers` above 1 can give a different graph each time.
- Pruning can remove every link to a node, so a few nodes may be unreachable on layer 0 and never returned: 3 of 3,000 in one of the tests' data sets, built with M 4. Many identical vectors make this much worse: most copies of a vector may never be found.
- Similarity is the inner product. For cosine, scale the vectors to unit length first.
- The file holds the graph without the vectors, and `Read` and `View` need the rows the graph was built over: they check their count and dimension, not their values. `Build`, `Read` and `View` keep the caller's slice without copying it. `WriteTo`'s file starts with the bytes `recserve-hnsw-1\n`, kept because the format is pinned; `WriteAligned`'s starts with `vecindex-hnsw-2\n`. `View` needs a little-endian CPU.
- Input is not validated further: `Search` returns nil for an empty graph or k <= 0 and otherwise panics on a query whose dimension is not the graph's, and NaN values are not rejected.
- `vec.Matrix.TopK` searches IDs 1 and up, because recserve reserves row 0.
- Search speed is measured on one laptop under WSL 2, an Intel Core Ultra 7 256V, on one thread, on three datasets at M 16 and 32; the figures do not carry to other CPUs. CI runs each Go benchmark once.
