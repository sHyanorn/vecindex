# Every row in reach (D055, D056)

Which change keeps the rows that pruning cuts off in reach of every search, also where rows differ in length by `InnerProduct`. D055 fixed the rule before two candidates were compared. **No candidate passes. The ring is the only one that breaks none of points 1, 2, 3 and 5, but it breaks point 4: builds are within the lines, and on one of 31 inputs the longest `Insert` takes 2.6 times as long, where twice is allowed.** **By D057, which amends that part of point 4 for this version, it holds:** by the least of ten times the insert that costs most costs at most 1.90 times as much. That is on 400 one-hot rows with M 4, and near enough to the line that other runs can come out above it (`pauses.txt`). The files of the ring are of b1694db, but for `mutants.txt` and those whose names end in `-first` or `-second`. [tables.md](tables.md) has all counts, and marks each that breaks the rule. `tables.py` makes it from the files here.

| Candidate | Lost rows (1) | Recall by `InnerProduct` (2) | Rows found (3) | Time (4) | Memory and files (5) | Lines of `hnsw/` (6) |
|---|---|---|---|---|---|---|
| `ring` | 0 | at most 0.0091 below on the rows moved by 0.3, 0.0007 elsewhere | yes | builds within the lines; **the longest `Insert` over twice on one of 31 inputs**, by D057 on none | 4 bytes a row, the same files; opening gives the lost rows back | 3,339 |
| `detour-mended` (a027ef5) | 0 | **up to 0.47 below** | it sets the line | | **opening does not** | 3,403 |
| `detour-split` | 0 of the sets by `L2` | as 711660e | as a027ef5 | | **opening does not** | 3,407 |
| 711660e | **9,793 of 49,900 after a build, 21,588 after ten rounds** | it sets the line | **no** | it sets the line | **opening does not** | 2,977 |

An empty place was not judged, since the candidate fails on another point. Lines are those of the Go files without tests.

## What was measured

- `noise.txt`: how far another draw of the levels moves 711660e on the sets of point 2. The lines of the rule come from it.
- `groups.txt`, `churn.txt`, `parallel.txt`, `writers.txt`, `center.txt` and `real.txt`: the sets of D053, as in [near-copies](../near-copies), whose `main.go` measures here too.
- `apart.txt`: 3,000 one-hot rows, all at one distance. `uneven.txt`: the sets of point 2, over ten seeds.
- `time.txt`: builds, repairs and searches in turns. `slowest.txt` and `onehot.txt`: the longest single `Insert`, five runs of each version in turns, as D055 asks. `slowest-first.txt` and `onehot-first.txt`: the same of ffefa31. For `slowest-first.txt` the two versions ran at once, each on two CPUs of its own. `open.txt`: how long it takes to open 1,000,000 rows, and 499,000 of which every sixth is lost.
- `pauses.txt`: what an `Insert` costs, for D057, by ten runs in turns on draw 58, and how near that is to the line. `load.txt`: what the machine does by itself before and after them. The times above have no such record, since `load.sh` was broken when they were taken. Two starts of `pauses.sh` were stopped before their first run ended, one for that and one since `time.sh` ran beside it, and nobody looked at what they had written. Beside the one that counts nothing ran but one commit, in its first run.
- `pauses-first.txt`: the same inserts ten times by each version in turns, to tell what an insert costs from what stops it. It was made after point 4 was broken, and does not take the place of the rule. ffefa31's longest insert costs more than twice as much on two inputs: 1.14 ms for 0.21 ms in groups of 300, where one insert searched to the end for each of eight links, and 0.04 ms for 0.02 ms on 400 one-hot rows with M 4. The rest is what stops an insert from outside, and by the median of five runs 711660e would break the line of point 4 over itself on at least one of the 31 inputs in 82% of all cases. So D057 judges b1694db by the least times, beside D055.
- `files.txt`: v0.11.1, 711660e and the ring write the same bytes for the same rows and changes, and open each other's files.
- `churn-second.txt` and `uneven-first.txt`: where the first two versions of the ring broke the rule (D056).
- `published.txt`: the two graphs of S4 in [BENCHMARKS.md](../../../docs/BENCHMARKS.md) whose lists do not lead to every row.
- `placing.txt`: ways to place a row on the ring that were tried, on draws that the tables do not use.
- `twice.txt`: how often a027ef5 writes a link twice, and `detour-mended` does not.
- `mutants.txt`: each part of the ring taken out once, and the tests that fail then. None fails for two: the order of the two writes that put a node on the ring, which a search would have to read between, and where an insert starts to look for a place, which shows only at the size of `placing.txt`.
- `oldstore/` wrote the store of v0.11.1 in `store/testdata`.

## Commands

On 2026-12-25, on a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 15 GB, Linux 6.18.44-fc-v5705, go1.27.5. The times were taken with nothing else running. Counts are the same each time but after builds on 4 goroutines.

```bash
cd bench-results/ann/near-copies
./prepare.sh base 711660e
./prepare.sh ring b1694db86e67ec25e9292232d99084c6cf41f6ec
./prepare.sh detour-mended 711660e detour-mended.diff
./prepare.sh detour-split 711660e detour-split.diff
cd ../ring
./noise.sh                                          # before D055
./run.sh SETS base detour-mended detour-split ring  # SETS as for near-copies/run.sh; two hours
./files.sh && ./placing.sh && ./twice.sh && python3 mutants.py > mutants.txt
./time.sh SETS DIR                                  # with nothing else running; two hours
./pauses.sh                                         # the same
./published.sh SETS DIR
python3 tables.py > tables.md
```
