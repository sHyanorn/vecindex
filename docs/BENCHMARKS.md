# Benchmarks

The figures of v0.11.0 are under [S4](#s4-v0110-on-two-rented-servers), on two rented servers beside hnswlib and v0.4.0, with L2. What comes before it is older.

Since v0.13.0 searches go along a ring too where the links do not lead to every row (D056). The graphs stay the same. Of S4's eight that touches those of glove and nytimes at M 16, whose links do not lead to 2 and 4 rows. A search there finds up to 0.0003 more at the same `ef` and looks at up to 0.06% more rows. At the same number of distances its recall is within 0.0003 of that below ([published.txt](../bench-results/ann/ring/published.txt)). Their speed was not timed again.

Recall@10 against queries per second for vecindex's HNSW graph on two ann-benchmarks datasets and one VIBE dataset, on one thread of one laptop, beside hnswlib, faiss's HNSW and coder/hnsw timed in the same slot. This protocol was committed before the first timed pass; a change to it after that pass is recorded in docs/DECISIONS.md with its reason. `annbench report` generates the tables under S4's "Every point" from the records in `bench-results/ann/`, and those under "One byte a value" have a script of their own; CI requires this file to hold them as it writes them. The other tables (slots, valid passes, points by number of valid passes, batch passes) are typed from the records and the reports' text. The tool is the nested module `bench/` (D012).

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

## S1: v0.3.0 on a laptop

Two timed slots ran on 2026-12-07 and 2026-12-08 under WSL 2 on an Intel Core Ultra 7 256V: A on glove-100-angular, B on nytimes-256-angular and yandex-200-cosine. The library was 9fb226c, whose `hnsw` and `vec` equal v0.3.0's.

vecindex's QPS over hnswlib's, from the rows "vecindex / hnswlib" of the tables, with the range over the passes: on glove-100-angular 0.76 (0.74 to 0.78) at recall 0.90 and 0.73 (0.71 to 0.74) at 0.95; on nytimes-256-angular 0.78 (0.77 to 0.79), against hnswlib's batch pass, and 0.84 (0.82 to 0.86); on yandex-200-cosine 0.85 (0.84 to 0.87) and 0.66 (0.64 to 0.67). In five of the six, both reach the recall at the same M and ef. On yandex-200-cosine at 0.95, vecindex reaches 0.9483 at M 32 and ef 80, so its figure is its point at M 32 and ef 120 (recall 0.9663), and hnswlib's is its point at M 32 and ef 80 (0.9517).

Every point is in the tables of [slot A](../bench-results/ann/slot-A/report/tables.md) and [slot B](../bench-results/ann/slot-B/report/tables.md), which CI builds again from the records beside them. How the slots ran, pass by pass, is told [in this file at v0.12.0](https://github.com/sHyanorn/vecindex/blob/v0.12.0/docs/BENCHMARKS.md#results).

## S3: two changes to the search, each timed against the build before

C1 computes an expanded node's distances in one call and prefetches each row while it computes the one before (D016); C2 prefetches the next candidate's list and collects neighbors without a branch (D017). Neither changes a distance or the order of the search, so every hit stays bit for bit. Each change is accepted or rejected by a rule fixed before S3's first timed pass (D018).

Two slots ran on 2026-12-09 on S1's machine, graphs and run list: B0, the library at 30ece5f, beside B1, b49d6a7, which is B0 with C1, B2, 8c689cc, which is B1 with C2, and hnswlib. The script was `bench/s3-slot.sh`, which v0.12.0 has. The outcome of D018's rule, where r is the speed of a build over that of the one before at a point:

- C1, B1 against B0: 51 of 51 points counted; median r 1.155; 51 of 51 separated; median r per dataset glove-100-angular 1.158, nytimes-256-angular 1.171, yandex-200-cosine 1.087. Accepted. r lies between 1.054 and 1.199.
- C2, B2 against B1: 50 of 51 points counted; median r 1.094; 49 of 50 separated; median r per dataset glove-100-angular 1.107, nytimes-256-angular 1.086, yandex-200-cosine 1.111. Accepted. r lies between 1.002 and 1.205. The point not counted is glove-100-angular M 32 ef 600, where B2 has one valid pass; the point not separated is glove-100-angular M 32 ef 10, at r 1.002.

vecindex-B2's QPS over hnswlib's, from the rows "vecindex-B2 / hnswlib" of the tables, with the range over the passes: on glove-100-angular 0.99 (0.98 to 1.01) at recall 0.90 and 1.00 (0.97 to 1.01) at 0.95; on nytimes-256-angular 1.05 (1.04 to 1.06) and 1.11 (1.07 to 1.14); on yandex-200-cosine 1.03 (1.00 to 1.06) and 0.76 (0.75 to 0.77), against hnswlib's batch pass. In five of the six, both reach the recall at the same M and ef. On yandex-200-cosine at 0.95, vecindex reaches 0.9483 at M 32 and ef 80, so its figure is its point at M 32 and ef 120 (recall 0.9663), and hnswlib's is its point at M 32 and ef 80 (0.9517). At M 32 and ef 80, vecindex-B2 ran at 4319 QPS, hnswlib at 3987 in its single-query passes and 4137 in its batch pass. In the same slots, vecindex-B0's ratios are 0.76 (0.75 to 0.78) and 0.71 (0.68 to 0.72) on glove-100-angular, 0.81 (0.80 to 0.84) and 0.87 (0.85 to 0.88) on nytimes-256-angular, and 0.85 (0.82 to 0.88) and 0.63 (0.62 to 0.63) on yandex-200-cosine.

Every point is in [the tables over both slots](../bench-results/ann/s3/report/tables.md), which CI builds again from the records. The protocol and how the slots ran are told [in this file at v0.12.0](https://github.com/sHyanorn/vecindex/blob/v0.12.0/docs/BENCHMARKS.md#s3-two-changes-to-the-search-each-timed-against-the-build-before).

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
- In S1, no invalid batch pass ran again, a departure from the protocol's rule for invalid passes. hnswlib's batch pass is invalid at four of the six points of the headline, whose ratios batch passes run again could have lowered by up to about 5%.
- The Python comparators' times include the cost of a call from Python, as ann-benchmarks' do.
- A batch pass is one call, which the minimum of 10 s per pass (Timing; D015) does not cover: S1's batch passes ran 0.051 to 37.3 s, S3's 0.042 to 28.7 s, and the one in S3's headline, hnswlib's on yandex-200-cosine at M 32 and ef 80, 0.24 s.
- In S1 and S3 vecindex searches its rows in a read-only shared mapping of their file, hnswlib and faiss in their own heap. On a virtual machine the mapping made vecindex 9% faster (D042); on the laptop the effect is not measured. In S4 every program has its rows in its own memory.
- In S3, the Go sentinel's loop is compiled into each build, and its medians per build differ by up to 2.2% (B1 over B0 in S3-A); each Go pass is judged against the median of all Go passes of its slot.
