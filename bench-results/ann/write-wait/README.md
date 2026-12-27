# What the writes of a store wait for

A program replaces the documents of a store, one or 1,000 in each `Put`, while two goroutines search it without pause. At 1,000,000 rows the longest `Put` takes 9 to 10 s, nearly all of it in one repair. The repair, a save and more slots for the index each hold a write up for longer the more rows there are.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16 GB, Linux 6.18.44-fc-v5796, ext4 on a virtual disk, go1.27.5, on 2026-12-27. The rows are those of sift-128-euclidean by `L2`. A new vector is the old one moved by 0.3 of a row's length. The code is that of cbdfa86 with `parts.diff`, which times each part. Each row of the first table is one run.

| Documents | in each `Put` | replaced a second | `Put`: median | 99.9% | longest | search: 99.9% | longest | searches a second, beside / before |
|---|---|---|---|---|---|---|---|---|
| 100,000 | 1 | 750 | 1.16 ms | 13.6 ms | 0.78 s | 2.0 ms | 41.1 ms | 0.55 |
| 100,000 | 1,000 | 1,379 | 0.66 s | | 1.47 s | 4.1 ms | 24.3 ms | 0.65 |
| 1,000,000 | 1 | 481 | 1.92 ms | 7.6 ms | 9.20 s | 5.9 ms | 61.5 ms | 0.49 |
| 1,000,000 | 1,000 | 669 | 1.40 s | | 10.03 s | 10.8 ms | 31.0 ms | 0.50 |

What holds a write up, the longest of each in ms (`small.txt`, `big.txt`). The first figure is with one document in each `Put`, the second with 1,000:

| | 100,000 | 1,000,000 |
|---|---|---|
| a repair, once a ninth as many are deleted as live | 778, 788 | 9,193, 8,526 |
| of that, new lists for the neighbors of deleted nodes | 697, 707 | 8,196, 7,571 |
| of that, the ring | 57, 52 | 789, 761 |
| more slots for the index | none were needed | 422, 495 |
| a save | 32, 38 | 293, 266 |

A repair takes 3.7% to 8.1% of the time of the writes. For each replaced document a write waits until the searches under way have ended, which takes 22% of its time with one in each `Put`, and 47% to 57% with 1,000. At 1,000,000 rows it then takes 0.4 ms to take one label out of the list of all, while searches wait: 23% to 29% of the time.

## Why searches are slower beside writes

`why.txt`: 100,000 rows and one `Put` of one document each millisecond, three rounds. The figures are searches a second beside the writes over those before them.

| The writes | rounds |
|---|---|
| go to another store | 0.95, 0.90, 0.92 |
| add new documents to the store searched | 0.82, 0.84, 0.85 |
| replace documents of the store searched | 0.69, 0.67, 0.58 |

So cores and caches take 5% to 10%, a graph that changes about as much again, and the lock that a replaced document takes 13% to 27%. After the writes searches run at 0.88 to 0.91 of the rate before them, since deleted nodes are still in the graph.

## Commands

DATA and WORK are empty directories on a disk, and `sift-128-euclidean.hdf5` is the file that `annbench fetch` checks.

```bash
python -I sift.py sift-128-euclidean.hdf5 DATA
git worktree add --detach PARTS cbdfa86 && git -C PARTS apply "$PWD/parts.diff"
cp -r . PROGRAM && cd PROGRAM && go mod edit -replace "github.com/sHyanorn/vecindex=PARTS" && go build -o waits .
./waits -data DATA -dir WORK/a100 -step fill -n 100000
./waits -data DATA -dir WORK/a1000 -step fill -n 1000000   # 2 minutes
./small.sh DATA WORK ./waits > small.txt   # 2 minutes
./big.sh DATA WORK ./waits > big.txt       # 8 minutes
./why.sh DATA WORK ./waits > why.txt       # 4 minutes
```
