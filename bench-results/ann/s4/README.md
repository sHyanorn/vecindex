# S4: v0.11.0 on two rented servers (D042)

`avx2/` is the first machine: an AMD EPYC 7713, which has no AVX-512, 2026-12-23, 14:25:48Z to 22:21:38Z, at commit 369c745 by `bash bench/s4-slot.sh start` with `CAP=54000`. The SHA-256 of the archive the script made is 54d81c82176feb2e05c9bf4624fa0eb30dacb6a63138d72e990a03f138ff2e0b. The records name that commit 8fc2782, its id before it came into main.

`avx512/` is the second machine: an AMD EPYC 9655P, which has AVX-512, 2026-12-24, 05:36:56Z to 08:36:14Z, at the same commit with `CAP=23400`, on sift and glove. The SHA-256 of its archive is f053835f587d8f30b746d0b46d8813d136da38db6a095438d8f841572e2c5869.

Of each archive this leaves out the marks of finished steps (`done`), the second of the start (`start-epoch`) and the programs' output (`slot.log`), which the records repeat.

The results are in [BENCHMARKS.md](../../../docs/BENCHMARKS.md#s4-v0110-on-two-rented-servers), the rules and their outcome in D042.

| File | What it holds |
|---|---|
| `commit`, `builds.tsv`, `l2.tsv` | the commit that was timed and, per program, its library, the SHA-256 of its binary and its `bench/` tree |
| `machine.txt`, `cores.txt` | the CPU, the container's limits, the compiler; per CPU the first CPU of its core and whether the run could use it |
| `log.txt` | every step and round with its time |
| `pilot/` | the pilot's records and report |
| `build/`, `graphs.sha256` | the seconds of each build beside seven others, and the graphs |
| `plan.tsv` | the `ef` values of each program, and those of hnswlib's batch passes |
| `slot-<set>/rec/` | the passes, one JSON line each, and the untimed passes they are checked against |
| `slot-<set>/cpu.tsv` | per pass its CPU, how busy it, its core's other CPU and the whole server were, and its clock |
| `slot-<set>/report.txt`, `report/` | the report of one set |
| `report.txt`, `report/` | the report over sift and glove, which D030's rules read |
| `all.txt`, `all/` | the report over all sets of the machine, whose tables BENCHMARKS.md holds |

CI makes every report again from the records and requires the same bytes. The archives' `all/` also gave the outcome of D018's rule, which judges S3's changes and does not apply here (D042), so `all/` is made without it.

## How the first server ran

- `bench/s4-slot.sh` at 369c745, whose `hnsw` and `vec` are those of fb9911d, version 0.11.0. It ended by itself after 7.93 h. Its deadline was set to 15 h where D042 says 16, and was not reached
- The container had 8 logical CPUs of 256, which are 4 cores: 21, 36, 56 and 64 with 149, 164, 184 and 192. The passes ran on 149, 184, 36 and 64, at 3.1 GHz
- Go 1.27.3; hnswlib built by g++ 13.3.0 for `znver3`, without an instruction on 512-bit registers; transparent huge pages on `madvise`
- The pilot had 5 and 6 of 6 valid passes, their QPS within 7.2% and 4.3%
- On sift, vecindex's program has the `bench/` of 369c745 (`l2.tsv`), where D042 names that of 9abae61, which knows no L2. The code that times a search is the same in both
- The six graphs of v0.4.0 and the six of hnswlib on S1's sets equal S1's to the byte

| Slot | Time, UTC | Load at start over 1, 5 and 15 minutes | Valid timed passes | vecindex | v0.4.0 | hnswlib | hnswlib, batch | Sentinel median, Go and Python |
|---|---|---|---|---|---|---|---|---|
| S4-sift | 15:50:02 to 16:36:09 | 60.88, 62.53, 60.43 | 89 of 107 | 26 of 43 | does not run | 45 of 46 | 18 of 18 | 2.282 ms, 1.610 ms |
| S4-glove | 16:36:27 to 19:01:09 | 42.20, 61.27, 64.50 | 218 of 267 | 57 of 83 | 63 of 83 | 82 of 83 | 16 of 18 | 2.229 ms, 1.594 ms |
| S4-yandex | 19:01:28 to 20:15:27 | 87.53, 83.25, 87.77 | 165 of 181 | 48 of 56 | 52 of 56 | 52 of 56 | 13 of 13 | 2.212 ms, 1.619 ms |
| S4-nytimes | 20:15:42 to 22:21:36 | 92.13, 88.68, 82.11 | 198 of 232 | 57 of 72 | 61 of 72 | 66 of 72 | 14 of 16 | 2.216 ms, 1.607 ms |

- The load is the whole server's, whose CPUs were 22% busy in the median pass. The other CPU of a pass's core was 0.5% busy in the median, 2.5% or less in 95 of 100 passes and 15% at most (`cpu.tsv`)
- The highest median sentinel of a slot is 3.2% above the lowest in Go and 1.6% in Python, so no set is void
- Two points have two valid passes after four further rounds: glove, v0.4.0 at M 32 and `ef` 200, and sift, vecindex at M 16 and `ef` 20. Neither is a figure of BENCHMARKS.md. All others have three or more
- The Go sentinel found more passes slow than the Python one: 101 of 465 invalid against 16 of 322, all of them slower than the median. So a slow time could strike out a pass of vecindex and leave hnswlib's. Counted without striking out any pass, the eight ratios move by 0.04 at most: yandex at 0.95 falls from 0.80 to 0.77, and both ranges of nytimes grow wider than a quarter. Median r on glove is 1.013
- On glove at recall 0.90, whose ratio is void, three of hnswlib's five passes ran at 1,670 to 2,035 QPS and two at 2,147 and 2,234
- The range of the ratio to v0.4.0 on yandex at 0.95 is 1.2497 wide, just inside the quarter that D042 allows
- The steps between the `ef` values weigh in nytimes' ratios to v0.4.0, 1.37 at 0.90 and 0.92 at 0.95. Read on a straight line between the points, log QPS over recall, they are 1.09 and 1.05. This reading was not registered

hnswlib's batch passes at the points of its figures, over its single-query passes. Above 1.03 they are used:

| Dataset | At recall 0.90 | At recall 0.95 |
|---|---|---|
| sift-128-euclidean | M 32, ef 20: 1.037, used | M 32, ef 40: 1.015 |
| glove-100-angular | M 32, ef 120: 0.958 | M 16, ef 600: 1.049, used |
| yandex-200-cosine | M 16, ef 80: 1.025 | M 32, ef 80: 0.990 |
| nytimes-256-angular | M 16, ef 120: 1.033, used | M 16, ef 400: 0.946 |

## How the second server ran

- `bench/s4-slot.sh` at 369c745, as on the first, with sift and glove. It ended by itself after 2.99 h, before its deadline of 6.5 h
- Two servers rented before it failed the pilot and were given back. The QPS of the same setting lay 13% to 16% apart there, where D042 allows 10%
- The pilot had 6 and 6 of 6 valid passes, their QPS within 2.6% and 2.3%
- The container had 8 logical CPUs of 192, which are 4 cores: 9, 27, 68 and 82 with 105, 123, 164 and 178. The passes ran on 27, 164 and 178, at 4.5 GHz
- Go 1.27.3; hnswlib built by g++ 13.3.0 for `znver4`, with 205 instructions on 512-bit registers; transparent huge pages on `madvise`
- The graphs of vecindex equal the first server's to the byte, and so do hnswlib's on sift. hnswlib's two on glove differ, and its untimed passes return the same IDs as there

| Slot | Time, UTC | Load at start over 1, 5 and 15 minutes | Valid timed passes | vecindex | v0.4.0 | hnswlib | hnswlib, batch | Sentinel median, Go and Python |
|---|---|---|---|---|---|---|---|---|
| S4-sift | 06:20:20 to 06:58:57 | 39.04, 48.09, 63.45 | 76 of 98 | 29 of 38 | does not run | 34 of 42 | 13 of 18 | 1.233 ms, 0.779 ms |
| S4-glove | 06:58:57 to 08:36:13 | 21.92, 28.88, 34.98 | 196 of 219 | 60 of 68 | 62 of 68 | 61 of 68 | 13 of 15 | 1.232 ms, 0.773 ms |

- The server's CPUs were 13% busy in the median pass. The other CPU of a pass's core was 0.4% busy in the median and 10% at most (`cpu.tsv`)
- The highest median sentinel of a slot is 0.1% above the lowest in Go and 0.8% in Python, so no set is void. Every point has three valid passes or more
- 23 of 174 Go passes and 22 of 143 Python passes are invalid. Counted without striking out any pass, the four ratios to hnswlib move by 0.04 at most, and both ranges of sift grow wider than a quarter
- No batch pass of hnswlib is used. At the points of its figures they ran at 1.010 and 0.975 of the single queries on sift and at 1.023 and 0.975 on glove
