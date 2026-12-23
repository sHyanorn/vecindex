# peers.py DIR SET METRIC EF...: hnswlib 0.8.0 over DIR/SET, counted as
# main.go counts, and for copies moved by noise the rows that are not the
# first hit of a search for the row itself at ef 1000. `./copies.bin -dir DIR write` makes the sets; "complaints"
# is what complaints.py makes. Needs numpy and hnswlib.
import sys

import hnswlib
import numpy as np

directory, name, metric = sys.argv[1:4]
k = 10
dim = 384 if name == "complaints" else 64
rows, queries = (np.fromfile(f"{directory}/{name}/{f}.f32", np.float32).reshape(-1, dim) for f in ("rows", "q"))
R, Q = rows.astype(np.float64), queries.astype(np.float64)
near = max(1e-6, 20 * float(name.split("-", 1)[1])) if "-" in name else 1e-6


def scores(q):
    return R @ q if metric == "ip" else -((R - q) ** 2).sum(1)


all_scores = [scores(q) for q in Q]
x = hnswlib.Index(space=metric, dim=dim)
x.init_index(len(rows), ef_construction=200, M=16, random_seed=100)
x.add_items(rows, num_threads=4)
for ef in map(int, sys.argv[4:]):
    x.set_ef(ef)
    right = none = half = no_best = 0
    for s, ids in zip(all_scores, x.knn_query(queries, k)[0]):
        got = s[ids.astype(np.int64)]
        c = int((got >= np.partition(s, -k)[-k] - near).sum())
        right, none, half, no_best = right + c, none + (c == 0), half + (c < k // 2), no_best + (got.max() < s.max() - near)
    print(f"{name}\thnswlib\tef {ef}\t{right} of {k * len(Q)} right\t{none} none\t{half} under half\t{no_best} without the best", flush=True)
if "-" in name:
    x.set_ef(1000)
    first = x.knn_query(rows, 1)[0][:, 0]
    print(f"{name}\thnswlib\t{int((first != np.arange(len(rows))).sum())} of {len(rows)} rows are not the first hit of a search for the row", flush=True)
