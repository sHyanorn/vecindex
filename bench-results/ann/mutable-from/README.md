# A Mutable from a built index against an Insert per row (D031)

The time to get a `Mutable` that holds 100,000 rows: `NewMutableFrom` on an index from `Build`, against `NewMutable` and an `Insert` of each row in order, in one process, with the hnsw code of 0585dbd.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15.7 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute from other processes was 17.02 to 24.07, read before and after each step (`run1.tsv`).

`main.go` takes 100,000 rows of 100 values from `ann.Synth(100000, 100, 1)` (bench/ann/synth.go) and the configuration M 16, efConstruction 200, seed 1, `Build` on 4 goroutines, capacity 110,000. Each of three repetitions times `Build`, `NewMutableFrom` on the index it built, and `NewMutable` with an `Insert` per row; the second repetition inserts first. Each step runs after `runtime.GC()`; its wall time is from `time.Now`, its CPU time is the process's user and system time from `getrusage`, and the load is the first field of `/proc/loadavg`. After each repetition the program checks that both `Mutable`s hold 100,000 rows and that the one from the index returns the index's hits for 100 of the rows as queries at k 10 and ef 40.

Command, on 2026-12-19, from 17:23:56 to 17:29:58 UTC:

```bash
./mfrommeasure -rows 100000 -dim 100 -reps 3 -workers 4 > run1.tsv
```

The binary was built with `go build -mod=mod -o mfrommeasure .` from this `main.go` in a module of its own whose `replace` directives pointed at a checkout whose `hnsw` package is that of 0585dbd; the binary was not kept. `go.mod` here points at this repository instead, so on a checkout the same run is:

```bash
cd bench-results/ann/mutable-from && go run . -rows 100000 -dim 100 -reps 3 -workers 4
```

| Repetition, step | wall s | CPU s | load before | load after |
|---|---|---|---|---|
| 1, Build | 64.249 | 43.203 | 17.76 | 21.53 |
| 1, NewMutableFrom | 0.131 | 0.037 | 21.53 | 21.53 |
| 1, Insert per row | 70.246 | 40.622 | 21.53 | 24.07 |
| 2, Insert per row | 63.623 | 38.834 | 24.07 | 20.80 |
| 2, Build | 49.374 | 38.538 | 20.80 | 18.61 |
| 2, NewMutableFrom | 0.115 | 0.036 | 18.61 | 18.61 |
| 3, Build | 60.499 | 40.660 | 18.61 | 20.66 |
| 3, NewMutableFrom | 0.072 | 0.025 | 20.66 | 20.66 |
| 3, Insert per row | 53.253 | 37.699 | 20.66 | 17.02 |

An `Insert` per row took 536, 553 and 740 times the wall time of `NewMutableFrom` and 1,098, 1,079 and 1,508 times its CPU time. At this load `Build` on four goroutines took more wall time than CPU time, 49 to 64 s against 39 to 43 s, and 0.99 to 1.08 times the CPU time of the inserts; `Build` with `NewMutableFrom` took 0.78 to 1.14 times their wall time.
