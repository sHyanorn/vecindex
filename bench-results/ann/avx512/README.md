# AVX-512, and rows asked for further ahead (D044, D045, D046)

The speed of a search before and after two changes to `vec`, and beside hnswlib v0.9.0 (d9b3608) over its own graph. fb9911d is v0.11.0. 4f985e4 adds the AVX-512 kernels. e910381 also asks for rows 4 to 6 KB before it needs them.

Machine: a cloud machine that shares its CPU with others, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz" with AVX-512 and a third cache of 260 MB, 16 GB, Linux 6.18.44, go1.27.5, g++ (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0. One search at a time on one CPU, the programs in turn, so only the ratios mean something. Each is the median over 16 to 60 rounds, with the lowest and highest round in `runs.txt`.

| Set, size of the rows | M, `ef` | AVX-512 over v0.11.0 | Both over v0.11.0 | Both with AVX2 alone, over v0.11.0 | v0.11.0 over hnswlib | Both over hnswlib |
|---|---|---|---|---|---|---|
| yandex, 5,000 rows, 4 MB | 16, 80 | 0.98 | 0.97 | 0.96 | | |
| yandex, 50,000 rows, 40 MB | 16, 80 | 1.01 | 1.04 | 1.02 | | |
| yandex, 100,000 rows, 80 MB | 16, 80 | 1.03 | 1.14 | 1.13 | | |
| nytimes, 297 MB | 16, 120 | 1.13 | 1.31 | 1.24 | 0.91 | 1.19 |
| sift by L2, 512 MB | 32, 40 | 1.16 | 1.50 | 1.38 | 1.11 | 1.68 |
| yandex, 800 MB, recall 0.90 | 16, 80 | 1.09 | 1.31 | 1.24 | 1.04 | 1.37 |
| yandex, 800 MB, recall 0.95 | 32, 84, hnswlib 80 | 1.10 | 1.37 | 1.27 | 1.06 | 1.42 |
| yandex, 800 MB, as S4 reads 0.95 | 32, 120, hnswlib 80 | 1.10 | 1.40 | 1.32 | 0.82 | 1.12 |

- "Both with AVX2 alone" is e910381 with `GODEBUG=cpu.avx512f=off`, so it shows the second change by itself
- hnswlib is compiled for this CPU, with AVX-512. `runs.txt` also has it compiled for AVX2
- In each row the recall of the versions of vecindex is the same, and hnswlib's within 0.004 of it but in the last, where it is 0.9517 against 0.9663
- The lowest and highest ratios lie far apart, 0.92 to 1.56 around 1.31 for instance, since other programs use the same machine

Files:

- `runs.txt`: the output of `run.sh`. The graphs have efConstruction 500 and were built on one thread, vecindex's with seed 1 and hnswlib's with seed 100, from `bench/`. The two of vecindex on yandex equal S4's to the byte. The small sets are yandex's first rows with their own graphs, and of nytimes and sift the first 1,000 queries ran
- `counts.txt`: recall and distances of both programs on yandex, and over graphs of eleven seeds
- `kernels.txt`: `vec`'s benchmarks at the three commits, by `kernels.py 1 8 fb9911d 4f985e4 e910381`
- `trials.txt`: what was tried before the choice, with loops that took the width and the distance as variables: 256 or 512 bits, VNNI, and how far ahead to ask

```bash
bench-results/ann/avx512/build.sh BIN HNSWLIB fb9911d 4f985e4 e910381   # HNSWLIB: a checkout of hnswlib
bench-results/ann/avx512/run.sh BIN DATA GRAPHS 1
```
