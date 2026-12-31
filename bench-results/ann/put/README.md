# A Put of one document beside 0.12.0

The changelog of 0.13.0 said that a `Put` of one document takes as long as before. A user measured about 1.2 times as long. This directory measures it, and two more things that the user asked about.

**What came out** ([tables.md](tables.md) has all figures):

- A `Put` of one document takes 1.12 to 1.22 times as long as with v0.12.0 where the links of the index do not lead to every document, among 100,000 and 560,000 complaints. Single rounds are between 0.97 and 1.37. Among 20,000 the links lead to all, and it is 0.97 to 1.03 times. So the sentence of the changelog went.
- 18% of the time of such a `Put` is the second search that finds the new node its place on the ring.
- A search for a document by its own vector can miss it, also if it has no near copy. `ef` 1,000 leaves 1 such of 100,000, for 23 at the default of 200. **In the store of 560,000 it breaks the line of rule 3**: 33 are 1 in 17,000, where 1 in 50,000 is allowed. At 200 it is 289 there and at 4,000 5. The advice stays, and the reference gives these figures. Of 200,000 rows of sift none is missed at any `ef`.
- On 2 cores a new store fills in 0.75 to 0.80 times the time for complaints, with 1.10 to 1.17 times the CPU time, and in 0.56 times for sift, with as much CPU time as before.

Machine: a cloud machine with 4 vCPUs of an "Intel(R) Xeon(R) Processor @ 2.10GHz", 16 GB, Linux 6.18.44-fc-v5796, ext4 on a virtual disk, go1.27.5, on 2026-12-31.

## What is measured, and the rules, written before the first figure

The documents are the consumer complaints of [store](../store), vectors of 384 values by `Cosine`. `more.py` takes more of the same file for the largest store, and the rows of sift from [fill](../fill) are beside them, 128 values by `L2`. v0.12.0 and the checked out version take turns, each run is a process of its own, and nothing else runs meanwhile.

1. **A `Put` of one document.** 1,500 of them, one after the other, into a store that v0.12.0 wrote and closed, as after an upgrade: new documents, documents in place of others, and new ones while two goroutines search. Stores of 20,000, 100,000 and as many documents as the file gives, on 1 and 4 cores, beside searches on 2 and 4, over six rounds. New documents go into a store that the new version filled itself, too.
   - What counts is the ratio of the medians, and of the 99th percentiles, within a round. Told are the median of the six ratios and the lowest and the highest.
   - "As long as before" stays only if each median of ratios is at most 1.05. Otherwise the documents name the range of them.
2. **Waste in `place`.** A change is proposed if it takes at most 20 lines, leaves graphs, files, hits and hashes as they are, and brings the median `Put` of new documents at 100,000 on one core to at most 0.95 times in each of six rounds.
3. **Rows that a search for themselves misses**, without a filter, for ten hits, at `ef` 200, 1,000, 4,000 and a sixteenth of the documents, where a store compares the query with all. A common row is one without another above cosine 0.95.
   - The advice to users is the smallest of these `ef` at which at most 1 common row in 50,000 is missed in the store of 100,000. It is picked from the stores of 20,000 and 100,000 and then checked on the largest and on sift, which do not change it. If it fails there, that is told.
4. **Filling on 2 cores**, 1,000 documents in each `Put`, over three rounds: the ratio of the seconds, and of those of all cores.

**Picked by 3 on 2026-12-31, before the vectors of the largest store were made: `ef` 1,000.** Of 100,000 documents it misses 1 common one, for 23 at the default of 200, and of 20,000 none (`self.tsv`). A sixteenth of the documents misses none, since it compares the query with all.

One thing differs from rule 3: in the largest store the `ef` of a sixteenth was not run, since it would have taken hours.

## A `Put` of one document

The median of 1,500 Puts in ms, over six rounds:

| Documents there, and what is put | Cores | v0.12.0 | 0.13.0 | ratio |
|---|---|---|---|---|
| complaints, 20000, new | 1 | 0.689 (0.675 to 0.754) | 0.674 (0.653 to 0.739) | 0.99 (0.87 to 1.08) |
| complaints, 20000, replaced | 1 | 0.698 (0.646 to 0.803) | 0.718 (0.635 to 0.765) | 1.02 (0.84 to 1.16) |
| complaints, 20000, new | 4 | 0.679 (0.581 to 0.783) | 0.667 (0.643 to 0.735) | 0.97 (0.82 to 1.17) |
| complaints, 20000, replaced | 4 | 0.724 (0.648 to 0.829) | 0.734 (0.711 to 0.774) | 1.03 (0.86 to 1.10) |
| complaints, 20000, new, beside searches | 2 | 0.855 (0.773 to 0.941) | 0.835 (0.820 to 0.852) | 0.98 (0.87 to 1.10) |
| complaints, 20000, new, beside searches | 4 | 0.673 (0.658 to 0.740) | 0.691 (0.633 to 0.801) | 1.02 (0.94 to 1.08) |
| complaints, 20000, new, own store | 4 | 0.679 (0.581 to 0.783) | 0.669 (0.606 to 0.840) | 1.03 (0.87 to 1.14) |
| complaints, 100000, new | 1 | 0.944 (0.913 to 1.059) | 1.117 (1.029 to 1.181) | 1.16 (1.04 to 1.24) |
| complaints, 100000, replaced | 1 | 0.960 (0.924 to 1.041) | 1.141 (1.124 to 1.157) | 1.19 (1.09 to 1.22) |
| complaints, 100000, new | 4 | 0.907 (0.815 to 1.016) | 1.063 (1.031 to 1.172) | 1.22 (1.04 to 1.32) |
| complaints, 100000, replaced | 4 | 0.998 (0.906 to 1.021) | 1.110 (0.991 to 1.149) | 1.12 (0.97 to 1.23) |
| complaints, 100000, new, beside searches | 2 | 0.985 (0.919 to 1.008) | 1.180 (1.037 to 1.231) | 1.20 (1.06 to 1.25) |
| complaints, 100000, new, beside searches | 4 | 0.791 (0.739 to 0.835) | 0.980 (0.900 to 1.055) | 1.22 (1.14 to 1.37) |
| complaints, 100000, new, own store | 4 | 0.907 (0.815 to 1.016) | 1.097 (1.007 to 1.130) | 1.20 (1.07 to 1.32) |
| complaints, 560000, new | 1 | 1.119 (1.066 to 1.250) | 1.352 (1.255 to 1.393) | 1.20 (1.00 to 1.31) |
| complaints, 560000, replaced | 1 | 1.413 (1.352 to 1.438) | 1.617 (1.546 to 1.753) | 1.14 (1.11 to 1.23) |
| complaints, 560000, new | 4 | 1.105 (1.070 to 1.127) | 1.277 (1.210 to 1.322) | 1.16 (1.13 to 1.20) |
| complaints, 560000, replaced | 4 | 1.351 (1.321 to 1.378) | 1.560 (1.546 to 1.592) | 1.17 (1.12 to 1.18) |
| complaints, 560000, new, beside searches | 2 | 1.271 (1.154 to 1.316) | 1.482 (1.428 to 1.524) | 1.18 (1.11 to 1.24) |
| complaints, 560000, new, beside searches | 4 | 1.036 (0.992 to 1.077) | 1.220 (1.135 to 1.224) | 1.16 (1.13 to 1.23) |
| complaints, 560000, new, own store | 4 | 1.105 (1.070 to 1.127) | 1.297 (1.276 to 1.335) | 1.19 (1.13 to 1.23) |

The 99th percentile moves less: 1.01 to 1.17 times in the store of 100,000 and 1.05 to 1.13 in that of 560,000, with single rounds between 0.68 and 1.66.

## Where the time goes

`profile.txt` has 4.52 s of samples of Puts into the store of 100,000 on one core. `place` takes 0.81 s of them. While the links may not lead to every node, it searches layer 0 again for the new row, with a list of 64, to find the node behind which the row goes on the ring. That search takes 0.75 s, and its distances 0.61 s. Over 1,500 Puts it computes 1,072,689 distances, and 1,068,618 of them, 99.6%, had just been computed by the search for the row's neighbors.

`trial.diff` keeps these distances for `place`. The median `Put` then takes 0.91 times as long (0.87 to 0.98 over six rounds, `trial.tsv`), and the 99th percentile 0.92 (0.83 to 1.04). It has 32 added lines and takes 8 bytes a slot. Rule 2 allows 20 lines and asks for 0.95 in each round, so it is not proposed (D093). Its graphs and files were not compared as a whole.

## Commands

DATA is the output of [`store/docs.py`](../store) for 100,000 documents, MORE an empty directory, SIFT the output of [`fill/sift.py`](../fill), and WORK an empty directory on a disk. A run that is started again goes on.

```bash
python -I more.py DATA MORE 600000               # 100 minutes
./run.sh put MORE SIFT WORK puts.tsv
SIZES="complaints:560000" ./run.sh put MORE SIFT WORK puts.tsv
ROUNDS=3 SIZES="complaints:60000 complaints:100000 complaints:560000 sift:200000" ./run.sh fill MORE SIFT WORK fills.tsv
ROUNDS=1 SIZES="complaints:20000 complaints:100000 complaints:560000 sift:200000" ./run.sh self MORE SIFT WORK self.tsv
python3 tables.py > tables.md
```

## 0.14.0 beside 0.13.0

README and the reference tell the figures above of 0.14.0 too, whose repairs go on in parts. These rules were written before the first figure with it.

1. **Which rows a search misses** depends on the graph alone. If `save` of a store of 100,000 complaints, filled by each version and closed, has the same bytes, the figures of 0.13.0 hold for 0.14.0. Otherwise they are measured again.
2. **A `Put` of one document** is timed as above beside 86eb574, the finished 0.13.0, in a store of 100,000 that 0.13.0 filled, over six rounds in turns. **Filling** is timed on 4 cores over three rounds, 100,000 complaints and 200,000 rows of sift. "As long as with v0.13.0" is said only if each median of ratios is from 0.95 to 1.05. Otherwise the documents name the range of them.
3. **15,000 documents in place of others**, one after the other, start a repair in both versions. The median, the 99th percentile and the longest `Put` are told, without a line.

```bash
OLD=86eb574 SIZES="complaints:100000" ./run.sh put MORE SIFT WORK 0.14.0/puts.tsv
OLD=86eb574 SIZES="complaints:100000" ./run.sh repair MORE SIFT WORK 0.14.0/puts.tsv
OLD=86eb574 ROUNDS=3 CPUS=0-3 SIZES="complaints:100000 sift:200000" ./run.sh fill MORE SIFT WORK 0.14.0/fills.tsv
OLD=86eb574 ROUNDS=1 SIZES="complaints:100000" ./run.sh self MORE SIFT WORK 0.14.0/self.tsv   # the new version alone was run
python3 tables.py 0.13.0 0.14.0 0.14.0 > 0.14.0/tables.md
```

On 2026-12-31, on a machine with the same description as above ([tables.md](0.14.0/tables.md)):

- **The same documents are missed.** The index in `save` differs in 12 of its 191,236,897 bytes: the share at which it repairs itself, and the checksum. Rule 1 asks for the same `save`, so the searches ran again (`0.14.0/self.tsv`), with the same numbers missed at each `ef`.
- **A `Put` of one document takes 0.99 to 1.17 times as long** in the median, and three of the seven lines are above 1.05. So "as long as with v0.13.0" is not said. A run of 1,500 takes 1.3 s, and single rounds go from 0.88 to 1.22. After these were seen, two rounds of 8,000 new documents on 4 cores gave 0.89 and 0.96 (`0.14.0/long.txt`).
- **The longest `Put`** is the first after `Open` in 0.13.0, since it makes the table of equal rows, 50 to 91 ms. 0.14.0 makes it in `Open`. With 15,000 replaced the longest is 57 ms, for 525 ms with the whole repair of 0.13.0.
- **A new store fills in 0.97 to 0.98 times the time.**

## 0.15.0, whose stores can have their vectors in bytes

These rules were written before the first figure of a store in bytes.

1. **A store in float32** keeps the figures above if its index has the same bytes as that of 0.14.0, from the same documents. Searches and inserts in float32 were timed beside the version before for D073.
2. **Which documents a store of `OpenBytes` misses** is measured as above, on 100,000 complaints, at the same `ef`. The advice `SetEf(1000)` is given for it too if at most 1 common document in 50,000 is missed there. Otherwise the reference tells what is missed. A hit counts for recall by its vector in float32.
3. **A `Put` of one document** into such a store is timed beside one in float32, over six rounds in turns. The ratios are told, without a line.

```bash
./bytes.sh put MORE WORK 0.15.0/puts.tsv
ROUNDS=1 ./bytes.sh self MORE WORK 0.15.0/self.tsv
python3 tables.py float32 bytes 0.15.0 > 0.15.0/tables.md
```

On 2026-12-31, on the machine of the part on 0.14.0 ([tables.md](0.15.0/tables.md)):

- **In float32 nothing changes.** The index in `save` has the same 191,236,897 bytes as that of 0.14.0.
- **In bytes a search misses about as many documents**: 21 common ones of 100,000 at `ef` 200, 1 at 1,000 and none at 4,000, for 23, 1 and none. So the advice stands. Recall@10 of other queries is 0.0070 to 0.0077 lower at each `ef`, since the bytes round.
- **A `Put` of one document takes 0.64 to 0.71 times as long** as into a store in float32, with single rounds from 0.57 to 0.83.
