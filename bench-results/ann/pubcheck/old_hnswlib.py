"""glove-100-angular, M 16, efConstruction 500, with hnswlib's 2018 branch denorm built in SCRATCH/lib, fed as
ann-benchmarks' hnswlib wrapper feeds it: the file's rows as stored, space cosine, labels in row order; one
thread. Then ef 10, 20, 40, one query per call, k 10.  usage: old_hnswlib.py HDF5 DATASET_DIR SCRATCH"""
import subprocess
import sys
import time

import h5py
import numpy as np

hdf5, data, scratch = sys.argv[1:4]
sys.path.insert(0, f"{scratch}/lib")
import hnswlib  # noqa: E402  the 2018 build


def mat(path, dtype):
    raw = np.fromfile(path, dtype=np.uint8)
    rows, cols = np.frombuffer(raw[8:24].tobytes(), dtype="<u8")
    return np.frombuffer(raw[24:].tobytes(), dtype=dtype).reshape(int(rows), int(cols))


head = subprocess.run(["git", "-C", f"{scratch}/hnsw", "log", "-1", "--format=%H %cI"], capture_output=True, text=True, check=True)
print("hnswlib source:", head.stdout.strip())
f = h5py.File(hdf5, "r")
train, test, fd = f["train"][:], f["test"][:], f["distances"][:]
ti = mat(f"{data}/truth-ids.i32", "<i4")
p = hnswlib.Index(space="cosine", dim=train.shape[1])
p.init_index(max_elements=len(train), ef_construction=500, M=16)
t0 = time.time()
p.add_items(np.asarray(train), np.arange(len(train)), num_threads=1)
print(f"built {len(train)} rows in {time.time() - t0:.1f} s")
p.set_num_threads(1)

# The bindings normalize the first row added into a buffer that is freed before the row is stored.
p.set_ef(10)
lab, dist = p.knn_query(train[0:1], k=3)
print("row 0 as the query: labels", lab[0].tolist(), "distances", dist[0].tolist())


def ab_dist(v, x):  # ann-benchmarks' angular metric (distance.py), on the file's rows
    return 1 - np.dot(v, x) / ((np.sum(v ** 2) ** 0.5) * (np.sum(x ** 2) ** 0.5))


for ef in (10, 20, 40):
    p.set_ef(ef)
    ids = np.array([p.knn_query(test[i:i + 1], k=10)[0][0] for i in range(len(test))], dtype=np.int64)
    strict = sum(len(set(ids[i].tolist()) & set(ti[i, :10].tolist())) for i in range(len(ids)))
    rule = sum(1 for i in range(len(ids)) for j in ids[i] if ab_dist(test[i], train[j]) <= fd[i][9] + 1e-3)
    row0 = int((ids == 0).any(axis=1).sum())
    n = len(ids) * 10
    print(f"ef {ef}: by ID {strict / n:.5f}, knn rule on the file {rule / n:.5f}, queries returning row 0 {row0} of {len(ids)}")
