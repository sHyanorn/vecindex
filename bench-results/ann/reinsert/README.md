# Deleting rows and inserting them again (D021)

Recall, distances per search and insert and search rates of a `Mutable` whose rows are deleted and inserted again, with the code before and after D021's amendment of 2026-12-20. Before it, a repair filled each list up to its capacity with the candidates its selection left out, and every insert selected M neighbors on layer 0. After it, a repair fills a list up to the length it had, and an insert into a freed slot selects up to 2M neighbors on layer 0. "Before" is c610432 and "after" the commit that adds this directory.

Machine: a cloud machine shared with other work, 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.30GHz" (`nproc` 4; lscpu: 4 cores, 1 thread per core), 15 GiB, Linux 6.18.44-fc-v3140, go1.27.3, GOMAXPROCS 4. The load average over 1 minute, which counts a run's own threads, was 22 to 45 from other work until 12:24 UTC and under 5 from 12:27 to 12:34 UTC.

## Recall at the same count of distances

`count.diff` counts the rows that `dots` scores, which are all the distances a search computes but the entry point's. `count_test.go`, copied into `hnsw/` without its build line in a checkout with `count.diff` applied, inserts the 20,000 rows of the cycle test in CI (`annbench synth -n 20000 -q 2000 -dim 32 -seed 7`) into a `Mutable` of 25,000 slots at M 16 and efConstruction 200, runs 60 rounds that delete 1,000 rows and insert them again, repairing at the share 0.1, and after the inserts and after rounds 20 and 60 logs recall@10 of the 2,000 queries and the distances per search at ef 30 to 60. Its recalls at ef 40 equal those of `annbench cycle` on the same rows. Commands, on 2026-12-20 from 12:08:46 to 12:10:15 UTC, in copies of each checkout:

```bash
patch -p1 < bench-results/ann/reinsert/count.diff
sed 1,2d bench-results/ann/reinsert/count_test.go > hnsw/count_test.go
go test -count=1 -run TestCountDistances -v ./hnsw
```

| Rows | ef 30 | ef 40 | ef 50 | ef 60 |
|---|---|---|---|---|
| inserted once (round 0) | 0.8177, 770 | 0.8799, 952 | 0.9152, 1,126 | 0.9402, 1,299 |
| before, round 20 | 0.8033, 798 | 0.8626, 980 | 0.9028, 1,162 | 0.9307, 1,339 |
| before, round 60 | 0.7719, 737 | 0.8354, 907 | 0.8800, 1,074 | 0.9117, 1,239 |
| after, round 20 | 0.8681, 914 | 0.9196, 1,136 | 0.9474, 1,352 | 0.9662, 1,564 |
| after, round 60 | 0.8756, 941 | 0.9213, 1,168 | 0.9491, 1,391 | 0.9665, 1,610 |

Each cell is recall@10 and distances per search (`count-before.log`, `count-after.log`). Against round 0's recall at the same distances, taken on the line between the two efs of round 0 around them where there are two, the code before lost 0.018 to 0.024 at round 20 and 0.020 to 0.029 at round 60; the code after is 0.001 and 0.003 above at round 20 and 0.0005 below to equal at round 60. At ef 40 its searches compute 19% and 23% more distances than after the inserts, since the rows in freed slots hold more links.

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

The repairs of the 50% cycle, 31 in each run, took 48.5, 20.7 and 18.8 s in all before and 21.6, 24.4 and 15.3 s after, at most 4.3 and 3.9 s in a round in the third pass, which ran under the lowest load; those of the 5% cycle, 9 in each run, 25.3 s before and 23.8 s after. The load changed more between runs than these totals differ, so they show no change in the repairs' time on glove either way.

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
