# Reference

What each type and method of vecindex does beyond the signature: rules, waits, costs, file formats and measured limits. The doc comments hold each function's contract: [hnsw](https://pkg.go.dev/github.com/sHyanorn/vecindex@main/hnsw), [vec](https://pkg.go.dev/github.com/sHyanorn/vecindex@main/vec). [DECISIONS.md](DECISIONS.md) holds the reasons, under the D numbers given here.

- [Metrics](#metrics)
- [Equal rows](#equal-rows)
- [Rows never found](#rows-never-found)
- [Index](#index)
- [Mutable](#mutable)
- [Files](#files)
- [vec](#vec)
- [What stays the same to the bit](#what-stays-the-same-to-the-bit)
- [Measured](#measured)
- [Tests](#tests)

**New in v0.10.0:** [equal rows](#equal-rows) cost nothing in recall and are all found; `Reachable` and `Unreachable` count the rows that no search returns.

**New in v0.9.0:** `Config.Metric` with `L2` and `Cosine`; `NewMutableFrom` and `ReadMutable`; `WriteTo`, `Grow`, `Vector`, `Labels`, `Dim` and `Metric` of `Mutable`; `Dim` and `Metric` of `Index`; `Normalize`, `L2Sq32` and `L2Sq32Rows` of `vec`. v0.8.0 and earlier need Go 1.27.3.

## Metrics

A graph links and searches by its `Config.Metric`. That holds for `Index` and `Mutable`, for `SearchFiltered`, and for an index loaded from a file. The README says [when to take which](../README.md#which-metric).

- `InnerProduct`, the zero value, scores a row by `vec.Dot32`. For rows and queries of unit length that is their cosine. `vec.Normalize` scales them, and returns an error for a row of zeros (D028).
- `L2` links and searches by the squared distance, `vec.L2Sq32`. A hit scores minus its squared distance, so the nearest row comes first and an identical one scores 0 (D029).
- `Cosine` scores a row by its cosine with the query, whatever their lengths. The rows stay as given, with 4 bytes for each beside them. A row whose length is outside 1e-18 to 1e18, such as a row of zeros, is an error (D035).

`Example_l2` in [example_test.go](../hnsw/example_test.go):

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

By inner product node 3 would come first.

## Equal rows

Rows are equal if the metric sees no difference: every value is the same, 0 and -0 alike, or by `Cosine` they differ in length only. One of them stands in the graph for all, and the others, its copies, are strung to it in a chain (D036). This holds for every way to build or change an index.

- **The other rows are found as if there were no copies.** With 100 of 20,000 rows held 300 times each, 4,999 of 5,000 hits at `ef` 100 are right, as without the copies. v0.9.0 had 3,657, and nothing right for 90 of the 500 queries.
- **Every copy is found** that belongs among the best k. If more copies tie than `max(ef, k)`, a search returns some of them.
- **At the same `ef` a search goes through more different rows** than in v0.9.0, where copies took places of `ef`. On the complaints below that takes 1.16 times as long at `ef` 100.
- **A search pays for the copies it returns.** It adds them after it has searched the others. For a row held 100,000 times that took 49 µs at k 10 and `ef` 100, against 29 µs without the copies, and 1.0 ms at k 1000, against 0.5 ms. A `skip` function is asked about one copy after the other until enough are taken, so the cost grows with the group: 1.2 ms if it takes only the last of the 100,000.
- **An insert finds an equal row by its values**, in a table that the index keeps, and not by a search. So it finds one by `InnerProduct` too, where longer rows are nearer to a row than its copies are. Inserting a copy costs no search.
- A row gets a second node in the graph if its slot lives on more layers than the first. For `Cosine`, copies whose lengths are rounded may get a few more. Searches return the copies of each.
- **Deleting a row that has copies** frees a slot at once, and `Deleted` does not count it. The slot freed can be another than the row's own.
- **A row deleted and inserted again** gets a new node beside its deleted one. From the second deleted node on it takes the place of one of them.

**An index built by v0.9.0 or earlier keeps its graph.** Build it again if one row occurs more than M times. From more than 2M copies on, 32 at M 16, such a graph also loses rows, which `Reachable` and `Unreachable` show: about 1,900 of 50,000 in the example below. For an `Index` call `Build`, for a `Mutable` call `Repair`: it inserts every row into a new graph if it finds two equal ones side by side, which took 19 s for those 50,000 rows of 384 values. Searches go on meanwhile and writes wait.

**v0.9.0 reads the files of this version**, and searches of it find 4,940 of the 5,000 above. If it inserts, deletes or repairs, it links to copies as to any other row. This version then opens the file as an index without chains, with every label and row in place, and `Repair` makes the chains again.

On 50,000 consumer complaints as vectors of 384 values, 42,679 of them different and one held 286 times, by `Cosine` at M 16 ([record](../bench-results/ann/copies)):

| `ef` | v0.9.0: right of 10,000, queries with none right | this version | without the copies |
|---|---|---|---|
| 40 | 9,289, 26 | 9,689, 1 | 9,641, 3 |
| 100 | 9,605, 21 | 9,918, 0 | 9,911, 0 |
| 1000 | 9,703, 21 | 9,994, 0 | 9,995, 0 |

**Nearly equal rows are not copies**, such as one text with two dates. A large group of them fills the places of `ef` with its rows, and hides rows of its own from every search. With 100 of 20,000 rows held several times, each moved by 0.001 of the distance to the next row:

| In each group | Queries of 500 with nothing right at `ef` 100, at 1000 | Rows that no search finds |
|---|---|---|
| 10 | 0, 0 | 4 of 20,900 |
| 34 | 1, 0 | 9 of 23,300 |
| 100 | 1, 0 | 952 of 29,900 |
| 300 | 7, 0 | 9,182 of 49,900 |

hnswlib 0.8.0 does the same. To find the other rows, let `ef` be larger than the largest group. To find each row of a group, index one row for it and keep the others beside, or score all rows with `vec`.

## Rows never found

Pruning can remove every link to a node, and then no search through the graph returns it, whatever `ef`. `Reachable` marks the nodes that some search can return, and `Unreachable` counts the live labels that none can. Use them as a check after a build:

- **A few in 10,000** are common: 4 of 20,000 in the example above.
- **Many more** mean that rows are nearly equal, that an index of v0.9.0 or earlier holds [equal ones](#equal-rows), or that by `InnerProduct` many rows are much shorter than others. Of 20,000 rows whose lengths span a factor of 10, 7,011 were lost by inner product.
- **None** does not say that searches find the best rows. That is the recall on your own queries, against a scan with `vec.Dot32Rows`.

`SearchFiltered` finds lost rows too while it [scores the allowed rows one by one](#searchfiltered).

## Index

`Build` makes an `Index`, and `Read` and `View` load one. It takes no inserts or deletes: `NewMutableFrom` makes a [Mutable](#mutable) of it. Any number of goroutines may search it at once.

- `Build(data, dim, cfg)` keeps `data` without copying it, as `Read` and `View` do. With `Workers` 1 or less the same rows and `Config` give the same graph. With more, the graph can differ each time. A row with a NaN or infinite value is an error that names the row, the dimension and the value (D027).
- `Search(q, k, ef, skip)` returns the best k of the nodes it finds, ties to the lower ID. `ef` is the size of the result list of the search on layer 0, raised to k if it is smaller. A larger `ef` is slower and finds more of the true neighbors. The search goes through the nodes that `skip` leaves out, so it computes more the more they are. See [Queries](#queries).
- `SearchFiltered(q, k, ef, allowed)` is under [SearchFiltered](#searchfiltered).
- `SearchFunc(dist, ef, skip)` searches by a distance the caller gives, such as one over [codes of the rows](#vec). It returns up to `ef` nodes, nearest first, each scored −dist. With `ef` at least the node count it returns every node that is not skipped and that its layer-0 search can reach from where it starts, whatever the distance, as long as that is never NaN (D011).
- `StronglyConnected()` tells whether every node reaches every other on layer 0. Then such a `SearchFunc` returns every node (D011).
- `Reachable()` marks the nodes that some search can return. No query and no `ef` finds the others, so they are lost to searches. See [Rows never found](#rows-never-found).
- `WriteAligned(w)` saves the graph for `View(buf, data, dim)`: see [Files](#files).
- `WriteTo(w)` saves an inner-product graph for `Read(r, data, dim)`: see [Files](#files).
- `Check()` verifies the graph. `Read` and `View` run it before they return.
- `Len()` returns the number of nodes.
- `Params()` returns M and the efConstruction of the build.
- `Dim()` returns the number of values in a row, which a query must have.
- `Metric()` returns what the graph ranks by.

### Queries

These rules hold for `Index` and `Mutable`.

- A search returns nil for an empty index or k <= 0.
- A search panics on a query whose length is not the index's dimension. The panic marks a programming error, as an index out of range does. A service checks the length of a client's query against `Dim()` first.
- A query with a NaN or infinite value is not refused. Its hits score NaN or infinite. By `Cosine` they score NaN, and so do those of a query of zeros.

### SearchFiltered

`allowed` lists the IDs a hit may have, in increasing order, such as the rows of one tenant or category. A list that is not increasing panics.

- **Up to sqrt(n·max(ef, k)·M) allowed nodes**, n being the node count, it scores each one and returns their exact top k, ties to the lower ID, whatever `ef`. An empty list costs nothing.
- **Above that limit** it returns what `Search` returns with the other nodes skipped (D024).

The limit is where the two compute about as many inner products on uniform synthetic rows with allowed nodes drawn at random. A search with a skip function computes more the fewer nodes are allowed, up to one for every node it reaches when none is. On clustered rows it is cheaper, and the counts meet at about 0.6 of the limit. Above the limit, a filter whose nodes lie far from the query costs more, up to one inner product per node.

Each call passes over `allowed` once to check its order. Above the limit it finds each node the search reaches in `allowed` by binary search.

## Mutable

A `Mutable` is a graph over slots. Each row takes a slot, under a label the caller chooses. A deleted node stays in the graph until a repair removes it (D019, D021).

- `NewMutable(dim, capacity, cfg)` makes an empty index and allocates all its slots.
- `NewMutableFrom(idx, capacity, cfg)` copies a built index's graph link for link and its rows, row i under label i. `cfg` is the `Config` it was built with. The index stays valid, also over a mapped file. On 100,000 rows of 100 values this took 0.07 to 0.13 s, where an `Insert` per row took 53 to 70 s, in one run on 4 cores under a load of 17 to 24 (D031; [mutable-from](../bench-results/ann/mutable-from)).
- `Grow(capacity)` adds slots and keeps every slot as it was. The grown index equals the one made with that capacity from the start that ran the same inserts, deletes and repairs, including a repair that an insert into the full index ran (D032).
- `Insert(label, row)` copies the row into the lowest freed slot, or else the next unused one, and links it as `Build` would. In a freed slot it selects up to 2M neighbors on layer 0, where `Build` selects M (D021). It refuses a label that is live and a row that `Build` would refuse, and then changes nothing. With no slot left it repairs the graph if any node is deleted, and is an error if none is.
- `Delete(label)` marks the label's node deleted. Searches go through it and never return it. Once deleted nodes reach the repair share, this `Delete` runs a [repair](#repairs).
- `SetRepairShare(share)` sets that share of the nodes in the graph, 0.1 by default. With 0, only `Repair` and an insert that finds no free slot repair.
- `Repair()` runs a repair at once. An index of v0.9.0 or earlier with [equal rows](#equal-rows) side by side it builds anew.
- `Search(q, k, ef, skip)` returns labels, and `skip` is given labels. Hits that tie go to the lower slot, which can hold the later insert once a repair has freed slots.
- `SearchFiltered(q, k, ef, allowed)` takes labels and leaves out those not live. Its [limit](#searchfiltered) counts the nodes in the graph, live and deleted, and labels that are not live count toward it.
- `Vector(label)` returns a copy of a live label's row as it was inserted. A deleted or unknown label is an error, as in `Delete`.
- `Labels()` returns the live labels in increasing order, as `SearchFiltered` takes them.
- `Len()` returns the number of live labels.
- `Deleted()` returns the number of deleted nodes that no repair has removed yet. A deleted row that has [copies](#equal-rows) leaves none.
- `Cap()` returns the number of slots.
- `Dim()` returns the number of values in a row, which a query must have.
- `Metric()` returns what the index ranks by.
- `Unreachable()` returns the number of live labels that no search through the graph can return, as `Reachable` of `Index` tells it.
- `Check()` verifies the graph and the state of every slot. `ReadMutable` runs it before it returns.
- `WriteTo(w)` saves the index, and `ReadMutable(r, workers)` loads it: see [Files](#files).

Labels are int32. The same inserts and deletes give the same graph, on any number of workers.

### Who waits for whom

Inserts, deletes, repairs and `Grow` run one at a time. Searches run at the same time as each other and as all of these, except where this table says (D026):

| Writer | Searches wait | Saves wait |
|---|---|---|
| `Insert` | only if the row becomes the entry point | for the whole insert |
| `Delete` | while it marks its node | while it marks its node |
| a repair | while it swaps its new lists in | while it swaps its new lists in |
| `Grow` | while it swaps the larger arrays in | while it swaps the larger arrays in |

`Check` and `Unreachable` wait as saves do. The other methods that read the index wait as searches do.

`WriteTo` copies the index first and writes the copy afterwards. Inserts, deletes and swaps wait for the copy, and so does a search that is queued behind a delete or a swap: 11 to 60 ms for 100,000 rows of 100 values at M 16, on a 4-core 2.3 GHz Xeon.

A goroutine that inserted without pause left three searching goroutines 0.67 to 1.07 of the searches per second they had with no writer. Beside one that inserted into another index they had 0.61 to 0.78. That is from six runs on an index that started with 100,000 rows of 128 values at M 16, on a 4-core 2.3 GHz Xeon under a load of 13.5 to 24.2 ([insert-wait](../bench-results/ann/insert-wait)).

### Repairs

A repair relinks the neighbors of the deleted nodes and frees their slots, which later inserts take (D021).

- The `Delete` that starts it holds all writes until it ends: 3.4 to 3.8 s with `Workers` unset and 1.0 to 1.2 s with 4, for the same result, on 100,000 rows of 384 values on a 4-core 2.3 GHz Xeon under a load of 0.9 ([mutable-load](../bench-results/ann/mutable-load)).
- Its swap holds searches and saves under 1 µs, in ten repairs at the share 0.1 on 100,000 synthetic rows of 100 values at M 16 (D026).
- The swap waits for the searches that run when it starts, and new searches wait behind it. The longest search during a repair took 32 to 84 ms with two goroutines searching, against 20 to 48 ms outside repairs, on a 4-core machine under a load of 15 to 28 ([repair-wait](../bench-results/ann/repair-wait)).
- It works on a copy of the graph's links, 13.7 MB for 100,000 rows at M 16.

What deletes and inserts in freed slots do to recall is under [Measured](#measured).

### Memory

- A `Mutable` takes the memory of all its slots when it is made, but for 8 to 12 bytes per slot of the table that finds equal rows. The first insert makes that, also after a load or a `Grow`: 41 ms for 50,000 rows of 384 values.
- While `Grow` copies, the process holds the old arrays and the larger ones.
- `WriteTo` copies the index, so a save takes the index's memory a second time (D025).
- `ReadMutable` allocates each array once when it is given the `*os.File` itself, whose size it can read. From another reader the arrays grow as they are read (D025).

## Files

| Written by | Read by | First bytes | Metric | Holds |
|---|---|---|---|---|
| `Index.WriteAligned` | `View` | `vecindex-hnsw-3\n` | inner product | the graph and the rows' CRC-32 |
| `Index.WriteAligned` | `View` | `vecindex-hnsw-4\n` | `L2` or `Cosine`, recorded | the graph and the rows' CRC-32 |
| `WriteAligned` of v0.2.0 to v0.6.0 | `View` | `vecindex-hnsw-2\n` | inner product | the graph |
| `Index.WriteTo` | `Read` | `recserve-hnsw-1\n` | inner product | the graph |
| `Mutable.WriteTo` | `ReadMutable` | `vecindex-mutable-1\n` | inner product | graph, rows, slots and a CRC-32 of the file |
| `Mutable.WriteTo` | `ReadMutable` | `vecindex-mutable-2\n` | `L2` or `Cosine`, recorded | graph, rows, slots and a CRC-32 of the file |

v0.8.0 and earlier refuse `vecindex-hnsw-4` and `vecindex-mutable-2`.

**An `Index`'s file does not hold the rows.** `Read` and `View` need the rows the graph was built over.

- `View` compares the rows' CRC-32 with the file's and returns an error if they differ, as for the same rows in another order or with one value changed. A `vecindex-hnsw-2` file has no checksum and is viewed without this check.
- `Read` checks only the count and the dimension of the rows: the format of `WriteTo` is pinned and has no room for a checksum or a metric. `WriteTo` returns an error for an `L2` or `Cosine` index.
- `Read` and `View` accept a row with a NaN or infinite value, which `Build` took up to v0.8.0. Searches that reach such a row score NaN or infinite (D027).

**`View` uses the buffer in place**, without reading it into the heap. The buffer can be a file mapped into memory, for example with `syscall.Mmap`.

- The buffer must start at a multiple of 4, as a mapped file does. It must stay mapped and unchanged while the index is in use.
- Truncating a mapped file that is in use can crash the process. Replace a file by writing a new one and renaming it.
- `View` reads the levels, the offsets and every list before it returns, to check them.
- `View` needs a little-endian CPU.
- `View` checks that the graph is well formed, and has no checksum of it. With one bit of a file changed at random it opened 978 of 1,500 files; `ReadMutable` opened none ([copies](../bench-results/ann/copies)). A changed link costs recall without an error, so keep a checksum of the file where it can be damaged.
- A viewed graph gives the same hits as the graph it was written from, and writes the same `WriteTo` file. A test does this from a file mapped read-only on Linux.

**A `Mutable`'s file holds everything**, so a restarted service does not insert its rows again.

- The loaded index gives the same results as the saved one for the same later inserts, deletes and searches.
- A file that is cut, extended or changed is an error (D025).
- The file holds every slot, used or not, so it is as large as the index in memory.
- The file does not record the seed. A loaded index grows with the levels of `Seed` 0 (D032).

**Replace a file by a rename.** A save written over the old file loses both if the process or the machine stops partway. `save` in [example_test.go](../hnsw/example_test.go) writes a temporary file beside the old one, syncs it to the disk, closes it and renames it over the old one, so a crash leaves one of the two whole.

**Log the writes between saves**, or a crash loses them. [examples/service](../examples/service/main.go) does (D034).

## vec

- `Dot32`, `L2Sq32` and `Dot` add in a fixed order that their comments define. In Go and in AVX2 and FMA assembly they equal that definition to the bit.
- `Dot32Rows` and `L2Sq32Rows` equal `Dot32` and `L2Sq32` on every row.
- `Normalize` scales rows to unit length in place.
- `FitInt8`, `Encode`, `Query` and `DotInt8` are an int8 code of the rows, for `SearchFunc` (D009). `DotInt8` is the exact sum wrapped into int32.
- `SignBits` and `Hamming` are a binary code (D010).
- `Matrix.TopK` searches IDs 1 and up: it never returns row 0.

## What stays the same to the bit

- The float32 search and the `WriteTo` format, since v0.1.0. A hash test pins one configuration: a graph over 5,000 fixed vectors at M 16, efConstruction 200 and seed 1, built on one goroutine, its file and the hits of 100 queries in six search settings (D006).
- The `L2` graph, its files and its hits, by a second hash test (D029), and those of `Cosine` by a third (D035).
- The graph of `Build` on one goroutine and that of a `Mutable` that inserted the same rows in order (D019).
- Since v0.10.0 a graph over rows of which some are equal differs from that of earlier versions (D036). Over rows that all differ it is the same.

CI runs these tests on amd64, with and without AVX2, and on arm64.

## Measured

**Search speed.** [BENCHMARKS.md](BENCHMARKS.md) holds the protocol and every point, on one laptop, on one thread, on three inner-product datasets at M 16 and 32. The figures do not carry to other CPUs. hnswlib's times include its calls from Python, as in ann-benchmarks. vecindex searched a read-only file mapping of the rows and hnswlib its heap. Neither effect is measured. The data: GloVe (Pennington, Socher and Manning, 2014), PDDL; New York Times articles from the UCI Machine Learning Repository's Bag of Words data (Newman, 2008), CC BY 4.0, as ann-benchmarks' nytimes-256-angular; Yandex Text-to-Image, via VIBE, CC BY 4.0. `Cosine` against `InnerProduct` is in [bench-results/ann/cosine](../bench-results/ann/cosine).

**Recall with int8 codes.** On FiQA's 57,638 documents, with int8 codes steering the search and every candidate rescored exactly, recall@10 is 0.9259 at `ef` 40 and 0.9921 at `ef` 200, against 0.9265 and 0.9921 by float32 ([retrieval-lab](https://github.com/sHyanorn/retrieval-lab) with v0.3.0, Pyserini's BGE-base-en-v1.5 vectors, one graph).

**The wrong metric.** On 5,000 rows whose lengths run from 0.1 to 10, an `L2` graph finds 0.999 of the 10 nearest rows by Euclidean distance at `ef` 100, and an inner-product graph 0.017 (D029).

**Rows deleted and inserted again** ([reinsert](../bench-results/ann/reinsert), D021). A row in a freed slot selects more neighbors, so the graph gains links. After 20 rounds that delete 5% of 20,000 synthetic rows and insert them again, a search at `ef` 40 computes 19% more distances than over the rows inserted once. Its recall@10 is 0.9196 against their 0.8799, and within 0.006 of theirs at the same count of distances. On glove it is 0.7918 against 0.7716, with 11.8% more distances.

**Streaming recall** ([stream-wikipedia-1M](../bench-results/ann/stream-wikipedia-1M), D022). On the NeurIPS'23 streaming track's wikipedia-1M runbook at `ef` 40, recall@10 is 0.8367 to 0.9150 per search step and 0.8385 at the end, against 0.8494 for a static build of the same rows.

| On that runbook | Mean recall@10 of 100 searches | Time, first machine | Time, second machine |
|---|---|---|---|
| vecindex, `ef` 40 | 0.8502 | 1,510 s | 1,289 s |
| hnswlib 0.9.0, `ef` 40 | 0.8506 | not run | 3,555 s |
| diskannpy 0.7.0, search complexity 40 | 0.8635 | 1,178 s | 1,312 s |
| diskannpy 0.7.0, search complexity 100 | 0.9432 | 1,403 s | 1,540 s |

Each ran once per machine. The runs used the code before D021's amendment of 2026-12-20. `annbench stream` in `bench/` runs such a runbook (D020).

## Tests

```bash
go test -race -timeout 30m ./...
GODEBUG=cpu.avx2=off go test ./...   # vec's Go kernels in place of the amd64 assembly
go test -run '^$' -bench . -benchmem ./vec
test -z "$(gofmt -l .)" && go vet ./...
```

CI runs them on Linux on amd64 and arm64, macOS on arm64 and Windows on amd64, each with Go 1.27.3 and Go 1.26. It also requires recall and returned IDs on synthetic sets to equal the committed files `ci-recall.tsv`, `ci-recall-l2.tsv` and `ci-stream.tsv` in `bench-results/ann` (D012, D020, D029). The comment of each test says what it checks.
