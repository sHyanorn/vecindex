# Search wait during a repair (D026)

The longest time a search waits while a `Mutable` repairs at the share 0.1, and the repair's own time, with the code of ccdf77e, where a repair held the lock from start to end, and of 3ea0815, where it holds it only to write its new lists.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15 GiB, Linux 6.18.44-fc-v2836, go1.27.3. The load average from other processes was 13 to 19 during the runs (the `#` lines of `final.log`).

`main.go` builds, once, a `Mutable` of 100,000 slots at M 16, efConstruction 200 and seed 1 over 100,000 unit rows of 100 Gaussian values (`NormFloat64` from PCG(1, 1)), inserted in order, and saves it to the file `-file` names. Each run loads that file with `ReadMutable` on 2 repair workers, sets the repair share 0.1, deletes 9,999 labels drawn by PCG(2, run), starts the search goroutines (`-searchers`; k 10, ef 40, each search timed), waits 0.5 s, times the 10,000th delete, which reaches the share and repairs, and searches 0.5 s more.

Commands, on 2026-12-18:

```bash
./measure-head -file idx.bin -runs 0   # 13:03:48 UTC, 33.9 s; idx.bin SHA-256 f76956baf156a34e5ed15070cb3b76808d13f93d1e31ee1413965e0e6a554356
./run.sh                               # 13:09:54 to 13:12:48 UTC; writes final.log and final-instr.err
```

`run.sh` runs three builds of `main.go` in turns: five passes of two runs each with two search goroutines, then three passes of two runs of `old` and `head` with none. The binaries were built with `go build` in a module of their own whose `replace` directive pointed at a checkout of ccdf77e (`measure-old`), of 3ea0815 (`measure-head`), and of 3ea0815 with `instr.diff` applied (`measure-instr`), which prints the wait for the write lock and the writes of each repair to stderr (`final-instr.err`). Rebuilt from the same checkouts after the runs, they have the same SHA-256: 7b915a806d0780a4ccd3d84af73fdc8a927a3d099b391b171c000271aee12866, e8e68f1b4aeb62cff8b148ec11d7a093158daea819a15b088f827487960b7827 and 501c3a5a19197097ac362ebf13627b3150e6625e7a47eb4f06e52e88fe1c1c10. `main.go` here is the program they were built from with its first comment rewritten and the build line added, so that the module's packages leave it out. To run it on a checkout, copy it there and run `go run main.go -file idx.bin -runs 2 -searchers 2`.

Columns of `final.log`: build, search goroutines, pass and run, then the program's: the repair's time; the longest search that overlapped the repair and the number of those searches; the longest, the 99.9th percentile and the median of the searches outside the repair, and how many of them took over 5 ms; times in ms. With no search goroutine, only the repair's time.

| Ten runs each, two search goroutines | ccdf77e | 3ea0815 |
|---|---|---|
| repair | 1.49 to 2.59 s | 2.62 to 4.61 s |
| longest search during the repair | 1.50 to 2.59 s | 24 to 52 ms |
| longest search outside the repair | 13 to 28 ms | 16 to 32 ms |
| median search outside the repair | 0.075 to 0.096 ms | 0.083 to 0.094 ms |

With no search goroutine, six runs each, the repair took 1.84 to 2.35 s at ccdf77e and 2.10 to 2.73 s at 3ea0815. In the `instr` runs a repair waited 0.1 to 6.3 ms for the write lock and wrote for 4.5 to 12.7 ms.

## The write lock held only to swap the new lists in (2f7ffeb)

From 2f7ffeb a repair writes its new lists into copies of the link arrays and takes the write lock only to swap the copies in. The same measurement, before (37c2db2, which still writes the lists under the lock as 3ea0815 did) and after, with two and with four search goroutines.

Machine: the same kind of cloud machine, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15 GiB, Linux 6.18.44-fc-v2836, go1.27.3. The load average from other processes was 14.6 to 28.0 during the runs (the `#` lines of `swap.log`).

Commands, on 2026-12-18:

```bash
./measure-before -file idx.bin -runs 0   # 19:22:43 to 19:23:36 UTC; idx.bin SHA-256 f76956baf156a34e5ed15070cb3b76808d13f93d1e31ee1413965e0e6a554356, as above
./swap-run.sh                            # 19:25:58 to 19:38:56 UTC; writes swap.log and swap-instr.err
./alloc-before idx.bin; ./alloc-after idx.bin   # 19:41:08 to 19:41:30 UTC; alloc.log
```

`swap-run.sh` runs four builds of `main.go` in turns, five passes of two runs each with two search goroutines and then four: `before` from 37c2db2, `after` from 2f7ffeb, and each with an instrumentation that prints to stderr the repair's wait for the write lock and how long it held it (`swap-instr.err`, each line led by build, search goroutines and pass): `instr.diff` applied to 37c2db2 (`before-instr`) and `swap-instr.diff` to 2f7ffeb (`after-instr`). They were built as above, with `replace` pointed at a `git archive` of each commit; SHA-256 39638a5c7de6ef738f72432d9023cd33ff21eb66831d9a80425f9e8022d4365a, 441636285284476a9d5494e6658fb54320f851b237098f14070d00f94ef06689, fee3586d3cbdc15f3101b6a5661a009a85becce1510213509af86b0f5271ede9 and ba302a51ab69e6f329c65e8790f65b9374bd850578e432734a043ddff9cee663. `alloc.go`, built the same way from each commit (`alloc-before` 122bf21c956e6ab534abedaebfb50e0c2d5947a99f9dfbdcd3077135470f1fa2, `alloc-after` f42a1ecf5b2540d437a81f9f302d5294811bde7fe6d922fd7d3113f518ef1a1c), loads the same file, deletes as `main.go` does and prints what the repair allocated, three runs each with no search goroutine. Rebuilt from the same archives after the runs, all six binaries have the same SHA-256. `swap.log` has the columns of `final.log`, led by build, search goroutines and pass.

| Ten runs each | 37c2db2 | 2f7ffeb |
|---|---|---|
| write lock held, two goroutines searching (`instr`) | 6.2 to 37.1 ms | 0.07 to 0.75 µs |
| write lock held, four goroutines searching (`instr`) | 6.1 to 32.8 ms | 0.16 to 0.80 µs |
| wait for the write lock, two and four goroutines (`instr`) | 0.1 to 25.6 ms | 0.1 to 37.8 ms |
| longest search during the repair, two goroutines | 28 to 72 ms | 32 to 84 ms |
| longest search outside the repair, two goroutines | 14 to 35 ms | 20 to 48 ms |
| longest search during the repair, four goroutines | 72 to 194 ms | 81 to 152 ms |
| longest search outside the repair, four goroutines | 32 to 64 ms | 36 to 68 ms |
| allocated by the repair, no search goroutine (three runs) | 78.93 MiB | 13.39 MiB |

The hold fell from milliseconds to under a microsecond, and the longest search during a repair did not fall with it. At this load the system pauses a search for tens of milliseconds, as the searches outside the repair show; the repair's two workers take CPU from the searches; and the swap first waits for the searches running when it starts, up to 37.8 ms here, while `sync.RWMutex` holds every new search behind it. The copies take 4(2M+1) bytes per slot for layer 0, 4 bytes per upper-layer slot (114,308 here) and two marks per slot, 13.9 MB in all, in place of the buffers the lists were collected in.
