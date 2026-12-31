# What the writes of a store wait for

A program replaces the documents of a store, one or 1,000 in each `Put`, while two goroutines search it without pause. At 1,000,000 documents the longest `Put` of one took 8.7 s, nearly all of it in one repair of the index. Now the repair goes on in parts between the writes (D077), and that `Put` takes 18 ms.

The medians of three rounds, before (d4469b9) and after (5d365f1), without the log, the writes that begin a save and those that give the index more slots:

| Documents | in each `Put` | longest `Put` | the one in the middle | documents a second | longest search |
|---|---|---|---|---|---|
| 1,000,000 | 1 | 8.7 s, 18 ms | 1.53 ms, 1.53 ms | 477, 488 | 34 ms, 25 ms |
| 1,000,000 | 1,000 | 10.8 s, 0.60 s | 1.60 s, 0.25 s | 594, 3,015 | 57 ms, 26 ms |

- [times.md](times.md) has all figures with their ranges, and what D076 asked of them before they were measured. Of 10 lines 2 are broken. All in, the longest `Put` of one document took 0.87 s where 0.6 s was asked, and 0.61 s after D079. The longest `Put` of 1,000 took 2.4 times as long as the one in the middle, where 2 was asked.
- What still grows with the store is the copy of the index when it needs more slots, 0.5 to 0.6 s at 1,000,000 documents, and the begin of a save, 0.3 to 0.4 s.
- Of the lines on what searches find 3 of 20 are broken (`compare.py`). D076 tells which, and what of it is chance.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16 GB, Linux 6.18.44-fc-v5796, ext4 on a virtual disk, go1.27.5, on 2026-12-27. The rows are those of sift-128-euclidean by `L2`. A new vector is the old one moved by 0.3 of a row's length.

## What held a write up before

With 1f494cb, one run each. The longest of each in ms (`small.txt`, `big.txt`). The first figure is with one document in each `Put`, the second with 1,000:

| | 100,000 | 1,000,000 |
|---|---|---|
| a repair, once a ninth as many are deleted as live | 778, 788 | 9,193, 8,526 |
| of that, new lists for the neighbors of deleted nodes | 697, 707 | 8,196, 7,571 |
| of that, the ring | 57, 52 | 789, 761 |
| more slots for the index | none were needed | 422, 495 |
| a save | 32, 38 | 293, 266 |

A repair took 3.7% to 8.1% of the time of the writes. For each replaced document a write waited until the searches under way had ended, which took 22% of its time with one in each `Put`, and 47% to 57% with 1,000. At 1,000,000 rows it then took 0.4 ms to take one label out of the list of all, while searches waited: 23% to 29% of the time.

Why searches are slower beside writes (`why.txt`): 100,000 rows and one `Put` of one document each millisecond, three rounds. The figures are searches a second beside the writes over those before them.

| The writes | rounds |
|---|---|
| go to another store | 0.95, 0.90, 0.92 |
| add new documents to the store searched | 0.82, 0.84, 0.85 |
| replace documents of the store searched | 0.69, 0.67, 0.58 |

So cores and caches took 5% to 10%, a graph that changes about as much again, and the lock that a replaced document takes 13% to 27%.

## Other checks

- **Kills** (`kills.txt`): 101 processes that replaced documents were killed at random moments. Every confirmed document was there, and those of the `Put` under way whole or not at all. No vector came a second time, so this does not tell what becomes of a row that is deleted and put again.
- **Versions** (`versions.txt`): indexes and a store saved amid repairs open in v0.11.1, 0.12.0 (711660e) and 0.13.0 (211c8c6). What these change and save opens again. After the load 100 rows that were deleted twice come again. With M 8 0.12.0 does not find 7 of 54,000 of them. In files of e95dd6e, which had every node that a repair takes out as a deleted row, it was 1,545 (`versions-e95dd6e.txt`). Before that the program put no row again, and showed nothing.
- **Slots** (`slots.txt`): a `Mutable` of 60,000 rows, of which half are replaced. With 1.12 slots for each row inserts find no free one and do all of a repair, 0.8 s, and with 1.15 to 1.25 they do not. Of 3,000 one-hot rows, all replaced, they do with 1.25 and not with 1.3 to 1.5. A store is not affected, since it gets more slots before it runs out.
- **Faults** (`mutants.txt`): 53, each planted alone, with the tests that fail. Two are not found, since they cost time alone: a search for a place on the ring in each insert amid a repair, and one that starts at the entry point.
- **Recall after rounds of deletes**: `rounds-before.txt`, `rounds-after.txt`, `chance.txt` with other seeds, and `exact.txt`, the rows of `lengths` that no search for them returns. `cycle.txt` has the cycle test of D021 on four draws.
- **Rows of one round** that link to each other alone: `mates.txt`, by the program that `mates.diff` adds to the tests.
- **`Open`** (`open.txt`): as fast as before, with 20 MB more in use at 1,000,000 documents.

## Commands

DATA and WORK are empty directories on a disk, and `sift-128-euclidean.hdf5` is the file that `annbench fetch` checks. `parts.diff` times each part of a write in d4469b9, its form in commit 40380a2 does so in 1f494cb, and `parts-after.diff` in 5d365f1 and bcfde58.

```bash
python -I sift.py sift-128-euclidean.hdf5 DATA
git worktree add --detach BEFORE d4469b9 && git -C BEFORE apply "$PWD/parts.diff"
git worktree add --detach AFTER 5d365f1 && patch -d AFTER -p1 -F3 < parts-after.diff
# for BEFORE and AFTER, each in a copy of this directory:
go mod edit -replace "github.com/sHyanorn/vecindex=BEFORE" -replace "github.com/sHyanorn/vecindex/bench=BEFORE/bench"
go build -o waits . && go build -o rounds ./rounds && go build -o kills ./kills

./waits -data DATA -dir WORK/a100 -step fill -n 100000
./waits -data DATA -dir WORK/a1000 -step fill -n 1000000      # 2 minutes
./run.sh DATA WORK BEFORE/waits AFTER/waits > runs.txt        # an hour
./run-grow.sh DATA WORK BEFORE/waits AFTER/waits > runs-grow.txt   # with bcfde58 in place of 5d365f1
python judge.py > times.md
./rounds DATA > rounds-after.txt                              # with each version, then
python compare.py rounds-before.txt rounds-after.txt
./rounds DATA lengths 10                                      # chance.txt, also groups and 20
./rounds DATA exact > exact.txt
./cycle.sh WORK d4469b9 b8c2d24 5d365f1 > cycle.txt
./open.sh DATA WORK BEFORE/waits AFTER/waits > open.txt
./kills DATA WORK/killed 101 > kills.txt                      # 7 minutes
go run ./slots > slots.txt                                    # 14 minutes
./versions.sh WORK v0.11.1 711660e 211c8c6 7ca6341 > versions.txt
python mutants.py > mutants.txt                               # 30 minutes
./small.sh DATA WORK ./waits > small.txt                      # with 1f494cb, as big.sh and why.sh
```
