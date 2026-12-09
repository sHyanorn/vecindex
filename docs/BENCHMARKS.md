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

Two timed slots ran at vecindex 9fb226c, whose `hnsw` and `vec` packages equal v0.3.0's: A on glove-100-angular, B on nytimes-256-angular and yandex-200-cosine. `bench-results/ann/slot-A/` and `slot-B/` hold each slot's `machine.json` and `start-load.txt`; `rec/`, the records `annbench report` reads, which are the slot's timed passes (`timed-*.jsonl`) and copies of the untimed passes of its datasets from `bench-results/ann/rec/`, against which it checks them; and what `annbench report -in rec -out report > report.txt` writes there: `report.txt`, `report/tables.md` and the curves. CI runs that command on each slot and requires the same bytes, and requires this file to hold both `tables.md`, which follow at the end of this section.

Every timed pass searched the graph of its untimed pass. The 705 timed passes of hnswlib, faiss and vecindex returned the untimed pass's IDs and so its recall, and coder/hnsw's 33 timed passes returned its recall.

### Slots

| Slot | Datasets | Time, UTC | Load at start over 1, 5 and 15 minutes | Valid timed passes | Single-query | Batch | Sentinel median, Go and Python |
|---|---|---|---|---|---|---|---|
| A | glove-100-angular | 2026-12-07 20:58:18 to 22:06:29 | 0.12, 0.98, 2.74 | 158 of 240 | 149 of 204 | 9 of 36 | 0.922 ms, 0.622 ms |
| B | nytimes-256-angular, yandex-200-cosine | 2026-12-07 22:07:50 to 2026-12-08 00:48:24 | 0.26, 0.76, 0.91 | 299 of 498 | 271 of 432 | 28 of 66 | 1.071 ms, 0.737 ms |

Both machine records show an Intel Core Ultra 7 256V with 8 logical CPUs, 12,250,772 kB of memory inside WSL, the kernel 6.18.58.1-microsoft-standard-WSL2, the Windows power scheme Balanced and Go 1.27.3. Every timed pass ran pinned to vCPU 2. Slot B's sentinel medians lie 16% (Go) and 18% (Python) above slot A's: the vCPU ran the same loops more slowly in slot B, so figures from different slots are not compared.

Valid passes per repetition:

| Slot | Rep 1 | Rep 2 | Rep 3 | Batch | Rep 4, run again | Rep 5, run again |
|---|---|---|---|---|---|---|
| A | 51 of 54 | 50 of 54 | 38 of 54 | 9 of 36 | 10 of 28 | 0 of 14 |
| B | 68 of 106 | 71 of 106 | 72 of 106 | 28 of 66 | 44 of 73 | 16 of 41 |

A pass is judged against the median of every timed pass of its slot and language, the passes run again included. The passes run again were chosen against the median of the passes before them, so the counts the slot printed while it ran differ from these.

Valid single-query passes per implementation:

| Dataset | vecindex | hnswlib | faiss | coder/hnsw |
|---|---|---|---|---|
| glove-100-angular | 48 of 67 | 46 of 68 | 55 of 69 | not run |
| nytimes-256-angular | 47 of 74 | 36 of 81 | 51 of 70 | 17 of 33 |
| yandex-200-cosine | 42 of 57 | 34 of 67 | 44 of 50 | not run |

Of the invalid passes, all 82 in slot A and 161 of 199 in slot B had a mean sentinel above the median, that is, slower loops.

### Points with fewer than three valid passes

A single-query point with fewer than three valid passes is shown with the number it has, in the tables' Passes column; a point with none has no figure. Single-query points by their number of valid passes:

| Dataset | 0 | 1 | 2 | 3 | 4 |
|---|---|---|---|---|---|
| glove-100-angular | 1 | 2 | 11 | 35 | 5 |
| nytimes-256-angular | 2 | 4 | 18 | 37 | 0 |
| yandex-200-cosine | 0 | 2 | 11 | 32 | 0 |

- No valid pass: glove-100-angular hnswlib M 32 ef 600; nytimes-256-angular hnswlib M 16 ef 800 and M 32 ef 800.
- One: glove-100-angular faiss M 32 ef 800 and vecindex M 32 ef 20; nytimes-256-angular hnswlib M 32 ef 20, 80, 400 and 600; yandex-200-cosine hnswlib M 16 ef 120 and 400.
- Four: glove-100-angular faiss M 16 ef 40, 120 and 600 and M 32 ef 40 and 80. Each was run again at the end of slot A. The 42 passes run again there, 32 of them with a mean sentinel more than 5% above the median, raised the slot's Python median by 0.7%, and against it an earlier pass of each of these points became valid. Its figure is the median of four.

### Batch passes

One batch pass ran at every hnswlib and faiss point: 37 of 102 are valid, and none of hnswlib's 18 on glove-100-angular. No invalid batch pass ran again: the slots ran passes again for single-query points only, a departure from the rule that an invalid pass runs again at the end of the slot, at most twice (Timing). A batch point whose pass is invalid has no figure, so the comparison with the single-query QPS (Timing) is made only where its pass is valid. A batch pass times one call, so its p50 and p99 read 0.0. At the points of the headline, the batch pass's QPS over the point's single-query QPS:

| Dataset | Recall | hnswlib point | Its batch pass | faiss point | Its batch pass |
|---|---|---|---|---|---|
| glove-100-angular | 0.90 | M 32, ef 120 | invalid | M 32, ef 120 | invalid |
| glove-100-angular | 0.95 | M 16, ef 600 | invalid | M 32, ef 400 | 1.028, not used |
| nytimes-256-angular | 0.90 | M 16, ef 120 | 1.047, used | M 16, ef 120 | 1.051, used |
| nytimes-256-angular | 0.95 | M 32, ef 200 | invalid | M 32, ef 200 | 1.065, used |
| yandex-200-cosine | 0.90 | M 16, ef 80 | invalid | M 16, ef 80 | invalid |
| yandex-200-cosine | 0.95 | M 32, ef 80 | 1.026, not used | M 16, ef 120 | invalid |

hnswlib's batch pass is invalid at four of the six points of the headline: glove-100-angular at 0.90 and 0.95, nytimes-256-angular at 0.95 and yandex-200-cosine at 0.90, where the ratio is to its single-query QPS. In slot B, the 12 of hnswlib's 13 valid batch passes whose point has a single-query figure ran 0.993 to 1.050 times as fast as it, so batch passes run again could have lowered those four ratios by up to about 5%.

### Headline

vecindex's QPS over hnswlib's, from the rows "vecindex / hnswlib" below, with the range over the passes: on glove-100-angular 0.76 (0.74 to 0.78) at recall 0.90 and 0.73 (0.71 to 0.74) at 0.95; on nytimes-256-angular 0.78 (0.77 to 0.79), against hnswlib's batch pass, and 0.84 (0.82 to 0.86); on yandex-200-cosine 0.85 (0.84 to 0.87) and 0.66 (0.64 to 0.67). In five of the six, both reach the recall at the same M and ef. On yandex-200-cosine at 0.95, vecindex reaches 0.9483 at M 32 and ef 80, so its figure is its point at M 32 and ef 120 (recall 0.9663), and hnswlib's is its point at M 32 and ef 80 (0.9517).

### Other work on the machine

The other jobs on the machine were held during both slots; each slot started after their processes had ended and the load had met the start condition. Work on Windows, outside WSL, which the load figures do not count, ran in both. Through all of slot A, a process sent one request to GitHub's API every 120 s. From 21:37:09 to 21:41:22 UTC there were also about a dozen more requests to GitHub's API, a fetch of GitHub's status, a Python script reading local files, file writes and a git commit and push. The passes that ran at least partly in that time, vecindex's last at M 16 and its nine at M 32 of repetition 3 and faiss's first four at M 16 of repetition 3, are 7 of 14 valid; the slot's other passes, 151 of 226. In slot B, a file edit and a git commit and push ended at 22:07:59 UTC, 9 s after the first process started and inside its 30 s preheat, before the first timed pass at 22:08:24; no other work was started outside WSL for the rest of slot B, apart from Windows' own processes.

### Slot A: glove-100-angular

![Recall@10 against QPS on glove-100-angular](../bench-results/ann/slot-A/report/glove-100-angular.svg)

#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| faiss | batch | 16 | 600 | 0.9481 | 806 | 806 to 806 | 0.0 | 0.0 | 1 |
| faiss | batch | 16 | 800 | 0.9599 | 582 | 582 to 582 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 10 | 0.5966 | 16778 | 16778 to 16778 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 20 | 0.7160 | 10574 | 10574 to 10574 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 80 | 0.8819 | 3430 | 3430 to 3430 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 200 | 0.9457 | 1475 | 1475 to 1475 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 400 | 0.9763 | 785 | 785 to 785 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 600 | 0.9868 | 523 | 523 to 523 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 800 | 0.9916 | 392 | 392 to 392 | 0.0 | 0.0 | 1 |
| faiss | single | 16 | 10 | 0.4976 | 24255 | 23696 to 24491 | 37.9 | 84.7 | 3 |
| faiss | single | 16 | 20 | 0.6269 | 15450 | 14446 to 15561 | 59.9 | 121.4 | 3 |
| faiss | single | 16 | 40 | 0.7322 | 9149 | 8796 to 9363 | 102.9 | 195.2 | 4 |
| faiss | single | 16 | 80 | 0.8160 | 5191 | 5110 to 5207 | 184.7 | 326.2 | 3 |
| faiss | single | 16 | 120 | 0.8521 | 3603 | 3529 to 3624 | 270.6 | 444.0 | 4 |
| faiss | single | 16 | 200 | 0.8890 | 2230 | 2228 to 2282 | 441.0 | 688.8 | 3 |
| faiss | single | 16 | 400 | 0.9302 | 1164 | 1160 to 1196 | 850.8 | 1367.5 | 3 |
| faiss | single | 16 | 600 | 0.9481 | 778 | 761 to 797 | 1283.9 | 1903.5 | 4 |
| faiss | single | 16 | 800 | 0.9599 | 584 | 573 to 594 | 1700.9 | 2548.8 | 3 |
| faiss | single | 32 | 10 | 0.5966 | 16687 | 16467 to 16906 | 56.1 | 115.3 | 2 |
| faiss | single | 32 | 20 | 0.7160 | 10342 | 10099 to 10451 | 91.5 | 177.4 | 3 |
| faiss | single | 32 | 40 | 0.8113 | 6120 | 5960 to 6362 | 158.0 | 279.3 | 4 |
| faiss | single | 32 | 80 | 0.8819 | 3393 | 3312 to 3488 | 292.7 | 466.2 | 4 |
| faiss | single | 32 | 120 | 0.9140 | 2332 | 2311 to 2401 | 429.4 | 644.2 | 3 |
| faiss | single | 32 | 200 | 0.9457 | 1497 | 1487 to 1507 | 673.2 | 956.3 | 2 |
| faiss | single | 32 | 400 | 0.9763 | 763 | 762 to 780 | 1316.5 | 2040.8 | 3 |
| faiss | single | 32 | 600 | 0.9868 | 524 | 512 to 532 | 1934.7 | 2773.1 | 3 |
| faiss | single | 32 | 800 | 0.9916 | 395 | 395 to 395 | 2569.8 | 3382.0 | 1 |
| hnswlib | single | 16 | 10 | 0.4937 | 31615 | 31567 to 32506 | 29.3 | 64.4 | 3 |
| hnswlib | single | 16 | 20 | 0.6227 | 20608 | 20432 to 20839 | 45.3 | 93.3 | 3 |
| hnswlib | single | 16 | 40 | 0.7293 | 12487 | 12043 to 12719 | 75.4 | 150.4 | 3 |
| hnswlib | single | 16 | 80 | 0.8109 | 7332 | 7296 to 7350 | 131.5 | 235.5 | 3 |
| hnswlib | single | 16 | 120 | 0.8492 | 5258 | 5130 to 5348 | 184.3 | 309.8 | 3 |
| hnswlib | single | 16 | 200 | 0.8890 | 3289 | 3212 to 3370 | 298.7 | 461.4 | 3 |
| hnswlib | single | 16 | 400 | 0.9328 | 1766 | 1745 to 1790 | 562.1 | 869.0 | 3 |
| hnswlib | single | 16 | 600 | 0.9522 | 1186 | 1176 to 1218 | 837.2 | 1314.1 | 3 |
| hnswlib | single | 16 | 800 | 0.9632 | 856 | 854 to 868 | 1174.8 | 1763.3 | 3 |
| hnswlib | single | 32 | 10 | 0.5998 | 19082 | 18765 to 19434 | 49.0 | 103.3 | 3 |
| hnswlib | single | 32 | 20 | 0.7158 | 12568 | 12440 to 12696 | 75.0 | 152.5 | 2 |
| hnswlib | single | 32 | 40 | 0.8067 | 7490 | 7380 to 7601 | 128.0 | 240.9 | 2 |
| hnswlib | single | 32 | 80 | 0.8767 | 4339 | 4337 to 4341 | 225.4 | 378.8 | 2 |
| hnswlib | single | 32 | 120 | 0.9100 | 3026 | 2972 to 3081 | 326.0 | 530.4 | 2 |
| hnswlib | single | 32 | 200 | 0.9424 | 1914 | 1866 to 1962 | 521.3 | 803.9 | 2 |
| hnswlib | single | 32 | 400 | 0.9738 | 1009 | 1005 to 1025 | 995.0 | 1566.3 | 3 |
| hnswlib | single | 32 | 800 | 0.9908 | 487 | 484 to 487 | 2099.8 | 3116.3 | 3 |
| vecindex | single | 16 | 10 | 0.4950 | 25764 | 25148 to 25772 | 35.9 | 79.5 | 3 |
| vecindex | single | 16 | 20 | 0.6238 | 15191 | 15060 to 15514 | 61.3 | 131.7 | 3 |
| vecindex | single | 16 | 40 | 0.7293 | 8839 | 8724 to 9066 | 107.6 | 212.3 | 3 |
| vecindex | single | 16 | 80 | 0.8109 | 5120 | 5112 to 5154 | 189.4 | 338.2 | 3 |
| vecindex | single | 16 | 120 | 0.8487 | 3651 | 3545 to 3672 | 268.2 | 453.8 | 3 |
| vecindex | single | 16 | 200 | 0.8886 | 2329 | 2304 to 2353 | 425.9 | 671.8 | 2 |
| vecindex | single | 16 | 400 | 0.9326 | 1234 | 1208 to 1269 | 808.3 | 1235.4 | 3 |
| vecindex | single | 16 | 600 | 0.9522 | 866 | 859 to 873 | 1157.6 | 1723.1 | 2 |
| vecindex | single | 16 | 800 | 0.9628 | 656 | 654 to 657 | 1527.3 | 2287.3 | 2 |
| vecindex | single | 32 | 10 | 0.5990 | 15809 | 15518 to 16133 | 59.2 | 126.7 | 3 |
| vecindex | single | 32 | 20 | 0.7152 | 9970 | 9970 to 9970 | 94.8 | 187.5 | 1 |
| vecindex | single | 32 | 40 | 0.8073 | 5661 | 5626 to 5787 | 170.2 | 320.3 | 3 |
| vecindex | single | 32 | 80 | 0.8776 | 3307 | 3177 to 3336 | 298.1 | 506.3 | 3 |
| vecindex | single | 32 | 120 | 0.9107 | 2307 | 2289 to 2325 | 432.2 | 696.0 | 2 |
| vecindex | single | 32 | 200 | 0.9430 | 1450 | 1431 to 1504 | 694.0 | 1110.9 | 3 |
| vecindex | single | 32 | 400 | 0.9738 | 779 | 763 to 780 | 1292.0 | 2063.3 | 3 |
| vecindex | single | 32 | 600 | 0.9849 | 537 | 534 to 552 | 1888.3 | 2797.9 | 3 |
| vecindex | single | 32 | 800 | 0.9907 | 413 | 398 to 415 | 2448.8 | 3810.9 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | faiss | 2332 (single, M 32, ef 120) | 763 (single, M 32, ef 400) |
| glove-100-angular | hnswlib | 3026 (single, M 32, ef 120) | 1186 (single, M 16, ef 600) |
| glove-100-angular | vecindex | 2307 (single, M 32, ef 120) | 866 (single, M 16, ef 600) |
| glove-100-angular | vecindex / hnswlib | 0.76 (0.74 to 0.78) | 0.73 (0.71 to 0.74) |
### Slot B: nytimes-256-angular and yandex-200-cosine

![Recall@10 against QPS on nytimes-256-angular](../bench-results/ann/slot-B/report/nytimes-256-angular.svg)

![Recall@10 against QPS on yandex-200-cosine](../bench-results/ann/slot-B/report/yandex-200-cosine.svg)

#### nytimes-256-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| coder-hnsw | single | 16 | 10 | 0.5124 | 2660 | 2630 to 2689 | 346.3 | 737.4 | 2 |
| coder-hnsw | single | 16 | 20 | 0.6082 | 1539 | 1476 to 1539 | 607.6 | 1266.4 | 3 |
| coder-hnsw | single | 16 | 40 | 0.6885 | 745 | 744 to 746 | 1255.0 | 2516.2 | 2 |
| coder-hnsw | single | 16 | 80 | 0.7493 | 403 | 395 to 411 | 2366.8 | 4247.5 | 2 |
| coder-hnsw | single | 16 | 120 | 0.7791 | 272 | 271 to 272 | 3550.5 | 6197.1 | 2 |
| coder-hnsw | single | 16 | 200 | 0.8124 | 158 | 152 to 161 | 6101.6 | 17725.0 | 3 |
| coder-hnsw | single | 16 | 400 | 0.8471 | 77 | 75 to 78 | 12822.1 | 33681.5 | 3 |
| faiss | batch | 16 | 40 | 0.8455 | 7297 | 7297 to 7297 | 0.0 | 0.0 | 1 |
| faiss | batch | 16 | 80 | 0.8970 | 4166 | 4166 to 4166 | 0.0 | 0.0 | 1 |
| faiss | batch | 16 | 120 | 0.9144 | 2924 | 2924 to 2924 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 10 | 0.7691 | 12427 | 12427 to 12427 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 20 | 0.8498 | 7640 | 7640 to 7640 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 40 | 0.8993 | 4265 | 4265 to 4265 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 80 | 0.9332 | 2464 | 2464 to 2464 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 200 | 0.9639 | 1059 | 1059 to 1059 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 400 | 0.9817 | 528 | 528 to 528 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 800 | 0.9930 | 268 | 268 to 268 | 0.0 | 0.0 | 1 |
| faiss | single | 16 | 10 | 0.6509 | 18992 | 18615 to 19284 | 48.6 | 106.3 | 3 |
| faiss | single | 16 | 20 | 0.7692 | 12015 | 12012 to 12018 | 77.2 | 160.6 | 2 |
| faiss | single | 16 | 40 | 0.8455 | 7170 | 7139 to 7244 | 130.8 | 256.6 | 3 |
| faiss | single | 16 | 80 | 0.8970 | 4138 | 3966 to 4152 | 231.9 | 419.3 | 3 |
| faiss | single | 16 | 120 | 0.9144 | 2782 | 2781 to 2861 | 349.3 | 580.5 | 3 |
| faiss | single | 16 | 200 | 0.9328 | 1775 | 1708 to 1785 | 559.9 | 858.7 | 3 |
| faiss | single | 16 | 400 | 0.9559 | 904 | 870 to 906 | 1131.8 | 1691.7 | 3 |
| faiss | single | 16 | 600 | 0.9680 | 588 | 583 to 595 | 1731.7 | 2403.4 | 3 |
| faiss | single | 16 | 800 | 0.9753 | 430 | 426 to 435 | 2373.7 | 3252.3 | 3 |
| faiss | single | 32 | 10 | 0.7691 | 11794 | 11683 to 11906 | 79.3 | 166.0 | 2 |
| faiss | single | 32 | 20 | 0.8498 | 7329 | 7225 to 7434 | 128.9 | 256.5 | 2 |
| faiss | single | 32 | 40 | 0.8993 | 4375 | 4275 to 4413 | 222.4 | 393.4 | 3 |
| faiss | single | 32 | 80 | 0.9332 | 2364 | 2350 to 2415 | 421.1 | 696.5 | 3 |
| faiss | single | 32 | 120 | 0.9479 | 1665 | 1572 to 1687 | 610.8 | 849.5 | 3 |
| faiss | single | 32 | 200 | 0.9639 | 995 | 994 to 1025 | 1027.0 | 1536.6 | 3 |
| faiss | single | 32 | 400 | 0.9817 | 528 | 521 to 537 | 1969.8 | 2423.4 | 3 |
| faiss | single | 32 | 600 | 0.9891 | 345 | 343 to 356 | 2990.6 | 4080.6 | 3 |
| faiss | single | 32 | 800 | 0.9930 | 268 | 260 to 268 | 3886.9 | 5198.4 | 3 |
| hnswlib | batch | 16 | 10 | 0.6221 | 23508 | 23508 to 23508 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.7513 | 14425 | 14425 to 14425 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.8898 | 5102 | 5102 to 5102 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.9123 | 3669 | 3669 to 3669 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 800 | 0.9731 | 601 | 601 to 601 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8508 | 8139 | 8139 to 8139 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8987 | 4965 | 4965 to 4965 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9791 | 647 | 647 to 647 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 600 | 0.9873 | 426 | 426 to 426 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.6221 | 22388 | 21771 to 22414 | 41.5 | 89.3 | 3 |
| hnswlib | single | 16 | 20 | 0.7513 | 13797 | 13700 to 13854 | 67.3 | 139.1 | 3 |
| hnswlib | single | 16 | 40 | 0.8389 | 8328 | 8323 to 8330 | 112.7 | 222.0 | 3 |
| hnswlib | single | 16 | 80 | 0.8898 | 4910 | 4789 to 4977 | 195.9 | 359.7 | 3 |
| hnswlib | single | 16 | 120 | 0.9123 | 3503 | 3472 to 3534 | 279.4 | 478.3 | 2 |
| hnswlib | single | 16 | 200 | 0.9312 | 2265 | 2224 to 2276 | 440.8 | 687.3 | 3 |
| hnswlib | single | 16 | 400 | 0.9540 | 1194 | 1191 to 1197 | 854.8 | 1294.3 | 2 |
| hnswlib | single | 16 | 600 | 0.9656 | 791 | 781 to 793 | 1295.6 | 1982.2 | 3 |
| hnswlib | single | 32 | 10 | 0.7704 | 12886 | 12858 to 12914 | 72.4 | 151.7 | 2 |
| hnswlib | single | 32 | 20 | 0.8508 | 8013 | 8013 to 8013 | 116.8 | 241.4 | 1 |
| hnswlib | single | 32 | 40 | 0.8987 | 4977 | 4972 to 5008 | 194.7 | 351.5 | 3 |
| hnswlib | single | 32 | 80 | 0.9300 | 2801 | 2801 to 2801 | 354.1 | 584.3 | 1 |
| hnswlib | single | 32 | 120 | 0.9443 | 1973 | 1943 to 1990 | 511.5 | 779.9 | 3 |
| hnswlib | single | 32 | 200 | 0.9614 | 1248 | 1239 to 1258 | 829.5 | 1096.1 | 2 |
| hnswlib | single | 32 | 400 | 0.9791 | 628 | 628 to 628 | 1660.9 | 2477.2 | 1 |
| hnswlib | single | 32 | 600 | 0.9873 | 429 | 429 to 429 | 2442.0 | 3477.2 | 1 |
| vecindex | single | 16 | 10 | 0.6272 | 19933 | 19907 to 19958 | 46.3 | 104.0 | 2 |
| vecindex | single | 16 | 20 | 0.7514 | 12019 | 12001 to 12069 | 77.7 | 162.7 | 3 |
| vecindex | single | 16 | 40 | 0.8380 | 6958 | 6939 to 7035 | 135.6 | 267.9 | 3 |
| vecindex | single | 16 | 80 | 0.8899 | 4013 | 3967 to 4058 | 240.8 | 443.8 | 2 |
| vecindex | single | 16 | 120 | 0.9099 | 2879 | 2819 to 2904 | 341.9 | 573.7 | 3 |
| vecindex | single | 16 | 200 | 0.9295 | 1838 | 1819 to 1845 | 548.5 | 857.6 | 3 |
| vecindex | single | 16 | 400 | 0.9521 | 949 | 944 to 954 | 1082.8 | 1432.8 | 3 |
| vecindex | single | 16 | 600 | 0.9635 | 642 | 632 to 646 | 1608.5 | 2355.1 | 3 |
| vecindex | single | 16 | 800 | 0.9714 | 479 | 477 to 491 | 2158.5 | 3019.0 | 3 |
| vecindex | single | 32 | 10 | 0.7653 | 11894 | 11785 to 12004 | 78.2 | 169.4 | 2 |
| vecindex | single | 32 | 20 | 0.8478 | 7303 | 7295 to 7312 | 129.0 | 268.3 | 2 |
| vecindex | single | 32 | 40 | 0.8967 | 4316 | 4284 to 4337 | 225.1 | 403.5 | 3 |
| vecindex | single | 32 | 80 | 0.9295 | 2417 | 2410 to 2424 | 413.4 | 667.3 | 2 |
| vecindex | single | 32 | 120 | 0.9440 | 1690 | 1683 to 1698 | 598.9 | 910.8 | 2 |
| vecindex | single | 32 | 200 | 0.9608 | 1050 | 1036 to 1064 | 982.1 | 1325.5 | 2 |
| vecindex | single | 32 | 400 | 0.9783 | 549 | 538 to 550 | 1913.1 | 2443.6 | 3 |
| vecindex | single | 32 | 600 | 0.9867 | 367 | 366 to 376 | 2841.0 | 3602.6 | 3 |
| vecindex | single | 32 | 800 | 0.9912 | 278 | 277 to 285 | 3773.4 | 4627.1 | 3 |

#### yandex-200-cosine

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| faiss | batch | 16 | 400 | 0.9886 | 976 | 976 to 976 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 40 | 0.8932 | 5822 | 5822 to 5822 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 80 | 0.9475 | 3220 | 3220 to 3220 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 120 | 0.9677 | 2300 | 2300 to 2300 | 0.0 | 0.0 | 1 |
| faiss | batch | 32 | 200 | 0.9814 | 1474 | 1474 to 1474 | 0.0 | 0.0 | 1 |
| faiss | single | 16 | 10 | 0.5913 | 17294 | 16871 to 17488 | 53.9 | 114.7 | 3 |
| faiss | single | 16 | 20 | 0.7394 | 11195 | 11181 to 11223 | 83.8 | 174.2 | 3 |
| faiss | single | 16 | 40 | 0.8513 | 7088 | 7010 to 7214 | 134.7 | 257.8 | 3 |
| faiss | single | 16 | 80 | 0.9212 | 4044 | 4033 to 4111 | 240.5 | 454.1 | 3 |
| faiss | single | 16 | 120 | 0.9518 | 2897 | 2807 to 2902 | 339.9 | 616.0 | 3 |
| faiss | single | 16 | 200 | 0.9742 | 1851 | 1792 to 1876 | 532.3 | 928.3 | 3 |
| faiss | single | 16 | 400 | 0.9886 | 974 | 931 to 984 | 1018.0 | 1643.8 | 3 |
| faiss | single | 16 | 600 | 0.9923 | 659 | 651 to 667 | 1511.3 | 2167.1 | 2 |
| faiss | single | 32 | 10 | 0.6679 | 13510 | 13155 to 13753 | 68.9 | 146.2 | 3 |
| faiss | single | 32 | 20 | 0.8039 | 9030 | 8850 to 9100 | 105.5 | 204.1 | 3 |
| faiss | single | 32 | 40 | 0.8932 | 5558 | 5519 to 5630 | 174.3 | 315.0 | 3 |
| faiss | single | 32 | 80 | 0.9475 | 3179 | 3125 to 3256 | 307.7 | 519.9 | 3 |
| faiss | single | 32 | 120 | 0.9677 | 2258 | 2209 to 2264 | 434.1 | 787.1 | 3 |
| faiss | single | 32 | 200 | 0.9814 | 1445 | 1392 to 1463 | 684.2 | 1056.5 | 3 |
| faiss | single | 32 | 400 | 0.9934 | 767 | 766 to 776 | 1287.1 | 2028.3 | 3 |
| hnswlib | batch | 16 | 600 | 0.9928 | 994 | 994 to 994 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8017 | 10612 | 10612 to 10612 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.9517 | 3832 | 3832 to 3832 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9712 | 2751 | 2751 to 2751 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.5804 | 22298 | 22235 to 22361 | 42.3 | 86.3 | 2 |
| hnswlib | single | 16 | 20 | 0.7268 | 14270 | 14256 to 14284 | 65.3 | 132.5 | 2 |
| hnswlib | single | 16 | 40 | 0.8450 | 9250 | 9097 to 9361 | 102.1 | 197.1 | 3 |
| hnswlib | single | 16 | 80 | 0.9194 | 5497 | 5394 to 5579 | 175.4 | 322.6 | 3 |
| hnswlib | single | 16 | 120 | 0.9424 | 3960 | 3960 to 3960 | 245.4 | 448.8 | 1 |
| hnswlib | single | 16 | 200 | 0.9691 | 2528 | 2498 to 2577 | 386.7 | 715.6 | 3 |
| hnswlib | single | 16 | 400 | 0.9865 | 1399 | 1399 to 1399 | 703.8 | 1190.4 | 1 |
| hnswlib | single | 16 | 600 | 0.9928 | 983 | 981 to 984 | 1008.4 | 1623.9 | 2 |
| hnswlib | single | 32 | 10 | 0.6736 | 15013 | 14883 to 15142 | 62.5 | 139.5 | 2 |
| hnswlib | single | 32 | 20 | 0.8017 | 10172 | 10151 to 10193 | 94.0 | 181.2 | 2 |
| hnswlib | single | 32 | 40 | 0.8932 | 6319 | 6317 to 6321 | 153.4 | 284.5 | 2 |
| hnswlib | single | 32 | 80 | 0.9517 | 3734 | 3716 to 3809 | 260.7 | 458.0 | 3 |
| hnswlib | single | 32 | 120 | 0.9712 | 2657 | 2652 to 2662 | 367.7 | 633.1 | 2 |
| hnswlib | single | 32 | 200 | 0.9860 | 1751 | 1742 to 1764 | 560.0 | 979.5 | 3 |
| hnswlib | single | 32 | 400 | 0.9945 | 967 | 949 to 977 | 1019.8 | 1665.7 | 3 |
| vecindex | single | 16 | 10 | 0.5748 | 21637 | 21546 to 21727 | 42.7 | 94.5 | 2 |
| vecindex | single | 16 | 20 | 0.7185 | 13548 | 13446 to 13673 | 68.7 | 143.7 | 3 |
| vecindex | single | 16 | 40 | 0.8384 | 7974 | 7900 to 8050 | 118.7 | 234.3 | 3 |
| vecindex | single | 16 | 80 | 0.9205 | 4690 | 4684 to 4714 | 205.5 | 370.9 | 3 |
| vecindex | single | 16 | 120 | 0.9447 | 3351 | 3301 to 3412 | 291.5 | 498.0 | 3 |
| vecindex | single | 16 | 200 | 0.9688 | 2185 | 2182 to 2222 | 446.5 | 815.6 | 3 |
| vecindex | single | 16 | 400 | 0.9888 | 1204 | 1189 to 1215 | 816.8 | 1247.0 | 3 |
| vecindex | single | 16 | 600 | 0.9942 | 846 | 810 to 852 | 1176.3 | 1669.4 | 3 |
| vecindex | single | 32 | 10 | 0.6589 | 15300 | 15177 to 15423 | 60.8 | 139.3 | 2 |
| vecindex | single | 32 | 20 | 0.7956 | 9928 | 9853 to 9953 | 95.2 | 192.5 | 3 |
| vecindex | single | 32 | 40 | 0.8906 | 5936 | 5869 to 6010 | 163.0 | 309.0 | 3 |
| vecindex | single | 32 | 80 | 0.9483 | 3408 | 3389 to 3449 | 288.1 | 504.7 | 3 |
| vecindex | single | 32 | 120 | 0.9663 | 2459 | 2432 to 2473 | 398.6 | 670.1 | 3 |
| vecindex | single | 32 | 200 | 0.9831 | 1588 | 1551 to 1624 | 620.8 | 1061.5 | 2 |
| vecindex | single | 32 | 400 | 0.9934 | 870 | 864 to 872 | 1134.8 | 1853.4 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| nytimes-256-angular | coder-hnsw | not reached | not reached |
| nytimes-256-angular | faiss | 2924 (batch, M 16, ef 120) | 1059 (batch, M 32, ef 200) |
| nytimes-256-angular | hnswlib | 3669 (batch, M 16, ef 120) | 1248 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex | 2879 (single, M 16, ef 120) | 1050 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex / hnswlib | 0.78 (0.77 to 0.79) | 0.84 (0.82 to 0.86) |
| yandex-200-cosine | faiss | 4044 (single, M 16, ef 80) | 2897 (single, M 16, ef 120) |
| yandex-200-cosine | hnswlib | 5497 (single, M 16, ef 80) | 3734 (single, M 32, ef 80) |
| yandex-200-cosine | vecindex | 4690 (single, M 16, ef 80) | 2459 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex / hnswlib | 0.85 (0.84 to 0.87) | 0.66 (0.64 to 0.67) |

## S3: two changes to the search, each timed against the build before

C1 computes an expanded node's distances in one call and prefetches each row while it computes the one before (D016); C2 prefetches the next candidate's list and collects neighbors without a branch (D017). Neither changes a distance or the order of the search, so every hit stays bit for bit. Each change is accepted or rejected by a rule fixed before S3's first timed pass (D018).

### Protocol

- S1's protocol above, unchanged, on S1's data and graph files. `bench/s3-slot.sh prep` checks every vecindex and hnswlib graph against its SHA-256 in `bench-results/ann/run-list.txt`; none is rebuilt.
- Builds: B0, the library at 30ece5f, whose `hnsw` and `vec` equal those S1 timed; B1, b49d6a7, B0 with C1; B2, 8c689cc, B1 with C2. `prep` takes a `git archive` of each build and of the commit holding `bench/s3-slot.sh`, the tree, and refuses any other builds or order. It builds each `annbench` from the tree's `bench/` with `replace` pointed at the build's library, by Go 1.27.3 with `-ldflags "-X main.commit=<commit>"`, and writes `builds.tsv`: label, commit, the SHA-256 of the binary and the tree's commit. An archive of a commit holds no uncommitted change. A slot checks every binary against `builds.tsv` before it starts.
- Implementations: B0, B1, B2 and hnswlib from S1's environment and build, on S1's run list for vecindex and hnswlib; no faiss or coder/hnsw.
- Order: for each dataset and M, the processes hnswlib, B0, B1 and B2 in a fixed order per repetition, rows 1 to 3 of a Williams square: hnswlib, B0, B2, B1 in repetition 1; B0, B1, hnswlib, B2 in 2; B1, B2, B0, hnswlib in 3. Each takes another place in each repetition, and within a dataset and M no process runs directly after the same one twice (D018, amended before any timed pass). Then one batch pass per hnswlib series; then, at most twice, every single-query point with fewer than three valid passes and every batch point with none run again, the first time in row 1's order and the second in row 2's. S1 ran no invalid batch pass again (Batch passes); S3 does.
- Checks: every timed vecindex pass is checked as it ends (`annbench search -expect`): it searched S1's graph, the SHA-256 of its IDs equals S1's untimed pass's, and each later run of its query set returned the first run's IDs, query by query. A difference stops the slot, as does a failed check of `annbench report` after each round.
- A slot stopped by a failed check (exit 4) is not resumed: the script writes the reason to the slot's `STOPPED` file, refuses to run the slot again and leaves every record, the failing pass's included, as it is.
- Slots: S3-A, glove-100-angular, capped at 1.5 h; S3-B, nytimes-256-angular and yandex-200-cosine, capped at 2.75 h; each exclusive and started under S1's load condition. The cap counts from the slot's first start, which its `start-epoch` file keeps for every resume. B0 runs again in each slot: S1's slot B sentinels ran 16% slower than slot A's, so S3's figures are compared within a slot and not with S1's.
- Report: `annbench report -builds builds.tsv` names each timed vecindex pass after its build, by its version (vecindex-B0, vecindex-B1, vecindex-B2), and refuses a version that is no build's commit and an implementation whose timed passes come from two versions. It writes S1's tables, with a row per build in "QPS at recall", and per change a table of its points. With `-outcome`, which only the report over all slots takes, it also writes the outcome of D018's rule, prints the Go sentinel median of each build per slot, since the sentinel's loop is compiled into each build, and names the datasets rule 4 runs once more. `bench-results/ann/s3/` holds `builds.tsv`, each slot's records and report, and the report over all slots, which CI regenerates and requires to equal the committed files.
- Acceptance of a change, Bk against Bk−1 (D018, word for word there): a point, a dataset, M and ef in one slot, counts when both builds have at least 2 valid single-query passes; r is Bk's median valid QPS over Bk−1's; the point is separated when Bk's slowest valid pass beats Bk−1's fastest. The change is accepted when median r over all counted points is at least 1.03, at least two thirds of counted points are separated, and no dataset's median r is below 1.00. A dataset with under half its points counted gets its slot once more, under a new name that starts with the slot's letter, and that rerun runs only the short datasets (`SETS`, which the report over all slots must list). A change is accepted only if every dataset has at least half its points counted: a dataset still short after its rerun rejects the change, a dataset without a counted point fails the per-dataset median test, and nothing stays pending after the rerun (D018, amended before any timed pass). C2 is measured against B1 only; if C1 is rejected, so is C2. A test or a hash that changes, or a timed pass with other IDs, rejects the change as a bug.
- Headline: the last accepted build over hnswlib in the S3 slots, read as in S1. On S1's grid the 0.95 figure on yandex-200-cosine compares vecindex at M 32 and ef 120 with hnswlib at M 32 and ef 80, since vecindex's recall at M 32 and ef 80 is 0.9483. At that shared point S1 timed vecindex at 3,408 QPS and hnswlib at 3,734, 0.91 times (slot B).

## Limits

- One laptop under WSL 2: an Intel Core Ultra 7 256V with 4 performance and 4 low-power cores, whose vCPUs WSL does not tie to cores, so a pinned vCPU can run on either kind; the sentinels detect a change of speed within a slot, not which core ran it. No figure carries to another CPU.
- One thread per search; no concurrent load.
- coder/hnsw's graph differs from build to build and its results can differ from call to call, so its recall is not reproducible to the query; CI does not check it.
- On glove-100-angular at ef 10 to 40, recall here lies above ann-benchmarks' published points, by 0.126 for faiss at ef 10; ann-benchmarks' own rule, applied to vecindex's IDs with its own file's distances, gives the recall found here, so the difference lies in the published runs (D015).
- coder/hnsw is built and timed on nytimes-256-angular at M 16 only: its build at M 32 was stopped at the 3 h cap with no index written, and it was not built on glove-100-angular and yandex-200-cosine. `annbench report` lists only the implementations with points, so coder/hnsw appears at nytimes-256-angular M 16 only (D015).
- A pinned vCPU is checked from the process's allowed CPUs; that the order of implementations rotated and that invalid passes ran again is up to the slot's script.
- A pass is judged against the median of every timed pass of its slot and language, so the passes run again at the end of a slot can change which earlier passes are valid, and a point can end with more than three valid passes.
- hnswlib and faiss share one Python sentinel median. In repetitions 1 to 4 of slot B, the median of the mean sentinels of hnswlib's single-query passes lay 3.5% to 5.3% above it per repetition and faiss's 0.5% to 0.8% above, so hnswlib's passes were judged invalid more often: 70 of its 148 single-query passes are valid, against faiss's 95 of 120. In repetition 5 the two lay 2.1% above and 4.2% below.
- No invalid batch pass ran again, a departure from the protocol's rule for invalid passes. hnswlib's batch pass is invalid at four of the six points of the headline, whose ratios batch passes run again could have lowered by up to about 5% (Batch passes).
- The Python comparators' times include the cost of a call from Python, as ann-benchmarks' do.
