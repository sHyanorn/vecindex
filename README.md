# vecindex

[![CI](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sHyanorn/vecindex/actions/workflows/ci.yml?query=branch%3Amain)

Approximate nearest neighbor search in Go: an HNSW graph (Malkov and Yashunin, arXiv:1603.09320) searched by float32 inner product or Euclidean distance, or by a distance the caller gives, such as one over int8 or binary codes of the rows. Since v0.5.0 a second index type takes inserts and deletes after it is made.

- **Float32 search and the `WriteTo` file format kept bit for bit since v0.1.0.** A hash test checks this on one configuration: a graph over 5,000 fixed vectors, the SHA-256 of its file and of the hits of 100 queries in six search settings. CI runs it on amd64, with and without AVX2, and on arm64.
- **Dot-product and squared-distance kernels equal their fixed-order definitions to the bit**, in Go and in AVX2 and FMA assembly, for lengths 0 to 300 and under fuzzing; `Dot32Rows` equals `Dot32` and `L2Sq32Rows` equals `L2Sq32` on every row; the int8 kernel equals the exact sum wrapped into int32.
- **Recall@10 of 0.9265 at ef 40 and 0.9921 at ef 200** against exact search on FiQA's 57,638 documents (Pyserini's BGE-base-en-v1.5 vectors, one graph), measured by [retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0. With int8 codes steering the search and every candidate rescored exactly, it is 0.9259 and 0.9921.
- **0.76 to 1.11 times hnswlib's queries per second at recall@10 0.90 and 0.95, on one thread, at 8c689cc.** v0.3.0's search, timed in the same slots, ran at 0.63 to 0.87 times. hnswlib is called from Python, one query per call or all queries in one call where that was more than 3% faster, and its times include the cost of the calls, as in ann-benchmarks. An Intel Core Ultra 7 256V laptop under WSL 2; the ratio per dataset, tables and curves in [Speed](#speed).
- **Inserts and deletes with the build's own code.** `Mutable` links each insert into a new slot as `Build` links a node, so the hash test's 5,000 vectors inserted one at a time give its graph and its hashes. A deleted label is never returned. Deleted nodes are repaired out of the graph in batches and their slots reused ([Limits](#limits)).
- **Filtered search that stays exact and cheap when few nodes are allowed.** `SearchFiltered` takes the allowed IDs. Up to sqrt(n·max(ef, k)·M) of them it scores each one and returns their exact top k, so a narrow filter costs at most that many inner products and an empty one none, where a search that skips the other nodes can go through the whole graph. Above that it returns what `Search` returns with the other nodes skipped.
- **Searches a graph in place, such as from a file the caller maps into memory.** `View` serves a graph written by `WriteAligned` without copying it into the heap and, in the hash test's six search settings, returns the same hits as the graph it was written from, also from a file mapped read-only on Linux.

```mermaid
flowchart LR
    rows[("float32 rows<br>kept by the caller")]
    build["Build<br>HNSW graph"]
    ix["index"]
    file["WriteTo, Read<br>pinned format"]
    mapped["WriteAligned, View<br>searched in place"]
    search["Search, SearchFiltered<br>inner product or L2, vec.Dot32, vec.L2Sq32"]
    func["SearchFunc<br>caller's distance, such as int8 or binary codes"]
    mutable["Mutable<br>Insert, Delete, Search by label"]
    mfile["WriteTo, ReadMutable<br>rows and slots, CRC-32"]
    rows --> build --> ix
    rows -- copied --> mutable --> search
    mutable <--> mfile
    ix <--> file
    ix <--> mapped
    ix --> search & func
```

## Use

The module needs Go 1.26 or later (D005). v0.9.0 and earlier need Go 1.27.3: with Go 1.26, install from main until the next release.

```bash
go get github.com/sHyanorn/vecindex/hnsw@latest
```

The examples below call functions that no release has yet: until the next one, run `go get github.com/sHyanorn/vecindex/hnsw@main`.

```go
data := []float32{ // node i is row i
	2, 0,
	0.8, 0.6,
	0, 5,
	-1, 0,
}
q := []float32{2, 1}
if err := errors.Join(vec.Normalize(data, 2), vec.Normalize(q, 2)); err != nil {
	log.Fatal(err)
}
ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1})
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

Scale rows and queries with `vec.Normalize` when they are compared by cosine, as most embeddings are: the index ranks by inner product and does not check lengths, so without the calls long rows rank too high, here node 2. Leave vectors trained for the dot product as they are, since their length is part of the score, and use `Metric: L2`, below, for those compared by Euclidean distance. `vec.Normalize` returns an error for a zero row (D028).

The example is `hnsw/example_test.go`, so `go test` checks its output; `hnsw/readme_test.go` checks that each Go block of this README has the code and output of its function there. `Search` returns the best k of the nodes it finds, by inner product, ties to the lower ID; with `Metric: L2`, below, by Euclidean distance. `ef` is the size of the result list of the layer-0 search, raised to k if it is smaller: a larger ef is slower and finds more of the true neighbors. A skip function keeps nodes out of the results but not out of the traversal. A built index is safe for concurrent searches.

`SearchFiltered(q, k, ef, allowed)` searches only the nodes listed in allowed, in increasing order, such as the rows of one tenant or category. When there are at most sqrt(n·max(ef, k)·M) of them, n the node count, it computes the inner product of q with each and returns their exact top k, ties to the lower ID, whatever ef; otherwise it returns what `Search` returns with the other nodes skipped (D024). The limit is where the two compute about as many inner products on synthetic rows: a search with a skip function goes through the skipped nodes and computes more the fewer nodes are allowed, up to one for every node it reaches when none is.

`Config.Metric` chooses what a graph links and searches by. The zero value, `InnerProduct`, scores a row by its inner product with the query, which for unit rows is their cosine. `L2` is for rows compared by Euclidean distance, such as SIFT descriptors or embeddings trained with a Euclidean loss, where the nearest row can have a small inner product: the graph links and searches by squared distance (`vec.L2Sq32`), and each hit's score is minus its squared distance, so the nearest row comes first and an identical one scores 0 (D029). `Example_l2` in `hnsw/example_test.go`:

```go
data := []float32{
	0, 0,
	3, 4,
	1, 1,
	10, 0,
}
ix, err := hnsw.Build(data, 2, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: 1, Metric: hnsw.L2})
if err != nil {
	log.Fatal(err)
}
for _, h := range ix.Search([]float32{2, 2}, 3, 100, nil) {
	fmt.Printf("node %d, squared distance %.0f\n", h.ID, -h.Score)
}
// node 2, squared distance 2
// node 1, squared distance 5
// node 0, squared distance 8
```

By inner product node 3 would come first. `Mutable`, `SearchFiltered` and the saved files take the metric too; `WriteTo` saves inner-product graphs only, in the format pinned since v0.1.0, so an L2 graph is saved with `WriteAligned` ([Limits](#limits)).

`WriteAligned` writes the same graph in a second format, which `View` uses in place: the index's arrays are the bytes of the buffer, so a file mapped into memory, for example with `syscall.Mmap`, serves searches without being read into the heap.

- The buffer must start at a multiple of 4, as a mapped file does, and stay mapped and unchanged while the index is in use; a mapped file truncated meanwhile can crash the process, so replace a file by writing a new one and renaming it.
- `View` checks the graph as `Read` does, reading its levels, offsets and every list before it returns.
- `WriteAligned` also records the CRC-32 of the rows the graph was built over, and `View` returns an error when the rows it is given have another, such as the same rows in another order or with one value changed; a file written before v0.7.0 has no checksum and is viewed without this check.
- A viewed graph writes the same `WriteTo` file and returns the same hits as the graph it was written from, also from a file mapped read-only on Linux (`hnsw/aligned_test.go`, `hnsw/mmap_test.go`).

`SearchFunc` searches the graph with a distance the caller gives, such as one computed from codes of the rows, and returns up to ef nodes it finds, nearest by that distance first, each scored −dist; `vec` has an int8 code (`FitInt8`, `Encode`, `Query`, `DotInt8`, D009) and a binary one (`SignBits`, `Hamming`, D010). With ef at least the node count, `SearchFunc` returns every node reachable on layer 0 from where its layer-0 search starts and not skipped, whatever the distance, as long as it returns no NaN; `StronglyConnected` tells when that is every node for any start (D011).

A `Mutable` takes inserts and deletes (D019). Inserts, deletes and repairs run one at a time. Searches run concurrently with each other, with an insert and with a repair while it computes its new lists; they wait for an insert whose row becomes the entry point, for a delete while it marks its node, and for a repair while it swaps its new lists in (D026). In `bench/`, `annbench stream` runs a runbook of the NeurIPS'23 streaming track with it and scores each search step as the track does (D020).

```go
rows, q := []float32{2, 0, 0.8, 0.6, 0, 5, -1, 0}, []float32{2, 1}
if err := errors.Join(vec.Normalize(rows, 2), vec.Normalize(q, 2)); err != nil {
	log.Fatal(err)
}
m, err := hnsw.NewMutable(2, 8, hnsw.Config{M: 16, EfConstruction: 200, Seed: 1, Workers: runtime.GOMAXPROCS(0)})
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

- `NewMutable(dim, capacity, cfg)` makes an empty index. Each insert takes one of its capacity slots.
- `NewMutableFrom(idx, capacity, cfg)` makes one from an index that `Build`, `Read` or `View` returned, with `cfg` the `Config` it was built with: it copies the graph link for link and the rows, row i under label i, into memory of its own, so the index stays valid, also over a mapped file. On 100,000 rows of 100 values that took 0.07 to 0.13 s, where an `Insert` per row took 53 to 70 s, in one run on 4 cores under a load of 17 to 24 (D031). `NewMutableFrom` is not in v0.9.0: until the next release, install from main with `go get github.com/sHyanorn/vecindex/hnsw@main`.
- `Grow(capacity)` gives an index more slots, keeping every slot as it was and giving each new one the level `NewMutable` would have drawn for it with that capacity, so the grown index equals the one made with that capacity from the start that ran the same inserts, deletes and repairs, including a repair that an insert into the full index ran (D032); searches and saves run while it copies the index into the larger arrays and wait only while it swaps them in. `Grow` is not in v0.9.0 either.
- `Insert(label, row)` refuses a label that is live, copies the row into the lowest freed slot or else the next unused one, and links it as `Build` would, selecting up to 2M neighbors on layer 0 in a freed slot where `Build` selects M (D021); searches run meanwhile unless the row becomes the entry point ([Limits](#limits)).
- `Delete(label)` marks the label's node deleted: searches go through it and never return it. Once deleted nodes reach a tenth of the graph, a repair relinks their neighbors and frees their slots (D021). The `Delete` that starts it holds all writes until it ends, 3.4 to 3.8 s with `Workers` unset and 1.0 to 1.2 s with 4, for the same result: 100,000 rows of 384 values on a 4-core 2.3 GHz Xeon under a load of 0.9 (`bench-results/ann/mutable-load`).
- `SetRepairShare(share)` sets the share at which a delete starts a repair; 0 leaves repairs to `Repair` and to an insert that finds no free slot.
- `Repair()` runs a repair at once.
- `Search(q, k, ef, skip)` returns labels, and skip is given labels.
- `SearchFiltered(q, k, ef, allowed)` takes allowed labels, leaves out those not live and applies its limit to the nodes in the graph, live and deleted.
- `Vector(label)` returns a copy of a live label's row; a deleted or unknown label is an error, as in `Delete`. `Vector` is not in v0.9.0 either.
- `Labels()` returns the live labels in increasing order, as `SearchFiltered` takes them. `Labels` is not in v0.9.0 either.
- `Len()` returns the number of live labels.
- `Deleted()` returns the number of deleted nodes that no repair has removed yet.
- `Cap()` returns the number of slots.
- `Dim()` returns the number of values in a row, which a query must have. `Dim` is not in v0.9.0 either.
- `Metric()` returns the metric the index links and searches by. `Metric` is not in v0.9.0 either.
- `Unreachable()` returns the number of live nodes that a search cannot return, those not reached on layer 0 from the entry point.
- `Check()` verifies the graph and the state of every slot, as `ReadMutable` does before it returns an index.
- `WriteTo(w)` saves the index with its rows, the state of every slot and a CRC-32 of the file.
- `ReadMutable(r, workers)` loads what `WriteTo` saved, so a restarted service does not insert its rows again: the loaded index gives the same results as the saved one for the same later inserts, deletes and searches, and a file that is cut, extended or changed is an error (D025). Give it the `*os.File` itself, whose size lets it allocate each array once.

A save written over the old file in place loses both if the process or the machine stops partway. `save` in `hnsw/example_test.go` writes a temporary file beside the old one, syncs it to the disk, closes it and renames it over the old one, so a crash leaves one of the two whole. The same goes for an `Index` saved with `WriteTo` or `WriteAligned`.

Writes after the last save are lost in a crash unless the caller logs them, as [`examples/service`](examples/service/main.go) does, a program to copy that needs main until the next release too: it keeps string IDs and each document's customer beside a `Mutable`, searches within one customer, and logs each write before it confirms it.

## What the tests pin

- `hnsw/hash_test.go` builds a graph over 5,000 fixed vectors of 50 values with M 16, efConstruction 200, seed 1 and one goroutine. It checks the SHA-256 of the input (those vectors and 100 more used as queries), of `WriteTo`'s output, and of the hits of the 100 queries at ef 10, 50, 100 and 400, at ef 100 with odd IDs skipped, and at ef 10 with only the IDs divisible by 100 kept. The values were taken with recserve's code at 35a47a2. They hold with `vec.Dot32` in AVX2 assembly and in Go on amd64, and on arm64.
- The tests of `vec` check that `Dot` and `Dot32` equal their definitions to the bit, in Go and, on CPUs with AVX2 and FMA, in assembly, for lengths 0 to 300, and under `go test -fuzz` on random lengths and values. `DotInt8`'s Go code and assembly equal the exact sum wrapped into int32 (D009), and `SearchFunc` with −`Dot32` as its distance returns what `Search` returns in the six cases of the hash test (D011).
- The hash test's 5,000 vectors inserted one at a time into a `Mutable` of 5,000 slots give the same `WriteTo` hash and the same six search hashes; after random inserts, deletes and inserts of deleted labels, on a graph strongly connected on layer 0 as the test checks, a `Mutable` search with ef at least the capacity returns the exact top k of the live labels and no deleted one, a check that fails when deleted nodes are not skipped (D019). With repair on, the same holds with freed slots taken again, and one and four repair workers give the same index byte for byte after every step of a stream of inserts and deletes (D021).
- A repair parked between computing its new lists and swapping them in lets `Search`, `SearchFiltered` and `WriteTo` return what they returned before it, the shortest of three repairs on 200,000 slots holds the write lock under 1 ms, which fails when the lists are written under the lock, a stream of 6,000 inserts, deletes and repairs saves after each of its 95 repairs the file of the code that held the lock through the whole repair, and under `-race` searches beside inserts, deletes and repairs return no label deleted before they began (D026).
- An insert parked before it links its row lets `Search`, `SearchFiltered`, `Len`, `Labels` and `Vector` return, the searches through the graph with what they returned before it and the scan with the new row first, which fails when `Insert` holds the write lock; a search that read a node's version before an insert changed the node's list, or began during the change, returns only after it, with the list the insert left; under `-race` two goroutines insert from 32 slots beside deletes, repairs, `Grow`, searches, saves and `Check`, each hit inserted before its search returned and scored as its row to the bit; and the same writes give the same file with four goroutines searching as with none (D026).
- `TestInsertLinksItsListsBeforeOthersLinkToIt` parks the inserts of a row of level 1 and of a row of level 2 or more on each layer above 0, once every node that links to the row on that layer has linked to it: a search for the row, its label skipped, returns k hits at each park, which fails when nodes link to the row on a layer before its lists on the layers below are written (D026).
- A `Mutable` saved after 6,100 inserts, deletes and repairs loads equal in every slot, saves the same bytes again and gives the same hits over the next 1,000 steps, and its file cut at any length or with any one byte flipped is an error (D025). `TestViewRejects` gives `View` files in which a list links to its own node, repeats a link, holds more links than its capacity or links to a node not on its layer, each an error that names its cause; `TestMutableCheckCatches` changes a `Mutable`'s state in 16 ways, among them a node's version left odd, and `Check` finds each.
- A full `Mutable` grown to more slots equals, in every slot and file byte, one made with that many slots that ran the same inserts, deletes and repairs, also with deleted nodes and freed slots at the time and after an insert into the full index repaired it, and both give the same hits over 1,200 to 1,500 more steps, by inner product and by L2; under `-race`, searches and saves run beside `Grow`, and inserts, deletes and repairs run on another goroutine (D032).
- A NaN, +Inf or -Inf in a row is an error naming it in `Build`, `Insert` and `ReadMutable`, and a repair over finite rows whose inner products overflow to NaN leaves a graph that passes `Check` and loads again, which fails when the repair compares its candidates by distance too (D027).
- Up to its limit `SearchFiltered` returns the exact top k among the allowed nodes to the bit, and its scan marks as visited one node per allowed node and no other, none when none is allowed, where the search with a skip function marks every node; from one above the limit it returns `Search`'s hits with the other nodes skipped, to the bit; the checks fail when the two paths are swapped at the limit, and the limit is where the two paths' counts meet within a factor of 2 on 16,000 synthetic rows (D024).
- `L2Sq32` and `L2Sq32Rows` equal their definition, the float32 differences squared and summed in `Dot32`'s order, in Go and in assembly, for lengths 0 to 300, on special values and under fuzzing.
- With `Metric: L2`, on a graph of 2,000 rows strongly connected on layer 0, `Search` at ef at least the node count returns the exact top k by squared distance to the bit, and so do `SearchFiltered` and a `Mutable` after deletes, a repair and inserts into freed slots.
- On 5,000 rows whose norms run from 0.1 to 10, recall@10 at ef 100 is 0.999 for an L2 graph and 1.000 for an L2 `Mutable` after deletes and a repair, against 0.017 for an inner-product graph, and below 0.95 when the build or the inserts link by inner product; a repair that orders its candidates by inner product fails a test of its own.
- A second hash test pins one L2 graph's `WriteAligned` file, a `Mutable`'s file and six searches as the first pins the inner-product graph, whose hashes are unchanged, and the files of L2 graphs load back as L2, while each version's magic over the other's contents is an error (D029).
- `examples/service`'s tests kill the program amid concurrent writes, saves among them: after each restart every confirmed write is there and each customer's search returns what scoring all of its documents returns; they also start it twice, make a save and a write of the log fail, and change bytes of its files (D034).

docs/DECISIONS.md D006 gives the reasons for each choice.

## Tests and benchmarks

```bash
go test -race -timeout 30m ./...
GODEBUG=cpu.avx2=off go test ./...   # vec's Go kernels in place of the amd64 assembly
go test -run '^$' -bench . -benchmem ./vec
test -z "$(gofmt -l .)" && go vet ./...
```

CI's test job runs on Linux on amd64 and arm64, macOS on arm64 and Windows on amd64, each with Go 1.27.3, the toolchain go.mod names, and with Go 1.26: gofmt, go vet, the race tests with a timeout of 30 minutes, the tests once more on amd64 with AVX2 off, and each benchmark once. The bench job requires vecindex's recall and returned IDs at each ef on a synthetic angular set and a synthetic euclidean one, `bench-results/ann/ci-recall.tsv` and `ci-recall-l2.tsv`, and of each search step of a synthetic streaming runbook, `bench-results/ann/ci-stream.tsv`, to stay as committed (D012, D020, D029).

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

- An index from `Build` takes no inserts or deletes. A `Mutable` does: a deleted node stays in the graph, where searches and inserts go through it, until deleted nodes reach a share of the graph (0.1 by default) and a repair relinks their neighbors and frees their slots (D021).
- A repair holds inserts and deletes while it runs, and searches and saves only while it swaps in its new lists: under 1 µs in ten repairs at the share 0.1 on 100,000 synthetic rows of 100 values at M 16, where writing the lists under the lock held them 6 to 37 ms. It writes the lists into a copy of the graph's links, 13.7 MB there.
- The swap still waits for the searches running when it starts, and new searches wait behind it, so a search the system pauses delays the others: on a 4-core machine under a load of 15 to 28 from other work, the longest search during a repair took 32 to 84 ms with two goroutines searching, against 20 to 48 ms outside repairs (D026; `bench-results/ann/repair-wait`).
- Deleting rows and inserting them again leaves more links in the graph than inserting the rows once, since a row in a freed slot selects up to 2M neighbors on layer 0: after 20 rounds that delete 5% of 20,000 synthetic rows and insert them again, a search at ef 40 computes 19% more distances than over the rows inserted once, and its recall@10 is 0.9196 against their 0.8799, within 0.006 of theirs at the same count of distances on two seeds; on glove, 0.7918 against 0.7716, with 11.8% more distances. In three runs on 50,000 such rows the inserts of the rounds ran 4% to 17% slower than with M neighbors and filling lists up to their capacity, and the deletes with their repairs 12% to 30% slower (D021; `bench-results/ann/reinsert`). Without repairs, in an index with a slot per insert, the same synthetic rounds end at 0.8612.
- Deleting rows without inserting them again leaves fewer links after a repair than filling each list up to its capacity did, so recall at the same ef is lower and at the same count of distances higher: after 2,000 of 20,000 synthetic rows are deleted, recall@10 at ef 40 is 0.8819 against 0.9070 with lists filled up to their capacity, which computed 21% more distances, and 0.013 to 0.033 above it at the same count of distances; CI's synthetic runbook gives 0.9895, 0.9910 and 0.9930 at ef 40 after its first three deletes, where filling up to capacity gave 0.9955, 0.9940 and 0.9950 (D021; `bench-results/ann/reinsert`).
- Searches run while an `Insert` links its row, and an insert whose row becomes the entry point, a `Delete` while it marks its node and a repair's swap take the write lock: in six runs on an index that started with 100,000 rows of 128 values at M 16, a goroutine inserting without pause into the searched index left three searching goroutines 0.67 to 1.07 of their searches per second with no writer, against 0.61 to 0.78 beside one inserting into another index, on a 4-core 2.3 GHz Xeon under a load average of 13.5 to 24.2 (D026; `bench-results/ann/insert-wait`).
- A `Mutable` takes the memory of all its slots when it is made and refuses an insert once every slot holds a live node, until `Grow` gives it more; while `Grow` copies, the process holds the old arrays and the larger ones. An index loaded by `ReadMutable`, whose file does not record the seed, grows with the levels of Seed 0.
- A `Mutable`'s labels are int32, hits that tie go to the lower slot, which can hold the later insert once a repair has freed slots.
- A `Mutable`'s file holds every slot, so it takes the index's memory on disk, and `WriteTo` copies the index under the read lock and a lock that inserts take, which holds inserts, deletes and a repair's swap, and searches queued behind a delete or a swap, for the copy: 11 to 60 ms for 100,000 rows of 100 values at M 16, on a 4-core 2.3 GHz Xeon.
- Only a one-goroutine build is reproducible. A build with `Workers` above 1 can give a different graph each time. A `Mutable` inserts one row at a time and repairs to the same graph on any number of workers, so the same inserts and deletes give the same graph.
- Pruning can remove every link to a node, so a few nodes may be unreachable on layer 0 and never returned: 3 of 3,000 in one of the tests' data sets, built with M 4. Many identical vectors make this much worse: most copies of a vector may never be found.
- The file holds the graph without the vectors, and `Read` and `View` need the rows the graph was built over. `View` checks their values against the CRC-32 that `WriteAligned` records; `Read` checks only their count and dimension, because `WriteTo`'s pinned format has no room for a checksum. `Build`, `Read` and `View` keep the caller's slice without copying it. `WriteTo`'s file starts with the bytes `recserve-hnsw-1\n`, kept because the format is pinned, and holds inner-product graphs only: for an L2 graph `WriteTo` returns an error. `WriteAligned`'s file starts with `vecindex-hnsw-3\n` for an inner-product graph and `vecindex-hnsw-4\n`, which records the metric, for an L2 graph, and `View` also reads the `vecindex-hnsw-2\n` files of v0.2.0 to v0.6.0. A `Mutable` with `Metric: L2` saves `vecindex-mutable-2\n`. v0.9.0 and earlier refuse the files of L2 graphs. `View` needs a little-endian CPU.
- `SearchFiltered`'s limit is where the two paths compute as many inner products on uniform synthetic rows with allowed nodes drawn at random. On clustered rows the search is cheaper and the counts meet at about 0.6 of the limit; a filter whose nodes lie far from the query makes the search above the limit compute more, up to one inner product per node. Each call checks that allowed is increasing, a pass over it, and above the limit finds each node the search reaches in it by binary search. On a `Mutable`, allowed labels that are not live count toward the limit.
- A row with a NaN or infinite value is an error in `Build`, `Insert` and `ReadMutable`, which name the row, the dimension and the value (D027). `Read` and `View` accept such rows, which `Build` took up to v0.8.0, and searches that reach them score NaN or infinite, as before. Queries are not validated further: `Search` returns nil for an empty graph or k <= 0, panics on a query whose dimension is not the graph's, and returns hits scored NaN or infinite for a query with such a value. The panic marks a programming error, as an index out of range does; a service that searches with vectors from its clients checks each one's length against the index's `Dim()` first, and `Metric()` tells it whether the index ranks by inner product or by L2. `Dim()` and `Metric()` are not in v0.9.0: until the next release, install from main with `go get github.com/sHyanorn/vecindex/hnsw@main`.
- `vec.Matrix.TopK` searches IDs 1 and up, because recserve reserves row 0.
- Search speed is measured on one laptop under WSL 2, an Intel Core Ultra 7 256V, on one thread, on three inner-product datasets at M 16 and 32, in S3's two timed slots of 2026-12-09; the figures do not carry to other CPUs. CI runs each Go benchmark once.
- A batch pass is one call, which D015's minimum of 10 s per pass does not cover: S3's ran 0.04 to 28.7 s, the one in the headline 0.24 s.
- Streaming recall on the NeurIPS'23 streaming track's wikipedia-1M runbook (`bench-results/ann/stream-wikipedia-1M`, D022) at ef 40: recall@10 of 0.8367 to 0.9150 per search step, 0.8385 at the end, against 0.8494 for a static build of the same rows; diskannpy 0.7.0 gives 0.0133 more on the mean at the same list size and 0.0930 more at a list size of 100; in one run each, its runbook took 1,178 s and 1,403 s against vecindex's 1,510 s. On a second machine diskannpy took 1,312 s and 1,540 s against vecindex's 1,289 s, and hnswlib 0.9.0 at ef 40 gave 0.0004 more than vecindex on the mean in 3,555 s. The track's truth files for this runbook do not fit it, so the truth is computed once per step in float64. The wikipedia runs used the code before D021's amendment of 2026-12-20. In CI, on a synthetic runbook: 0.9825 to 0.9990 per step, 0.9865 at the end, with repair at the share 0.1.
- In the benchmark, hnswlib's times include the cost of its calls from Python, as in ann-benchmarks, and vecindex searches a read-only file mapping of the rows, hnswlib its heap; neither effect is measured.
