# Searches beside an Insert (D026)

The searches that three goroutines complete per second on a `Mutable` that starts with 100,000 rows, with no writer, beside a goroutine that inserts into another `Mutable`, and beside one that inserts into the same one, with the hnsw code of 28316c6. An `Insert` holds the write lock, which `Search` read-locks, from taking its slot until its row is linked, so the searches wait for each insert.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15.7 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute was 30.03 to 37.77, read before and after each phase (the last two columns of `run1.tsv` and `run2.tsv`); it counts the program's own threads.

`main.go` makes 151,000 unit rows of 128 Gaussian values from PCG(1, 1): 100,000 to build over, 1,000 queries and 50,000 to insert. It builds an index over the 100,000 at M 16, efConstruction 200 and seed 1 on one goroutine and makes two `Mutable`s of 150,000 slots from it with `NewMutableFrom`. Then it runs 13 phases of 5 s. In each, three goroutines search the first `Mutable` at k 10 and ef 40, taking the queries in turn, while the main goroutine sleeps (`none`) or inserts the next rows with no pause into the second `Mutable` (`other`) or into the first (`same`): `none`, then three times `other`, `none`, `same`, `none`. An `other` phase takes the CPU of the inserts from the searches without holding their lock. The last line of each file gives the mean searches per second of the seven `none` phases, of the three `other` phases and of the three `same` phases, each writer's mean against the `none` mean, and the rows each `Mutable` ends with: the searched one grows by the rows inserted in the `same` phases.

Commands, on 2026-12-20, from 00:50:27 to 00:55:30 UTC, at the root of a checkout of 28316c6 with `main.go` in this directory:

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
