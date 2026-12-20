# Cycle test of deletes and inserts

FreshDiskANN's cycle test (arXiv:2105.09613v1) on the first 100,000 unit rows of glove-100-angular (D013) and its 10,000 test queries, run on the machine of `machine.json` at commit 16c90c7. A static build, then rounds that each delete a share of the rows, drawn from a PCG stream, and insert the same rows again: 20 rounds of 5% (`p5-*`) and 5 rounds of 50% (`p50-*`). After the build (round 0) and after each round: recall@10 at ef 40 and 100 by the streaming track's rule (D020) against the exact top 100 of the 100,000 rows, all live at the end of every round; the time of each ef's search pass on one goroutine; the live nodes not reached on layer 0 from the entry point, through deleted nodes too, which searches go through; the slots in use (live and deleted nodes); and for vecindex the repairs run and their summed wall time.

Runs, at M 16, efConstruction 200:

- `repair-0.1`, `repair-0.01`: vecindex with batch repair at a share of 10% and 1% of deleted nodes, 125,000 slots, repairs on 4 goroutines
- `exclude-0.1`: the same at 10%, with deleted nodes kept out of a new node's neighbors (hnswlib's rule)
- `fill-0.1`: the same at 10%, with each repaired list filled up to its capacity with the nearest candidates the selection left out
- `none-0`: vecindex without repair, one slot per insert
- `hnswlib`: hnswlib 0.9.0 with `allow_replace_deleted`, `mark_deleted` and `add_items(replace_deleted=True)`, 125,000 slots, one thread, seed 100; its IDs are scored by `annbench cycle-score` into `*-hnswlib-recall.tsv`

`p5-summary.tsv` and `p50-summary.tsv` gather the runs per round.

Commands, with the dataset directory written by `bench/py/convert.py`:

```bash
annbench cycle -dir DIR -rows 100000 -frac 0.05 -rounds 20 -variant repair -share 0.1 -work WORK -out p5-repair-0.1.tsv
python -E -s -B cycle.py --dir DIR --schedule WORK/schedule-100000-5000-20-1.i32 --out p5-hnswlib
annbench cycle-score -dir DIR -rows 100000 -work WORK -ids p5-hnswlib-ef40.i32,p5-hnswlib-ef100.i32
```

At 16c90c7, `-variant fill` and `-variant exclude` gave the runs of those names. From v0.6.0 every repair fills, so `-variant repair` gave `fill-0.1` until D021's amendment of 2026-12-20, from which a repair fills each list up to the length it had and a row in a freed slot selects up to 2M neighbors on layer 0 (`bench-results/ann/reinsert` runs both cycles with that code); the selection alone and hnswlib's rule are no longer in the code.

Departures: hnswlib runs in space `ip`, where D014 uses `cosine`; on unit rows both give the same order, and `ip` stores the rows as given. hnswlib inserts each round's rows under new labels, since `replace_deleted` loses a deleted label that is inserted again (hnswalg.h line 984 at d9b3608; `hnswlib-replace-label.py` shows it on 50 rows). The Python packages are PyPI wheels of the versions in `bench/py/conda-lock.txt` on CPython 3.12.13, in place of the lock's conda builds and 3.12.16 (`env.txt`). Search times come from one pass each on a cloud machine shared with other work: the same search over the same static build took 0.631 s in hnswlib's 5% run and 1.155 s in its 50% run.

Limit of this test: recall at a fixed ef cannot separate repair from no repair. Without repair, searches walk through the deleted nodes until they hold ef live results, so recall rises while each search costs more: at round 20 of the 5% cycle the search pass took 1.34 s against 0.69 s after the build, over 200,000 slots against the 110,313 that repair at 10% used at most.

Outcome: v0.6.0 repairs at the 10% share and fills each repaired list up to its capacity (`fill-0.1`), which held recall in both cycles, where repair by the selection alone lost more the more repairs ran (`repair-0.1`, 9 repairs, and `repair-0.01`, about 100). Filling costs repair time: up to 4.3 s per round of the 50% cycle against 2.0 s. hnswlib's rule for deleted nodes lowered recall in both cycles and is not adopted.
