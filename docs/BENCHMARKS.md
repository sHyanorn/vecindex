# Benchmarks

The figures of v0.11.0 are under [S4](#s4-v0110-on-two-rented-servers), on two rented servers beside hnswlib and v0.4.0, with L2. What comes before it is older.

Since v0.13.0 searches go along a ring too where the links do not lead to every row (D056). The graphs stay the same. Of S4's eight that touches those of glove and nytimes at M 16, whose links do not lead to 2 and 4 rows. A search there finds up to 0.0003 more at the same `ef` and looks at up to 0.06% more rows. At the same number of distances its recall is within 0.0003 of that below ([published.txt](../bench-results/ann/ring/published.txt)). Their speed was not timed again.

Recall@10 against queries per second for vecindex's HNSW graph on two ann-benchmarks datasets and one VIBE dataset, on one thread of one laptop, beside hnswlib, faiss's HNSW and coder/hnsw timed in the same slot. This protocol was committed before the first timed pass; a change to it after that pass is recorded in docs/DECISIONS.md with its reason. `annbench report` generates, from the records in `bench-results/ann/`, the per-dataset tables and the "QPS at recall" tables under "Slot A" and "Slot B" of Results and, under S3's "Report over both slots", those tables, "Builds" and one table per change, and so under S4's "Every point"; CI requires this file to hold them as it writes them. The other tables (slots, valid passes, points by number of valid passes, batch passes) are typed from the records and the reports' text. The tool is the nested module `bench/` (D012).

## At a glance

Queries per second on one thread, vecindex v0.11.0 / hnswlib v0.9.0, and their ratio:

| Dataset | Rows | At recall@10 0.90 | At recall@10 0.95 |
|---|---|---|---|
| sift-128-euclidean, by `L2` | 1,000,000 | 11377 / 11272, 1.01 | 6917 / 6509, 1.06 |
| glove-100-angular | 1,183,514 | void, passes too far apart | 870 / 852, 1.02 |
| yandex-200-cosine | 1,000,000 | 4795 / 4696, 1.02 | 2669 / 3316, 0.80 |
| nytimes-256-angular | 289,761 | 4413 / 2735, 1.61 | 1045 / 986, 1.06 |

This is a rented server with an AMD EPYC 7713, a CPU without AVX-512. On a second one, with an AMD EPYC 9655P and AVX-512, the ratios are 1.17 and 1.14 on sift and 1.09 and 1.05 on glove. hnswlib used AVX-512 on sift there, and has no such code for the 100 values of glove. It also uses it for 256, 384, 768 and 1,536 values, which were not timed there. v0.11.0 runs on AVX2 alone.

The protocol, every point and the curves are under [S4](#s4-v0110-on-two-rented-servers).

What to know about these numbers:

- A figure is the fastest measured setting that reaches the recall. A library that just misses it is read at the next, slower one. The 0.80 and the 1.61 come from that: one library missed by less than 0.002.
- Two comparisons were added after the results were seen. At the same settings the datasets' medians are 1.05 to 1.12 times hnswlib's speed on the first server, and 1.07 and 1.15 on the second. The other is weaker evidence: a third machine with AVX-512 that other programs shared, at one setting per dataset ([record](../bench-results/ann/avx512)). The ratios there:

  | | sift | glove | yandex | nytimes |
  |---|---|---|---|---|
  | v0.11.0 | 1.11 | 0.99 | 1.05 | 0.86 |
  | v0.12.0 | 1.66 | 1.30 | 1.37 | 1.17 |

- hnswlib is called from Python with one query per call, or with all in one call where that was more than 3% faster.
- p99 was 1.3 to 1.8 times hnswlib's on sift, glove and yandex on the first server, by the median of each dataset. It was no higher on nytimes and on the second server. [The cause is not found](#slowest-searches).
- On nytimes v0.11.0 runs at 0.92 of v0.4.0's speed at recall 0.95, and at 1.37 at 0.90.

Later versions:

- v0.12.0 uses AVX-512, and v0.13.0 has assembly for arm64. Over 1,000,000 rows of sift, on two machines with a Neoverse-N2, one thread of v0.13.0 answered 2.57 to 2.71 times as many queries as hnswlib and 1.29 to 1.34 times as many as FAISS, at recall 0.95 and 0.99 ([record](../bench-results/ann/arm64/table.md)).

## Protocol

### Data

| Dataset | Source | Rows | Queries | Dimensions | SHA-256 of the file |
|---|---|---|---|---|---|
| glove-100-angular | ann-benchmarks.com, file of 2024-12-09, 485,413,888 bytes | 1,183,514 | 10,000 | 100 | 544af1d5e84e112cd4749571dcfd8ca109818a572f850af75a3a09e093a953c4 |
| nytimes-256-angular | ann-benchmarks.com, file of 2024-12-09, 315,208,288 bytes | 289,761 of the file's 290,000 | 9,991 of its 10,000 | 256 | 6ad5d2cde6d6a6f21528d541901304ebfd40885d6ce6afae37bccbe278254a93 |
| yandex-200-cosine | VIBE, Hugging Face `vector-index-bench/vibe` at revision 07b3878, 2,002,416,192 bytes | 1,000,000 | 1,000 | 200 | 6026207dfe23ef0730d227f8269744fbf24c4052989feecffaeb12ce22264af5 |
| sift-128-euclidean | ann-benchmarks.com, file of 2024-12-09, 525,128,288 bytes | 1,000,000 | 10,000 | 128 | dd6f0a6ed6b7ebb8934680f861a33ed01ff33991eaee4fd60914d854a0ca5984 |

`annbench fetch` downloads a file and refuses it unless its size and SHA-256 equal the pinned ones. ann-benchmarks publishes no SHA-256, so its two files were pinned at their first download, on 2026-12-06, with `-record`, which accepts a file that has no pinned SHA-256 on its size and appends the SHA-256 found to `bench/data.sha256`. `py/convert.py` drops the rows and queries of length 0, divides every other row of `train` and `test` by its norm in float64 and rounds it to float32, renumbers the file's neighbors to the rows kept, and refuses a file whose neighbors include a dropped row or whose distance is not angular or cosine. Only nytimes-256-angular has rows of length 0: 239 rows, none of them among any query's 100 neighbors in the file, and 9 queries. A row of length 0 has no direction, so its cosine distance is undefined. ann-benchmarks keeps these rows; its file gives the 9 queries NaN distances, which its recall rule counts 0 for every algorithm, so its recall on nytimes is at most 0.9991 and does not compare digit for digit with the recall here. Every implementation is given these unit rows. The distance between a query q and a row x is 1 − q·x, the inner product in float64: in Go summed in `vec.Dot`'s fixed order, in Python by numpy's float64 product. On these rows it equals 1 − cosine to within about 1e-7; the tools refuse a row whose norm differs from 1 by more than 1e-5. `annbench truth` recomputes each query's 100 nearest rows by this distance over all rows, ties to the lower ID, and `annbench check` requires, for every query, each of the file's own 10 nearest neighbors to lie within the 10th recomputed distance plus 0.001.

sift-128-euclidean is ANN_SIFT1M (Jégou, Douze and Schmid, 2011), which its authors release under CC0, and the set for `Metric: L2` (D029); its SHA-256 was pinned at its first download, on 2026-12-19, with `-record`. For a file whose distance is euclidean, `py/convert.py` writes `train` and `test` as the file gives them and drops no row; it writes a file `space` holding `euclidean`, or `angular` for the other sets, and the tools read a directory without one as angular. The distance of a euclidean set is the Euclidean distance in float64, in Go summed in order (`ann.L2Dist`), in Python by numpy's float64 norm of the difference, and the tools refuse a NaN or infinite value in place of the unit-length check. On a euclidean set vecindex builds with `Metric: L2` and saves with `WriteAligned`, hnswlib gets space `l2`, faiss's `IndexHNSWFlat` is unchanged, and coder/hnsw gets `EuclideanDistance`.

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

### Records

Two timed slots ran on 2026-12-09 from the tree 9abae61: S3-A on glove-100-angular, S3-B on nytimes-256-angular and yandex-200-cosine. `bench-results/ann/s3/` holds `builds.tsv`; per slot, `machine.json`, `start-load.txt`, `rec/`, which holds the slot's timed passes and copies of S1's untimed passes of its datasets, and what `annbench report -builds builds.tsv` writes from `rec/` (`report.txt` and `report/`); and the report over both slots with `-outcome`, `report.txt` and `report/`. CI regenerates each report and requires the same bytes, and requires this file to hold the `tables.md` of the report over both slots, which ends this section.

Every timed pass searched the graph of its untimed pass in S1, and all 764 timed passes, of hnswlib and the three builds, returned that pass's IDs and so its recall. `annbench report` checks both; each vecindex pass was also checked as it ended.

### Slots

| Slot | Datasets | Time, UTC | Load at start over 1, 5 and 15 minutes | Valid timed passes | Single-query | Batch | Sentinel median, Go and Python |
|---|---|---|---|---|---|---|---|
| S3-A | glove-100-angular | 2026-12-09 12:56:05 to 14:15:08 | 0.02, 0.95, 2.04 | 231 of 268 | 213 of 248 | 18 of 20 | 0.9315 ms, 0.6225 ms |
| S3-B | nytimes-256-angular, yandex-200-cosine | 2026-12-09 14:16:08 to 16:41:18 | 0.37, 0.82, 0.94 | 425 of 496 | 394 of 454 | 31 of 42 | 0.9306 ms, 0.6245 ms |

S3-A's script started at 12:51:05 and waited for the start condition, which the load met at 12:56:05; S3-B's started at 14:15:08 and met it at 14:16:08. Both machine records equal S1's apart from their time: an Intel Core Ultra 7 256V with 8 logical CPUs, 12,250,772 kB of memory inside WSL, the kernel 6.18.58.1-microsoft-standard-WSL2, the Windows power scheme Balanced and Go 1.27.3. Every timed pass ran pinned to vCPU 2. The two slots' sentinel medians lie 0.10% (Go) and 0.33% (Python) apart; figures are still compared within one slot only. The Go sentinel's loop is compiled into each build, and its median per build is 0.9200, 0.9402 and 0.9348 ms for B0, B1 and B2 in S3-A, and 0.9252, 0.9350 and 0.9313 ms in S3-B.

Valid passes per repetition:

| Slot | Rep 1 | Rep 2 | Rep 3 | Batch | Rep 4, run again | Rep 5, run again |
|---|---|---|---|---|---|---|
| S3-A | 62 of 72 | 63 of 72 | 60 of 72 | 16 of 18 | 24 of 27 | 6 of 7 |
| S3-B | 107 of 132 | 109 of 132 | 126 of 132 | 27 of 33 | 43 of 51 | 13 of 16 |

Repetitions 4 and 5 hold the single-query and batch passes run again: 2 batch passes in S3-A's repetition 4, 6 in S3-B's repetition 4 and 3 in its repetition 5.

Valid passes per implementation:

| Dataset | vecindex-B0 | vecindex-B1 | vecindex-B2 | hnswlib | hnswlib, batch |
|---|---|---|---|---|---|
| glove-100-angular | 54 of 61 | 53 of 65 | 53 of 61 | 53 of 61 | 18 of 20 |
| nytimes-256-angular | 54 of 56 | 53 of 68 | 54 of 61 | 54 of 62 | 17 of 25 |
| yandex-200-cosine | 45 of 57 | 44 of 50 | 44 of 50 | 46 of 50 | 14 of 17 |

All 37 invalid passes of S3-A and all 71 of S3-B had a mean sentinel above the median, that is, slower loops.

### Outcome of D018's rule

- C1, B1 against B0: 51 of 51 points counted; median r 1.155; 51 of 51 separated; median r per dataset glove-100-angular 1.158, nytimes-256-angular 1.171, yandex-200-cosine 1.087. Accepted. r lies between 1.054 and 1.199.
- C2, B2 against B1: 50 of 51 points counted; median r 1.094; 49 of 50 separated; median r per dataset glove-100-angular 1.107, nytimes-256-angular 1.086, yandex-200-cosine 1.111. Accepted. r lies between 1.002 and 1.205. The point not counted is glove-100-angular M 32 ef 600, where B2 has one valid pass; the point not separated is glove-100-angular M 32 ef 10, at r 1.002.

No dataset had under half its points counted, so no slot ran again under rule 4. The tables "C1: B1 against B0" and "C2: B2 against B1" below list every point.

### Points with fewer than three valid passes

Single-query points by their number of valid passes:

| Dataset | 1 | 2 | 3 | 4 |
|---|---|---|---|---|
| glove-100-angular | 1 | 2 | 68 | 1 |
| nytimes-256-angular | 0 | 1 | 71 | 0 |
| yandex-200-cosine | 0 | 2 | 57 | 1 |

- Every point has a valid pass.
- One: glove-100-angular vecindex-B2 M 32 ef 600.
- Two: glove-100-angular hnswlib M 16 ef 800 and vecindex-B1 M 32 ef 400; nytimes-256-angular vecindex-B1 M 16 ef 600; yandex-200-cosine vecindex-B1 M 16 ef 600 and vecindex-B2 M 16 ef 400.
- Four: glove-100-angular vecindex-B2 M 16 ef 800 and yandex-200-cosine hnswlib M 32 ef 120. Each was run again at the end of its slot, and against the median of every timed pass of the slot, the passes run again included, an earlier pass is valid as well. Its figure is the median of four.

### Batch passes

One batch pass ran at each of hnswlib's 51 points, and an invalid one ran again at the end of the slot, at most twice: 49 of 62 batch passes are valid. Every batch point has a valid pass except nytimes-256-angular M 16 ef 400 and yandex-200-cosine M 32 ef 200, invalid three times each. A batch pass times one call, so its p50 and p99 read 0.0. At the 49 points with both figures, the batch pass's QPS is 0.929 to 1.147 times the single-query QPS, more than 1.03 times at 16. At the points of the headline:

| Dataset | Recall | hnswlib point | Its batch pass |
|---|---|---|---|
| glove-100-angular | 0.90 | M 32, ef 120 | 0.929, not used |
| glove-100-angular | 0.95 | M 16, ef 600 | 0.976, not used |
| nytimes-256-angular | 0.90 | M 16, ef 120 | 1.012, not used |
| nytimes-256-angular | 0.95 | M 32, ef 200 | 1.005, not used |
| yandex-200-cosine | 0.90 | M 16, ef 80 | 1.028, not used |
| yandex-200-cosine | 0.95 | M 32, ef 80 | 1.038, used |

### Headline

vecindex-B2's QPS over hnswlib's, from the rows "vecindex-B2 / hnswlib" below, with the range over the passes: on glove-100-angular 0.99 (0.98 to 1.01) at recall 0.90 and 1.00 (0.97 to 1.01) at 0.95; on nytimes-256-angular 1.05 (1.04 to 1.06) and 1.11 (1.07 to 1.14); on yandex-200-cosine 1.03 (1.00 to 1.06) and 0.76 (0.75 to 0.77), against hnswlib's batch pass. In five of the six, both reach the recall at the same M and ef. On yandex-200-cosine at 0.95, vecindex reaches 0.9483 at M 32 and ef 80, so its figure is its point at M 32 and ef 120 (recall 0.9663), and hnswlib's is its point at M 32 and ef 80 (0.9517). At M 32 and ef 80, vecindex-B2 ran at 4319 QPS, hnswlib at 3987 in its single-query passes and 4137 in its batch pass. In the same slots, vecindex-B0's ratios are 0.76 (0.75 to 0.78) and 0.71 (0.68 to 0.72) on glove-100-angular, 0.81 (0.80 to 0.84) and 0.87 (0.85 to 0.88) on nytimes-256-angular, and 0.85 (0.82 to 0.88) and 0.63 (0.62 to 0.63) on yandex-200-cosine.

### Other work on the machine

Inside WSL, the one other job on the machine, a reranking run of another project on two threads, stopped at 12:51:09 UTC, while S3-A's script waited for the start condition, and stayed stopped until after S3-B ended. Outside WSL, which the load figures do not count, a process watched a CI run through GitHub's API until 12:59:12 UTC, and file writes and a git commit and push ran, the push ending at 12:59:37. The passes that ran at least partly before 12:59:37, hnswlib's nine at M 16 of repetition 1 and vecindex-B0's first four, are 8 of 13 valid; the slot's other passes, 223 of 255. Through both slots a process on Windows checked once a minute whether a file existed. Nothing else is recorded as started on the machine during the slots, apart from Windows' own processes.

### Report over both slots

![Recall@10 against QPS on glove-100-angular](../bench-results/ann/s3/report/glove-100-angular.svg)

![Recall@10 against QPS on nytimes-256-angular](../bench-results/ann/s3/report/nytimes-256-angular.svg)

![Recall@10 against QPS on yandex-200-cosine](../bench-results/ann/s3/report/yandex-200-cosine.svg)

#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.4937 | 31342 | 31342 to 31342 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.6227 | 19456 | 19456 to 19456 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.7293 | 12222 | 12222 to 12222 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.8109 | 7376 | 7376 to 7376 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.8492 | 5290 | 5290 to 5290 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.8890 | 3430 | 3430 to 3430 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 400 | 0.9328 | 1748 | 1748 to 1748 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9522 | 1140 | 1140 to 1140 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 800 | 0.9632 | 874 | 874 to 874 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.5998 | 20969 | 20969 to 20969 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.7158 | 13707 | 13707 to 13707 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8067 | 7649 | 7649 to 7649 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.8767 | 4571 | 4571 to 4571 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9100 | 2815 | 2815 to 2815 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 200 | 0.9424 | 1934 | 1934 to 1934 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9738 | 1033 | 1033 to 1033 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 600 | 0.9849 | 658 | 658 to 658 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 800 | 0.9908 | 502 | 502 to 502 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.4937 | 31330 | 31258 to 31962 | 29.7 | 65.1 | 3 |
| hnswlib | single | 16 | 20 | 0.6227 | 20111 | 19684 to 20615 | 46.5 | 95.5 | 3 |
| hnswlib | single | 16 | 40 | 0.7293 | 12122 | 11980 to 12464 | 78.0 | 154.2 | 3 |
| hnswlib | single | 16 | 80 | 0.8109 | 7148 | 6992 to 7255 | 134.4 | 240.2 | 3 |
| hnswlib | single | 16 | 120 | 0.8492 | 5158 | 5031 to 5317 | 187.8 | 317.4 | 3 |
| hnswlib | single | 16 | 200 | 0.8890 | 3231 | 3158 to 3301 | 302.4 | 500.5 | 3 |
| hnswlib | single | 16 | 400 | 0.9328 | 1728 | 1708 to 1735 | 574.5 | 858.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9522 | 1168 | 1168 to 1190 | 850.2 | 1314.4 | 3 |
| hnswlib | single | 16 | 800 | 0.9632 | 844 | 837 to 851 | 1193.6 | 1777.7 | 2 |
| hnswlib | single | 32 | 10 | 0.5998 | 19187 | 18256 to 19421 | 48.7 | 100.5 | 3 |
| hnswlib | single | 32 | 20 | 0.7158 | 11954 | 11865 to 12539 | 79.4 | 160.4 | 3 |
| hnswlib | single | 32 | 40 | 0.8067 | 7555 | 7190 to 7658 | 128.2 | 231.2 | 3 |
| hnswlib | single | 32 | 80 | 0.8767 | 4286 | 4211 to 4325 | 228.9 | 375.2 | 3 |
| hnswlib | single | 32 | 120 | 0.9100 | 3032 | 2975 to 3044 | 327.0 | 519.4 | 3 |
| hnswlib | single | 32 | 200 | 0.9424 | 1903 | 1835 to 1954 | 524.3 | 791.1 | 3 |
| hnswlib | single | 32 | 400 | 0.9738 | 975 | 974 to 990 | 1020.7 | 1613.2 | 3 |
| hnswlib | single | 32 | 600 | 0.9849 | 659 | 643 to 662 | 1549.9 | 2336.3 | 3 |
| hnswlib | single | 32 | 800 | 0.9908 | 489 | 483 to 489 | 2100.3 | 2930.8 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.4950 | 25253 | 24494 to 25893 | 36.9 | 79.0 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.6238 | 15374 | 15159 to 15398 | 61.2 | 122.5 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.7293 | 8948 | 8931 to 8998 | 107.4 | 198.9 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.8109 | 5175 | 5100 to 5242 | 189.6 | 316.9 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.8487 | 3722 | 3685 to 3732 | 266.2 | 420.4 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.8886 | 2311 | 2299 to 2348 | 430.1 | 634.2 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9326 | 1264 | 1239 to 1265 | 798.5 | 1101.9 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9522 | 831 | 809 to 844 | 1214.1 | 1697.4 | 3 |
| vecindex-B0 | single | 16 | 800 | 0.9628 | 655 | 638 to 661 | 1538.3 | 2148.6 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.5990 | 16102 | 15705 to 16120 | 58.3 | 122.4 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.7152 | 10089 | 9771 to 10114 | 94.0 | 184.6 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8073 | 5778 | 5757 to 5920 | 167.4 | 305.2 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.8776 | 3334 | 3239 to 3350 | 297.3 | 482.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9107 | 2291 | 2277 to 2313 | 436.0 | 705.0 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9430 | 1453 | 1434 to 1507 | 691.3 | 1045.9 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9738 | 785 | 774 to 791 | 1289.4 | 1903.0 | 3 |
| vecindex-B0 | single | 32 | 600 | 0.9849 | 542 | 535 to 545 | 1870.5 | 2748.7 | 3 |
| vecindex-B0 | single | 32 | 800 | 0.9907 | 417 | 409 to 419 | 2430.4 | 3644.2 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.4950 | 28381 | 28266 to 28431 | 32.4 | 74.4 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.6238 | 17328 | 17322 to 17649 | 53.7 | 112.0 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.7293 | 10303 | 10243 to 10437 | 92.5 | 175.2 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.8109 | 5884 | 5693 to 5971 | 164.5 | 287.5 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.8487 | 4188 | 4156 to 4227 | 233.3 | 388.3 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.8886 | 2682 | 2675 to 2684 | 368.5 | 563.9 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9326 | 1423 | 1409 to 1425 | 705.9 | 1018.4 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9522 | 976 | 971 to 987 | 1027.5 | 1461.6 | 3 |
| vecindex-B1 | single | 16 | 800 | 0.9628 | 755 | 753 to 765 | 1331.0 | 1869.5 | 3 |
| vecindex-B1 | single | 32 | 10 | 0.5990 | 18783 | 18296 to 18979 | 49.7 | 105.9 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.7152 | 11451 | 11437 to 11626 | 82.4 | 160.8 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8073 | 6853 | 6750 to 6949 | 140.7 | 257.5 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.8776 | 3853 | 3819 to 3897 | 257.9 | 413.2 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9107 | 2732 | 2732 to 2745 | 364.7 | 553.0 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9430 | 1705 | 1703 to 1739 | 588.2 | 862.2 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9738 | 917 | 914 to 921 | 1104.9 | 1543.5 | 2 |
| vecindex-B1 | single | 32 | 600 | 0.9849 | 631 | 629 to 637 | 1608.5 | 2271.0 | 3 |
| vecindex-B1 | single | 32 | 800 | 0.9907 | 486 | 484 to 488 | 2093.4 | 2983.7 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 29954 | 29904 to 30147 | 30.8 | 69.9 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 18541 | 18438 to 18547 | 50.5 | 108.2 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 11290 | 11279 to 11433 | 84.3 | 164.0 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 6734 | 6620 to 6750 | 144.4 | 259.7 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 4707 | 4654 to 4779 | 208.7 | 354.8 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 3129 | 3107 to 3146 | 318.0 | 504.4 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1662 | 1626 to 1688 | 599.8 | 887.5 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 1164 | 1151 to 1178 | 858.4 | 1258.0 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 883 | 880 to 895 | 1134.4 | 1687.1 | 4 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 18827 | 18815 to 19027 | 49.5 | 106.9 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 11973 | 11898 to 12133 | 78.9 | 158.5 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 7349 | 7197 to 7357 | 131.8 | 241.3 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 4204 | 4175 to 4242 | 235.3 | 398.3 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 3016 | 2996 to 3018 | 331.2 | 524.2 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 1886 | 1876 to 1906 | 533.2 | 815.5 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 1032 | 1016 to 1050 | 977.9 | 1473.5 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 725 | 725 to 725 | 1399.1 | 2082.5 | 1 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 554 | 554 to 558 | 1824.9 | 2704.8 | 3 |

#### nytimes-256-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.6221 | 24839 | 24839 to 24839 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.7513 | 15033 | 15033 to 15033 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.8389 | 9025 | 9025 to 9025 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.8898 | 5396 | 5396 to 5396 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.9123 | 3797 | 3797 to 3797 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.9312 | 2409 | 2409 to 2409 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9656 | 862 | 862 to 862 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 800 | 0.9731 | 638 | 638 to 638 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.7704 | 14013 | 14013 to 14013 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8508 | 8814 | 8814 to 8814 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8987 | 5297 | 5297 to 5297 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.9300 | 3018 | 3018 to 3018 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9443 | 2132 | 2132 to 2132 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 200 | 0.9614 | 1294 | 1294 to 1294 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9791 | 684 | 684 to 684 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 600 | 0.9873 | 460 | 460 to 460 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 800 | 0.9916 | 348 | 348 to 348 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.6221 | 22922 | 22827 to 23724 | 40.5 | 85.1 | 3 |
| hnswlib | single | 16 | 20 | 0.7513 | 14529 | 14466 to 14728 | 63.9 | 128.9 | 3 |
| hnswlib | single | 16 | 40 | 0.8389 | 8883 | 8837 to 8992 | 106.0 | 203.8 | 3 |
| hnswlib | single | 16 | 80 | 0.8898 | 5220 | 5139 to 5329 | 186.0 | 326.7 | 3 |
| hnswlib | single | 16 | 120 | 0.9123 | 3751 | 3717 to 3766 | 261.4 | 432.7 | 3 |
| hnswlib | single | 16 | 200 | 0.9312 | 2424 | 2377 to 2453 | 413.5 | 614.1 | 3 |
| hnswlib | single | 16 | 400 | 0.9540 | 1260 | 1254 to 1267 | 811.2 | 1167.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9656 | 842 | 832 to 866 | 1222.7 | 1732.7 | 3 |
| hnswlib | single | 16 | 800 | 0.9731 | 636 | 632 to 639 | 1624.2 | 2364.1 | 3 |
| hnswlib | single | 32 | 10 | 0.7704 | 13389 | 13227 to 13435 | 69.9 | 143.1 | 3 |
| hnswlib | single | 32 | 20 | 0.8508 | 8515 | 8322 to 8601 | 110.3 | 221.5 | 3 |
| hnswlib | single | 32 | 40 | 0.8987 | 5172 | 5086 to 5265 | 186.4 | 341.3 | 3 |
| hnswlib | single | 32 | 80 | 0.9300 | 2939 | 2884 to 2954 | 339.4 | 528.5 | 3 |
| hnswlib | single | 32 | 120 | 0.9443 | 2075 | 2065 to 2113 | 487.0 | 725.6 | 3 |
| hnswlib | single | 32 | 200 | 0.9614 | 1288 | 1280 to 1311 | 796.8 | 1149.3 | 3 |
| hnswlib | single | 32 | 400 | 0.9791 | 679 | 664 to 680 | 1546.7 | 2302.3 | 3 |
| hnswlib | single | 32 | 600 | 0.9873 | 453 | 446 to 458 | 2319.3 | 3126.6 | 3 |
| hnswlib | single | 32 | 800 | 0.9916 | 343 | 341 to 349 | 3059.6 | 4158.5 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.6272 | 21516 | 21369 to 21558 | 42.9 | 95.9 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.7514 | 12690 | 12637 to 13110 | 73.3 | 149.8 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.8380 | 7439 | 7411 to 7484 | 127.2 | 250.7 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.8899 | 4288 | 4215 to 4304 | 226.1 | 401.4 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.9099 | 3034 | 3025 to 3109 | 324.6 | 527.4 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.9295 | 1939 | 1929 to 1957 | 515.8 | 792.5 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9521 | 1009 | 996 to 1017 | 1012.2 | 1460.1 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9635 | 692 | 689 to 693 | 1501.0 | 2017.2 | 3 |
| vecindex-B0 | single | 16 | 800 | 0.9714 | 520 | 516 to 523 | 2002.8 | 2605.9 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.7653 | 12726 | 12571 to 12824 | 73.0 | 156.0 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.8478 | 7805 | 7770 to 7861 | 120.5 | 250.2 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8967 | 4552 | 4542 to 4581 | 212.1 | 394.4 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.9295 | 2591 | 2549 to 2600 | 385.7 | 617.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9440 | 1780 | 1764 to 1815 | 566.7 | 882.2 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9608 | 1124 | 1115 to 1132 | 913.9 | 1307.8 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9783 | 580 | 577 to 595 | 1795.6 | 2488.1 | 3 |
| vecindex-B0 | single | 32 | 600 | 0.9867 | 395 | 393 to 400 | 2642.7 | 3633.9 | 3 |
| vecindex-B0 | single | 32 | 800 | 0.9912 | 303 | 300 to 304 | 3455.7 | 4644.5 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.6272 | 24319 | 24067 to 24521 | 37.8 | 87.0 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.7514 | 14624 | 14613 to 14660 | 63.5 | 135.4 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.8380 | 8667 | 8635 to 8674 | 108.2 | 220.9 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.8899 | 4990 | 4931 to 5030 | 192.5 | 351.4 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.9099 | 3545 | 3519 to 3546 | 276.6 | 474.1 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.9295 | 2286 | 2283 to 2289 | 438.0 | 663.5 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9521 | 1191 | 1186 to 1197 | 859.4 | 1240.9 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9635 | 810 | 802 to 818 | 1277.0 | 1718.8 | 2 |
| vecindex-B1 | single | 16 | 800 | 0.9714 | 608 | 608 to 615 | 1701.4 | 2391.5 | 3 |
| vecindex-B1 | single | 32 | 10 | 0.7653 | 14749 | 14708 to 14793 | 62.7 | 137.6 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.8478 | 9044 | 9014 to 9082 | 103.5 | 216.5 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8967 | 5363 | 5331 to 5386 | 179.3 | 336.2 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.9295 | 3027 | 3014 to 3032 | 328.2 | 534.8 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9440 | 2114 | 2098 to 2121 | 475.1 | 737.5 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9608 | 1340 | 1332 to 1346 | 765.1 | 1053.5 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9783 | 695 | 691 to 695 | 1497.5 | 2086.4 | 3 |
| vecindex-B1 | single | 32 | 600 | 0.9867 | 473 | 471 to 476 | 2216.4 | 3015.7 | 3 |
| vecindex-B1 | single | 32 | 800 | 0.9912 | 359 | 358 to 361 | 2913.2 | 3877.6 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.6272 | 25419 | 25418 to 25594 | 36.2 | 82.6 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.7514 | 15503 | 15447 to 15610 | 59.8 | 129.3 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8380 | 9407 | 9333 to 9444 | 99.7 | 204.8 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8899 | 5449 | 5423 to 5483 | 175.8 | 334.2 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.9099 | 3934 | 3914 to 3952 | 248.5 | 430.2 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9295 | 2543 | 2534 to 2558 | 394.4 | 611.7 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9521 | 1328 | 1317 to 1337 | 769.6 | 1081.7 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9635 | 905 | 885 to 907 | 1143.2 | 1658.2 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9714 | 683 | 678 to 688 | 1524.5 | 2052.0 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.7653 | 15132 | 15091 to 15164 | 61.1 | 135.2 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.8478 | 9431 | 9423 to 9436 | 99.3 | 210.7 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8967 | 5648 | 5620 to 5657 | 170.2 | 324.1 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9295 | 3202 | 3198 to 3241 | 309.9 | 514.6 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9440 | 2277 | 2262 to 2288 | 443.8 | 683.3 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9608 | 1435 | 1409 to 1453 | 716.7 | 1033.5 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9783 | 755 | 750 to 756 | 1386.9 | 1955.1 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9867 | 513 | 509 to 515 | 2051.5 | 2791.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9912 | 391 | 390 to 391 | 2702.6 | 3637.9 | 3 |

#### yandex-200-cosine

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 10 | 0.5804 | 23829 | 23829 to 23829 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 20 | 0.7268 | 16029 | 16029 to 16029 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 40 | 0.8450 | 9859 | 9859 to 9859 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 80 | 0.9194 | 6026 | 6026 to 6026 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 120 | 0.9424 | 4301 | 4301 to 4301 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 200 | 0.9691 | 2821 | 2821 to 2821 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 400 | 0.9865 | 1547 | 1547 to 1547 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 16 | 600 | 0.9928 | 1063 | 1063 to 1063 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 10 | 0.6736 | 16029 | 16029 to 16029 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 20 | 0.8017 | 10944 | 10944 to 10944 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 40 | 0.8932 | 6971 | 6971 to 6971 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 80 | 0.9517 | 4137 | 4137 to 4137 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 120 | 0.9712 | 2755 | 2755 to 2755 | 0.0 | 0.0 | 1 |
| hnswlib | batch | 32 | 400 | 0.9945 | 1031 | 1031 to 1031 | 0.0 | 0.0 | 1 |
| hnswlib | single | 16 | 10 | 0.5804 | 23408 | 23255 to 23409 | 40.1 | 81.2 | 3 |
| hnswlib | single | 16 | 20 | 0.7268 | 15362 | 15333 to 15762 | 60.6 | 120.0 | 3 |
| hnswlib | single | 16 | 40 | 0.8450 | 9722 | 9499 to 9785 | 97.9 | 184.4 | 3 |
| hnswlib | single | 16 | 80 | 0.9194 | 5864 | 5711 to 5982 | 165.2 | 295.2 | 3 |
| hnswlib | single | 16 | 120 | 0.9424 | 4199 | 4086 to 4309 | 232.2 | 405.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9691 | 2743 | 2719 to 2787 | 357.8 | 603.7 | 3 |
| hnswlib | single | 16 | 400 | 0.9865 | 1476 | 1471 to 1524 | 668.3 | 1112.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9928 | 1062 | 1055 to 1068 | 939.8 | 1338.7 | 3 |
| hnswlib | single | 32 | 10 | 0.6736 | 15940 | 15914 to 16212 | 59.0 | 123.3 | 3 |
| hnswlib | single | 32 | 20 | 0.8017 | 10630 | 10381 to 10881 | 90.4 | 167.0 | 3 |
| hnswlib | single | 32 | 40 | 0.8932 | 6618 | 6604 to 6640 | 146.7 | 268.4 | 3 |
| hnswlib | single | 32 | 80 | 0.9517 | 3987 | 3956 to 4050 | 245.0 | 427.3 | 3 |
| hnswlib | single | 32 | 120 | 0.9712 | 2834 | 2754 to 2912 | 346.1 | 579.3 | 4 |
| hnswlib | single | 32 | 200 | 0.9860 | 1851 | 1831 to 1875 | 529.0 | 871.9 | 3 |
| hnswlib | single | 32 | 400 | 0.9945 | 1038 | 1026 to 1040 | 954.4 | 1540.1 | 3 |
| vecindex-B0 | single | 16 | 10 | 0.5748 | 22896 | 22371 to 22935 | 40.4 | 88.5 | 3 |
| vecindex-B0 | single | 16 | 20 | 0.7185 | 14339 | 14307 to 14548 | 65.1 | 133.4 | 3 |
| vecindex-B0 | single | 16 | 40 | 0.8384 | 8703 | 8538 to 8794 | 109.0 | 209.7 | 3 |
| vecindex-B0 | single | 16 | 80 | 0.9205 | 4968 | 4907 to 5026 | 194.3 | 360.9 | 3 |
| vecindex-B0 | single | 16 | 120 | 0.9447 | 3532 | 3397 to 3583 | 275.2 | 481.9 | 3 |
| vecindex-B0 | single | 16 | 200 | 0.9688 | 2318 | 2274 to 2320 | 424.5 | 706.1 | 3 |
| vecindex-B0 | single | 16 | 400 | 0.9888 | 1258 | 1221 to 1272 | 782.9 | 1310.4 | 3 |
| vecindex-B0 | single | 16 | 600 | 0.9942 | 888 | 851 to 889 | 1115.9 | 1742.9 | 3 |
| vecindex-B0 | single | 32 | 10 | 0.6589 | 16388 | 15720 to 16411 | 57.2 | 126.8 | 3 |
| vecindex-B0 | single | 32 | 20 | 0.7956 | 10379 | 10364 to 10462 | 91.7 | 179.6 | 3 |
| vecindex-B0 | single | 32 | 40 | 0.8906 | 6354 | 6263 to 6360 | 153.0 | 276.5 | 3 |
| vecindex-B0 | single | 32 | 80 | 0.9483 | 3652 | 3587 to 3653 | 268.3 | 466.1 | 3 |
| vecindex-B0 | single | 32 | 120 | 0.9663 | 2587 | 2545 to 2589 | 379.7 | 616.5 | 3 |
| vecindex-B0 | single | 32 | 200 | 0.9831 | 1685 | 1676 to 1695 | 584.0 | 1018.9 | 3 |
| vecindex-B0 | single | 32 | 400 | 0.9934 | 914 | 907 to 921 | 1080.2 | 1724.6 | 3 |
| vecindex-B1 | single | 16 | 10 | 0.5748 | 24126 | 23974 to 24203 | 38.1 | 85.2 | 3 |
| vecindex-B1 | single | 16 | 20 | 0.7185 | 15237 | 15088 to 15381 | 60.9 | 125.9 | 3 |
| vecindex-B1 | single | 16 | 40 | 0.8384 | 9325 | 9215 to 9398 | 101.2 | 205.9 | 3 |
| vecindex-B1 | single | 16 | 80 | 0.9205 | 5454 | 5359 to 5458 | 177.0 | 326.5 | 3 |
| vecindex-B1 | single | 16 | 120 | 0.9447 | 3845 | 3833 to 3910 | 254.0 | 433.4 | 3 |
| vecindex-B1 | single | 16 | 200 | 0.9688 | 2481 | 2462 to 2509 | 395.0 | 660.3 | 3 |
| vecindex-B1 | single | 16 | 400 | 0.9888 | 1372 | 1366 to 1379 | 720.2 | 1202.9 | 3 |
| vecindex-B1 | single | 16 | 600 | 0.9942 | 957 | 947 to 968 | 1040.6 | 1520.1 | 2 |
| vecindex-B1 | single | 32 | 10 | 0.6589 | 17374 | 17271 to 17592 | 53.6 | 122.1 | 3 |
| vecindex-B1 | single | 32 | 20 | 0.7956 | 11249 | 11116 to 11277 | 84.6 | 167.7 | 3 |
| vecindex-B1 | single | 32 | 40 | 0.8906 | 6910 | 6876 to 6948 | 140.4 | 259.4 | 3 |
| vecindex-B1 | single | 32 | 80 | 0.9483 | 3975 | 3941 to 3985 | 248.2 | 426.7 | 3 |
| vecindex-B1 | single | 32 | 120 | 0.9663 | 2830 | 2790 to 2865 | 347.5 | 568.7 | 3 |
| vecindex-B1 | single | 32 | 200 | 0.9831 | 1838 | 1820 to 1858 | 535.7 | 927.4 | 3 |
| vecindex-B1 | single | 32 | 400 | 0.9934 | 998 | 995 to 1012 | 994.3 | 1494.0 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.5748 | 24896 | 24857 to 25112 | 37.0 | 83.5 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.7185 | 16191 | 15963 to 16385 | 57.9 | 119.4 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8384 | 10253 | 10125 to 10274 | 92.2 | 184.9 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.9205 | 6059 | 5955 to 6070 | 159.3 | 306.1 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.9447 | 4427 | 4394 to 4461 | 221.2 | 384.7 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9688 | 2900 | 2891 to 2910 | 337.6 | 591.3 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9888 | 1623 | 1605 to 1640 | 608.8 | 960.4 | 2 |
| vecindex-B2 | single | 16 | 600 | 0.9942 | 1154 | 1148 to 1157 | 862.6 | 1266.7 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.6589 | 17949 | 17782 to 18195 | 51.9 | 119.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7956 | 11782 | 11548 to 11850 | 81.1 | 160.1 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8906 | 7308 | 7257 to 7337 | 132.3 | 249.1 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9483 | 4319 | 4308 to 4346 | 226.6 | 400.7 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9663 | 3148 | 3100 to 3173 | 313.6 | 518.0 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9831 | 2071 | 2040 to 2103 | 472.6 | 850.0 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9934 | 1164 | 1159 to 1181 | 847.6 | 1374.8 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 3032 (single, M 32, ef 120) | 1168 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B0 | 2291 (single, M 32, ef 120) | 831 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B1 | 2732 (single, M 32, ef 120) | 976 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 3016 (single, M 32, ef 120) | 1164 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B0 / hnswlib | 0.76 (0.75 to 0.78) | 0.71 (0.68 to 0.72) |
| glove-100-angular | vecindex-B1 / hnswlib | 0.90 (0.90 to 0.92) | 0.84 (0.82 to 0.85) |
| glove-100-angular | vecindex-B2 / hnswlib | 0.99 (0.98 to 1.01) | 1.00 (0.97 to 1.01) |
| nytimes-256-angular | hnswlib | 3751 (single, M 16, ef 120) | 1288 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B0 | 3034 (single, M 16, ef 120) | 1124 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B1 | 3545 (single, M 16, ef 120) | 1340 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B2 | 3934 (single, M 16, ef 120) | 1435 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-B0 / hnswlib | 0.81 (0.80 to 0.84) | 0.87 (0.85 to 0.88) |
| nytimes-256-angular | vecindex-B1 / hnswlib | 0.95 (0.93 to 0.95) | 1.04 (1.02 to 1.05) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.05 (1.04 to 1.06) | 1.11 (1.07 to 1.14) |
| yandex-200-cosine | hnswlib | 5864 (single, M 16, ef 80) | 4137 (batch, M 32, ef 80) |
| yandex-200-cosine | vecindex-B0 | 4968 (single, M 16, ef 80) | 2587 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B1 | 5454 (single, M 16, ef 80) | 2830 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 | 6059 (single, M 16, ef 80) | 3148 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B0 / hnswlib | 0.85 (0.82 to 0.88) | 0.63 (0.62 to 0.63) |
| yandex-200-cosine | vecindex-B1 / hnswlib | 0.93 (0.90 to 0.96) | 0.68 (0.67 to 0.69) |
| yandex-200-cosine | vecindex-B2 / hnswlib | 1.03 (1.00 to 1.06) | 0.76 (0.75 to 0.77) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B0 | 30ece5f455edea9f780d6dbd8c9c79678bf22941 | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | d484d7dcb2b3c559cbfdbd957435fe9d777ea3429c4aded1edeb17d126f2cec0 |
| B1 | b49d6a7fb389e34e124a63da4a8f35820515b925 | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | da17d713e129e07daa288e41ba95456a8700f9ae0be9548601496dd6cc4b4414 |
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772 | d4e395385de79fab62f5233a499d1487de65132dfaddc45b8f788292b3fb3cec |

#### C1: B1 against B0

| Dataset | Slot | M | ef | B0 QPS | B1 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S3-A | 16 | 10 | 25253 | 28381 | 3, 3 | 1.124 | yes |
| glove-100-angular | S3-A | 16 | 20 | 15374 | 17328 | 3, 3 | 1.127 | yes |
| glove-100-angular | S3-A | 16 | 40 | 8948 | 10303 | 3, 3 | 1.151 | yes |
| glove-100-angular | S3-A | 16 | 80 | 5175 | 5884 | 3, 3 | 1.137 | yes |
| glove-100-angular | S3-A | 16 | 120 | 3722 | 4188 | 3, 3 | 1.125 | yes |
| glove-100-angular | S3-A | 16 | 200 | 2311 | 2682 | 3, 3 | 1.161 | yes |
| glove-100-angular | S3-A | 16 | 400 | 1264 | 1423 | 3, 3 | 1.126 | yes |
| glove-100-angular | S3-A | 16 | 600 | 831 | 976 | 3, 3 | 1.175 | yes |
| glove-100-angular | S3-A | 16 | 800 | 655 | 755 | 3, 3 | 1.152 | yes |
| glove-100-angular | S3-A | 32 | 10 | 16102 | 18783 | 3, 3 | 1.167 | yes |
| glove-100-angular | S3-A | 32 | 20 | 10089 | 11451 | 3, 3 | 1.135 | yes |
| glove-100-angular | S3-A | 32 | 40 | 5778 | 6853 | 3, 3 | 1.186 | yes |
| glove-100-angular | S3-A | 32 | 80 | 3334 | 3853 | 3, 3 | 1.155 | yes |
| glove-100-angular | S3-A | 32 | 120 | 2291 | 2732 | 3, 3 | 1.193 | yes |
| glove-100-angular | S3-A | 32 | 200 | 1453 | 1705 | 3, 3 | 1.174 | yes |
| glove-100-angular | S3-A | 32 | 400 | 785 | 917 | 3, 2 | 1.169 | yes |
| glove-100-angular | S3-A | 32 | 600 | 542 | 631 | 3, 3 | 1.165 | yes |
| glove-100-angular | S3-A | 32 | 800 | 417 | 486 | 3, 3 | 1.166 | yes |
| nytimes-256-angular | S3-B | 16 | 10 | 21516 | 24319 | 3, 3 | 1.130 | yes |
| nytimes-256-angular | S3-B | 16 | 20 | 12690 | 14624 | 3, 3 | 1.152 | yes |
| nytimes-256-angular | S3-B | 16 | 40 | 7439 | 8667 | 3, 3 | 1.165 | yes |
| nytimes-256-angular | S3-B | 16 | 80 | 4288 | 4990 | 3, 3 | 1.164 | yes |
| nytimes-256-angular | S3-B | 16 | 120 | 3034 | 3545 | 3, 3 | 1.168 | yes |
| nytimes-256-angular | S3-B | 16 | 200 | 1939 | 2286 | 3, 3 | 1.179 | yes |
| nytimes-256-angular | S3-B | 16 | 400 | 1009 | 1191 | 3, 3 | 1.180 | yes |
| nytimes-256-angular | S3-B | 16 | 600 | 692 | 810 | 3, 2 | 1.171 | yes |
| nytimes-256-angular | S3-B | 16 | 800 | 520 | 608 | 3, 3 | 1.171 | yes |
| nytimes-256-angular | S3-B | 32 | 10 | 12726 | 14749 | 3, 3 | 1.159 | yes |
| nytimes-256-angular | S3-B | 32 | 20 | 7805 | 9044 | 3, 3 | 1.159 | yes |
| nytimes-256-angular | S3-B | 32 | 40 | 4552 | 5363 | 3, 3 | 1.178 | yes |
| nytimes-256-angular | S3-B | 32 | 80 | 2591 | 3027 | 3, 3 | 1.168 | yes |
| nytimes-256-angular | S3-B | 32 | 120 | 1780 | 2114 | 3, 3 | 1.188 | yes |
| nytimes-256-angular | S3-B | 32 | 200 | 1124 | 1340 | 3, 3 | 1.192 | yes |
| nytimes-256-angular | S3-B | 32 | 400 | 580 | 695 | 3, 3 | 1.199 | yes |
| nytimes-256-angular | S3-B | 32 | 600 | 395 | 473 | 3, 3 | 1.196 | yes |
| nytimes-256-angular | S3-B | 32 | 800 | 303 | 359 | 3, 3 | 1.185 | yes |
| yandex-200-cosine | S3-B | 16 | 10 | 22896 | 24126 | 3, 3 | 1.054 | yes |
| yandex-200-cosine | S3-B | 16 | 20 | 14339 | 15237 | 3, 3 | 1.063 | yes |
| yandex-200-cosine | S3-B | 16 | 40 | 8703 | 9325 | 3, 3 | 1.071 | yes |
| yandex-200-cosine | S3-B | 16 | 80 | 4968 | 5454 | 3, 3 | 1.098 | yes |
| yandex-200-cosine | S3-B | 16 | 120 | 3532 | 3845 | 3, 3 | 1.089 | yes |
| yandex-200-cosine | S3-B | 16 | 200 | 2318 | 2481 | 3, 3 | 1.070 | yes |
| yandex-200-cosine | S3-B | 16 | 400 | 1258 | 1372 | 3, 3 | 1.091 | yes |
| yandex-200-cosine | S3-B | 16 | 600 | 888 | 957 | 3, 2 | 1.078 | yes |
| yandex-200-cosine | S3-B | 32 | 10 | 16388 | 17374 | 3, 3 | 1.060 | yes |
| yandex-200-cosine | S3-B | 32 | 20 | 10379 | 11249 | 3, 3 | 1.084 | yes |
| yandex-200-cosine | S3-B | 32 | 40 | 6354 | 6910 | 3, 3 | 1.087 | yes |
| yandex-200-cosine | S3-B | 32 | 80 | 3652 | 3975 | 3, 3 | 1.089 | yes |
| yandex-200-cosine | S3-B | 32 | 120 | 2587 | 2830 | 3, 3 | 1.094 | yes |
| yandex-200-cosine | S3-B | 32 | 200 | 1685 | 1838 | 3, 3 | 1.091 | yes |
| yandex-200-cosine | S3-B | 32 | 400 | 914 | 998 | 3, 3 | 1.093 | yes |

C1, B1 against B0: 51 of 51 points counted; median r 1.155 (at least 1.03: yes); 51 of 51 separated (at least two thirds: yes); median r per dataset glove-100-angular 1.158, nytimes-256-angular 1.171, yandex-200-cosine 1.087 (each at least 1.00: yes); under half of their points counted: none. Outcome: accepted.

#### C2: B2 against B1

| Dataset | Slot | M | ef | B1 QPS | B2 QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S3-A | 16 | 10 | 28381 | 29954 | 3, 3 | 1.055 | yes |
| glove-100-angular | S3-A | 16 | 20 | 17328 | 18541 | 3, 3 | 1.070 | yes |
| glove-100-angular | S3-A | 16 | 40 | 10303 | 11290 | 3, 3 | 1.096 | yes |
| glove-100-angular | S3-A | 16 | 80 | 5884 | 6734 | 3, 3 | 1.144 | yes |
| glove-100-angular | S3-A | 16 | 120 | 4188 | 4707 | 3, 3 | 1.124 | yes |
| glove-100-angular | S3-A | 16 | 200 | 2682 | 3129 | 3, 3 | 1.167 | yes |
| glove-100-angular | S3-A | 16 | 400 | 1423 | 1662 | 3, 3 | 1.168 | yes |
| glove-100-angular | S3-A | 16 | 600 | 976 | 1164 | 3, 3 | 1.192 | yes |
| glove-100-angular | S3-A | 16 | 800 | 755 | 883 | 3, 4 | 1.169 | yes |
| glove-100-angular | S3-A | 32 | 10 | 18783 | 18827 | 3, 3 | 1.002 | no |
| glove-100-angular | S3-A | 32 | 20 | 11451 | 11973 | 3, 3 | 1.046 | yes |
| glove-100-angular | S3-A | 32 | 40 | 6853 | 7349 | 3, 3 | 1.072 | yes |
| glove-100-angular | S3-A | 32 | 80 | 3853 | 4204 | 3, 3 | 1.091 | yes |
| glove-100-angular | S3-A | 32 | 120 | 2732 | 3016 | 3, 3 | 1.104 | yes |
| glove-100-angular | S3-A | 32 | 200 | 1705 | 1886 | 3, 3 | 1.107 | yes |
| glove-100-angular | S3-A | 32 | 400 | 917 | 1032 | 2, 3 | 1.125 | yes |
| glove-100-angular | S3-A | 32 | 600 | 631 | 725 | 3, 1 | not counted |  |
| glove-100-angular | S3-A | 32 | 800 | 486 | 554 | 3, 3 | 1.139 | yes |
| nytimes-256-angular | S3-B | 16 | 10 | 24319 | 25419 | 3, 3 | 1.045 | yes |
| nytimes-256-angular | S3-B | 16 | 20 | 14624 | 15503 | 3, 3 | 1.060 | yes |
| nytimes-256-angular | S3-B | 16 | 40 | 8667 | 9407 | 3, 3 | 1.085 | yes |
| nytimes-256-angular | S3-B | 16 | 80 | 4990 | 5449 | 3, 3 | 1.092 | yes |
| nytimes-256-angular | S3-B | 16 | 120 | 3545 | 3934 | 3, 3 | 1.110 | yes |
| nytimes-256-angular | S3-B | 16 | 200 | 2286 | 2543 | 3, 3 | 1.113 | yes |
| nytimes-256-angular | S3-B | 16 | 400 | 1191 | 1328 | 3, 3 | 1.115 | yes |
| nytimes-256-angular | S3-B | 16 | 600 | 810 | 905 | 2, 3 | 1.117 | yes |
| nytimes-256-angular | S3-B | 16 | 800 | 608 | 683 | 3, 3 | 1.124 | yes |
| nytimes-256-angular | S3-B | 32 | 10 | 14749 | 15132 | 3, 3 | 1.026 | yes |
| nytimes-256-angular | S3-B | 32 | 20 | 9044 | 9431 | 3, 3 | 1.043 | yes |
| nytimes-256-angular | S3-B | 32 | 40 | 5363 | 5648 | 3, 3 | 1.053 | yes |
| nytimes-256-angular | S3-B | 32 | 80 | 3027 | 3202 | 3, 3 | 1.058 | yes |
| nytimes-256-angular | S3-B | 32 | 120 | 2114 | 2277 | 3, 3 | 1.077 | yes |
| nytimes-256-angular | S3-B | 32 | 200 | 1340 | 1435 | 3, 3 | 1.071 | yes |
| nytimes-256-angular | S3-B | 32 | 400 | 695 | 755 | 3, 3 | 1.086 | yes |
| nytimes-256-angular | S3-B | 32 | 600 | 473 | 513 | 3, 3 | 1.086 | yes |
| nytimes-256-angular | S3-B | 32 | 800 | 359 | 391 | 3, 3 | 1.087 | yes |
| yandex-200-cosine | S3-B | 16 | 10 | 24126 | 24896 | 3, 3 | 1.032 | yes |
| yandex-200-cosine | S3-B | 16 | 20 | 15237 | 16191 | 3, 3 | 1.063 | yes |
| yandex-200-cosine | S3-B | 16 | 40 | 9325 | 10253 | 3, 3 | 1.100 | yes |
| yandex-200-cosine | S3-B | 16 | 80 | 5454 | 6059 | 3, 3 | 1.111 | yes |
| yandex-200-cosine | S3-B | 16 | 120 | 3845 | 4427 | 3, 3 | 1.151 | yes |
| yandex-200-cosine | S3-B | 16 | 200 | 2481 | 2900 | 3, 3 | 1.169 | yes |
| yandex-200-cosine | S3-B | 16 | 400 | 1372 | 1623 | 3, 2 | 1.182 | yes |
| yandex-200-cosine | S3-B | 16 | 600 | 957 | 1154 | 2, 3 | 1.205 | yes |
| yandex-200-cosine | S3-B | 32 | 10 | 17374 | 17949 | 3, 3 | 1.033 | yes |
| yandex-200-cosine | S3-B | 32 | 20 | 11249 | 11782 | 3, 3 | 1.047 | yes |
| yandex-200-cosine | S3-B | 32 | 40 | 6910 | 7308 | 3, 3 | 1.058 | yes |
| yandex-200-cosine | S3-B | 32 | 80 | 3975 | 4319 | 3, 3 | 1.086 | yes |
| yandex-200-cosine | S3-B | 32 | 120 | 2830 | 3148 | 3, 3 | 1.112 | yes |
| yandex-200-cosine | S3-B | 32 | 200 | 1838 | 2071 | 3, 3 | 1.127 | yes |
| yandex-200-cosine | S3-B | 32 | 400 | 998 | 1164 | 3, 3 | 1.166 | yes |

C2, B2 against B1: 50 of 51 points counted; median r 1.094 (at least 1.03: yes); 49 of 50 separated (at least two thirds: yes); median r per dataset glove-100-angular 1.107, nytimes-256-angular 1.086, yandex-200-cosine 1.111 (each at least 1.00: yes); under half of their points counted: none. Outcome: accepted.


## S4: v0.11.0 on two rented servers

One thread of v0.11.0 against hnswlib v0.9.0 and v0.4.0, by the protocol and the rules of D042. The first server has an AMD EPYC 7713 without AVX-512 and ran four sets on 2026-12-23. The second has an AMD EPYC 9655P with AVX-512 and ran two of them on 2026-12-24. The figures of one server do not compare with the other's.

v0.11.0 has assembly for AVX2 and none for AVX-512. hnswlib is compiled for the CPU it runs on. On the second server it computes the distances of sift, 128 values, with AVX-512. For the 100 values of glove it has AVX code only, since it uses AVX-512 where the number of values is a multiple of 16, or above 16 and no multiple of 4 ([source](https://github.com/nmslib/hnswlib/blob/d9b3608c83d83b46c96e25088cb1d729b29dcfe9/hnswlib/space_ip.h#L372-L379)).

### Outcome

vecindex's QPS over hnswlib's on the first server, with the range over the passes:

| Dataset | At recall 0.90 | At recall 0.95 |
|---|---|---|
| sift-128-euclidean, `Metric: L2` | 1.01 (0.96 to 1.11) | 1.06 (0.98 to 1.13) |
| glove-100-angular | void (1.04, 0.86 to 1.34) | 1.02 (1.00 to 1.08) |
| yandex-200-cosine | 1.02 (0.97 to 1.07) | 0.80 (0.70 to 0.85) |
| nytimes-256-angular | 1.61 (1.47 to 1.66) | 1.06 (0.99 to 1.09) |

On the second server, with AVX-512:

| Dataset | At recall 0.90 | At recall 0.95 |
|---|---|---|
| sift-128-euclidean, `Metric: L2` | 1.17 (1.14 to 1.27) | 1.14 (1.08 to 1.25) |
| glove-100-angular | 1.09 (0.99 to 1.16) | 1.05 (0.97 to 1.13) |

- D030's rule a, L2 at 0.95 of hnswlib or more at both recalls: met
- D030's rule b, inner product at 0.99 of v0.4.0 or more on glove: met, median r 1.008 over all 18 points
- On the first server two figures are void, both of glove at 0.90, since their ranges are wider than a quarter: the ratio to hnswlib, 0.86 to 1.34, and the one to v0.4.0 [below](#against-v040), 0.84 to 1.06.
- On the second server one figure is void for the same reason, the ratio to v0.4.0 on glove at 0.90, 0.92 to 1.16
- No other figure, no set and no run is void. Every pass returned the IDs of its untimed pass

### What the ratios mean

- The figure at a recall is the fastest measured point that reaches it, as in S1. The `ef` values lie apart, so a program that just misses the recall at one of them is judged at a slower one
- That makes the 0.80 and the 1.61. On yandex at M 32 and `ef` 80 hnswlib has recall 0.9517 and vecindex 0.9483. At that point vecindex ran at 3,438 QPS and hnswlib at 3,316, 1.04 times, but vecindex is read at `ef` 120. On nytimes at M 32 and `ef` 40 vecindex has 0.9056 and hnswlib 0.8987. At that point they ran at 4,413 and 3,872, 1.14 times, but hnswlib is read at M 16 and `ef` 120
- At the same M and `ef`, single-query passes, the median ratio over a set's points is 1.06 on sift (1.02 to 1.11 from point to point), 1.05 on glove (0.93 to 1.13), 1.06 on yandex (1.02 to 1.14) and 1.12 on nytimes (1.05 to 1.17). The recalls are within 0.015 of each other, on nytimes vecindex's are 0.002 to 0.028 higher. These medians and the two comparisons above were added after the results were seen
- On the second server the same median is 1.15 on sift (1.10 to 1.17) and 1.07 on glove (0.98 to 1.14)
- On yandex at M 32 vecindex has recall 0.9500 at `ef` 84. There it ran at 1.07 times the speed of hnswlib at `ef` 80 (0.84 to 1.46 over 24 rounds). Over an hnswlib compiled for AVX2 it was 1.01 times (0.79 to 1.65). This was measured after S4's figures were seen, on a shared virtual machine with a Xeon ([output](../bench-results/ann/avx512/runs.txt), [every pass](../bench-results/ann/avx512/passes.tsv))

### Against v0.4.0

On the first server:

| Dataset | At recall 0.90 | At recall 0.95 | At the same M and `ef`, median (points) |
|---|---|---|---|
| glove-100-angular | void (0.95, 0.84 to 1.06) | 1.00 (0.97 to 1.09) | 1.008 (0.89 to 1.05) |
| yandex-200-cosine | 1.04 (0.96 to 1.07) | 1.05 (0.894 to 1.117) | 1.007 (0.96 to 1.05) |
| nytimes-256-angular | 1.37 (1.27 to 1.43) | 0.92 (0.82 to 0.95) | 0.933 (0.88 to 0.97) |

- glove and yandex run at the speed of v0.4.0
- On nytimes, where a seventh of the rows are copies, v0.11.0 is slower at every one of the 18 points, by 7% in the median, and finds more at each: 0.002 to 0.023 more recall. Copies no longer fill places of `ef`, so a search goes through more different rows (D036)
- At equal recall it is ahead at 0.90 and behind at 0.95. By D042 this counts as slower than v0.4.0 at 0.95, by 8%
- On the second server, which ran no set with copies, glove is level again: void at 0.90 (1.00, 0.92 to 1.16), 0.99 at 0.95 (0.90 to 1.07) and 1.008 at the same settings (0.93 to 1.15)

### Slowest searches

p99 of a search over hnswlib's at the same M and `ef`, single-query passes, median over the points of a set (lowest to highest point):

| Dataset | p50 | p99 |
|---|---|---|
| First server | | |
| sift-128-euclidean | 0.89 | 1.68 (1.54 to 1.79) |
| glove-100-angular | 0.91 | 1.32 (1.01 to 1.71) |
| yandex-200-cosine | 0.88 | 1.80 (1.62 to 2.16) |
| nytimes-256-angular | 0.88 | 0.99 (0.88 to 1.10) |
| Second server | | |
| sift-128-euclidean | 0.86 | 0.90 (0.88 to 0.93) |
| glove-100-angular | 0.93 | 0.98 (0.93 to 1.07) |

The median search is faster than hnswlib's. On the first server the slowest hundredth begins at up to 2.2 times hnswlib's time, on the second at about the same time. On glove at M 16 and `ef` 200, p99 is 1,041 µs against 607 on the first.

The cause is not found. A test of one suspect, Linux's automatic NUMA balancing, on the second server was inconclusive, and whether the first had it on is not recorded (D043, [record](../bench-results/ann/p99/numa)).

What the records of the first server and one check exclude:

- A garbage collection: none ended in any of the 465 Go passes
- A change since v0.4.0: on glove and yandex its p99 is as high, 1.34 and 1.86 of hnswlib's by the median. On glove at M 16 and `ef` 200 it is 800 µs. It did not run on sift
- The graph and the queries: on the laptop v0.4.0 had p99 at 1.75 times p50 on yandex at M 16 and `ef` 200 and hnswlib at 1.69 (S3). Here, with the same graphs, it is 3.38 and 1.60
- The rows on the Go heap alone: on a virtual machine with a Xeon, with this run's graph of sift, p99 over p50 is alike with the rows on the heap, with the rows mapped and in hnswlib, 1.76, 1.98 and 1.71 at `ef` 40 ([record](../bench-results/ann/p99))

### How the servers ran

The machines, the slots with their valid passes and sentinels, the invalid passes, and hnswlib's batch passes beside its single queries are in [bench-results/ann/s4](../bench-results/ann/s4/README.md), with the records.

### Every point on the first server

vecindex-BL is v0.11.0, vecindex-B2 v0.4.0. On sift vecindex-BL searches by L2, which v0.4.0 does not have, so the last table has no figure of it there.

![Recall@10 against QPS on sift-128-euclidean](../bench-results/ann/s4/avx2/all/sift-128-euclidean.svg)

![Recall@10 against QPS on glove-100-angular](../bench-results/ann/s4/avx2/all/glove-100-angular.svg)

![Recall@10 against QPS on yandex-200-cosine](../bench-results/ann/s4/avx2/all/yandex-200-cosine.svg)

![Recall@10 against QPS on nytimes-256-angular](../bench-results/ann/s4/avx2/all/nytimes-256-angular.svg)

#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 400 | 0.9328 | 1221 | 1087 to 1263 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 16 | 600 | 0.9522 | 852 | 836 to 865 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 120 | 0.9100 | 1949 | 1599 to 2199 | 0.0 | 0.0 | 5 |
| hnswlib | batch | 32 | 400 | 0.9738 | 717 | 659 to 736 | 0.0 | 0.0 | 4 |
| hnswlib | single | 16 | 10 | 0.4937 | 20687 | 18989 to 22706 | 45.8 | 86.0 | 4 |
| hnswlib | single | 16 | 20 | 0.6227 | 13384 | 12818 to 14033 | 71.0 | 131.3 | 4 |
| hnswlib | single | 16 | 40 | 0.7293 | 8151 | 7866 to 8488 | 117.9 | 210.3 | 4 |
| hnswlib | single | 16 | 80 | 0.8109 | 4830 | 4731 to 5014 | 203.1 | 330.6 | 4 |
| hnswlib | single | 16 | 120 | 0.8492 | 3456 | 3319 to 3603 | 288.1 | 432.3 | 7 |
| hnswlib | single | 16 | 200 | 0.8890 | 2289 | 2113 to 2336 | 440.0 | 607.3 | 5 |
| hnswlib | single | 16 | 400 | 0.9328 | 1214 | 1195 to 1232 | 832.9 | 1112.5 | 4 |
| hnswlib | single | 16 | 600 | 0.9522 | 812 | 750 to 847 | 1255.7 | 1618.7 | 4 |
| hnswlib | single | 16 | 800 | 0.9632 | 619 | 614 to 644 | 1646.7 | 2086.4 | 3 |
| hnswlib | single | 32 | 10 | 0.5998 | 13481 | 12882 to 13550 | 70.8 | 130.9 | 3 |
| hnswlib | single | 32 | 20 | 0.7158 | 8780 | 8134 to 8897 | 109.2 | 202.9 | 3 |
| hnswlib | single | 32 | 40 | 0.8067 | 5271 | 5238 to 5335 | 184.7 | 322.7 | 4 |
| hnswlib | single | 32 | 80 | 0.8767 | 2970 | 2784 to 3073 | 334.3 | 537.1 | 6 |
| hnswlib | single | 32 | 120 | 0.9100 | 2035 | 1670 to 2234 | 497.1 | 747.2 | 5 |
| hnswlib | single | 32 | 200 | 0.9424 | 1329 | 1126 to 1419 | 767.7 | 1049.0 | 6 |
| hnswlib | single | 32 | 400 | 0.9738 | 713 | 588 to 739 | 1440.4 | 1902.7 | 5 |
| hnswlib | single | 32 | 600 | 0.9849 | 485 | 460 to 503 | 2096.1 | 2808.6 | 5 |
| hnswlib | single | 32 | 800 | 0.9908 | 365 | 348 to 379 | 2823.6 | 3672.5 | 6 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 21190 | 19778 to 22905 | 42.4 | 125.3 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 13618 | 12937 to 13963 | 65.9 | 203.5 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 8501 | 8027 to 8780 | 107.8 | 309.3 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 4739 | 4448 to 5087 | 198.8 | 504.4 | 4 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 3449 | 3337 to 3592 | 276.5 | 650.3 | 6 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 2393 | 2084 to 2447 | 406.2 | 800.4 | 4 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1288 | 1170 to 1292 | 761.2 | 1509.3 | 3 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 866 | 827 to 887 | 1131.5 | 2205.9 | 3 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 658 | 638 to 697 | 1484.3 | 2996.6 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 14678 | 13622 to 15062 | 62.1 | 165.3 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 8952 | 8778 to 9271 | 101.7 | 289.6 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 5361 | 5236 to 5535 | 174.5 | 410.3 | 4 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 3129 | 3043 to 3210 | 302.7 | 603.2 | 4 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 2238 | 2119 to 2285 | 433.9 | 820.3 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 1412 | 1408 to 1417 | 695.8 | 1345.5 | 2 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 779 | 750 to 802 | 1264.5 | 2375.5 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 540 | 534 to 567 | 1853.6 | 3012.8 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 414 | 389 to 428 | 2430.2 | 3827.8 | 5 |
| vecindex-BL | single | 16 | 10 | 0.4950 | 22354 | 22247 to 24684 | 39.9 | 123.2 | 3 |
| vecindex-BL | single | 16 | 20 | 0.6238 | 13759 | 12904 to 14290 | 65.7 | 187.5 | 4 |
| vecindex-BL | single | 16 | 40 | 0.7293 | 8077 | 7748 to 9244 | 113.0 | 327.5 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8109 | 4906 | 4684 to 5000 | 191.2 | 483.0 | 3 |
| vecindex-BL | single | 16 | 120 | 0.8487 | 3373 | 3111 to 3479 | 283.2 | 651.6 | 3 |
| vecindex-BL | single | 16 | 200 | 0.8886 | 2137 | 2122 to 2459 | 450.5 | 1040.6 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9326 | 1337 | 1189 to 1352 | 737.4 | 1337.3 | 3 |
| vecindex-BL | single | 16 | 600 | 0.9522 | 870 | 864 to 903 | 1122.1 | 2147.2 | 3 |
| vecindex-BL | single | 16 | 800 | 0.9628 | 668 | 647 to 681 | 1480.1 | 2759.7 | 3 |
| vecindex-BL | single | 32 | 10 | 0.5990 | 14168 | 13760 to 14664 | 64.6 | 160.8 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7152 | 9195 | 8946 to 9340 | 99.8 | 235.9 | 3 |
| vecindex-BL | single | 32 | 40 | 0.8073 | 5546 | 5419 to 5555 | 170.4 | 363.6 | 3 |
| vecindex-BL | single | 32 | 80 | 0.8776 | 3092 | 3026 to 3194 | 310.8 | 714.6 | 3 |
| vecindex-BL | single | 32 | 120 | 0.9107 | 2124 | 1920 to 2243 | 453.2 | 1094.1 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9430 | 1452 | 1327 to 1471 | 682.2 | 1126.5 | 5 |
| vecindex-BL | single | 32 | 400 | 0.9738 | 782 | 754 to 800 | 1260.4 | 2338.8 | 3 |
| vecindex-BL | single | 32 | 600 | 0.9849 | 547 | 546 to 557 | 1795.0 | 2972.1 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9907 | 408 | 388 to 420 | 2464.8 | 3723.7 | 3 |

#### nytimes-256-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 120 | 0.9123 | 2735 | 2720 to 2842 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 16 | 400 | 0.9540 | 933 | 878 to 953 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 80 | 0.9300 | 2148 | 2076 to 2188 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 200 | 0.9614 | 942 | 840 to 976 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.6221 | 16715 | 16011 to 17053 | 56.7 | 108.4 | 4 |
| hnswlib | single | 16 | 20 | 0.7513 | 10064 | 9946 to 10913 | 94.1 | 177.9 | 3 |
| hnswlib | single | 16 | 40 | 0.8389 | 6199 | 5934 to 6698 | 153.7 | 286.5 | 4 |
| hnswlib | single | 16 | 80 | 0.8898 | 3923 | 3503 to 3949 | 249.0 | 421.9 | 5 |
| hnswlib | single | 16 | 120 | 0.9123 | 2647 | 2505 to 2862 | 374.5 | 592.1 | 4 |
| hnswlib | single | 16 | 200 | 0.9312 | 1761 | 1733 to 1794 | 572.1 | 833.0 | 3 |
| hnswlib | single | 16 | 400 | 0.9540 | 986 | 969 to 992 | 1047.0 | 1322.8 | 3 |
| hnswlib | single | 16 | 600 | 0.9656 | 632 | 602 to 671 | 1649.3 | 2003.5 | 4 |
| hnswlib | single | 16 | 800 | 0.9731 | 482 | 384 to 507 | 2167.3 | 2583.0 | 4 |
| hnswlib | single | 32 | 10 | 0.7704 | 9844 | 9417 to 10156 | 96.3 | 184.5 | 3 |
| hnswlib | single | 32 | 20 | 0.8508 | 6510 | 6214 to 6972 | 146.6 | 277.4 | 4 |
| hnswlib | single | 32 | 40 | 0.8987 | 3872 | 3756 to 4065 | 252.0 | 441.3 | 4 |
| hnswlib | single | 32 | 80 | 0.9300 | 2122 | 2084 to 2278 | 472.9 | 722.3 | 3 |
| hnswlib | single | 32 | 120 | 0.9443 | 1542 | 1515 to 1592 | 661.6 | 921.0 | 3 |
| hnswlib | single | 32 | 200 | 0.9614 | 963 | 937 to 993 | 1077.3 | 1446.5 | 3 |
| hnswlib | single | 32 | 400 | 0.9791 | 520 | 513 to 532 | 2017.8 | 2460.6 | 4 |
| hnswlib | single | 32 | 600 | 0.9873 | 350 | 308 to 358 | 3010.8 | 3610.9 | 5 |
| hnswlib | single | 32 | 800 | 0.9916 | 271 | 259 to 275 | 3879.1 | 4679.0 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.6272 | 19870 | 19102 to 20681 | 46.3 | 113.7 | 4 |
| vecindex-B2 | single | 16 | 20 | 0.7514 | 12173 | 11810 to 12929 | 76.1 | 169.0 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8380 | 7871 | 7129 to 7882 | 118.7 | 257.7 | 3 |
| vecindex-B2 | single | 16 | 80 | 0.8899 | 4595 | 4199 to 4651 | 207.7 | 394.8 | 4 |
| vecindex-B2 | single | 16 | 120 | 0.9099 | 3222 | 3171 to 3303 | 300.1 | 562.2 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9295 | 1993 | 1963 to 2103 | 492.7 | 928.2 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9521 | 1124 | 1062 to 1140 | 907.0 | 1257.1 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9635 | 734 | 702 to 752 | 1392.2 | 2031.2 | 4 |
| vecindex-B2 | single | 16 | 800 | 0.9714 | 577 | 544 to 581 | 1780.7 | 2395.6 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.7653 | 12030 | 11808 to 13237 | 76.9 | 171.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.8478 | 7686 | 7466 to 8122 | 121.2 | 262.4 | 4 |
| vecindex-B2 | single | 32 | 40 | 0.8967 | 4536 | 4474 to 4577 | 210.1 | 423.8 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.9295 | 2654 | 2555 to 2745 | 372.1 | 639.8 | 4 |
| vecindex-B2 | single | 32 | 120 | 0.9440 | 1863 | 1800 to 1911 | 533.4 | 908.5 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9608 | 1140 | 1111 to 1202 | 895.6 | 1302.1 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9783 | 631 | 615 to 633 | 1650.6 | 2296.0 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9867 | 416 | 407 to 422 | 2528.6 | 3163.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9912 | 322 | 312 to 326 | 3255.4 | 4084.1 | 3 |
| vecindex-BL | single | 16 | 10 | 0.6505 | 18881 | 18654 to 19334 | 48.7 | 115.9 | 3 |
| vecindex-BL | single | 16 | 20 | 0.7665 | 11419 | 10731 to 11903 | 80.7 | 178.5 | 3 |
| vecindex-BL | single | 16 | 40 | 0.8472 | 7254 | 6682 to 7307 | 128.7 | 273.4 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8964 | 4297 | 4294 to 4376 | 222.5 | 433.3 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9151 | 2958 | 2871 to 3040 | 329.7 | 588.6 | 3 |
| vecindex-BL | single | 16 | 200 | 0.9340 | 1909 | 1899 to 1953 | 519.9 | 905.0 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9562 | 1045 | 983 to 1056 | 979.5 | 1366.0 | 3 |
| vecindex-BL | single | 16 | 600 | 0.9683 | 705 | 659 to 706 | 1450.3 | 2204.1 | 3 |
| vecindex-BL | single | 16 | 800 | 0.9764 | 507 | 431 to 546 | 2049.4 | 2566.1 | 3 |
| vecindex-BL | single | 32 | 10 | 0.7838 | 11127 | 9057 to 12066 | 83.0 | 182.8 | 3 |
| vecindex-BL | single | 32 | 20 | 0.8586 | 7414 | 6918 to 7564 | 125.7 | 269.1 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9056 | 4413 | 4191 to 4523 | 218.8 | 413.1 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9344 | 2492 | 2376 to 2559 | 401.3 | 635.0 | 4 |
| vecindex-BL | single | 32 | 120 | 0.9488 | 1709 | 1664 to 1794 | 592.0 | 889.6 | 4 |
| vecindex-BL | single | 32 | 200 | 0.9644 | 1040 | 1019 to 1111 | 978.2 | 1579.1 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9817 | 576 | 554 to 595 | 1804.5 | 2488.6 | 4 |
| vecindex-BL | single | 32 | 600 | 0.9892 | 392 | 391 to 393 | 2668.2 | 3516.8 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9932 | 298 | 290 to 303 | 3521.8 | 4373.2 | 3 |

#### sift-128-euclidean

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 40 | 0.9308 | 10023 | 9302 to 10167 | 0.0 | 0.0 | 6 |
| hnswlib | batch | 16 | 80 | 0.9773 | 5514 | 5431 to 5729 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 20 | 0.9046 | 11272 | 10623 to 11805 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 40 | 0.9679 | 6604 | 5941 to 7000 | 0.0 | 0.0 | 4 |
| hnswlib | single | 16 | 10 | 0.7133 | 22824 | 21796 to 25742 | 42.7 | 71.9 | 4 |
| hnswlib | single | 16 | 20 | 0.8438 | 15479 | 14417 to 16701 | 63.2 | 99.4 | 7 |
| hnswlib | single | 16 | 40 | 0.9308 | 9671 | 8703 to 9866 | 103.6 | 151.1 | 6 |
| hnswlib | single | 16 | 80 | 0.9773 | 5468 | 5357 to 5535 | 185.6 | 246.1 | 4 |
| hnswlib | single | 16 | 120 | 0.9898 | 3822 | 3670 to 4027 | 268.5 | 353.5 | 5 |
| hnswlib | single | 16 | 200 | 0.9969 | 2523 | 2481 to 2562 | 406.8 | 533.7 | 3 |
| hnswlib | single | 32 | 10 | 0.7946 | 16584 | 16118 to 16904 | 59.5 | 102.0 | 4 |
| hnswlib | single | 32 | 20 | 0.9046 | 10866 | 10795 to 11201 | 92.5 | 141.5 | 4 |
| hnswlib | single | 32 | 40 | 0.9679 | 6509 | 6153 to 6875 | 156.5 | 230.4 | 4 |
| hnswlib | single | 32 | 80 | 0.9923 | 3837 | 3294 to 3929 | 269.4 | 385.6 | 4 |
| vecindex-BL | single | 16 | 10 | 0.7154 | 25077 | 22862 to 26864 | 36.2 | 116.4 | 3 |
| vecindex-BL | single | 16 | 20 | 0.8443 | 15819 | 15775 to 15862 | 58.4 | 178.4 | 2 |
| vecindex-BL | single | 16 | 40 | 0.9323 | 10143 | 9467 to 10453 | 93.6 | 268.4 | 3 |
| vecindex-BL | single | 16 | 80 | 0.9781 | 5828 | 5771 to 6020 | 166.0 | 429.1 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9901 | 4112 | 3924 to 4164 | 238.9 | 545.6 | 3 |
| vecindex-BL | single | 32 | 10 | 0.7963 | 18341 | 16629 to 18343 | 51.0 | 157.2 | 3 |
| vecindex-BL | single | 32 | 20 | 0.9072 | 11377 | 11282 to 11785 | 83.9 | 232.0 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9691 | 6917 | 6744 to 6954 | 140.1 | 387.3 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9926 | 3944 | 3930 to 3984 | 247.8 | 669.3 | 3 |

#### yandex-200-cosine

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 80 | 0.9194 | 4812 | 4584 to 4945 | 0.0 | 0.0 | 5 |
| hnswlib | batch | 16 | 200 | 0.9691 | 2202 | 1971 to 2211 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 80 | 0.9517 | 3283 | 3135 to 3373 | 0.0 | 0.0 | 5 |
| hnswlib | single | 16 | 10 | 0.5804 | 19300 | 18589 to 20006 | 49.4 | 88.1 | 4 |
| hnswlib | single | 16 | 20 | 0.7268 | 12714 | 12614 to 13292 | 75.0 | 135.5 | 3 |
| hnswlib | single | 16 | 40 | 0.8450 | 7738 | 7698 to 8216 | 124.5 | 216.9 | 3 |
| hnswlib | single | 16 | 80 | 0.9194 | 4696 | 4557 to 4781 | 208.1 | 357.1 | 5 |
| hnswlib | single | 16 | 120 | 0.9424 | 3439 | 3380 to 3647 | 285.6 | 479.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9691 | 2245 | 2210 to 2248 | 441.2 | 705.5 | 3 |
| hnswlib | single | 16 | 400 | 0.9865 | 1202 | 1096 to 1231 | 831.5 | 1175.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9928 | 855 | 825 to 874 | 1168.9 | 1615.6 | 3 |
| hnswlib | single | 32 | 10 | 0.6736 | 13199 | 13011 to 13350 | 72.0 | 140.5 | 3 |
| hnswlib | single | 32 | 20 | 0.8017 | 8814 | 8437 to 8971 | 109.2 | 199.7 | 3 |
| hnswlib | single | 32 | 40 | 0.8932 | 5413 | 5298 to 5851 | 180.8 | 315.9 | 4 |
| hnswlib | single | 32 | 80 | 0.9517 | 3316 | 3168 to 3460 | 297.5 | 489.8 | 5 |
| hnswlib | single | 32 | 120 | 0.9712 | 2362 | 2283 to 2432 | 417.6 | 655.8 | 4 |
| hnswlib | single | 32 | 200 | 0.9860 | 1541 | 1520 to 1595 | 642.0 | 986.7 | 3 |
| hnswlib | single | 32 | 400 | 0.9945 | 833 | 810 to 841 | 1193.1 | 1802.7 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.5748 | 21083 | 20378 to 21993 | 41.8 | 152.3 | 4 |
| vecindex-B2 | single | 16 | 20 | 0.7185 | 12394 | 12052 to 13254 | 71.1 | 249.8 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.8384 | 8041 | 7180 to 8634 | 110.8 | 368.7 | 4 |
| vecindex-B2 | single | 16 | 80 | 0.9205 | 4600 | 4546 to 4795 | 195.4 | 675.8 | 5 |
| vecindex-B2 | single | 16 | 120 | 0.9447 | 3611 | 3552 to 3791 | 253.9 | 845.8 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.9688 | 2308 | 2226 to 2360 | 394.8 | 1334.4 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9888 | 1296 | 1266 to 1342 | 709.3 | 2358.8 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9942 | 932 | 876 to 954 | 993.3 | 3391.8 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.6589 | 14443 | 14359 to 14737 | 61.3 | 232.0 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7956 | 9173 | 8880 to 9321 | 97.0 | 360.4 | 3 |
| vecindex-B2 | single | 32 | 40 | 0.8906 | 5808 | 5625 to 5909 | 159.0 | 573.7 | 4 |
| vecindex-B2 | single | 32 | 80 | 0.9483 | 3529 | 3369 to 3592 | 259.7 | 919.5 | 3 |
| vecindex-B2 | single | 32 | 120 | 0.9663 | 2546 | 2412 to 2692 | 360.5 | 1308.9 | 4 |
| vecindex-B2 | single | 32 | 200 | 0.9831 | 1703 | 1657 to 1720 | 545.0 | 1832.6 | 3 |
| vecindex-B2 | single | 32 | 400 | 0.9934 | 940 | 892 to 968 | 983.7 | 3499.7 | 3 |
| vecindex-BL | single | 16 | 10 | 0.5748 | 21795 | 20261 to 22489 | 40.4 | 146.8 | 3 |
| vecindex-BL | single | 16 | 20 | 0.7185 | 12972 | 12509 to 13941 | 67.9 | 244.8 | 3 |
| vecindex-BL | single | 16 | 40 | 0.8384 | 8079 | 7921 to 8117 | 109.2 | 388.9 | 3 |
| vecindex-BL | single | 16 | 80 | 0.9205 | 4795 | 4624 to 4860 | 187.4 | 638.6 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9447 | 3636 | 3578 to 3800 | 251.5 | 834.1 | 3 |
| vecindex-BL | single | 16 | 200 | 0.9688 | 2336 | 2336 to 2379 | 391.6 | 1310.4 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9888 | 1253 | 1158 to 1296 | 734.5 | 2509.7 | 4 |
| vecindex-BL | single | 16 | 600 | 0.9942 | 922 | 852 to 956 | 1001.1 | 3491.7 | 3 |
| vecindex-BL | single | 32 | 10 | 0.6589 | 15054 | 14675 to 15229 | 58.4 | 227.5 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7956 | 9599 | 9458 to 9627 | 93.1 | 356.0 | 3 |
| vecindex-BL | single | 32 | 40 | 0.8906 | 5801 | 5709 to 6113 | 155.4 | 567.2 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9483 | 3438 | 3228 to 3604 | 265.5 | 957.8 | 5 |
| vecindex-BL | single | 32 | 120 | 0.9663 | 2669 | 2407 to 2694 | 345.6 | 1239.0 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9831 | 1632 | 1572 to 1712 | 562.0 | 1938.2 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9934 | 919 | 884 to 961 | 1022.9 | 3028.9 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 2035 (single, M 32, ef 120) | 852 (batch, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 2238 (single, M 32, ef 120) | 866 (single, M 16, ef 600) |
| glove-100-angular | vecindex-BL | 2124 (single, M 32, ef 120) | 870 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 1.10 (0.95 to 1.37) | 1.02 (0.96 to 1.06) |
| glove-100-angular | vecindex-BL / hnswlib | 1.04 (0.86 to 1.34) | 1.02 (1.00 to 1.08) |
| nytimes-256-angular | hnswlib | 2735 (batch, M 16, ef 120) | 986 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 | 3222 (single, M 16, ef 120) | 1140 (single, M 32, ef 200) |
| nytimes-256-angular | vecindex-BL | 4413 (single, M 32, ef 40) | 1045 (single, M 16, ef 400) |
| nytimes-256-angular | vecindex-B2 / hnswlib | 1.18 (1.12 to 1.21) | 1.16 (1.12 to 1.24) |
| nytimes-256-angular | vecindex-BL / hnswlib | 1.61 (1.47 to 1.66) | 1.06 (0.99 to 1.09) |
| sift-128-euclidean | hnswlib | 11272 (batch, M 32, ef 20) | 6509 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL | 11377 (single, M 32, ef 20) | 6917 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL / hnswlib | 1.01 (0.96 to 1.11) | 1.06 (0.98 to 1.13) |
| yandex-200-cosine | hnswlib | 4696 (single, M 16, ef 80) | 3316 (single, M 32, ef 80) |
| yandex-200-cosine | vecindex-B2 | 4600 (single, M 16, ef 80) | 2546 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-BL | 4795 (single, M 16, ef 80) | 2669 (single, M 32, ef 120) |
| yandex-200-cosine | vecindex-B2 / hnswlib | 0.98 (0.95 to 1.05) | 0.77 (0.70 to 0.85) |
| yandex-200-cosine | vecindex-BL / hnswlib | 1.02 (0.97 to 1.07) | 0.80 (0.70 to 0.85) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | fe7d5e5d9bfd69bb7d287e4b942c6149d42cb171b3c1704bbe754cbda4bb031a |
| BL | 8fc27829760bacdaaf9d371bf3a8c683752b792a | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | 41dd0ec566b7e85962e633f83e0f22e8b09f9354bec0586499271f41be9080cf |

#### C1: BL against B2

| Dataset | Slot | M | ef | B2 QPS | BL QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S4-glove | 16 | 10 | 21190 | 22354 | 3, 3 | 1.055 | no |
| glove-100-angular | S4-glove | 16 | 20 | 13618 | 13759 | 3, 4 | 1.010 | no |
| glove-100-angular | S4-glove | 16 | 40 | 8501 | 8077 | 3, 3 | 0.950 | no |
| glove-100-angular | S4-glove | 16 | 80 | 4739 | 4906 | 4, 3 | 1.035 | no |
| glove-100-angular | S4-glove | 16 | 120 | 3449 | 3373 | 6, 3 | 0.978 | no |
| glove-100-angular | S4-glove | 16 | 200 | 2393 | 2137 | 4, 3 | 0.893 | no |
| glove-100-angular | S4-glove | 16 | 400 | 1288 | 1337 | 3, 3 | 1.039 | no |
| glove-100-angular | S4-glove | 16 | 600 | 866 | 870 | 3, 3 | 1.004 | no |
| glove-100-angular | S4-glove | 16 | 800 | 658 | 668 | 3, 3 | 1.015 | no |
| glove-100-angular | S4-glove | 32 | 10 | 14678 | 14168 | 3, 3 | 0.965 | no |
| glove-100-angular | S4-glove | 32 | 20 | 8952 | 9195 | 3, 3 | 1.027 | no |
| glove-100-angular | S4-glove | 32 | 40 | 5361 | 5546 | 4, 3 | 1.035 | no |
| glove-100-angular | S4-glove | 32 | 80 | 3129 | 3092 | 4, 3 | 0.988 | no |
| glove-100-angular | S4-glove | 32 | 120 | 2238 | 2124 | 4, 3 | 0.949 | no |
| glove-100-angular | S4-glove | 32 | 200 | 1412 | 1452 | 2, 5 | 1.028 | no |
| glove-100-angular | S4-glove | 32 | 400 | 779 | 782 | 3, 3 | 1.005 | no |
| glove-100-angular | S4-glove | 32 | 600 | 540 | 547 | 3, 3 | 1.014 | no |
| glove-100-angular | S4-glove | 32 | 800 | 414 | 408 | 5, 3 | 0.986 | no |
| nytimes-256-angular | S4-nytimes | 16 | 10 | 19870 | 18881 | 4, 3 | 0.950 | no |
| nytimes-256-angular | S4-nytimes | 16 | 20 | 12173 | 11419 | 3, 3 | 0.938 | no |
| nytimes-256-angular | S4-nytimes | 16 | 40 | 7871 | 7254 | 3, 3 | 0.922 | no |
| nytimes-256-angular | S4-nytimes | 16 | 80 | 4595 | 4297 | 4, 3 | 0.935 | no |
| nytimes-256-angular | S4-nytimes | 16 | 120 | 3222 | 2958 | 3, 3 | 0.918 | no |
| nytimes-256-angular | S4-nytimes | 16 | 200 | 1993 | 1909 | 3, 3 | 0.958 | no |
| nytimes-256-angular | S4-nytimes | 16 | 400 | 1124 | 1045 | 4, 3 | 0.930 | no |
| nytimes-256-angular | S4-nytimes | 16 | 600 | 734 | 705 | 4, 3 | 0.960 | no |
| nytimes-256-angular | S4-nytimes | 16 | 800 | 577 | 507 | 3, 3 | 0.878 | no |
| nytimes-256-angular | S4-nytimes | 32 | 10 | 12030 | 11127 | 3, 3 | 0.925 | no |
| nytimes-256-angular | S4-nytimes | 32 | 20 | 7686 | 7414 | 4, 3 | 0.965 | no |
| nytimes-256-angular | S4-nytimes | 32 | 40 | 4536 | 4413 | 3, 3 | 0.973 | no |
| nytimes-256-angular | S4-nytimes | 32 | 80 | 2654 | 2492 | 4, 4 | 0.939 | no |
| nytimes-256-angular | S4-nytimes | 32 | 120 | 1863 | 1709 | 4, 4 | 0.918 | no |
| nytimes-256-angular | S4-nytimes | 32 | 200 | 1140 | 1040 | 3, 3 | 0.913 | no |
| nytimes-256-angular | S4-nytimes | 32 | 400 | 631 | 576 | 3, 4 | 0.913 | no |
| nytimes-256-angular | S4-nytimes | 32 | 600 | 416 | 392 | 3, 3 | 0.943 | no |
| nytimes-256-angular | S4-nytimes | 32 | 800 | 322 | 298 | 3, 3 | 0.926 | no |
| sift-128-euclidean | S4-sift | 16 | 10 | none | 25077 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 15819 | 0, 2 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 10143 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 5828 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 4112 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 18341 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 11377 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 6917 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 3944 | 0, 3 | not counted |  |
| yandex-200-cosine | S4-yandex | 16 | 10 | 21083 | 21795 | 4, 3 | 1.034 | no |
| yandex-200-cosine | S4-yandex | 16 | 20 | 12394 | 12972 | 3, 3 | 1.047 | no |
| yandex-200-cosine | S4-yandex | 16 | 40 | 8041 | 8079 | 4, 3 | 1.005 | no |
| yandex-200-cosine | S4-yandex | 16 | 80 | 4600 | 4795 | 5, 3 | 1.042 | no |
| yandex-200-cosine | S4-yandex | 16 | 120 | 3611 | 3636 | 3, 3 | 1.007 | no |
| yandex-200-cosine | S4-yandex | 16 | 200 | 2308 | 2336 | 3, 3 | 1.012 | no |
| yandex-200-cosine | S4-yandex | 16 | 400 | 1296 | 1253 | 4, 4 | 0.966 | no |
| yandex-200-cosine | S4-yandex | 16 | 600 | 932 | 922 | 3, 3 | 0.989 | no |
| yandex-200-cosine | S4-yandex | 32 | 10 | 14443 | 15054 | 3, 3 | 1.042 | no |
| yandex-200-cosine | S4-yandex | 32 | 20 | 9173 | 9599 | 3, 3 | 1.046 | yes |
| yandex-200-cosine | S4-yandex | 32 | 40 | 5808 | 5801 | 4, 3 | 0.999 | no |
| yandex-200-cosine | S4-yandex | 32 | 80 | 3529 | 3438 | 3, 5 | 0.974 | no |
| yandex-200-cosine | S4-yandex | 32 | 120 | 2546 | 2669 | 4, 3 | 1.049 | no |
| yandex-200-cosine | S4-yandex | 32 | 200 | 1703 | 1632 | 3, 3 | 0.958 | no |
| yandex-200-cosine | S4-yandex | 32 | 400 | 940 | 919 | 3, 3 | 0.977 | no |

### Every point on the second server

![Recall@10 against QPS on sift-128-euclidean with AVX-512](../bench-results/ann/s4/avx512/all/sift-128-euclidean.svg)

![Recall@10 against QPS on glove-100-angular with AVX-512](../bench-results/ann/s4/avx512/all/glove-100-angular.svg)

#### glove-100-angular

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 400 | 0.9328 | 1726 | 1633 to 1747 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 16 | 600 | 0.9522 | 1140 | 1130 to 1170 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 120 | 0.9100 | 3074 | 2929 to 3127 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 400 | 0.9738 | 1005 | 991 to 1029 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.4937 | 33395 | 30795 to 33685 | 28.5 | 51.5 | 3 |
| hnswlib | single | 16 | 20 | 0.6227 | 20572 | 17756 to 20774 | 46.1 | 86.0 | 4 |
| hnswlib | single | 16 | 40 | 0.7293 | 12228 | 12066 to 12337 | 78.9 | 134.6 | 3 |
| hnswlib | single | 16 | 80 | 0.8109 | 6985 | 6917 to 7230 | 141.0 | 222.0 | 3 |
| hnswlib | single | 16 | 120 | 0.8492 | 5128 | 4844 to 5180 | 194.2 | 290.6 | 3 |
| hnswlib | single | 16 | 200 | 0.8890 | 3217 | 3016 to 3340 | 312.7 | 430.7 | 3 |
| hnswlib | single | 16 | 400 | 0.9328 | 1687 | 1649 to 1695 | 602.6 | 762.6 | 3 |
| hnswlib | single | 16 | 600 | 0.9522 | 1170 | 1137 to 1188 | 871.4 | 1080.2 | 4 |
| hnswlib | single | 16 | 800 | 0.9632 | 866 | 822 to 879 | 1177.8 | 1456.1 | 4 |
| hnswlib | single | 32 | 10 | 0.5998 | 20186 | 19858 to 20687 | 47.3 | 86.4 | 4 |
| hnswlib | single | 32 | 20 | 0.7158 | 12678 | 11990 to 13172 | 75.8 | 137.8 | 4 |
| hnswlib | single | 32 | 40 | 0.8067 | 7745 | 7235 to 7791 | 127.1 | 206.9 | 3 |
| hnswlib | single | 32 | 80 | 0.8767 | 4420 | 4098 to 4457 | 228.2 | 345.0 | 4 |
| hnswlib | single | 32 | 120 | 0.9100 | 3005 | 2936 to 3107 | 338.0 | 472.6 | 4 |
| hnswlib | single | 32 | 200 | 0.9424 | 1883 | 1874 to 1912 | 542.7 | 710.7 | 3 |
| hnswlib | single | 32 | 400 | 0.9738 | 972 | 968 to 1017 | 1060.2 | 1337.5 | 3 |
| hnswlib | single | 32 | 600 | 0.9849 | 671 | 656 to 706 | 1533.9 | 1964.3 | 3 |
| hnswlib | single | 32 | 800 | 0.9908 | 517 | 504 to 526 | 1995.9 | 2541.2 | 3 |
| vecindex-B2 | single | 16 | 10 | 0.4950 | 33939 | 31660 to 34996 | 27.7 | 54.9 | 3 |
| vecindex-B2 | single | 16 | 20 | 0.6238 | 21663 | 21165 to 21795 | 43.9 | 82.5 | 3 |
| vecindex-B2 | single | 16 | 40 | 0.7293 | 12506 | 10223 to 13175 | 77.2 | 139.0 | 4 |
| vecindex-B2 | single | 16 | 80 | 0.8109 | 6609 | 6525 to 7512 | 149.6 | 244.3 | 3 |
| vecindex-B2 | single | 16 | 120 | 0.8487 | 5298 | 4874 to 5525 | 188.8 | 289.7 | 3 |
| vecindex-B2 | single | 16 | 200 | 0.8886 | 3454 | 3270 to 3531 | 292.4 | 413.7 | 3 |
| vecindex-B2 | single | 16 | 400 | 0.9326 | 1796 | 1683 to 1855 | 564.3 | 779.8 | 4 |
| vecindex-B2 | single | 16 | 600 | 0.9522 | 1241 | 1201 to 1280 | 818.0 | 1104.1 | 4 |
| vecindex-B2 | single | 16 | 800 | 0.9628 | 922 | 892 to 923 | 1099.0 | 1494.0 | 3 |
| vecindex-B2 | single | 32 | 10 | 0.5990 | 20831 | 19333 to 22293 | 45.7 | 89.2 | 3 |
| vecindex-B2 | single | 32 | 20 | 0.7152 | 13229 | 12045 to 13907 | 72.9 | 132.5 | 4 |
| vecindex-B2 | single | 32 | 40 | 0.8073 | 7908 | 7322 to 8188 | 124.5 | 209.4 | 3 |
| vecindex-B2 | single | 32 | 80 | 0.8776 | 4602 | 4227 to 4763 | 218.1 | 332.1 | 5 |
| vecindex-B2 | single | 32 | 120 | 0.9107 | 3274 | 2922 to 3342 | 310.3 | 447.8 | 3 |
| vecindex-B2 | single | 32 | 200 | 0.9430 | 2024 | 1941 to 2154 | 504.7 | 695.4 | 4 |
| vecindex-B2 | single | 32 | 400 | 0.9738 | 1064 | 1034 to 1102 | 963.3 | 1309.2 | 3 |
| vecindex-B2 | single | 32 | 600 | 0.9849 | 772 | 705 to 794 | 1321.6 | 1881.3 | 3 |
| vecindex-B2 | single | 32 | 800 | 0.9907 | 585 | 536 to 613 | 1749.4 | 2452.4 | 4 |
| vecindex-BL | single | 16 | 10 | 0.4950 | 33286 | 30099 to 35211 | 28.4 | 55.2 | 4 |
| vecindex-BL | single | 16 | 20 | 0.6238 | 20167 | 19479 to 21498 | 47.1 | 89.7 | 3 |
| vecindex-BL | single | 16 | 40 | 0.7293 | 13040 | 12149 to 13195 | 74.1 | 131.5 | 3 |
| vecindex-BL | single | 16 | 80 | 0.8109 | 7597 | 6967 to 7610 | 130.3 | 211.4 | 3 |
| vecindex-BL | single | 16 | 120 | 0.8487 | 5241 | 4962 to 5433 | 190.5 | 295.2 | 3 |
| vecindex-BL | single | 16 | 200 | 0.8886 | 3545 | 3050 to 3566 | 285.0 | 400.7 | 3 |
| vecindex-BL | single | 16 | 400 | 0.9326 | 1788 | 1667 to 1881 | 569.4 | 754.2 | 4 |
| vecindex-BL | single | 16 | 600 | 0.9522 | 1224 | 1147 to 1284 | 830.4 | 1132.5 | 4 |
| vecindex-BL | single | 16 | 800 | 0.9628 | 935 | 874 to 956 | 1086.5 | 1470.9 | 4 |
| vecindex-BL | single | 32 | 10 | 0.5990 | 21206 | 19901 to 22361 | 44.9 | 87.0 | 3 |
| vecindex-BL | single | 32 | 20 | 0.7152 | 12599 | 12333 to 13833 | 76.6 | 138.1 | 4 |
| vecindex-BL | single | 32 | 40 | 0.8073 | 8098 | 7413 to 8181 | 121.5 | 205.8 | 3 |
| vecindex-BL | single | 32 | 80 | 0.8776 | 4748 | 4576 to 4762 | 212.3 | 319.4 | 3 |
| vecindex-BL | single | 32 | 120 | 0.9107 | 3270 | 3068 to 3399 | 310.6 | 443.0 | 3 |
| vecindex-BL | single | 32 | 200 | 0.9430 | 2125 | 2062 to 2130 | 481.0 | 665.5 | 3 |
| vecindex-BL | single | 32 | 400 | 0.9738 | 1110 | 1093 to 1146 | 921.6 | 1259.1 | 3 |
| vecindex-BL | single | 32 | 600 | 0.9849 | 736 | 698 to 798 | 1392.4 | 1919.2 | 3 |
| vecindex-BL | single | 32 | 800 | 0.9907 | 586 | 558 to 592 | 1744.5 | 2424.5 | 4 |

#### sift-128-euclidean

| Implementation | Mode | M | ef | Recall@10 | QPS | QPS range | p50, µs | p99, µs | Passes |
|---|---|---|---|---|---|---|---|---|---|
| hnswlib | batch | 16 | 40 | 0.9308 | 13025 | 12307 to 13631 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 16 | 80 | 0.9773 | 7265 | 7209 to 7397 | 0.0 | 0.0 | 3 |
| hnswlib | batch | 32 | 20 | 0.9046 | 15618 | 15144 to 16269 | 0.0 | 0.0 | 4 |
| hnswlib | batch | 32 | 40 | 0.9679 | 9044 | 8901 to 9183 | 0.0 | 0.0 | 3 |
| hnswlib | single | 16 | 10 | 0.7133 | 33593 | 32398 to 34524 | 29.1 | 47.8 | 3 |
| hnswlib | single | 16 | 20 | 0.8438 | 21496 | 21479 to 21693 | 46.0 | 70.2 | 3 |
| hnswlib | single | 16 | 40 | 0.9308 | 12880 | 12423 to 13418 | 78.6 | 106.6 | 4 |
| hnswlib | single | 16 | 80 | 0.9773 | 7298 | 7010 to 7306 | 140.8 | 178.2 | 3 |
| hnswlib | single | 16 | 120 | 0.9898 | 5228 | 5113 to 5364 | 197.4 | 242.0 | 3 |
| hnswlib | single | 16 | 200 | 0.9969 | 3346 | 3188 to 3446 | 309.0 | 380.9 | 3 |
| hnswlib | single | 32 | 10 | 0.7946 | 23414 | 23074 to 24372 | 42.2 | 70.6 | 4 |
| hnswlib | single | 32 | 20 | 0.9046 | 15466 | 14484 to 15776 | 65.7 | 96.6 | 4 |
| hnswlib | single | 32 | 40 | 0.9679 | 9278 | 8667 to 9282 | 111.6 | 146.3 | 3 |
| hnswlib | single | 32 | 80 | 0.9923 | 5095 | 5003 to 5342 | 204.2 | 266.6 | 4 |
| vecindex-BL | single | 16 | 10 | 0.7154 | 37115 | 36138 to 39837 | 26.1 | 44.7 | 3 |
| vecindex-BL | single | 16 | 20 | 0.8443 | 24855 | 24694 to 25170 | 39.7 | 62.3 | 3 |
| vecindex-BL | single | 16 | 40 | 0.9323 | 14702 | 13171 to 15434 | 68.9 | 96.5 | 4 |
| vecindex-BL | single | 16 | 80 | 0.9781 | 8129 | 7972 to 8618 | 126.0 | 165.9 | 3 |
| vecindex-BL | single | 16 | 120 | 0.9901 | 6022 | 5765 to 6182 | 170.4 | 225.9 | 4 |
| vecindex-BL | single | 32 | 10 | 0.7963 | 26977 | 26604 to 28045 | 36.5 | 62.5 | 3 |
| vecindex-BL | single | 32 | 20 | 0.9072 | 18087 | 18029 to 18326 | 56.0 | 85.4 | 3 |
| vecindex-BL | single | 32 | 40 | 0.9691 | 10622 | 10065 to 10847 | 96.9 | 134.5 | 3 |
| vecindex-BL | single | 32 | 80 | 0.9926 | 5909 | 5813 to 6383 | 174.9 | 240.8 | 3 |

#### QPS at recall

| Dataset | Implementation | QPS at 0.90 | QPS at 0.95 |
|---|---|---|---|
| glove-100-angular | hnswlib | 3005 (single, M 32, ef 120) | 1170 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 | 3274 (single, M 32, ef 120) | 1241 (single, M 16, ef 600) |
| glove-100-angular | vecindex-BL | 3270 (single, M 32, ef 120) | 1224 (single, M 16, ef 600) |
| glove-100-angular | vecindex-B2 / hnswlib | 1.09 (0.94 to 1.14) | 1.06 (1.01 to 1.13) |
| glove-100-angular | vecindex-BL / hnswlib | 1.09 (0.99 to 1.16) | 1.05 (0.97 to 1.13) |
| sift-128-euclidean | hnswlib | 15466 (single, M 32, ef 20) | 9278 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL | 18087 (single, M 32, ef 20) | 10622 (single, M 32, ef 40) |
| sift-128-euclidean | vecindex-BL / hnswlib | 1.17 (1.14 to 1.27) | 1.14 (1.08 to 1.25) |

#### Builds

| Build | vecindex commit | bench/ commit | SHA-256 of its annbench |
|---|---|---|---|
| B2 | 8c689cca49650cd32fce8b496413411fa0e8718e | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | fe7d5e5d9bfd69bb7d287e4b942c6149d42cb171b3c1704bbe754cbda4bb031a |
| BL | 8fc27829760bacdaaf9d371bf3a8c683752b792a | 9abae61d23d64f2790d2d4f66f89b8e725fb1772+heap | 41dd0ec566b7e85962e633f83e0f22e8b09f9354bec0586499271f41be9080cf |

#### C1: BL against B2

| Dataset | Slot | M | ef | B2 QPS | BL QPS | Valid passes | r | Separated |
|---|---|---|---|---|---|---|---|---|
| glove-100-angular | S4-glove | 16 | 10 | 33939 | 33286 | 3, 4 | 0.981 | no |
| glove-100-angular | S4-glove | 16 | 20 | 21663 | 20167 | 3, 3 | 0.931 | no |
| glove-100-angular | S4-glove | 16 | 40 | 12506 | 13040 | 4, 3 | 1.043 | no |
| glove-100-angular | S4-glove | 16 | 80 | 6609 | 7597 | 3, 3 | 1.150 | no |
| glove-100-angular | S4-glove | 16 | 120 | 5298 | 5241 | 3, 3 | 0.989 | no |
| glove-100-angular | S4-glove | 16 | 200 | 3454 | 3545 | 3, 3 | 1.026 | no |
| glove-100-angular | S4-glove | 16 | 400 | 1796 | 1788 | 4, 4 | 0.995 | no |
| glove-100-angular | S4-glove | 16 | 600 | 1241 | 1224 | 4, 4 | 0.986 | no |
| glove-100-angular | S4-glove | 16 | 800 | 922 | 935 | 3, 4 | 1.014 | no |
| glove-100-angular | S4-glove | 32 | 10 | 20831 | 21206 | 3, 3 | 1.018 | no |
| glove-100-angular | S4-glove | 32 | 20 | 13229 | 12599 | 4, 4 | 0.952 | no |
| glove-100-angular | S4-glove | 32 | 40 | 7908 | 8098 | 3, 3 | 1.024 | no |
| glove-100-angular | S4-glove | 32 | 80 | 4602 | 4748 | 5, 3 | 1.032 | no |
| glove-100-angular | S4-glove | 32 | 120 | 3274 | 3270 | 3, 3 | 0.999 | no |
| glove-100-angular | S4-glove | 32 | 200 | 2024 | 2125 | 4, 3 | 1.050 | no |
| glove-100-angular | S4-glove | 32 | 400 | 1064 | 1110 | 3, 3 | 1.044 | no |
| glove-100-angular | S4-glove | 32 | 600 | 772 | 736 | 3, 3 | 0.953 | no |
| glove-100-angular | S4-glove | 32 | 800 | 585 | 586 | 4, 4 | 1.003 | no |
| sift-128-euclidean | S4-sift | 16 | 10 | none | 37115 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 20 | none | 24855 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 40 | none | 14702 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 80 | none | 8129 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 16 | 120 | none | 6022 | 0, 4 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 10 | none | 26977 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 20 | none | 18087 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 40 | none | 10622 | 0, 3 | not counted |  |
| sift-128-euclidean | S4-sift | 32 | 80 | none | 5909 | 0, 3 | not counted |  |

## One byte a value

`Config.Bytes` and `store.OpenBytes` (D075) beside float32 and FAISS 1.16.0, on one thread and in turns. Bytes take 0.26 to 0.31 of the memory of float32 from 512 values on, and 0.37 to 0.48 below. Recall and memory are of 13 sets, and seven of them were timed. On six of these bytes answer 1.46 to 2.55 times as many queries at recall 0.98. On laion-clip-512 they reach neither recall, and on ada-002-1536 not 0.98 with an `ef` of 2,560 ([recall.tsv](../bench-results/ann/bytes/release/recall.tsv)). The speed of the other six was not measured.

All but the two tables of arm64 are from one Intel Xeon at 2.3 GHz with 4 cores ([machine.txt](../bench-results/ann/bytes/release/machine.txt)), on 2026-12-27. Graphs have M 16 and `EfConstruction` 200. Eleven sets and the numbers of their rows are those of D071, unless a table says otherwise. Three more came later, since such vectors lose much:

- yi-128 of VIBE by `InnerProduct`, all 187,843 rows
- ada-002-1536 by `Cosine`, OpenAI's text-embedding-ada-002 over 114,386 entries of DBpedia. The set has no queries, so 1,000 other entries of it stand for them
- Covertype by `L2`, 100,000 rows of a table (Blackard, Colorado State University) and 1,000 others as queries. Its 10 measured columns or all 54, as they are or each scaled to mean 0 and standard deviation 1. For the exact search only

Recall is without the tolerance of the slots above, so it does not compare with theirs. On llama-128 and yi-128 a graph by inner product finds few of the ten nearest, with float32 as with bytes, so these two tell of bytes in the exact search alone. `run.sh` in [release](../bench-results/ann/bytes/release) makes the records, and CI makes the tables from them.

Memory of a process that has opened an `Index`, and recall@10 with float32 and with bytes:

| Set | float32 | bytes | bytes over float32 | `ef` 80 | `ef` 200 | `ef` 400 |
|---|---|---|---|---|---|---|
| sift-128 | 664 MB | 295 MB | 0.44 | 0.9742 / 0.9661 | 0.9961 / 0.9879 | 0.9994 / 0.9906 |
| laion-clip-512 | 2212 MB | 686 MB | 0.31 | 0.8346 / 0.8048 | 0.9152 / 0.8759 | 0.9480 / 0.9063 |
| ccnews-nomic-768 | 1610 MB | 473 MB | 0.29 | 0.9828 / 0.9758 | 0.9947 / 0.9862 | 0.9980 / 0.9893 |
| landmark-dino-768 | 1625 MB | 477 MB | 0.29 | 0.9804 / 0.9728 | 0.9958 / 0.9869 | 0.9985 / 0.9889 |
| agnews-mxbai-1024 | 2136 MB | 607 MB | 0.28 | 0.9902 / 0.9848 | 0.9974 / 0.9904 | 0.9991 / 0.9923 |
| simplewiki-openai-1536 | 1655 MB | 457 MB | 0.28 | 0.9795 / 0.9789 | 0.9921 / 0.9897 | 0.9950 / 0.9928 |
| simplewiki-openai-3072 | 3262 MB | 863 MB | 0.26 | 0.9792 / 0.9764 | 0.9914 / 0.9885 | 0.9953 / 0.9921 |
| glove-100 | 661 MB | 319 MB | 0.48 | 0.7916 / 0.7846 | 0.8696 / 0.8627 | 0.9148 / 0.9046 |
| nytimes-256 | 350 MB | 131 MB | 0.37 | 0.8763 / 0.8750 | 0.9195 / 0.9157 | 0.9434 / 0.9390 |
| yandex-200 | 961 MB | 372 MB | 0.39 | 0.8822 / 0.8743 | 0.9456 / 0.9300 | 0.9775 / 0.9585 |
| llama-128 | 179 MB | 84 MB | 0.47 | 0.0563 / 0.0556 | 0.0798 / 0.0778 | 0.1051 / 0.0997 |
| yi-128 | 133 MB | 64 MB | 0.48 | 0.1976 / 0.1941 | 0.2713 / 0.2725 | 0.3203 / 0.3191 |
| ada-002-1536 | 736 MB | 210 MB | 0.29 | 0.9931 / 0.9710 | 0.9984 / 0.9751 | 0.9994 / 0.9756 |

What the bytes cost and what more hits give back, as recall@10. First of an exact search by bytes, among the first 3,000 rows of a set and among all. Then of a search of the graph at `ef` 200, with float32, with bytes, and with bytes where 20, 50 or 100 hits were asked for and scored again by float32, as the caller can do with vectors of their own:

| Set | Rows | exact, 3,000 rows | exact, all rows | of 20 | of 50 | graph, float32 | graph, bytes | of 20 | of 50 | of 100 |
|---|---|---|---|---|---|---|---|---|---|---|
| sift-128 | 1,000,000 | 0.9928 | 0.9912 | 1.0000 | 1.0000 | 0.9961 | 0.9879 | 0.9964 | 0.9964 | 0.9964 |
| laion-clip-512 | 1,000,448 | 0.9660 | 0.9477 | 0.9998 | 1.0000 | 0.9152 | 0.8759 | 0.9108 | 0.9110 | 0.9110 |
| ccnews-nomic-768 | 495,328 | 0.9918 | 0.9913 | 1.0000 | 1.0000 | 0.9947 | 0.9862 | 0.9946 | 0.9946 | 0.9946 |
| landmark-dino-768 | 500,000 | 0.9942 | 0.9903 | 1.0000 | 1.0000 | 0.9958 | 0.9869 | 0.9960 | 0.9960 | 0.9960 |
| agnews-mxbai-1024 | 500,000 | 0.9943 | 0.9931 | 1.0000 | 1.0000 | 0.9974 | 0.9904 | 0.9971 | 0.9971 | 0.9971 |
| simplewiki-openai-1536 | 260,372 | 0.9960 | 0.9969 | 1.0000 | 1.0000 | 0.9921 | 0.9897 | 0.9922 | 0.9922 | 0.9922 |
| simplewiki-openai-3072 | 260,372 | 0.9966 | 0.9966 | 1.0000 | 1.0000 | 0.9914 | 0.9885 | 0.9918 | 0.9918 | 0.9918 |
| glove-100 | 1,183,514 | 0.9888 | 0.9851 | 1.0000 | 1.0000 | 0.8696 | 0.8627 | 0.8690 | 0.8690 | 0.8690 |
| nytimes-256 | 289,761 | 0.9889 | 0.9938 | 1.0000 | 1.0000 | 0.9195 | 0.9157 | 0.9188 | 0.9188 | 0.9188 |
| yandex-200 | 1,000,000 | 0.9914 | 0.9816 | 1.0000 | 1.0000 | 0.9456 | 0.9300 | 0.9441 | 0.9441 | 0.9441 |
| llama-128 | 256,921 | 0.9202 | 0.8496 | 0.9887 | 1.0000 | 0.0798 | 0.0778 | 0.0778 | 0.0778 | 0.0778 |
| yi-128 | 187,843 | 0.9526 | 0.9337 | 1.0000 | 1.0000 | 0.2713 | 0.2725 | 0.2730 | 0.2730 | 0.2730 |
| ada-002-1536 | 114,386 | 0.9774 | 0.9762 | 1.0000 | 1.0000 | 0.9984 | 0.9751 | 0.9986 | 0.9986 | 0.9986 |
| covertype-10 | 100,000 | 0.9729 | 0.9488 | 0.9999 | 1.0000 |  |  |  |  |  |
| covertype-10-scaled | 100,000 | 0.9925 | 0.9854 | 1.0000 | 1.0000 |  |  |  |  |  |
| covertype-54 | 100,000 | 0.9717 | 0.9444 | 1.0000 | 1.0000 |  |  |  |  |  |
| covertype-54-scaled | 100,000 | 0.9936 | 0.9800 | 1.0000 | 1.0000 |  |  |  |  |  |

Memory of a process with a store of 200,000 documents without texts, once it is open, and in use, after a tenth of them was put again beside searches:

| Set | float32, open | float32, in use | bytes, open | bytes, in use |
|---|---|---|---|---|
| sift-128 | 203 MB | 365 MB | 124 MB | 240 MB |
| ccnews-nomic-768 | 828 MB | 1518 MB | 261 MB | 504 MB |

Queries a second on one thread, each index at its least `ef` for the recall, with the median and the range of the ratios over 15 rounds:

| Set | Recall | Index | `ef` | Queries/s | over float32 | over FAISS `HNSW32,SQ8` |
|---|---|---|---|---|---|---|
| sift-128 | 0.95 | vecindex, float32 | 56 | 5977 |  | 1.13 (0.84 to 1.27) |
| sift-128 | 0.95 | vecindex, bytes | 59 | 9542 | 1.59 (1.39 to 2.20) | 1.84 (1.52 to 2.04) |
| sift-128 | 0.95 | FAISS `HNSW16,SQ8` | 62 | 5211 | 0.90 (0.69 to 1.22) | 1.02 (0.79 to 1.18) |
| sift-128 | 0.95 | FAISS `HNSW32,SQ8` | 46 | 5371 | 0.89 (0.79 to 1.19) |  |
| sift-128 | 0.98 | vecindex, float32 | 96 | 3781 |  | 1.41 (1.10 to 2.04) |
| sift-128 | 0.98 | vecindex, bytes | 120 | 5453 | 1.46 (1.17 to 1.78) | 2.01 (1.44 to 2.86) |
| sift-128 | 0.98 | FAISS `HNSW16,SQ8` | 142 | 2550 | 0.70 (0.54 to 0.81) | 0.93 (0.79 to 1.24) |
| sift-128 | 0.98 | FAISS `HNSW32,SQ8` | 97 | 2701 | 0.71 (0.49 to 0.91) |  |
| laion-clip-512 | 0.95 | vecindex, float32 | 415 | 469 |  | 0.99 (0.90 to 1.22) |
| laion-clip-512 | 0.95 | vecindex, bytes |  | not reached |  |  |
| laion-clip-512 | 0.95 | FAISS `HNSW16,SQ8` | 790 | 327 | 0.70 (0.62 to 0.89) | 0.74 (0.63 to 0.93) |
| laion-clip-512 | 0.95 | FAISS `HNSW32,SQ8` | 485 | 451 | 1.01 (0.82 to 1.11) |  |
| laion-clip-512 | 0.98 | vecindex, float32 | 1420 | 140 |  |  |
| laion-clip-512 | 0.98 | vecindex, bytes |  | not reached |  |  |
| laion-clip-512 | 0.98 | FAISS `HNSW16,SQ8` |  | not reached |  |  |
| laion-clip-512 | 0.98 | FAISS `HNSW32,SQ8` |  | not reached |  |  |
| ccnews-nomic-768 | 0.95 | vecindex, float32 | 31 | 3062 |  | 0.68 (0.47 to 0.87) |
| ccnews-nomic-768 | 0.95 | vecindex, bytes | 37 | 7342 | 2.57 (2.02 to 3.24) | 1.80 (1.31 to 1.96) |
| ccnews-nomic-768 | 0.95 | FAISS `HNSW16,SQ8` | 37 | 4429 | 1.50 (1.31 to 2.15) | 1.04 (0.87 to 1.19) |
| ccnews-nomic-768 | 0.95 | FAISS `HNSW32,SQ8` | 27 | 4305 | 1.46 (1.14 to 2.12) |  |
| ccnews-nomic-768 | 0.98 | vecindex, float32 | 72 | 1541 |  | 0.92 (0.80 to 1.20) |
| ccnews-nomic-768 | 0.98 | vecindex, bytes | 105 | 3340 | 2.14 (1.79 to 2.26) | 1.96 (1.68 to 2.35) |
| ccnews-nomic-768 | 0.98 | FAISS `HNSW16,SQ8` | 102 | 1989 | 1.22 (0.88 to 1.45) | 1.09 (0.87 to 1.33) |
| ccnews-nomic-768 | 0.98 | FAISS `HNSW32,SQ8` | 82 | 1752 | 1.09 (0.84 to 1.24) |  |
| landmark-dino-768 | 0.95 | vecindex, float32 | 42 | 2201 |  |  |
| landmark-dino-768 | 0.95 | vecindex, bytes | 46 | 5797 | 2.67 (2.35 to 3.10) |  |
| landmark-dino-768 | 0.98 | vecindex, float32 | 78 | 1342 |  |  |
| landmark-dino-768 | 0.98 | vecindex, bytes | 112 | 2938 | 2.16 (1.76 to 2.72) |  |
| agnews-mxbai-1024 | 0.95 | vecindex, float32 | 25 | 2824 |  |  |
| agnews-mxbai-1024 | 0.95 | vecindex, bytes | 29 | 6386 | 2.40 (1.66 to 2.90) |  |
| agnews-mxbai-1024 | 0.98 | vecindex, float32 | 50 | 1723 |  |  |
| agnews-mxbai-1024 | 0.98 | vecindex, bytes | 64 | 3664 | 2.09 (1.92 to 2.68) |  |
| simplewiki-openai-1536 | 0.95 | vecindex, float32 | 33 | 1774 |  | 0.50 (0.37 to 0.56) |
| simplewiki-openai-1536 | 0.95 | vecindex, bytes | 35 | 4255 | 2.46 (2.32 to 3.32) | 1.21 (1.06 to 1.44) |
| simplewiki-openai-1536 | 0.95 | FAISS `HNSW16,SQ8` | 33 | 3521 | 1.96 (1.68 to 2.63) | 0.98 (0.74 to 1.22) |
| simplewiki-openai-1536 | 0.95 | FAISS `HNSW32,SQ8` | 21 | 3618 | 2.01 (1.77 to 2.72) |  |
| simplewiki-openai-1536 | 0.98 | vecindex, float32 | 82 | 826 |  | 0.49 (0.43 to 0.54) |
| simplewiki-openai-1536 | 0.98 | vecindex, bytes | 88 | 2180 | 2.55 (1.89 to 2.95) | 1.21 (0.94 to 1.49) |
| simplewiki-openai-1536 | 0.98 | FAISS `HNSW16,SQ8` | 83 | 1534 | 1.84 (1.48 to 2.18) | 0.90 (0.68 to 1.08) |
| simplewiki-openai-1536 | 0.98 | FAISS `HNSW32,SQ8` | 51 | 1743 | 2.05 (1.85 to 2.31) |  |
| simplewiki-openai-3072 | 0.95 | vecindex, float32 | 34 | 1021 |  |  |
| simplewiki-openai-3072 | 0.95 | vecindex, bytes | 36 | 2488 | 2.38 (2.14 to 3.38) |  |
| simplewiki-openai-3072 | 0.98 | vecindex, float32 | 83 | 546 |  |  |
| simplewiki-openai-3072 | 0.98 | vecindex, bytes | 99 | 1226 | 2.25 (1.68 to 2.78) |  |

Queries with bytes on GitHub's arm64 machines, over sift-128. Each line is one run on one machine, with the ratios over 20 rounds. Line 5 of D073 is judged by the second. On the last three machines the code of 6d2ee69 and that of the line also ran in turns, over 30 rounds at recall 0.98:

| CPU | Code | over float32 at 0.95 | over float32 at 0.98 | over FAISS `HNSW32,SQ8` at 0.98 | 6d2ee69 in turns, over float32 | this code in turns, over float32 |
|---|---|---|---|---|---|---|
| Neoverse-N2 | 6d2ee69 | 1.16 (1.08 to 1.28) | 1.01 (0.94 to 1.25) | 1.64 (1.53 to 1.93) |  |  |
| Neoverse-N2 | 79dd193 | 1.03 (0.99 to 1.05) | 0.89 (0.88 to 0.91) | 1.31 (1.29 to 1.44) |  |  |
| Neoverse-V3 | 6e79188 | 0.87 (0.84 to 0.95) | 0.76 (0.68 to 0.81) | 1.34 (1.21 to 1.45) | 0.77 (0.70 to 0.83) | 0.76 (0.69 to 0.80) |
| Neoverse-V3 | 6e79188 | 0.93 (0.90 to 0.98) | 0.81 (0.79 to 1.07) | 1.53 (1.50 to 1.56) | 0.82 (0.77 to 0.92) | 0.81 (0.78 to 0.90) |
| Neoverse-N2 | 6e79188 | 1.33 (1.15 to 1.48) | 1.07 (1.03 to 1.29) | 1.55 (1.48 to 1.86) | 1.16 (0.99 to 1.31) | 1.06 (0.96 to 1.25) |

The same over the first 100,000 rows of ccnews-nomic-768:

| CPU | Code | over float32 at 0.95 | over float32 at 0.98 | over FAISS `HNSW32,SQ8` at 0.98 |
|---|---|---|---|---|
| Neoverse-N2 | 08f66bb | 2.19 (2.05 to 2.69) | 1.93 (1.56 to 2.09) | 2.36 (1.91 to 2.61) |
| Neoverse-N2 | 08f66bb | 2.32 (2.19 to 2.70) | 1.95 (1.77 to 2.16) | 2.32 (2.11 to 2.56) |
| Neoverse-N2 | 08f66bb | 2.11 (1.99 to 2.29) | 1.70 (1.63 to 1.82) | 2.07 (1.96 to 2.14) |

Recall@10 of an exact search by float32 and by bytes, over the first 100,000 rows of ccnews-nomic-768, whose first value was made so many times as large as the largest of the others, in the queries too:

| First value over the largest other | Its share of the squared length | `L2` | `Cosine` | `InnerProduct` |
|---|---|---|---|---|
| as given | 0.001 | 1.0000 / 0.9910 | 1.0000 / 0.9915 | 1.0000 / 0.9869 |
| 1 | 0.038 | 1.0000 / 0.9888 | 1.0000 / 0.9893 | 1.0000 / 0.9822 |
| 2 | 0.137 | 1.0000 / 0.9820 | 1.0000 / 0.9806 | 1.0000 / 0.9761 |
| 5 | 0.498 | 1.0000 / 0.9703 | 1.0000 / 0.9662 | 1.0000 / 0.9542 |
| 10 | 0.799 | 1.0000 / 0.9446 | 1.0000 / 0.9406 | 1.0000 / 0.9726 |
| 30 | 0.973 | 1.0000 / 0.8587 | 0.9999 / 0.8411 | 1.0000 / 0.9823 |
| 100 | 0.997 | 1.0000 / 0.5705 | 0.9977 / 0.5472 | 1.0000 / 1.0000 |

Time with bytes over that with float32, to build an `Index` over 50,000 rows on one goroutine, and to fill a store with 200,000 rows on 4 cores:

| Set | `Index`, float32 | bytes over float32 | store, float32 | bytes over float32 |
|---|---|---|---|---|
| sift-128 | 6.9 s | 0.935 (0.788 to 1.027) | 16.3 s | 0.871 (0.806 to 0.989) |
| laion-clip-512 | 23.9 s | 0.435 (0.408 to 0.496) |  |  |
| ccnews-nomic-768 | 42.9 s | 0.358 (0.333 to 0.370) | 83.2 s | 0.460 (0.418 to 0.501) |
| landmark-dino-768 | 37.8 s | 0.370 (0.332 to 0.413) |  |  |
| agnews-mxbai-1024 | 57.0 s | 0.340 (0.332 to 0.380) |  |  |
| simplewiki-openai-1536 | 86.6 s | 0.335 (0.314 to 0.357) |  |  |
| simplewiki-openai-3072 | 187.0 s | 0.300 (0.280 to 0.329) |  |  |

## Limits

- S1 and S3: one laptop under WSL 2: an Intel Core Ultra 7 256V with 4 performance and 4 low-power cores, whose vCPUs WSL does not tie to cores, so a pinned vCPU can run on either kind; the sentinels detect a change of speed within a slot, not which core ran it. No figure carries to another CPU.
- S4: two servers, shared with programs of others. The sentinels see a slower core and not a neighbor that takes the last cache or memory bandwidth; the rounds spread such a time over the programs (D042).
- One thread per search; no concurrent load.
- coder/hnsw's graph differs from build to build and its results can differ from call to call, so its recall is not reproducible to the query; CI does not check it.
- On glove-100-angular at ef 10 to 40, recall here lies above ann-benchmarks' published points, by 0.126 for faiss at ef 10; ann-benchmarks' own rule, applied to vecindex's IDs with its own file's distances, gives the recall found here, so the difference lies in the published runs (D015).
- coder/hnsw is built and timed on nytimes-256-angular at M 16 only: its build at M 32 was stopped at the 3 h cap with no index written, and it was not built on glove-100-angular and yandex-200-cosine. `annbench report` lists only the implementations with points, so coder/hnsw appears at nytimes-256-angular M 16 only (D015).
- A pinned vCPU is checked from the process's allowed CPUs; that the order of implementations rotated and that invalid passes ran again is up to the slot's script.
- A pass is judged against the median of every timed pass of its slot and language, so the passes run again at the end of a slot can change which earlier passes are valid, and a point can end with more than three valid passes.
- hnswlib and faiss share one Python sentinel median. In repetitions 1 to 4 of slot B, the median of the mean sentinels of hnswlib's single-query passes lay 3.5% to 5.3% above it per repetition and faiss's 0.5% to 0.8% above, so hnswlib's passes were judged invalid more often: 70 of its 148 single-query passes are valid, against faiss's 95 of 120. In repetition 5 the two lay 2.1% above and 4.2% below.
- In S1, no invalid batch pass ran again, a departure from the protocol's rule for invalid passes. hnswlib's batch pass is invalid at four of the six points of the headline, whose ratios batch passes run again could have lowered by up to about 5% (Batch passes).
- The Python comparators' times include the cost of a call from Python, as ann-benchmarks' do.
- A batch pass is one call, which the minimum of 10 s per pass (Timing; D015) does not cover: S1's batch passes ran 0.051 to 37.3 s, S3's 0.042 to 28.7 s, and the one in S3's headline, hnswlib's on yandex-200-cosine at M 32 and ef 80, 0.24 s.
- In S1 and S3 vecindex searches its rows in a read-only shared mapping of their file, hnswlib and faiss in their own heap. On a virtual machine the mapping made vecindex 9% faster (D042); on the laptop the effect is not measured. In S4 every program has its rows in its own memory.
- In S3, the Go sentinel's loop is compiled into each build, and its medians per build differ by up to 2.2% (B1 over B0 in S3-A); each Go pass is judged against the median of all Go passes of its slot.
