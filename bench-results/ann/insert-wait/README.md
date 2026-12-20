# Searches beside an Insert (D026)

The searches that three goroutines complete per second on a `Mutable` that starts with 100,000 rows, with no writer, beside a goroutine that inserts into another `Mutable`, and beside one that inserts into the same one. Up to 5914407 an `Insert` held the write lock, which `Search` read-locks, from taking its slot until its row was linked, so the searches waited for each insert. From fa3104f it links the row while searches run: it increments each node's version before and after changing the node's lists, and a search copies a list again until it reads the same even version around the copy (D026, amended 2026-12-20).

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15.7 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute was read before and after each phase (the last two columns of each `.tsv` file); it counts the program's own threads.

`main.go` makes 151,000 unit rows of 128 Gaussian values from PCG(1, 1): 100,000 to build over, 1,000 queries and 50,000 to insert. It builds an index over the 100,000 at M 16, efConstruction 200 and seed 1 on one goroutine and makes two `Mutable`s of 150,000 slots from it with `NewMutableFrom`. Then it runs 13 phases of 5 s. In each, three goroutines search the first `Mutable` at k 10 and ef 40, taking the queries in turn, while the main goroutine sleeps (`none`) or inserts the next rows with no pause into the second `Mutable` (`other`) or into the first (`same`): `none`, then three times `other`, `none`, `same`, `none`. An `other` phase takes the CPU of the inserts from the searches without holding their lock. The last line of each file gives the mean searches per second of the seven `none` phases, of the three `other` phases and of the three `same` phases, each writer's mean against the `none` mean, and the rows each `Mutable` ends with: the searched one grows by the rows inserted in the `same` phases. A line before the phases gives the heap that the searched `Mutable` adds, after a garbage collection, and then the other's, less the built index, which is garbage by then.

## The write lock: 28316c6

Commands, on 2026-12-20, from 00:50:27 to 00:55:30 UTC, at the root of a checkout of 28316c6 with `main.go` of 1d10221, which has no heap line:

```bash
go run bench-results/ann/insert-wait/main.go > bench-results/ann/insert-wait/run1.tsv
go run bench-results/ann/insert-wait/main.go > bench-results/ann/insert-wait/run2.tsv
```

| Mean searches per second | run 1 | run 2 |
|---|---|---|
| no writer, 7 phases | 4,503 | 4,494 |
| writer on another index, 3 phases | 3,316, 0.74 of no writer | 2,943, 0.65 of no writer |
| writer on the same index, 3 phases | 1,674, 0.37 of no writer | 1,593, 0.35 of no writer |
| rows of the searched index at the end, from 100,000 | 105,901 | 105,597 |
| load average | 30.03 to 32.63 | 32.18 to 37.77 |

In the two runs a writer on the same index left the three goroutines 0.37 and 0.35 of the searches per second of the phases with no writer, and a writer on another index, a thread as busy that holds no lock the searches take, 0.74 and 0.65, so with the lock they completed 0.50 and 0.54 of what they completed beside the writer that held none. Their median search took 0.140 to 0.167 ms with the writer on the same index, 0.110 to 0.125 ms with it on the other and 0.090 to 0.113 ms with no writer. The writer inserted 319 to 417 rows per second into the searched index and 151 to 205 into the other, where the searches it did not hold took the CPU; the searched index grew by 5,901 and 5,597 rows in a run, 5.9% and 5.6% of the 100,000 it started with.

## Versions per node against 5914407

`run.sh` built this directory's `main.go` in checkouts of the code named and ran the builds in turns, in four batches on 2026-12-20 from 01:38:04 to 03:13:24 UTC, each run's start and end in `times.txt`; a file is named by batch, build and pass. The versions ran as `c-versions.diff` on 5914407 in batch c and as fa3104f in batch d, which holds the label map's lock in `SearchFiltered` only around the label lookups and adds the test hooks. Every run here used the code before e87d125, which makes the same connects per insert and only moves those that link other nodes to the new node after its own.

| Batch and pass | Versions: same and other index, of no writer | 5914407: same and other | Versions: inserts per second into the searched and the other index | 5914407: inserts per second | Load average |
|---|---|---|---|---|---|
| c 1 | 1.07, 0.78 | 0.35, 0.57 | 523, 339 | 732, 253 | 17.60 to 21.71 |
| c 2 | 0.74, 0.72 | 0.29, 0.70 | 407, 299 | 1,014, 482 | 15.35 to 23.95 |
| c 3 | 0.67, 0.72 | 0.31, 0.66 | 446, 375 | 811, 325 | 18.49 to 24.22 |
| d 1 | 0.81, 0.61 | 0.29, 0.63 | 334, 227 | 637, 249 | 15.43 to 24.22 |
| d 2 | 0.74, 0.66 | 0.32, 0.72 | 327, 247 | 1,082, 380 | 15.44 to 18.55 |
| d 3 | 0.70, 0.69 | 0.29, 0.70 | 290, 254 | 885, 313 | 13.47 to 16.38 |

In each of the six passes a writer on the same index left the searches at least the share that a writer on another index left them less 0.1: 0.67 to 1.07 of the rate with no writer against 0.61 to 0.78, where with 5914407 they kept 0.29 to 0.35 against 0.57 to 0.72. The writer inserted 290 to 523 rows per second into the searched index and 227 to 375 into the other, where 5914407, whose inserts held the searches, inserted 637 to 1,082 and 249 to 482. A `Mutable` of 150,000 slots took 101,094,568 to 101,099,968 bytes of heap with the versions and 100,488,104 to 100,493,552 with 5914407: 4 bytes per slot.

## The node mutexes the versions replaced

`mutex.diff` (batch a) gave each node a mutex, which an insert held to change the node's lists and each search of a `Mutable` took to copy them, as in a parallel `Build`; `flag.diff` (batches b and c) took the mutexes only in the searches that began while an insert was linking a row.

| Batch and pass | Build | Same and other index, of no writer | 5914407: same and other | Inserts per second into the searched and the other index | 5914407: inserts per second | Load average |
|---|---|---|---|---|---|---|
| a 1 | mutex | 0.51, 0.72 | 0.15, 0.91 | 505, 894 | 1,140, 1,585 | 6.48 to 8.17 |
| a 2 | mutex | 0.80, 0.69 | 0.27, 0.74 | 109, 255 | 856, 504 | 7.64 to 21.05 |
| b 1 | flag | 0.64, 0.79 | 0.31, 0.70 | 360, 652 | 1,009, 435 | 10.42 to 13.02 |
| b 2 | flag | 0.62, 0.62 | 0.16, 0.71 | 169, 423 | 1,168, 807 | 7.49 to 15.25 |
| b 3 | flag | 0.65, 0.64 | 0.32, 0.68 | 106, 275 | 676, 294 | 12.15 to 18.81 |
| c 1 | flag | 0.68, 0.75 | 0.35, 0.57 | 116, 362 | 732, 253 | 14.94 to 20.39 |
| c 2 | flag | 0.71, 0.62 | 0.29, 0.70 | 193, 343 | 1,014, 482 | 14.50 to 20.23 |
| c 3 | flag | 0.85, 0.67 | 0.31, 0.66 | 125, 364 | 811, 325 | 16.89 to 22.99 |

The mutexes fell short of that mark in pass a 1, where a writer on the same index left the searches 0.51 against 0.72, and the flag in pass b 1, 0.64 against 0.79. With the flag the writer inserted 106 to 360 rows per second into the searched index and 275 to 652 into the other. The mutexes took 8 bytes per slot: 101,692,376 to 101,703,160 bytes for 150,000 slots.

## Searches with no writer

`nowriter_test.go`, copied into `hnsw/` of fa3104f without its build line and run with `NOWRITER=1 go test -run TestNoWriterCost -v ./hnsw`, searches a `Mutable` of 100,000 rows of 128 values at M 16 on three goroutines in 20 phases of 2 s that turn the versions on and off in turn. In two runs from 03:14:08 to 03:17:36 UTC the searches with the versions completed 0.984 and 0.987 of the searches per CPU second of the process without them, under a load average of 19.27 to 20.53 (`nowriter-1.log`, `nowriter-2.log`). `nowriter-mutex_test.go`, the same program for `mutex.diff`, gave 0.928 and 0.915 for the mutexes in two runs that ended at 01:52 and 02:30 UTC (`nowriter-mutex-1.log`, `nowriter-mutex-2.log`).
