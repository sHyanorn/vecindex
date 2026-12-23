# Equal rows (D036)

What rows held many times do to an index, with v0.9.0 (7ea610f, "before") and with chains of copies (d68082e, "after"), beside the same rows without their copies and hnswlib 0.8.0. `filter.txt` and `chain.txt` are of 3232d1b, whose searches with a filter are faster. Without one they return the same hits, by `Cosine` but for roundings. All at M 16 and efConstruction 200, built on 4 goroutines or threads, k 10. A hit is right if it scores as well as the tenth best row, less 1e-6, so any copy counts. "None" is the number of queries without a right hit, and "lost" the rows that no search returns, as `Reachable` counts them.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 15 GB, Linux 6.18.44-fc-v5705, go1.27.5. Counts from builds on 4 goroutines differ by a few hits from run to run. hnswlib's differ by much more, with the order in which its 4 threads insert: for 300 copies at `ef` 100, three runs gave 45, 139 and 166 queries without a right hit, and for the complaints four runs gave 9,718 to 9,918 right.

## Groups of equal rows

20,000 rows of 64 values around 50 centers, of which every 200th is there several times, and 500 queries (`groups.txt`, `hnswlib.txt`). Right of 5,000 / none, by L2:

| Copies of each | `ef` | before | after | without copies | hnswlib | lost before | lost after |
|---|---|---|---|---|---|---|---|
| 1 | 40 | 4,973 / 0 | 4,973 / 0 |  |  | 4 | 4 |
| 1 | 100 | 4,999 / 0 | 4,999 / 0 |  |  | 4 | 4 |
| 1 | 1000 | 5,000 / 0 | 5,000 / 0 |  |  | 4 | 4 |
| 17 | 100 | 4,999 / 0 | 5,000 / 0 | 5,000 / 0 |  | 2 | 2 |
| 25 | 100 | 4,981 / 1 | 5,000 / 0 | 5,000 / 0 |  | 5 | 5 |
| 33 | 100 | 4,940 / 6 | 5,000 / 0 | 5,000 / 0 |  | 60 | 8 |
| 34 | 40 | 4,697 / 28 | 4,978 / 0 | 4,978 / 0 |  | 175 | 5 |
| 34 | 100 | 4,718 / 28 | 5,000 / 0 | 5,000 / 0 | 4,990 / 1 | 175 | 5 |
| 34 | 1000 | 4,727 / 27 | 5,000 / 0 | 5,000 / 0 | 5,000 / 0 | 175 | 5 |
| 100 | 40 | 4,240 / 61 | 4,973 / 0 | 4,974 / 0 |  | 7,271 | 5 |
| 100 | 100 | 4,262 / 61 | 5,000 / 0 | 5,000 / 0 | 4,843 / 15 | 7,271 | 5 |
| 100 | 1000 | 4,337 / 54 | 5,000 / 0 | 5,000 / 0 | 4,995 / 0 | 7,271 | 5 |
| 300 | 40 | 3,644 / 90 | 4,968 / 0 | 4,968 / 0 |  | 28,874 | 7 |
| 300 | 100 | 3,657 / 90 | 4,999 / 0 | 4,999 / 0 | 3,027 / 166 | 28,874 | 7 |
| 300 | 1000 | 3,659 / 90 | 5,000 / 0 | 5,000 / 0 | 4,621 / 0 | 28,874 | 7 |

Up to 25 of each, before missed at most 2 queries at `ef` 40 and lost no more rows than the graph without copies; from 33 on, more than the 2M = 32 links of a list, it loses rows. By inner product over rows whose lengths span a factor of 10, and by `Cosine` with a length of its own for each copy, 300 of each at `ef` 100:

| Metric | before | after | without copies | lost before | lost after | lost without copies |
|---|---|---|---|---|---|---|
| inner product | 3,282 / 132 | 4,998 / 0 | 4,998 / 0 | 38,166 | 11,584 | 7,011 |
| Cosine | 4,724 / 21 | 5,000 / 0 |  | 496 | 4 |  |

By inner product the short rows are lost with copies or without.

## Consumer complaints

50,000 complaints as vectors of 384 values by `Cosine`, 42,679 of them different, the largest group 286, and 1,000 others as queries; `complaints.py` makes them (`complaints.txt`, `hnswlib.txt`). Right of 10,000 / none:

| `ef` | before | after | without copies | hnswlib |
|---|---|---|---|---|
| 40 | 9,289 / 26 | 9,689 / 1 | 9,641 / 3 | 9,470 / 13 |
| 100 | 9,605 / 21 | 9,918 / 0 | 9,911 / 0 | 9,807 / 7 |
| 200 | 9,671 / 21 | 9,971 / 0 | 9,970 / 0 |  |
| 400 | 9,695 / 21 | 9,984 / 0 | 9,983 / 0 | 9,980 / 0 |
| 1000 | 9,703 / 21 | 9,994 / 0 | 9,995 / 0 | 9,991 / 0 |

Before, 1,906 rows are lost, and none after.

## nytimes

Of the 289,761 rows of nytimes-256-angular 40,793 are copies of others. Recall@10 at M 16 and efConstruction 500, by the rule of [BENCHMARKS.md](../../../docs/BENCHMARKS.md#recall), of its graph there and of 0e2343a (`nytimes.jsonl`):

| `ef` | before | after |
|---|---|---|
| 120 | 0.9099 | 0.9151 |
| 200 | 0.9295 | 0.9340 |

## An index of before

The complaints built before into a `Mutable`, saved and opened after: 1,916 rows lost, 9,604 / 21 at `ef` 100. `Repair`, which finds equal rows side by side, inserts all 50,000 rows into a new graph in 18.8 s: 0 lost, 9,918 / 0. The first insert after a load of that index, which makes the table that finds equal rows, takes 41 ms, and the second 1.7 ms (`mend.txt`).

## Rows nearly equal

Groups as above, each copy moved by noise whose length is the given share of the distance to the next row; a hit counts as right within 20 times the share of the squared distance (`near.txt`, `hnswlib.txt`). Right of 5,000 / none, by L2. For hnswlib the lost rows are those that a search for the row itself at `ef` 1000 does not return first.

| Copies of each | Noise | before, `ef` 100 | after, `ef` 100 | after, `ef` 1000 | hnswlib, `ef` 100 | Rows | lost before | lost after | lost, hnswlib |
|---|---|---|---|---|---|---|---|---|---|
| 10 | 0.001 | 5,000 / 0 | 5,000 / 0 | 5,000 / 0 | 5,000 / 0 | 20,900 | 4 | 4 | 5 |
| 34 | 0.001 | 4,990 / 1 | 4,990 / 1 | 5,000 / 0 | 4,990 / 1 | 23,300 | 9 | 9 | 10 |
| 100 | 0.001 | 4,978 / 2 | 4,988 / 1 | 5,000 / 0 | 4,983 / 1 | 29,900 | 953 | 952 | 981 |
| 300 | 0.001 | 4,923 / 7 | 4,925 / 7 | 4,998 / 0 | 4,908 / 7 | 49,900 | 9,185 | 9,182 | 9,367 |
| 300 | 0.000001 | 4,883 / 10 | 4,905 / 8 | 4,996 / 0 | 4,935 / 5 | 49,900 | 7,983 | 8,020 | 7,046 |
| 300 | 0.0001 | 4,925 / 7 | 4,925 / 7 | 4,998 / 0 | 4,907 / 7 | 49,900 | 9,158 | 9,156 | 9,299 |
| 300 | 0.01 | 4,948 / 4 | 4,948 / 4 | 4,999 / 0 | 4,929 / 7 | 49,900 | 9,055 | 9,059 | 9,210 |
| 300 | 0.1 | 4,972 / 2 | 4,972 / 2 | 5,000 / 0 | 5,000 / 0 | 49,900 | 7,459 | 7,453 | 7,620 |

## Back to v0.9.0

An index with 300 of each is saved after, changed by the code before, and opened again after each step, where `Check` passes and the labels are those before had (`back.txt`):

| Step | `ef` 100 | lost |
|---|---|---|
| saved after, opened before | 4,940 / 5 | 7 |
| 4,990 rows inserted before, opened after | 4,741 / 25 | 140 |
| then 4,990 deleted before, opened after | 4,736 / 25 | 140 |
| then repaired before, opened there | 4,716 / 27 | 10,814 |
| then repaired before, opened after | 4,716 / 27 | 10,814 |
| then repaired after, in 2.8 s | 4,999 / 0 | 7 |

`fixture` in `main.go` made `hnsw/testdata/changed-by-v0.9.0.mutable` in the same way.

## Speed

Rows without copies, before and after in turns on one goroutine, with the same graph to the byte (`speed.txt`):

| Rows | What | Time after / before, median | Middle half | All rounds | Rounds |
|---|---|---|---|---|---|
| L2, 20,000 rows of 64 values | build of 4,000 rows | 1.005 | 0.986 to 1.023 | 0.795 to 1.158 | 40 |
| L2, 20,000 rows of 64 values | search at ef 10 | 0.993 | 0.981 to 0.996 | 0.970 to 1.020 | 12 |
| L2, 20,000 rows of 64 values | search at ef 100 | 1.000 | 0.993 to 1.013 | 0.983 to 1.087 | 12 |
| Cosine, 20,000 rows of 384 values | build of 4,000 rows | 1.004 | 0.982 to 1.019 | 0.809 to 1.143 | 40 |
| Cosine, 20,000 rows of 384 values | search at ef 10 | 1.004 | 0.994 to 1.013 | 0.980 to 1.027 | 12 |
| Cosine, 20,000 rows of 384 values | search at ef 100 | 1.010 | 1.000 to 1.013 | 0.993 to 1.029 | 12 |

The complaints, which have copies, on the graph of each version in turns (`cost.txt`). At the same `ef` a search now goes through more different rows, since copies no longer take places among the `ef`:

| What | Time after / before, median | Middle half | All rounds | Rounds |
|---|---|---|---|---|
| search at ef 40 | 1.159 | 1.147 to 1.161 | 1.125 to 1.189 | 8 |
| search at ef 100 | 1.156 | 1.150 to 1.169 | 1.119 to 1.175 | 8 |

A row held 100,000 times among 20,000, searched for itself at `ef` 100, the best of 20 (`chain.txt`):

| Search | Time |
|---|---|
| without the copies, k 10 | 17 µs |
| k 10 | 28 µs |
| without the copies, k 1000 | 0.35 ms |
| k 1000 | 0.76 ms |
| k 10, a filter that takes the other rows only | 0.91 ms |
| k 10, a filter that takes the last copy and the other rows | 0.94 ms |
| k 1000, a filter that takes the last copy and the other rows | 1.4 ms |
| k 10, a filter that takes the last copy and nothing else | 5.2 ms |

The last one goes through every row, since a search goes on until it has `ef` results. The build of these 120,000 rows on one goroutine took 1.74 s.

## A filter that takes copies

20,000 rows of which each is there twice, and a filter that takes one of the two, as where two customers store the same documents: 500 queries at `ef` 100 by L2. A node whose own row the filter leaves out counts toward `ef` if the filter takes one of its copies. Up to 5b3a547 it did not, and the search went on far past the best rows (`filter.txt`, and `filter-5b3a547.txt` with 5b3a547 as "before"). Distances computed for a query / right of 5,000:

| Rows | The filter takes | before | at 5b3a547 | after | without copies | Time after / before |
|---|---|---|---|---|---|---|
| around centers, 64 values | the first | 845 / 5,000 | 569 / 4,999 | 569 / 4,999 | 549 / 4,999 | 0.61 |
| around centers, 64 values | the second | 845 / 5,000 | 7,770 / 5,000 | 757 / 4,999 | 549 / 4,999 | 0.80 |
| random, 32 values | the first | 2,534 / 4,917 | 2,050 / 4,882 | 2,050 / 4,881 | 2,061 / 4,893 | 0.70 |
| random, 32 values | the second | 2,535 / 4,917 | 14,819 / 5,000 | 2,353 / 4,881 | 2,061 / 4,893 | 0.78 |

## One bit changed

Of 1,500 copies of a file of 2,000 rows with one bit changed at random, `View` opened 978 without an error, and `ReadMutable` 0 of a `Mutable`'s file with the same graph (`flip.txt`).

## Commands

On 2026-12-23. `complaints.py` names the files that DIR holds, and the versions it ran with. `before` and `after`, which `prepare.sh` checks out, are not committed.

```bash
bench-results/ann/copies/prepare.sh 7ea610f d68082e # 3232d1b for filter.txt and chain.txt
bench-results/ann/copies/run.sh DIR
# nytimes.jsonl, in a directory that py/convert.py wrote and annbench truth filled
annbench build -dir DIR -graph g16 -m 16
annbench search -dataset nytimes-256-angular -dir DIR -graph g16 -m 16 -ef 120,200 -out nytimes.jsonl -preheat 0s -min-pass 0s
```
