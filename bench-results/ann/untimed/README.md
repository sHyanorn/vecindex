# Untimed builds and passes

Plan step 7: every graph was built on one thread, and each graph's untimed recall pass over the ef grid was run, at most two jobs at a time within 3 GiB, beside other jobs on the machine. Their records give the run list and the slot forecast in `../run-list.txt`.

- `sched.py`: the scheduler that ran them (`python -E -s sched.py ROOT QUIET`).
- `done.jsonl`: one record per finished job: the job (kind, implementation, dataset, M), its status, seconds, peak RSS in bytes from `wait4`, the scheduler's memory estimate and the end time (UTC). The coder/hnsw nytimes-256-angular M 32 build's record was written by hand: the scheduler logged the stop at the 3 h cap, at an RSS of 1.09 GiB, then exited before writing it.
- `stopped.jsonl`: the first coder/hnsw nytimes-256-angular M 16 build, stopped unfinished after 6,351 s (D015).
- `forecast.py`: writes `../run-list.txt` from `done.jsonl` and `../rec/`, the untimed passes' records (`python -E -s forecast.py done.jsonl ../rec > ../run-list.txt`).
