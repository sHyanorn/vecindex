# Benchmarks

Recall@10 against queries per second for vecindex's HNSW graph on two ann-benchmarks datasets and one VIBE dataset, on one thread of one laptop, beside hnswlib, faiss's HNSW and coder/hnsw timed in the same slot. This protocol was committed before the first timed pass; a change to it after that pass is recorded in docs/DECISIONS.md with its reason. The tables below are generated from `bench-results/ann/` by `annbench report`. The tool is the nested module `bench/` (D012).

## Protocol

### Data

| Dataset | Source | Rows | Queries | Dimensions | SHA-256 of the file |
|---|---|---|---|---|---|
| glove-100-angular | ann-benchmarks.com, file of 2024-12-09, 485,413,888 bytes | 1,183,514 | 10,000 | 100 | 544af1d5e84e112cd4749571dcfd8ca109818a572f850af75a3a09e093a953c4 |
| nytimes-256-angular | ann-benchmarks.com, file of 2024-12-09, 315,208,288 bytes | 289,761 of the file's 290,000 | 9,991 of its 10,000 | 256 | 6ad5d2cde6d6a6f21528d541901304ebfd40885d6ce6afae37bccbe278254a93 |
| yandex-200-cosine | VIBE, Hugging Face `vector-index-bench/vibe` at revision 07b3878, 2,002,416,192 bytes | 1,000,000 | 1,000 | 200 | 6026207dfe23ef0730d227f8269744fbf24c4052989feecffaeb12ce22264af5 |

`annbench fetch` downloads a file and refuses it unless its size and SHA-256 equal the pinned ones. ann-benchmarks publishes no SHA-256, so its two files were pinned at their first download, on 2026-12-06, with `-record`, which accepts a file that has no pinned SHA-256 on its size and appends the SHA-256 found to `bench/data.sha256`. `py/convert.py` drops the rows and queries of length 0, divides every other row of `train` and `test` by its norm in float64 and rounds it to float32, renumbers the file's neighbors to the rows kept, and refuses a file whose neighbors include a dropped row or whose distance is not angular or cosine. Only nytimes-256-angular has rows of length 0: 239 rows, none of them among any query's 100 neighbors in the file, and 9 queries. A row of length 0 has no direction, so its cosine distance is undefined. ann-benchmarks keeps these rows; its file gives the 9 queries NaN distances, which its recall rule counts 0 for every algorithm, so its recall on nytimes is at most 0.9991 and does not compare digit for digit with the recall here. Every implementation is given these unit rows. The distance between a query q and a row x is 1 − q·x, the inner product in float64: in Go summed in `vec.Dot`'s fixed order, in Python by numpy's float64 product. On these rows it equals 1 − cosine to within about 1e-7; the tools refuse a row whose norm differs from 1 by more than 1e-5. `annbench truth` recomputes each query's 100 nearest rows by this distance over all rows, ties to the lower ID, and `annbench check` requires, for every query, each of the file's own 10 nearest neighbors to lie within the 10th recomputed distance plus 0.001.

### Recall

k = 10. A returned row counts when its distance to the query is at most the 10th true distance plus 0.001, ann-benchmarks' `knn` rule (`ann_benchmarks/plotting/metrics.py` at 2e081ad); only the first 10 returned rows are counted. Recall is the mean count over 10. The Python runner computes it with ann-benchmarks' `get_recall_values`, held unchanged in `bench/py/recall_ref.py`, and a test requires the Go recall's count per query to equal it on every ef of a synthetic run.

### Implementations

| Implementation | Version | Build | Search |
|---|---|---|---|
| vecindex | the commit under test, through the `replace` of `bench/go.mod` | `hnsw.Build`, M, efConstruction, seed 1, one goroutine | `Search(q, 10, ef, nil)`, inner product |
| coder/hnsw | main at 36cab60 (`v0.6.2-0.20260622133054-36cab6028fed`) | `NewGraph`'s defaults (`CosineDistance`, Ml 0.25), M, `EfSearch` = efConstruction while adding rows in ID order, `Rng` seeded 1 | `EfSearch` = ef, `Search(q, 10)` |
| hnswlib | v0.9.0 (d9b3608), built from its repository at that commit by pip, with `-O3 -march=native` (the command is in `bench/py/environment.yml`) | space `cosine`, `init_index(M, ef_construction, random_seed=100)`, `add_items` on one thread | `set_ef(ef)`, `knn_query` on a 1 × d array |
| faiss | faiss-cpu 1.16.0, pytorch channel, build py3.12_hf65b397_0_cpu, compiled with AVX2 | `IndexHNSWFlat(d, M)` (L2 on the unit rows), `efConstruction`, one OpenMP thread | `efSearch` = ef, `search` on a 1 × d array |

hnswlib and faiss get the spaces, index types and parameters that ann-benchmarks' wrappers give them (`ann_benchmarks/algorithms/hnswlib` and `faiss_hnsw` at 2e081ad), from `bench/py/annbench.py` in the conda environment of `bench/py/conda-lock.txt`; their builds run on one thread, where ann-benchmarks builds on all.

### Grid

M 16 and 32; efConstruction 500; ef 10, 20, 40, 80, 120, 200, 400, 600 and 800. efConstruction and the nine ef values are ann-benchmarks' configurations of hnswlib and faiss at 2e081ad; M 16 is one of its M values, M 32 lies between its 24 and 36. Every graph is built once on one thread and saved; `build` prints the file's SHA-256 and the build time, which no table uses. A coder/hnsw build that passes 3 h or 2.5 GiB is stopped, and its graph gets no timed pass. One untimed pass per implementation, M and ef fixes the run list, the graph each timed pass must search (its SHA-256) and the expected results: a series ends at the first ef whose recall in this pass reaches 0.99. coder/hnsw's series ends at ef 400, recall 0.847 in this pass: its ef 600 and 800 points take no part in the 0.90 and 0.95 comparisons, since it reaches 0.877 at most, and would add about 0.5 h to the timed run (D015).

### Timing

- Each implementation and M runs in a process of its own, pinned with `taskset` to one vCPU, on one thread (Go `GOMAXPROCS` 1; hnswlib `set_num_threads(1)`; faiss one OpenMP thread, `OMP_NUM_THREADS=1`).
- A timed slot, the pilot's included, starts when the load inside WSL is below 0.5 over 1 minute and below 1.0 over 5 minutes (`/proc/loadavg`, read every 30 s for at most 20 minutes, after which the slot does not start); both figures are recorded. The load counts WSL's kernel only, not Windows' own processes.
- After loading the index, a process searches the query set, untimed and whole, with its first ef until at least 30 s have passed (`-preheat`), then runs its passes; the records hold that time and its runs of the query set.
- Before a pass, the first 1,000 queries run untimed, from the start of the query set again if it has fewer.
- A Go pass runs a garbage collection after the warm-up; the collections its own allocations cause run within it.
- A pass times every query, one call per query, with the monotonic clock around the adapter's call: Go `time.Now` and `time.Since` around the adapter, which calls `Search` and copies the IDs (for coder/hnsw it also sets `EfSearch`), Python `time.perf_counter_ns` around the runner's method, which calls `knn_query` or `search` and indexes the result. It runs the query set again, whole, until its timed calls add up to at least 10 s (`-min-pass`), and the record holds the number of runs. QPS is the number of calls over the sum of their times; p50 and p99 are taken by nearest rank over every call. Recall and the IDs are the first run's; a later run that returns other IDs stops the pass, coder/hnsw excepted.
- A sentinel times a fixed loop, 75,000 calls of `vec.Dot32` on 512 values in Go and 2,000 calls of `numpy.dot` on 512 float32 values in Python, before the first call, after every 500 calls, counted across the runs, and after the last; a batch pass, one call for all queries, has one before and one after. Each slot has a name, given to every pass as `-slot`. A pass is valid when it ran pinned to one vCPU and the mean of its sentinels lies within 5% of the median of the sentinels of the slot's timed passes in its language (|mean − median| ≤ 0.05 · median); until the first pilot each sentinel had to lie within 5% (D015). A Go sentinel during which a garbage collection ended is left out of both. An invalid pass is run again at the end of the slot, at most twice; a point that still has fewer than three valid passes is shown with the number it has.
- Three timed passes per point; the order of the implementations rotates from one repetition to the next.
- A timed pass must search the graph of its untimed pass, and one of hnswlib, faiss or vecindex must also return the same IDs (the SHA-256 of the IDs); a difference is a bug and stops the slot. `annbench report` checks both. coder/hnsw is exempt from the second: it starts its top layer's search at the node Go's map iteration yields first, so when that layer holds more than one node its results can differ between calls; its recall is the median over its passes.
- For hnswlib and faiss, one batch pass (all queries in one call, one thread) runs at each point the headline uses. If its QPS is more than 3% above the single-query QPS, the headline uses the batch pass for that comparator and the table shows both.
- `annbench machine` records per slot the CPU, kernel, memory, power scheme (read only) and Go version. The records hold each implementation's version; the build flags are those above.

### Reading the results

- A point's QPS is the median of its valid passes, shown with their range; its recall is the median of its passes' recalls.
- "QPS at recall r" is the largest point QPS of an implementation, over both M and every ef, whose recall is at least r, ann-benchmarks' reading of a curve; otherwise "not reached".
- The headline is vecindex's QPS at recall 0.90 and 0.95 over hnswlib's, per dataset, with the range from the smallest vecindex pass over the largest hnswlib pass to the largest over the smallest.
- Figures are compared within one dataset and one slot only.

### Checks before the slots

- Pilot, in an exclusive slot of its own: vecindex on a synthetic set of 1,000,000 rows and 10,000 queries of 100 values, M 16, efConstruction 500, ef 40 and 200, six passes each, pinned to one vCPU. It passes when at least 5 of the 6 passes per ef are valid and the valid passes' QPS lie within 5% of each other (largest over smallest − 1) per ef; it reports no figure. A pass run beside a busy loop on the same vCPU must come out invalid. If the pilot fails, nothing is timed. The first three pilots failed; the fourth, on fresh passes with the preheat and the passes of at least 10 s, passed (D015).
- ann-benchmarks' published recall: its glove-100-angular page (k = 10, last modified 2024-12-09, results of April 2023) keeps only each algorithm's best points. At M 16 and efConstruction 500 it shows faiss's recall at ef 120, 200 and 800 as 0.85749, 0.89922 and 0.96822; faiss's recall here at those ef must lie within 0.02 of the page's. A check outside it stops the stage until the cause is found; no parameter is tuned to meet it. The page's faiss points at ef 10, 20 and 40 and its one hnswlib point are not compared (D015).
- Tests (`go test ./...` and `pytest` in `bench/`): an adapter that busy-waits 100 µs per query shows at least 100 µs per query (`TestTimingLowerBound`); each adapter returns the exact top 10 at ef at least the row count on 2,000 rows, and IDs shifted by one fail it; two vecindex builds write one `WriteTo` file (`TestVecindexBuildReproducible`); the recall's known answers, ties and epsilon edge included; a pass runs the query set until its calls add up to the least time, counts its sentinels across the runs and catches a later run with other IDs, and the preheat runs whole query sets (`TestRunPassRepeats`, `TestRunPassDiffer`, `TestPreheat`, `test_search_repeats`).

## Results

Filled from `bench-results/ann/` by `annbench report`.

## Limits

- One laptop under WSL 2: an Intel Core Ultra 7 256V with 4 performance and 4 low-power cores, whose vCPUs WSL does not tie to cores, so a pinned vCPU can run on either kind; the sentinels detect a change of speed within a slot, not which core ran it. No figure carries to another CPU.
- One thread per search; no concurrent load.
- coder/hnsw's graph differs from build to build and its results can differ from call to call, so its recall is not reproducible to the query; CI does not check it.
- On glove-100-angular at ef 10 to 40, recall here lies above ann-benchmarks' published points, by 0.126 for faiss at ef 10; ann-benchmarks' own rule, applied to vecindex's IDs with its own file's distances, gives the recall found here, so the difference lies in the published runs (D015).
- coder/hnsw is built and timed on nytimes-256-angular at M 16 only: its build at M 32 was stopped at the 3 h cap with no index written, and it was not built on glove-100-angular and yandex-200-cosine. `annbench report` lists only the implementations with points, so coder/hnsw appears at nytimes-256-angular M 16 only (D015).
- A pinned vCPU is checked from the process's allowed CPUs; that the order of implementations rotated and that invalid passes ran again is up to the slot's script.
- The Python comparators' times include the cost of a call from Python, as ann-benchmarks' do.
