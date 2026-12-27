# Filling a store, before and after InsertAll (D066 to D068)

200,000 rows of sift-128-euclidean go into package `store` by `Put`, 100 or 1,000 at a time or all at once, into a new store and into one that has 200,000 other rows. ff5d54b inserts them one after the other. The version with `InsertAll` takes a third of the time, with the same recall.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16 GB, Linux 6.18.44-fc-v5705, ext4 on a virtual disk, go1.27.5, on 2026-12-27. The two versions took turns over three rounds, each run in a process of its own, with nothing else running but light editing. A figure is the median, with the lowest and the highest in brackets, and the last column is that of the ratios within the rounds.

Into a new store, in seconds, the median of the rounds and the lowest and highest, with cbdfa86 (`runs-first.txt`; all tables are in [times.md](times.md)):

| Documents in each `Put` | ff5d54b | with `InsertAll` | after / before |
|---|---|---|---|
| 100 | 39.57 (37.16 to 41.67) | 14.51 (13.42 to 15.37) | 0.37 (0.36 to 0.37) |
| 1,000 | 36.53 (35.14 to 38.12) | 12.79 (12.33 to 14.30) | 0.35 (0.35 to 0.38) |
| all | 37.39 (36.41 to 40.95) | 11.56 (11.18 to 13.44) | 0.31 (0.31 to 0.33) |
| one, of 40,000 | 9.91 (9.74 to 11.98) | 10.30 (9.57 to 12.25) | 1.02 (0.98 to 1.04) |

`Build` makes the index alone in 8.76 to 9.12 s.

`InsertAll` changed after that (D069). The new form, f98d628, was timed on another machine of the same description that is slower: `Build` takes 12.5 to 13.4 s there. It takes 20.2, 17.3 and 16.0 s for the first three lines, and ff5d54b 60.0, 55.5 and 56.4 s (`runs.txt`). In turns with cbdfa86 it takes 0.98 to 1.01 times as long (`runs-cbdfa86.txt`).

In the runs beside others two goroutines search without pause and a third puts one document every 20 ms. The fill gets fewer cores there and takes 23.4 s for 36.4, 1,000 at a time. The longest search was 13 to 16 ms, and 8 to 44 with ff5d54b. The other `Put` waits for the whole `Put` before it, as with ff5d54b: up to 0.44 s for 0.50, and with all rows in one `Put` 21 s for 35.

## Where the time went

In ff5d54b the graph takes 93% to 97% of the time of batches of 100 and more, on one core. With one document in each `Put` it takes 57%, and the sync of each 35%. No write waits for a lock (`parts.txt`, by `parts.diff`, which counts the seconds of each part).

With `InsertAll` the search for neighbors takes 32.4 s of the cores and the linking, on one core, 1.9 s (`profile.txt`, for 1,000 at a time).

## Recall

`recall.txt` has the comparison of D066: over the same rows and levels an index by `Insert` and one by `InsertAll`, in the mean over three draws. It is nowhere more than 0.0009 lower, where 0.003 is allowed.

## Kills

`kills.txt`: 100 processes that put documents in calls of 100, 1,000 or 10,000 were killed 0.3 to 2.8 s after their start. After each kill `Open` found every document that had been confirmed, with its vector. Of the call under way it found all 82 times and nothing 18 times, and never a part. A kill leaves what the kernel has not written to the disk yet, so this does not show what a power cut does.

## Versions

`versions.txt`: v0.11.1, 0.12.0 (711660e) and this version each filled a store of 30,000 rows and ended it by `Close` and as a kill does. Each opened all of them, with every document and its vector, and found all 150 rows that it searched for.

## Faults planted

`mutants.txt`: each line is a fault that `mutants.py` puts into a copy of the code, the tests that fail then and what one of them says. Each is found. A sync that is left out would not be, since a kill does not lose what the kernel holds.

## Commands

`sift.py` takes the rows from the file that `annbench fetch` checks. DATA is its output, and WORK an empty directory on a disk.

```bash
python -I sift.py sift-128-euclidean.hdf5 DATA
./run.sh DATA WORK runs.txt                     # 35 minutes; started again it goes on
./parts.sh DATA WORK > parts.txt                # 7 minutes, after run.sh, whose WORK it uses
go run . -data DATA -dir WORK/db -prof fill.prof   # profile.txt has the lines on hnsw and store of go tool pprof -top -cum
go run ./recall DATA > recall.txt               # 8 minutes
go run . -data DATA -dir WORK/killed -step kill -n 100 > kills.txt
./versions.sh DATA WORK > versions.txt
python3 times.py > times.md
python3 mutants.py > mutants.txt                # 4 minutes
```

`run.sh` was stopped once after 68 of its 72 runs, by a time limit of 30 minutes, and went on with the last ones.
