# Every row in reach (D055 to D060)

Which change keeps the rows that pruning cuts off in reach of every search, also where rows differ in length by `InnerProduct`, and what it costs. D055 fixed the rule before two candidates were compared. **No candidate passes. The ring is the only one that breaks none of points 1, 2, 3 and 5, but it breaks point 4: builds are within the lines, and on one of 31 inputs the longest `Insert` takes 2.6 times as long, where twice is allowed.** D057 judges the insert by its least time instead, and b1694db came out below that line on the one draw that counts and above it on six others, 17e1aba above it, at 2.08 times on one of 31 inputs, and e4bd885 below it again: by neither way is it a safe pass.

**D058 sets lines for opening, searches and repairs, and the ring holds them on 42 inputs** ([costs.txt](costs.txt)). One more, 50,000 rows of 3,072 values around one, is at the line for opening: 4.46 µs a row here, and 5.1 to 5.9 on another machine (D060).

| | Line | The ring |
|---|---|---|
| Opening, where the lists lead to every row | 1 µs a row more than 711660e | at most 0.52 µs |
| Opening elsewhere | 5 µs a row more | at most 4.26 µs |
| A search, where the lists lose less than 1% of the rows | 1.05 times | at most 1.032 times |
| `Repair` | twice, or 10 µs a row | at most 3.53 times, there 3.80 µs a row |

The counts and `pauses.txt` are of e4bd885, `costs.txt` and `inserts.txt` of 1a377bd, which makes the same rings over all inputs of the counts (`rings.txt`). [What was measured](#what-was-measured) names the files of other versions. [tables.md](tables.md) has all counts, and marks each that breaks the rule. `tables.py` makes it from the files here.

| Candidate | Lost rows (1) | Recall by `InnerProduct` (2) | Rows found (3) | Time (4) | Memory and files (5) | Lines of `hnsw/` (6) |
|---|---|---|---|---|---|---|
| `ring` | 0 | at most 0.0091 below on the rows moved by 0.3, 0.0007 elsewhere | yes | builds within the lines; **the longest `Insert` over twice on one of 31 inputs** | 4 bytes a row, the same files; opening gives the lost rows back | 3,556 |
| `detour-mended` (a027ef5) | 0 | **up to 0.47 below** | it sets the line | | **opening does not** | 3,403 |
| `detour-split` | 0 of the sets by `L2` | as 711660e | as a027ef5 | | **opening does not** | 3,407 |
| 711660e | **9,793 of 49,900 after a build, 21,588 after ten rounds** | it sets the line | **no** | it sets the line | **opening does not** | 2,977 |

An empty place was not judged, since the candidate fails on another point. Lines are those of the Go files without tests.

## What was measured

- `noise.txt`: how far another draw of the levels moves 711660e on the sets of point 2. The lines of the rule come from it.
- `groups.txt`, `churn.txt`, `parallel.txt`, `writers.txt`, `center.txt` and `real.txt`: the sets of D053, as in [near-copies](../near-copies), whose `main.go` measures here too.
- `apart.txt`: 3,000 one-hot rows, all at one distance. `uneven.txt`: the sets of point 2, over ten seeds.
- `costs.txt`: opening, searches and repairs in turns, for D058 to D060. Searches are timed by one program that holds both versions (`pair.sh`). `queries-apart.txt` tells why: two copies of 711660e as programs of their own differ by up to 1.090 times. `reads-apart.txt`: 711660e (`base`) and a copy of it on the rows of 100,000 values, where the noise of `ReadMutable` is larger than the line; the columns are those that `costs` of `near-copies/main.go` prints.
- `rings.txt`: the ring of each input of the tables made by e4bd885 and by 1a377bd over the same graph, and which differ.
- `time.txt`: builds and repairs in turns. The two sets of which 711660e loses most rows by `InnerProduct` are of 1a377bd and the others of e4bd885.
- `pauses.txt`: what an `Insert` costs, by the way of D057, ten runs in turns on draw 58. With two inputs more, noted for D059: on 8,000 one-hot rows with M 4 the insert that costs most takes 2.27 times as long. `inserts.txt`: the same for rows of 1,536 values around one with M 4, for D060. `load.txt`: what the machine does by itself before and after the times above. Those of b1694db that follow have such a record only for `pauses-second.txt`, since `load.sh` was broken when the others were taken.
- `slowest-second.txt` and `onehot-second.txt`: the longest single `Insert` of b1694db, five runs of each version in turns, as D055 asks. `pauses-second.txt`: its outcome by D057. Two starts of that were stopped before their first run ended, one since `load.sh` was broken and one since `time.sh` ran beside it, and nobody looked at what they had written. Beside the one that counts nothing ran but one commit, in its first run.
- `slowest-first.txt`, `onehot-first.txt` and `pauses-first.txt`: the same of ffefa31. For the first the two versions ran at once, each on two CPUs of its own. The last was made after point 4 was broken, and does not take the place of the rule: ffefa31's longest insert costs more than twice as much on two inputs, 1.14 ms for 0.21 ms in groups of 300, where one insert searched to the end for each of eight links, and 0.04 ms for 0.02 ms on 400 one-hot rows with M 4. The rest is what stops an insert from outside, and by the median of five runs 711660e would break the line of point 4 over itself on at least one of the 31 inputs in 82% of all cases.
- `files.txt`: v0.11.1, 711660e and the ring write the same bytes for the same rows and changes, and open each other's files.
- `churn-second.txt` and `uneven-first.txt`: where the first two versions of the ring broke the rule (D056). `groups-2f98593.txt`, `churn-7214873.txt` and `uneven-7214873.txt`: where versions for D058 did.
- `beside.txt`: how often a search beside an insert misses a row that the next one finds. Those of 711660e are rows that its lists had lost and that a later insert linked again.
- `copies.txt`: what searches among 10,000 near copies of one row miss.
- `rounds.txt`: the rows missed after ten rounds, as in `churn.txt`, on 12 other draws.
- `writers-again.txt`: the count of `writers.txt` 20 times over, for b1694db and the ring, since the order of the inserts differs from run to run.
- `published.txt`: the two graphs of S4 in [BENCHMARKS.md](../../../docs/BENCHMARKS.md) whose lists do not lead to every row.
- `placing.txt`: ways to place a row on the ring that were tried, on draws that the tables do not use.
- `twice.txt`: how often a027ef5 writes a link twice, and `detour-mended` does not.
- `mutants.txt`: each part of the ring taken out once, and the tests that fail then. None fails for two: where a load starts to look for a place, which shows only at the size of `placing.txt`, and what spreads the searches of a load evenly over the lost rows.
- `oldstore/` wrote the store of v0.11.1 in `store/testdata`.

## Commands

On 2026-12-25, on a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 15 GB, Linux 6.18.44-fc-v5705, go1.27.5. The times were taken with nothing else running. Counts are the same each time but after builds on 4 goroutines.

```bash
cd bench-results/ann/near-copies
./prepare.sh base 711660e
./prepare.sh ring 1a377bdf3496bedafb6f985ba6ba9bf98e22b087
./prepare.sh b1694db b1694db
./prepare.sh detour-mended 711660e detour-mended.diff
./prepare.sh detour-split 711660e detour-split.diff
cd ../ring
./noise.sh                                          # before D055
./run.sh SETS base detour-mended detour-split ring  # SETS as for near-copies/run.sh; two hours
./files.sh && ./placing.sh && ./copies.sh && ./rounds.sh && ./writers.sh && ./beside.sh && ./twice.sh && python3 mutants.py > mutants.txt
./pair.sh ring 711660e 1a377bd && ./pair.sh same 711660e 711660e
./costs.sh SETS DIR                                 # with nothing else running; 20 minutes and the files
./time.sh SETS DIR                                  # the same; half an hour
./pauses.sh                                         # the same; 90 minutes
./inserts.sh                                        # the same; 3 minutes
./rings.sh SETS DIR                                 # after costs.sh, which makes its files; half an hour
./published.sh SETS DIR
python3 tables.py > tables.md
```
