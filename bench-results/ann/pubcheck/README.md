# Published-recall diagnostics (D015)

On 2026-12-07 the check of ann-benchmarks' published recall on glove-100-angular at M 16 failed at ef 10, 20 and 40 (the untimed passes are in `../rec/`). `run.sh` produced every other file here, untimed, one thread per job:

- `fetch.txt`: the SHA-256 of glove-100-angular.hdf5, fetched again, equal to the one pinned in `bench/data.sha256`.
- `vecindex-m16.jsonl`: annbench search records of vecindex's step 7 graph at ef 10, 20 and 40; the search also dumps the IDs that `file_vs_truth.py` reads.
- `file-vs-truth.txt`, from `file_vs_truth.py`: the file's own distances against annbench truth, and the recall of those IDs by ID, by ann-benchmarks' rule on the file's distances, and by annbench.
- `old-hnswlib.txt`, from `old_hnswlib.py`: hnswlib at 4b2cb72, the head of nmslib/hnsw's branch denorm that ann-benchmarks' `install/Dockerfile.hnswlib` checks out, built and searched here as ann-benchmarks' wrapper feeds it, with the queries that return row 0.
- `old-hnswlib-run1.txt`: an earlier build by the same steps, from a copy of `old_hnswlib.py` with its paths written in; row 0 holds what a freed buffer held, so it differs between the two builds, and the recall with it.

The ann-benchmarks source behind the published points: its README at 266b14f dates the results to April 2023; at e5dc43f (2023-04-29) `ann_benchmarks/plotting/metrics.py`, `distance.py`, `runner.py`, `algos.yaml` and `install/Dockerfile.hnswlib` and `Dockerfile.faiss` hold the rule, the parameters and the library builds.
