# Searches beside an Insert (D026)

The searches that three goroutines complete per second on a `Mutable` with no writer, beside a goroutine that inserts into another `Mutable`, and beside one that inserts into the same one, with the hnsw code of 28316c6. An `Insert` holds the write lock, which `Search` read-locks, from taking its slot until its row is linked, so the searches wait for each insert.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15.7 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute was 16.87 to 20.35, read before and after each phase (the last two columns of `run1.tsv` and `run2.tsv`); it counts the program's own threads.

`main.go` makes 151,000 unit rows of 128 Gaussian values from PCG(1, 1): 100,000 to build over, 1,000 queries and 50,000 to insert. It builds an index over the 100,000 at M 16, efConstruction 200 and seed 1 on one goroutine and makes two `Mutable`s of 150,000 slots from it with `NewMutableFrom`. Then it runs 13 phases of 5 s. In each, three goroutines search the first `Mutable` at k 10 and ef 40, taking the queries in turn, while the main goroutine sleeps (`none`) or inserts the next rows with no pause into the second `Mutable` (`other`) or into the first (`same`): `none`, then three times `other`, `none`, `same`, `none`. An `other` phase takes the CPU of the inserts from the searches without holding their lock. The last line of each file divides each writer phase's searches per second by the mean of the two `none` phases beside it.

Commands, on 2026-12-19, from 23:50:02 to 23:53:43 UTC, at the root of a checkout of 28316c6 with `main.go` in this directory:

```bash
go run bench-results/ann/insert-wait/main.go > bench-results/ann/insert-wait/run1.tsv
go run bench-results/ann/insert-wait/main.go > bench-results/ann/insert-wait/run2.tsv
```

| Searches per second against the `none` phases beside it | run 1 | run 2 |
|---|---|---|
| writer on another index | 0.69, 0.61, 0.60 | 0.72, 0.78, 0.76 |
| writer on the same index | 0.39, 0.33, 0.34 | 0.32, 0.21, 0.32 |
| load average | 17.82 to 20.35 | 16.87 to 19.00 |

With the writer on the same index the three goroutines completed 0.21 to 0.39 of the searches of the phases beside it, and their median search took 0.114 to 0.679 ms, against 0.073 to 0.100 ms with no writer. With the writer on another index, a thread as busy that holds no lock the searches take, they completed 0.60 to 0.78. The writer inserted 675 to 1,020 rows per second into the searched index and 328 to 480 into the other, where the searches it did not hold took the CPU.
