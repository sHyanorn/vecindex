# Filling a store, before and after InsertAll (D066 to D068)

200,000 rows of sift-128-euclidean go into package `store` by `Put`, 100 or 1,000 at a time or all at once, into a new store and into one that has 200,000 other rows. 26489b8 inserts them one after the other. The version with `InsertAll` takes 0.28 to 0.36 times as long, with the same recall.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz" (family 6, model 207), 16 GB, Linux 6.18.44-fc-v5796, ext4 on a virtual disk, go1.27.5, on 2026-12-27. The two versions took turns over three rounds, each run in a process of its own, with nothing else running. A figure is the median, with the lowest and the highest in brackets, and the last column is that of the ratios within the rounds.

Into a new store, in seconds, with the form of D069 (`runs.txt`; all tables are in [times.md](times.md)):

| Documents in each `Put` | 26489b8 | with `InsertAll` | after / before |
|---|---|---|---|
| 100 | 59.99 (57.03 to 61.50) | 20.22 (19.46 to 20.63) | 0.34 (0.33 to 0.34) |
| 1,000 | 55.48 (54.28 to 59.58) | 17.28 (16.89 to 17.84) | 0.31 (0.30 to 0.31) |
| all | 56.40 (54.63 to 56.70) | 15.97 (15.17 to 16.54) | 0.28 (0.28 to 0.29) |
| one, of 40,000 | 18.03 (15.00 to 18.28) | 17.48 (15.65 to 19.07) | 1.04 (0.96 to 1.06) |

`Build` makes the index alone in 12.5 to 13.4 s.

The first form, 1f494cb, was timed on a faster machine, of which only the same name of the CPU is known. There `Build` took 8.8 to 9.1 s, and the first three lines were 14.5, 12.8 and 11.6 s for 39.6, 36.5 and 37.4 s with 26489b8 (`runs-first.txt`). On the slower machine and in turns the new form takes 0.98 to 1.01 times as long as 1f494cb (`runs-1f494cb.txt`).

In the runs beside others two goroutines search without pause and a third puts one document every 20 ms:

- The fill gets fewer cores, and takes 30.8 s for 54.1, 1,000 at a time. The longest search was 17 to 61 ms, and 8 to 34 with 26489b8. The other `Put` waits for the whole `Put` before it, as with 26489b8: up to 0.53 s for 0.78, and with all rows in one `Put` 28 s for 50.
- 100,000 documents that get the vectors of other rows, 1,000 at a time, take 63.6 s for 69.5, and without the others 17.2 s for 39.2. Each document that takes the place of another waits for the searches that run then.
- Put again with the vectors that they have they take 41.8 s for 41.7, and 3.1 s without the others with both versions. A row that the index has already becomes a copy of it and looks for no neighbors.

## Where the time went

In 26489b8 the graph takes 93% to 97% of the time of batches of 100 and more, on one core. With one document in each `Put` it takes 57%, and the sync of each 35%. No write waits for a lock (`parts.txt`, by `parts.diff`, which counts the seconds of each part, one run each on the faster machine).

With `InsertAll` the search for neighbors takes 44.9 s of the cores and the linking, on one core, 2.2 s (`profile.txt`, for 1,000 at a time).

## Recall

`recall.txt` has the comparison of D066: over the same rows and levels an index by `Insert` and one by `InsertAll`, in the mean over three draws. It is nowhere more than 0.0010 lower, where 0.003 is allowed. `recall-small.txt` has that of D069 with small M and `EfConstruction`, where it is nowhere lower, and `recall-small-1f494cb.txt` the same of 1f494cb.

## Kills

`kills.txt`: 100 processes that put documents in calls of 100, 1,000 or 10,000 were killed 0.3 to 2.8 s after their start. After each kill `Open` found every document that had been confirmed, with its vector. Of the call under way it found all 87 times and nothing 13 times, and never a part. A kill leaves what the kernel has not written to the disk yet, so this does not show what a power cut does.

## Versions

`versions.txt`: v0.11.1, 0.12.0 (711660e) and this version each filled a store of 30,000 rows and ended it by `Close` and as a kill does. Each opened all of them, with every document and its vector, and found all 150 rows that it searched for.

## Faults planted

`mutants.txt`: each line is a fault that `mutants.py` puts into a copy of the code, the tests that fail then and what one of them says. Each is found. A sync that is left out would not be, since a kill does not lose what the kernel holds.

## Commands

`sift.py` takes the rows from the file that `annbench fetch` checks. DATA is its output, and WORK an empty directory on a disk.

```bash
python -I sift.py sift-128-euclidean.hdf5 DATA
./run.sh DATA WORK runs.txt                     # 65 minutes; started again it goes on
./run.sh DATA WORK2 runs-1f494cb.txt 1f494cb    # 8 minutes
./parts.sh DATA WORK > parts.txt                # 7 minutes, after run.sh, whose WORK it uses
go run . -data DATA -dir WORK/db -prof fill.prof   # profile.txt has the lines on hnsw and store of go tool pprof -top -cum
go run ./recall DATA > recall.txt               # 8 minutes
go run ./recall DATA small > recall-small.txt   # 2 minutes
go run . -data DATA -dir WORK/killed -step kill -n 100 > kills.txt
./versions.sh DATA WORK > versions.txt
python3 times.py > times.md
python3 mutants.py > mutants.txt                # 4 minutes
```

`run.sh` was stopped once amid `runs-first.txt`, by a time limit, and went on with the last 4 of its 72 runs. In `runs.txt` the 12 runs with other vectors came 11 minutes after the others.
