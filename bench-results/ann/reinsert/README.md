# Deleting rows and inserting them again (D021)

Recall, distances per search and insert and search rates of a `Mutable` whose rows are deleted and inserted again, with the code before and after D021's amendment of 2026-12-20. Before it, a repair filled each list up to its capacity with the candidates its selection left out, and every insert selected M neighbors on layer 0. After it, a repair fills a list up to the length it had, and an insert into a freed slot selects up to 2M neighbors on layer 0. "Before" is c610432 and "after" the code of c5038d3, which the commits after it leave as it is.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute, which counts a run's own threads, was 22 to 45 from other work until 12:24 UTC and under 5 from 12:27 to 12:34 UTC. Recalls and counts of distances do not depend on the load.

## Recall at the same count of distances

`count.diff` counts the rows that `dots` scores, which are all the distances a search computes but the entry point's. `count_test.go`, copied into `hnsw/` without its build line in a checkout with `count.diff` applied, inserts 20,000 synthetic unit rows of 32 values into a `Mutable` of 25,000 slots at M 16 and efConstruction 200, which repairs at the share 0.1, and logs recall@10 of 2,000 queries against the exact top 10 of the live rows and the distances per search at ef 20 to 60: for the rows of the cycle test in CI (`annbench synth -n 20000 -q 2000 -dim 32 -seed 7`, levels from Seed 1) after the inserts and after rounds 20 and 60 of 60 that each delete 1,000 rows and insert them again, drawn as `annbench cycle` draws them; the same for rows from seed 11, levels from Seed 2 and rounds drawn from PCG(3, 0x5eed); and for the rows of seed 7 after 2,000 of them are deleted, which runs one repair. With `COUNT_GLOVE` set, it does the same for 20 rounds of 5% on glove's first 100,000 rows and its 10,000 queries, and its recalls at ef 40 equal those of the glove cycle below. Commands, on 2026-12-20 from 13:30:18 to 13:36:13 UTC, in copies of each checkout, with DIR the directory `bench/py/convert.py` wrote for glove-100-angular:

```bash
patch -p1 < bench-results/ann/reinsert/count.diff
sed 1,2d bench-results/ann/reinsert/count_test.go > hnsw/count_test.go
COUNT_GLOVE=DIR go test -count=1 -run TestCountDistances -v ./hnsw
```

Each cell is recall@10 and distances per search (`count-before.log`, `count-after.log`).

| Seed 7 | ef 20 | ef 30 | ef 40 | ef 50 | ef 60 |
|---|---|---|---|---|---|
| inserted once | 0.7231, 584 | 0.8177, 770 | 0.8799, 952 | 0.9152, 1,126 | 0.9402, 1,299 |
| before, round 20 | 0.6996, 602 | 0.8033, 798 | 0.8626, 980 | 0.9028, 1,162 | 0.9307, 1,339 |
| after, round 20 | 0.7796, 689 | 0.8681, 914 | 0.9196, 1,136 | 0.9474, 1,352 | 0.9662, 1,564 |
| before, round 60 | 0.6726, 557 | 0.7719, 737 | 0.8354, 907 | 0.8800, 1,074 | 0.9117, 1,239 |
| after, round 60 | 0.7911, 706 | 0.8756, 941 | 0.9213, 1,168 | 0.9491, 1,391 | 0.9665, 1,610 |

| Seed 11 | ef 20 | ef 30 | ef 40 | ef 50 | ef 60 |
|---|---|---|---|---|---|
| inserted once | 0.7229, 581 | 0.8198, 769 | 0.8779, 949 | 0.9135, 1,125 | 0.9373, 1,297 |
| before, round 20 | 0.7035, 603 | 0.7995, 795 | 0.8603, 979 | 0.8990, 1,160 | 0.9258, 1,338 |
| after, round 20 | 0.7809, 689 | 0.8660, 917 | 0.9191, 1,139 | 0.9460, 1,355 | 0.9628, 1,565 |
| before, round 60 | 0.6658, 556 | 0.7686, 735 | 0.8377, 908 | 0.8787, 1,075 | 0.9127, 1,240 |
| after, round 60 | 0.7864, 708 | 0.8700, 941 | 0.9201, 1,170 | 0.9482, 1,394 | 0.9637, 1,613 |

| Glove | ef 20 | ef 30 | ef 40 | ef 50 | ef 60 |
|---|---|---|---|---|---|
| inserted once | 0.6702, 648 | 0.7324, 847 | 0.7716, 1,036 | 0.8006, 1,222 | 0.8226, 1,402 |
| before, round 20 | 0.6717, 686 | 0.7340, 897 | 0.7730, 1,099 | 0.8014, 1,297 | 0.8240, 1,489 |
| after, round 20 | 0.6937, 718 | 0.7545, 943 | 0.7918, 1,158 | 0.8190, 1,368 | 0.8408, 1,574 |

Against the rows inserted once at the same distances, taken on the line between the two efs around them where there are two, the code before lost 0.018 to 0.033 at round 20 and 0.017 to 0.034 at round 60 on the two seeds, and 0.008 to 0.010 on glove. The code after lies between 0.0053 below and 0.006 above on the two seeds, the lowest at ef 30 in round 60 of seed 11, and 0.0006 to 0.0022 above on glove. At ef 40 its searches compute 19% to 23% more distances than after the inserts on the two seeds and 11.8% more on glove, since the rows in freed slots hold more links.

| Seed 7, 2,000 of 20,000 rows deleted | ef 20 | ef 30 | ef 40 | ef 50 | ef 60 |
|---|---|---|---|---|---|
| inserted once | 0.7231, 584 | 0.8177, 770 | 0.8799, 952 | 0.9152, 1,126 | 0.9402, 1,299 |
| before, after the repair | 0.7635, 700 | 0.8545, 928 | 0.9070, 1,150 | 0.9372, 1,364 | 0.9566, 1,573 |
| after, after the repair | 0.7286, 587 | 0.8255, 774 | 0.8819, 954 | 0.9190, 1,131 | 0.9421, 1,304 |

Deletes alone show the cost of filling a list only up to the length it had: the repair leaves fewer links than filling up to capacity did, so at ef 40 the code after finds 0.8819 against 0.9070, with 17% fewer distances, and at the same distances 0.013 to 0.033 more than the code before. CI's synthetic runbook shows it at the searches after its first three deletes, steps 11, 14 and 17, the first of them before any row goes into a freed slot: 0.9895, 0.9910 and 0.9930 at ef 40 where c610432's `ci-stream.tsv` has 0.9955, 0.9940 and 0.9950.

## Each change undone in the cycle test

`annbench cycle` as `TestCycle` runs it (`bench/cmd/annbench/cycle_test.go`), on the rows of `annbench synth -n 20000 -q 2000 -dim 32` with seeds 7 and 11, with the code before, after, after with `no2M.diff` applied, where a row in a freed slot selects M neighbors, and after with `capfill.diff` applied, where a repair fills each list up to its capacity (`cycle-seed*-p5-*.tsv`, `cycle-seed*-p50-*.tsv`), on 2026-12-20 from 13:27:37 to 13:28:47 UTC:

```bash
annbench synth -dir DIR -n 20000 -q 2000 -dim 32 -seed 7
annbench cycle -dir DIR -rows 20000 -frac 0.05 -rounds 20 -share 0.1 -ef 40 -work DIR -out cycle-seed7-p5-amended.tsv
annbench cycle -dir DIR -rows 20000 -frac 0.5 -rounds 5 -share 0.1 -ef 40 -work DIR -out cycle-seed7-p50-amended.tsv
```

| Recall@10 at ef 40 at the end, less the build's | before | after | `no2M.diff` | `capfill.diff` |
|---|---|---|---|---|
| seed 7, 20 rounds of 5% | -0.0173 | 0.0397 | -0.0053 | 0.0364 |
| seed 7, 5 rounds of 50% | -0.0111 | 0.0409 | -0.0160 | 0.0403 |
| seed 11, 20 rounds of 5% | -0.0190 | 0.0404 | -0.0032 | 0.0372 |
| seed 11, 5 rounds of 50% | -0.0142 | 0.0391 | -0.0197 | 0.0377 |

The builds give 0.8799 and 0.8770. In the cycle, rows in freed slots selecting 2M carry the recall, and filling up to the old length adds 0.0032 to 0.0033 in the 5% cycle and 0.0006 to 0.0014 in the 50% cycle. `TestCycle` requires at least 0.038 and 0.03 above the build: the code after passes on both seeds, and each diff fails it on seed 7, the rows it runs.

## Recall and repairs on glove

`annbench cycle` on the first 100,000 rows of glove-100-angular and its 10,000 queries, as in `bench-results/ann/cycle`, built from each checkout: the 5% cycle once each and the 50% cycle three times each, in turns from 12:07:04 to 12:28:59 UTC (`glove-times.txt`). The recalls of the code before equal those of `fill-0.1` there, round for round.

```bash
annbench cycle -dir DIR -rows 100000 -frac 0.05 -rounds 20 -variant repair -share 0.1 -work WORK -out glove-p5-before.tsv
annbench cycle -dir DIR -rows 100000 -frac 0.5 -rounds 5 -variant repair -share 0.1 -work WORK -out glove-p50-before-1.tsv
```

| Cycle | recall@10 at ef 40 and 100, after the build | before, at the end | after, at the end | live nodes unreachable at the end, before and after |
|---|---|---|---|---|
| 20 rounds of 5% | 0.7716, 0.8760 | 0.7730, 0.8772 | 0.7918, 0.8923 | 1, 0 |
| 5 rounds of 50% | 0.7716, 0.8760 | 0.7680, 0.8709 | 0.7900, 0.8906 | 14, 8 |

The repairs of the 50% cycle, 31 in each run, took 48.5, 20.7 and 18.8 s in all before and 21.6, 24.3 and 15.3 s after, at most 4.3 and 3.9 s in a round in the third pass, which ran under the lowest load; those of the 5% cycle, 9 in each run, 25.3 s before and 23.8 s after. The load changed more between runs than these totals differ, so they show no change in the repairs' time on glove either way.

## Insert and search rates

`main.go` inserts 50,000 unit rows of 32 uniform values (`synth` as `bench/ann.Synth` makes them, seed 7) into a `Mutable` of 62,500 slots at M 16, efConstruction 200 and seed 1, timing the inserts, then runs 20 rounds that delete 2,500 rows and insert them again, timing the deletes, with the repairs they run, and the inserts. Then three goroutines search 1,000 queries at k 10 and ef 40 for 6 s with no writer and for 6 s beside a goroutine that deletes 2,500 rows and inserts them again in turns; the searches that end during its deletes and during its inserts are counted apart. `run.sh` built `main.go` in a checkout of each, with this directory's `main.go` copied into the checkout of c610432, and ran the builds in turns, three passes each, on 2026-12-20 from 12:30:03 to 12:33:16 UTC (`times.txt`):

```bash
bench-results/ann/reinsert/run.sh 3 before=CHECKOUT-OF-c610432 after=.
```

| Per second, passes 1 to 3 | before | after |
|---|---|---|
| inserts of the build | 8,353, 8,551, 8,366 | 9,038, 8,632, 8,279 |
| inserts of the rounds | 5,702, 5,835, 6,251 | 5,499, 5,332, 5,161 |
| deletes of the rounds, with their repairs | 27,946, 20,864, 24,112 | 19,685, 18,355, 16,993 |
| searches with no writer | 92,886, 79,653, 93,378 | 83,191, 90,778, 66,670 |
| searches during deletes | 42,764, 30,788, 29,810 | 33,106, 36,604, 25,412 |
| searches during inserts | 82,607, 55,932, 55,910 | 64,647, 65,623, 43,125 |
| recall@10 at ef 40 after the build, after the rounds | 0.8250, 0.8030 | 0.8250, 0.8763 |

In each pass the inserts of the rounds, most of them into freed slots, ran 4% to 17% slower after than before, and the deletes with their repairs 12% to 30% slower, the ranges of the two codes apart. The search rates after were 0.71 to 1.19 of those before in the same pass, a spread wider than the difference, so these runs do not measure what the denser graph costs a search; the distances above do. A first run of the same, from 11:57:14 to 12:01:06 UTC under a load average of 22 to 30 from other work (`loaded-*.tsv`, `loaded-times.txt`), gave the inserts of the rounds 16% to 24% slower after and search rates 0.54 to 1.53 of those before.
