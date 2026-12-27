"""hnswlib and FAISS on the sets that cmd/inner measures (bench-results/ann/inner):
M 16, efConstruction 200, one thread, by inner product.

usage: python -I inner.py NAME DIR

NAME is hnswlib, faiss16 or faiss32 (HNSW16 and HNSW32). FAISS's 16 has as many
links a row on layer 0 as M 16 of the others, 32, and its 32 has 64. DIR has
train.f32, test.f32 and the file that cmd/inner truth writes. It prints the
seconds of the build and the recall at each ef.
"""

import os
import sys
import time

import faiss
import hnswlib
import numpy as np

K, EFS = 10, (80, 200, 400, 2560)


def matrix(path, dtype):
    rows, cols = np.fromfile(path, "<u8", 2, offset=8)
    return np.fromfile(path, dtype, offset=24).reshape(int(rows), int(cols))


name, path = sys.argv[1:]
rows, queries, truth = (matrix(f"{path}/{f}", t) for f, t in (("train.f32", "<f4"), ("test.f32", "<f4"), ("truth.f64", "<f8")))
faiss.omp_set_num_threads(1)
began = time.time()
if name == "hnswlib":
    index = hnswlib.Index(space="ip", dim=rows.shape[1])
    index.init_index(max_elements=len(rows), M=16, ef_construction=200, random_seed=100)
    index.add_items(rows, num_threads=1)
else:
    index = faiss.IndexHNSWFlat(rows.shape[1], int(name[5:]), faiss.METRIC_INNER_PRODUCT)
    index.hnsw.efConstruction = 200
    index.add(rows)
print(os.path.basename(path), name, "build", f"{time.time() - began:.0f} s", sep="\t", flush=True)
for ef in EFS:
    if name == "hnswlib":
        index.set_ef(ef)
        ids = index.knn_query(queries, K, num_threads=1)[0]
    else:
        index.hnsw.efSearch = ef
        ids = index.search(queries, K)[1]
    # FAISS fills up with -1 where it finds fewer.
    found = sum(int((rows[i[i >= 0]].astype(np.float64) @ q.astype(np.float64) >= t - 1e-12 * abs(t)).sum()) for q, i, t in zip(queries, ids.astype(np.int64), truth[:, 0]))
    print(os.path.basename(path), name, ef, f"{found / (K * len(queries)):.4f}", sep="\t", flush=True)
