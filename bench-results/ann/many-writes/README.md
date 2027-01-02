# A store after many writes, beside a new one of the same documents

A store that had been written to for long found less than a new one. Since 0.14.0 a repair keeps the links between rows that stay, by `Cosine` and `L2`, and most of the loss is gone (D115). `main.go` adds, replaces and deletes documents in a store by `Cosine` until 1,250,000 rows are written, and then puts the documents that are left into a new store. `gen.go` makes them: 192 values, 1,000 topics that move on with each version, and 4% near copies. Everything follows from the seed.

"After" is 0.16.0 (3311dd0b) with the change that 0.14.0 has in 815d61a and 93958ff, and "before" 0.16.0 itself. Seeds 2 and 3 were the judges, once each. The others were seen while the change was made.

| | recall@10, `ef` 20 | `ef` 200, the default | `ef` 1,000 | not found by their own vector at `ef` 200: plain, in small groups, in large ones |
|---|---|---|---|---|
| seed 2, before (`runs-2-v0.16.0.txt`) | 0.9470 | 0.9997 | 0.9997 | 209, 1, 0 |
| after (`runs-2-after.txt`) | 0.9807 | 0.9997 | 0.9998 | 31, 0, 0 |
| with D121 too (`runs-2-both.txt`) | 0.9807 | 0.9997 | 0.9998 | 30, 0, 0 |
| a new store | 0.9880 | 1.0000 | 1.0000 | 15, 0, 0 |
| seed 3, before (`runs-3-v0.16.0.txt`) | 0.9403 | 0.9972 | 0.9997 | 205, 1, 0 |
| after (`runs-3-after.txt`) | 0.9722 | 0.9993 | 0.9998 | 30, 0, 17 |
| with D121 too (`runs-3-both.txt`) | 0.9722 | 0.9993 | 0.9998 | 31, 0, 36 |
| a new store | 0.9843 | 0.9997 | 1.0000 | 9, 0, 0 |
| seed 1, 0.12.0 (`runs-1-v0.12.0.txt`) | 0.9455 | 0.9988 | 0.9993 | 411 plain |
| 0.13.0 (`runs-1.txt`) | 0.9430 | 0.9980 | 0.9998 | 330, 1, 0 |
| before (`runs-1-v0.16.0.txt`) | 0.9547 | 0.9982 | 0.9997 | 141, 1, 4 |
| after (`runs-1-after.txt`) | 0.9863 | 0.9998 | 1.0000 | 42, 0, 0 |
| a new store | 0.9805 | 1.0000 | 1.0000 | 6, 0, 0 |

- Recall is over 600 queries near random documents, against all documents. The seconds in the outputs hold the checks too and are no figures of speed.
- "With D121 too" is 730ca98, which also finds the places of many rows on all cores. Its lines are in D121. The 36 rows in large groups are all found at `ef` 1,000. Which groups they are of was not looked at.
- It goes up and down on the way: see the checks at every 250,000 rows.
- A store that 0.16.0 wrote, written on by the code after (`runs-2-on-after.txt`) and by 0.16.0 (`runs-2-on-v0.16.0.txt`).
- With one byte a value: `runs-1-bytes-*.txt`.
- Made-up documents, by `Cosine`. What `InnerProduct` loses after so many writes was not counted.

## Other counts

| | |
|---|---|
| [cost.md](cost.md) | what writes, parts of a repair and searches cost, 15 rounds in turns, by `cost.sh` and `ratios.py` from `cost-*.tsv` |
| [sets.md](sets.md) | the five sets of [write-wait](../write-wait) after 20 rounds of a tenth, with and without a filter, by `sets.diff` and `sets.py` |
| `graphs.txt` | the graphs of `Build` over four public sets, by `graphs.sh` |
| `versions.txt` | 0.9.0 to 0.16.0 open and change files of the code after, by `versions.sh` |
| [cause](cause) | why recall was lost, and the rules that were tried. `run.sh` makes `cause/out` with 0.16.0 and `lab.diff`, `same.py` makes `same.md` from that and from `distances`, for which `distances.diff` is applied to `cost.go`. `switches` are seed 1 without one kind of write each, by the program of branch `pm-vi-recall-programs`. `step-2` is the second step of D115, and `groups.diff` names the 17 rows of seed 3 |

Machine: a cloud machine with 4 vCPUs, 16 GB, Linux 6.18.44-fc-v5796, go1.27.5, on 2027-01-01. `cost.sh` ran alone on it, and nothing else here is a time.

## Commands

```bash
go build -o manywrites . && mkdir /tmp/manywrites && ./manywrites -dir /tmp/manywrites -seed 2
./manywrites -dir STORE -seed 2 -from 1265260 -rows 2500000 -every 125000   # go on with a store
./cost.sh BEFORE WORK topics-192 15 > cost-topics.tsv      # BEFORE is the tree of the version before
./cost.sh BEFORE WORK glove-100 15 glove.f32 100 > cost-glove.tsv   # its first 102,000 rows as float32
python3 -I ratios.py cost-topics.tsv cost-glove.tsv > cost.md
python3 -I sets.py sets-before.txt sets-after.txt > sets.md
./versions.sh WORK v0.9.0 v0.10.0 v0.11.0 v0.11.1 v0.12.0 b6914d33 3ed53a19 b435df2 3311dd0b > versions.txt
cause/run.sh TREE WORK                                     # TREE is that of 3311dd0b, about 50 minutes
```

A run of `manywrites` takes about 15 minutes on 4 CPUs, with go1.27.5. `-bytes` needs 0.15.0 or later, and `sets.diff` is for the signatures of 0.16.0.
