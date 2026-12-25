# Rows nearly equal (D053, D054)

What groups of nearly equal rows do to an index, and which change keeps their rows from being lost. D053 fixed the rule that chooses, before the changes were compared. **`detour-near` is the only one that passes, and D054 put it in.** It was in no release: these sets hold no rows that differ in length by `InnerProduct`, where it costs recall, and [a ring beside the graph](../ring) took its place (D055, D056). The counts for 711660e and the reasons why rows are lost hold as before. `main.go` measures both.

It was added after the first five had been measured, and judged by the same rule. All its figures here are of its second version. The first one, `detour-near-first`, lost rows that are [at one distance](#rows-at-one-distance).

| Change | Lost rows of the groups, after a build and after ten rounds of deletes and inserts | With a filter | Recall | Time | `hash_test.go` |
|---|---|---|---|---|---|
| `fill-prune` | no: 7,443 to 44,168 in groups of 300 and more, and 20,688 | no | no | | no |
| `fill-both` | no: 0 to 8, but 738 after the rounds | yes | no | | no |
| `last` | no: up to 42,490, and 16,815 | no | yes | | yes |
| `after` | no: 0, but 2,411 after the rounds | no: 1 of 1,000 | yes | | yes |
| `detour` | yes: 0 and 0 | yes | | no: 2.2 to 4.9 times | yes |
| `detour-near` | yes: 0 and 0 | yes | yes | yes: 0.99 to 1.04 times, 1.20 on the groups | yes |

An empty place was not judged, since the change fails on another point. [tables.md](tables.md) has all counts; `tables.py` makes it from the files here.

The times are medians of 55 builds in turns on sift, glove and yandex, of 15 on the other sets (`time.txt`), and of 45 repairs of 50,000 rows and 5 of the million of sift (`time-repair.txt`). `time.txt` also has 10,000 rows around one by inner product, which take 22 times as long: 711660e loses 9,967 of them, and a search in what is left is short. `time-first.txt` and `time-4-first.txt` are of `detour-near` before its final form (D053).

## Why rows are lost

`why.txt` follows every link on layer 0 of graphs from 60 rows up, with `trace.diff` in the library. In 100 groups of 300, made by moving one row by a thousandth of the distance to the next, 8,279 rows are lost, 8,095 of them in groups.

- All were inserted after the row in the middle of their group but for 3. That row is the nearest to all others, and it keeps them from linking to each other. They link to 4.9 rows on average.
- 8,067 of them have no link to them. For 3,494 the last one went because the list was full of nearer rows, mostly the list of the row in the middle. For 4,573 it went because a neighbor that the list kept is closer to them. Algorithm 4 takes for granted that this neighbor leads to them, and nothing makes sure.
- 2,268 got no link that stayed from their own insert. The others lost the last one to a later insert.
- 28 have links, all from rows that are lost themselves.

## Rows at one distance

One-hot rows are all at one distance from each other. Algorithm 4 then rejects no node, every list fills up with the same few nodes, and no list has room for another link. `slowest.txt` inserts such rows and others into a `Mutable`, deletes a tenth five times and inserts it again, and times each `Insert`. [tables.md](tables.md) has all of it.

| One-hot rows, M 16, efConstruction 200 | 711660e | `detour-near-first` | `detour-near` |
|---|---|---|---|
| 800 rows, ten rounds: lost at the most | 750 | 216 | 0 |
| the longest `Insert` | 3.2 ms | 557 ms | 8.1 ms |
| 3,000 rows, five rounds: lost | 2,943 | 0 | 0 |
| the longest `Insert` | 14 ms | 22 ms | 53 ms |
| the median one | 4.7 ms | 4.8 ms | 12 ms |

The first two lines are from `onehot.txt`, the others from `slowest.txt`. Which rows are lost hangs on the order of the deletes. 711660e also loses 11,250 of 20,000 rows that have two 1s among 256 values.

`onehot.txt` has the three cases of `TestFullLists` in `hnsw/reach_test.go`. In the test `detour-near-first` lost 102 of 400 rows at M 8 after round 2, 216 of 800 at M 16 after round 3 and 291 of 400 at M 4 after round 7.

## How it is counted

- **Lost** is a row that none of 20 searches with `ef` at the number of rows returns. The count does not use `Reachable`, whose own count stands beside it in the files.
- **Right** is a hit that scores no lower than the tenth best row, to the bit. So a near copy of a right row does not count.
- **With a filter** a search for a row runs with a filter that takes this row, one of each other group, and rows in no group, more than `SearchFiltered` scores one by one. Ten rounds take ten other rows of each group.
- **Missed by a search for itself** leaves out a row if ten others that are equal to it were returned.
- The distances of a search are counted by `SearchFunc`, which returns what `Search` does.

## The sets

- `groups.txt`: the sets of [copies](../copies) near.txt, and groups of 1,000. `churn.txt`: ten rounds in a `Mutable` that delete a tenth and insert it again. `parallel.txt` and `writers.txt`: builds and inserts on 4 goroutines. `center.txt`: 10,000 rows around one. `lengths.txt`: rows of any length by inner product.
- `real.txt`: the first 100,000 rows of sift by L2, of glove and nytimes by InnerProduct, and of yandex by Cosine ([the sets](../../../docs/BENCHMARKS.md#data)), and 100,000 product titles by Cosine. `seeds.txt`: 711660e on them with three seeds. Another seed moves recall at the same number of distances by up to 0.007 downward and 0.017 upward.
- The titles are the English ones of Amazon Berkeley Objects (Amazon.com, CC BY 4.0, https://amazon-berkeley-objects.s3.amazonaws.com/index.html), embedded by `titles.py`: phone cases in many colors for many phones, shoes and sofas in many variants. Of the 100,000 titles 95,029 are different. Of a sample of 10,000 rows, 7.2% have 32 or more others at a cosine of 0.95 or above, and 1.1% at 0.98 (`titles.txt`).
- `recall.txt`: recall less that of 711660e at the same number of distances. Beside groups `detour-near` is up to 0.007 lower, and up to 0.011 beside groups of 1,000: the rows of the group that are found again take places among the `ef` results.
- `full.txt`, `whole.txt` and `points.txt`: the eight graphs of S4 in [BENCHMARKS.md](../../../docs/BENCHMARKS.md), over all rows at efConstruction 500. Six are the same to the byte with `detour-near`. In the other two 711660e loses 2 and 4 rows, and the published recall holds within 0.00002.
- `hashes.txt`: which of the pinned graphs each change leaves as they are. `files.txt`: 711660e and `detour-near` open each other's files with the same hits.

## Several goroutines

D053's rule says nothing of builds on several goroutines, which most users run. These lines were fixed on 2026-12-24 after the first counts of `fill-prune` on the groups had been seen, and after tests of `detour` that build on 4 goroutines had passed, but before anything below was measured. They do not take part in the rule.

- A build on 4 goroutines loses at most 4 in 10,000 rows of the groups, and so does a `Mutable` into which 4 goroutines insert while 2 search, counted when they are done. `detour-near` loses none. With the filter 1 of 1,000 searches missed its row beside groups of 100, and none beside larger ones.
- A build on 4 goroutines takes at most 1.05 times as long as with 711660e on sift, glove and yandex, and at most 1.25 times on the titles and the groups. `detour-near` takes 0.95 to 1.01 times as long, and 1.11 on the groups (`time-4.txt`).

## Commands

On 2026-12-24, on a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 15 GB, Linux 6.18.44-fc-v5705, go1.27.5. The counts after builds on one goroutine are the same each time. The counts and the times were not taken in one go: `prepare.sh` was run again when `main.go` got a further measurement, and each version gave the same graphs before and after.

```bash
cd bench-results/ann/near-copies
./prepare.sh base 711660e
for v in fill-prune fill-both last after detour detour-near; do ./prepare.sh $v 711660e $v.diff; done
./run.sh SETS base fill-prune fill-both last after detour detour-near   # SETS from bench/py/convert.py and titles.py
./prepare.sh detour-near-first 711660e detour-near-first.diff
./time.sh SETS                                                          # with nothing else running
./hashes.sh
./full.sh SETS                                                          # two hours
./files.sh base detour-near
./prepare.sh trace 711660e trace.diff && ./near-trace.bin -single 19900 -size 300 -groups 100
python3 tables.py > tables.md
```
