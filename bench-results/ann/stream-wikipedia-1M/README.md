# The wikipedia-1M expiration runbook

The NeurIPS'23 streaming track's `wikipedia-1M_expiration_time_runbook.yaml` at big-ann-benchmarks 7a41a02: 1,000,000 Cohere embeddings of Wikipedia passages (768 float32 values, inner product), inserted in batches of 10,000 and deleted as they expire, at most 410,000 live, with 100 searches of 5,000 queries for 10 neighbors. DECISIONS.md D022, committed before the first number here, holds the rule, the files and every parameter: T is the recall of a static build on the rows live at the last search, step 260, less 0.02, and vecindex passes if its recall at step 260 is at least T. Whether its mean recall is within 0.01 of the best comparator's, its time within 1.5 times and its memory within 8 GB is reported and decides nothing.

## Result

recall@10 by the track's definition (D020): the share of the 10 returned rows among the 10 true nearest, rows within 1e-6 of the 10th counting too, against the same truth files of 100 true neighbors per query:

| Run | Recall at step 260 | Mean of 100 steps | Range of steps | Index time | VmHWM (bytes) |
|---|---|---|---|---|---|
| vecindex static build on step 260's rows, ef 40 | 0.8494 | one search | one search | 444 s | 4,434,690,048 |
| vecindex, ef 40 | 0.8385 | 0.8502 | 0.8367 to 0.9150 | 1,510 s | 5,190,369,280 |
| diskannpy 0.7.0, search complexity 40 | 0.8688 | 0.8635 | 0.8303 to 0.9338 | 1,178 s | 4,553,469,952 |
| diskannpy 0.7.0, search complexity 100 | 0.9425 | 0.9432 | 0.9293 to 0.9811 | 1,403 s | the same process |

T = 0.8494 - 0.02 = 0.8294, and vecindex's recall at step 260 is 0.8385, above it. Index time is the time of the inserts, deletes, repairs or consolidations and searches; diskannpy's counts only the searches of its row's complexity. On mean recall vecindex at ef 40 is 0.0930 below diskannpy at complexity 100 and 0.0133 below it at 40, so it is not within 0.01 of the best comparator; its time is 1.08 and 1.28 times diskannpy's, and both stay under 8 GB. At the search steps up to 34,947 deleted nodes, of 512,500 slots, wait in vecindex's graph for a repair.

## Files

- `static.tsv`, `vecindex.tsv`: a line per search step from `annbench stream`, with the index's seconds so far; `static.txt`, `vecindex.txt`: what it printed
- `diskann-ls40.tsv`, `diskann-ls100.tsv`: a line per search step from `annbench stream-score`; `diskann-steps.tsv`: a line per operation from `py/stream.py`; `diskann-summary.tsv`: its parameters, seconds per operation and VmHWM
- `ops.tsv`: the runbook's steps from `annbench stream-ops`
- `machine.json`: `annbench machine`; 4 logical CPUs and 16,473,228 kB of memory

Each step's results_sha256 pins the IDs returned; the IDs themselves are not kept here.

## Commands

From `bench/`, with the data in `DIR` (`train.f32`, `test.f32`, hashes in D022) and annbench built from db9c109:

```bash
annbench stream-truth -runbook RB -name wikipedia-1M -dir DIR -workers 4 -out TRUTH
annbench stream -static -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -workers 1 -out static.tsv
annbench stream -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -workers 4 -ids IDS -out vecindex.tsv
annbench stream-ops -runbook RB -name wikipedia-1M -dir DIR -out ops.tsv
python -E -s py/stream.py --impl diskann --dir DIR --ops ops.tsv --out DK --search 100,40 --max-pts 410000
annbench stream-score -runbook RB -name wikipedia-1M -dir DIR -truth TRUTH -ids DK/search40 -label diskannpy-R32-L100-Ls40 -out diskann-ls40.tsv
```

diskannpy runs in Python 3.11.15 from `py/diskann/requirements.txt` (`uv pip sync --require-hashes`); M, efConstruction, ef and k are the defaults of `stream`, R, L and the threads those of `stream.py`.

## Limits

- The truth files at the runbook's `gt_url` do not fit this runbook (D020): 80 files for steps 2 to 222 with IDs up to 7,963,483. They were downloaded, each matched the server's Content-MD5, and are not used. The truth here is `annbench stream-truth`'s, in float64, where the track computes in float32. Against a numpy float32 scan at steps 2, 40, 100, 180 and 260, 4,993 to 4,998 of the 5,000 queries have the same 100 true neighbors, up to 2 more the same up to ties within 1e-6, and in the other 2 to 7 the neighbors that differ lie within 6.8e-6 of the 100th; the top 10 differs beyond ties in 1 query at steps 40 and 180.
- One run each, on one machine; the times are not repeated.
- VmHWM is the whole process. annbench reads `train.f32` (3,072,000,024 bytes) into memory; `stream.py` maps it, and the rows it touches count too.
- diskannpy's two complexities ran in one process, so its VmHWM covers both.
- hnswlib with `replace_deleted` (D022) is not in this table: no copy of hnswlib d9b3608 was at hand.
