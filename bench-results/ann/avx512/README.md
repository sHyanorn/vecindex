# AVX-512, and rows asked for further ahead (D044, D045, D046)

The speed of a search before and after two changes to `vec`, and beside hnswlib v0.9.0 (d9b3608) over its own graph. fb9911d is v0.11.0. c05246c adds the AVX-512 kernels. a085513 also asks for rows up to 6 KB before it needs them.

Machine: a cloud machine that shares its CPU with others, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz" with AVX-512 and a third cache of 260 MB, 16 GB, Linux 6.18.44, go1.27.5, g++ (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0. The programs run in turn, so only the ratios mean something. Each is the median over 18 to 300 rounds in 2 to 10 starts, and `runs.txt` has the lowest and highest round.

| Set, size of the rows | M, `ef` | AVX-512 over v0.11.0 | Both over v0.11.0 | Both with AVX2 alone, over v0.11.0 | v0.11.0 over hnswlib | Both over hnswlib |
|---|---|---|---|---|---|---|
| yandex, 1,000 rows, 0.8 MB | 16, 80 | 1.01 | 1.01 | 0.98 | | |
| yandex, 5,000 rows, 4 MB | 16, 80 | 1.00 | 1.00 | 0.99 | | |
| yandex, 20,000 rows, 16 MB | 16, 80 | 1.00 | 0.99 | 0.99 | | |
| yandex, 50,000 rows, 40 MB | 16, 80 | 1.00 | 1.02 | 1.02 | | |
| yandex, 100,000 rows, 80 MB | 16, 80 | 1.04 | 1.12 | 1.10 | | |
| nytimes, 297 MB | 16, 120 | 1.12 | 1.37 | 1.29 | 0.86 | 1.17 |
| glove, 473 MB | 16, 200 | 1.08 | 1.33 | 1.33 | 0.99 | 1.30 |
| sift by L2, 512 MB | 32, 40 | 1.14 | 1.50 | 1.39 | 1.11 | 1.66 |
| yandex, 800 MB, recall 0.90 | 16, 80 | 1.10 | 1.32 | 1.25 | 1.05 | 1.37 |
| yandex, 800 MB, recall 0.95 | 32, 84, hnswlib 80 | 1.10 | 1.36 | 1.23 | 1.07 | 1.46 |
| yandex, 800 MB, as S4 reads 0.95 | 32, 120, hnswlib 80 | 1.15 | 1.34 | 1.30 | 0.83 | 1.10 |
| yandex by int8 codes, 200 MB | 16, 80 | 1.33 | 1.30 | 1.02 | | |
| four searches at once: sift | 32, 40 | 1.11 | 1.42 | 1.44 | | |
| four searches at once: yandex | 16, 80 | 1.04 | 1.28 | 1.23 | | |
| four searches at once: yandex, 5,000 rows | 16, 80 | 1.01 | 1.01 | 0.99 | | |

- "Both with AVX2 alone" is a085513 with `GODEBUG=cpu.avx512f=off`, so it shows the second change by itself
- hnswlib is compiled for this CPU, with AVX-512. `runs.txt` also has it compiled for AVX2
- In each row the recall of the versions of vecindex is the same, and hnswlib's within 0.004 of it but at `ef` 120 on yandex, where it is 0.9517 against 0.9663
- The rounds of a ratio lie far apart, 0.84 to 1.47 around 1.32 for instance, since other programs use the same machine

Files:

- `runs.txt`: the output of `run.sh`, and `passes.tsv` the time of every pass. The graphs have efConstruction 500 and were built on one thread, vecindex's with seed 1 and hnswlib's with seed 100, from `bench/`. The two of vecindex on yandex equal S4's to the byte. The small sets are yandex's first rows with their own graphs, and of nytimes, glove and sift the first 1,000 queries ran
- `same.txt`: recall, distances per query and a checksum of all hits, IDs and scores, on seven sets: the same for the three commits, and for the last with AVX-512, AVX2 and the Go code
- `first-duel.txt`: the comparison at recall 0.95 that was made first, eight rounds, with its command
- `counts.txt`: recall and distances of both programs on yandex, and over graphs of eleven seeds
- `kernels.txt`: `vec`'s benchmarks at the three commits, by `kernels.py 1 8 fb9911d c05246c a085513`
- `trials.txt`: what was tried before the choice, with loops that took the width and the distance as variables: 256 or 512 bits, VNNI, and how far ahead to ask

```bash
bench-results/ann/avx512/build.sh BIN HNSWLIB fb9911d c05246c a085513   # HNSWLIB: a checkout of hnswlib
bench-results/ann/avx512/run.sh BIN DATA GRAPHS OUT
```
