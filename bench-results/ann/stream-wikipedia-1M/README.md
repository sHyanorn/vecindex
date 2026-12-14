# The wikipedia-1M expiration runbook

The NeurIPS'23 streaming track's `wikipedia-1M_expiration_time_runbook.yaml` at big-ann-benchmarks 7a41a02: 1,000,000 Cohere embeddings of Wikipedia passages (768 float32 values, inner product), inserted in batches of 10,000 and deleted as they expire, at most 410,000 live, with 100 searches of 5,000 queries for 10 neighbors. DECISIONS.md D022, committed before the first number here, holds the rule, the files and every parameter: T is the recall of a static build on the rows live at the last search, step 260, less 0.02, and vecindex's recall at step 260 is judged against T. Whether its mean recall is within 0.01 of the best comparator's, its time within 1.5 times and its memory within 8 GB is reported and decides nothing.

## Result

recall@10 by the track's definition (D020): the share of the 10 returned rows among the 10 true nearest, rows within 1e-6 of the 10th counting too, against the same truth files of 100 true neighbors per query:

| Run | Recall at step 260 | Mean of 100 steps | Range of steps | Index time | VmHWM (bytes) |
|---|---|---|---|---|---|
| vecindex static build on step 260's rows, ef 40 | 0.8494 | one search | one search | 444 s | 4,434,690,048 |
| vecindex, ef 40 | 0.8385 | 0.8502 | 0.8367 to 0.9150 | 1,510 s | 5,190,369,280 |
| diskannpy 0.7.0, search complexity 40 | 0.8688 | 0.8635 | 0.8303 to 0.9338 | 1,178 s | 4,553,469,952 |
| diskannpy 0.7.0, search complexity 100 | 0.9425 | 0.9432 | 0.9293 to 0.9811 | 1,403 s | the same process |

T = 0.8494 - 0.02 = 0.8294, and vecindex's recall at step 260 is 0.8385, above it. Index time is the time of the inserts, deletes, repairs or consolidations and searches; diskannpy's counts only the searches of its row's complexity. On mean recall vecindex at ef 40 is 0.0930 below diskannpy at complexity 100 and 0.0133 below it at 40, so it is not within 0.01 of the best comparator; its time is 1.08 and 1.28 times diskannpy's, and both stay under 8 GB. At the search steps up to 34,947 deleted nodes, of 512,500 slots, wait in vecindex's graph for a repair.

## A second machine

vecindex, diskannpy and hnswlib ran on a second machine (`machine2/machine.json`) in one session on 2026-12-14, one at a time, with annbench built from 0e5ae55, against the same files and truth; the static build was not run there. vecindex returned the same IDs as above at all 100 search steps (each step's results_sha256); diskannpy's IDs are the same as above at 93 of the 100 steps at each complexity, and its recall at every step.

| Run | Recall at step 260 | Mean of 100 steps | Range of steps | Index time | VmHWM (bytes) |
|---|---|---|---|---|---|
| vecindex, ef 40 | 0.8385 | 0.8502 | 0.8367 to 0.9150 | 1,289 s | 5,312,880,640 |
| diskannpy 0.7.0, search complexity 40 | 0.8688 | 0.8635 | 0.8303 to 0.9338 | 1,312 s | 4,555,530,240 |
| diskannpy 0.7.0, search complexity 100 | 0.9425 | 0.9432 | 0.9293 to 0.9811 | 1,540 s | the same process |
| hnswlib 0.9.0, ef 40 | 0.8445 | 0.8506 | 0.8360 to 0.9155 | 3,555 s | 4,490,121,216 |

hnswlib's mean recall is 0.0004 above vecindex's and its recall at step 260 0.0060 above, in 2.76 times vecindex's time. The best comparator is again diskannpy at complexity 100, 0.0930 above vecindex on the mean, so vecindex is not within 0.01 of it; vecindex's time is 0.98 and 0.84 times diskannpy's at complexities 40 and 100, and every run stays under 8 GB.

## Files

- `static.tsv`, `vecindex.tsv`: a line per search step from `annbench stream`, with the index's seconds so far; `static.txt`, `vecindex.txt`: what it printed
- `diskann-ls40.tsv`, `diskann-ls100.tsv`: a line per search step from `annbench stream-score`; `diskann-steps.tsv`: a line per operation from `py/stream.py`; `diskann-summary.tsv`: its parameters, seconds per operation and VmHWM
- `ops.tsv`: the runbook's steps from `annbench stream-ops`
- `machine.json`: `annbench machine`; 4 logical CPUs and 16,473,228 kB of memory
- `machine2/`: the second machine's runs under the same names, with `hnswlib-ef40.tsv` from `annbench stream-score` and `hnswlib-steps.tsv`, `hnswlib-summary.tsv` from `py/stream.py`; `env.txt` gives the builds and Python packages. Its runbook steps are `ops.tsv` here.

Each step's results_sha256 pins the IDs returned; the IDs themselves are not kept here.

## Commands

From `bench/`, with the data in `DIR` (`train.f32`, `test.f32`, hashes in D022) and annbench built from db9c109 (0e5ae55 for `machine2/`):

```bash
annbench stream-truth -runbook RB -name wikipedia-1M -dir DIR -workers 4 -out TRUTH
annbench stream -static -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -workers 1 -out static.tsv
annbench stream -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -workers 4 -ids IDS -out vecindex.tsv
annbench stream-ops -runbook RB -name wikipedia-1M -dir DIR -out ops.tsv
python -E -s py/stream.py --impl diskann --dir DIR --ops ops.tsv --out DK --search 100,40 --max-pts 410000
annbench stream-score -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -ids DK/search40 -label diskannpy-R32-L100-Ls40 -out diskann-ls40.tsv
python -E -s py/stream.py --impl hnswlib --dir DIR --ops ops.tsv --out HN --search 40 --capacity 512500
annbench stream-score -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -ids HN/search40 -label hnswlib-M16-efc200-ef40 -out hnswlib-ef40.tsv
```

diskannpy runs in Python 3.11 from `py/diskann/requirements.txt` (`uv pip sync --require-hashes`); M, efConstruction, ef and k are the defaults of `stream`, R, L and the threads those of `stream.py`. hnswlib 0.9.0 is built from d9b3608 with its setup.py's flags, in uv's CPython 3.12.13 with PyPI packages at the versions of `py/conda-lock.txt` (`machine2/env.txt`); M, ef_construction, the seed and the threads are the defaults of `stream.py`.

## Limits

- The truth files at the runbook's `gt_url` do not fit this runbook (D020): 80 files for steps 2 to 222 with IDs up to 7,963,483, so they are not used. The truth here is `annbench stream-truth`'s, in float64, where the track computes in float32; five steps are checked against an independent float32 scan (D020), and a tie within 1e-6 can count differently from the track's own tool.
- One run each per machine, and no time is repeated on one machine. From the first machine to the second, vecindex's time fell by 15% and diskannpy's rose by 11% at complexity 40 and 10% at 100, which reverses their order at both.
- VmHWM is the whole process. annbench reads `train.f32` (3,072,000,024 bytes) into memory; `stream.py` maps it, and the rows it touches count too.
- diskannpy's two complexities ran in one process, so its VmHWM covers both.
- hnswlib ran on the second machine only; its time is set against the runs there.
- The seven commits from D022 to this file reached GitHub in one push on 2026-12-14 at 05:05:58 UTC; their order is the commits' order, and their times are the commits' own.
