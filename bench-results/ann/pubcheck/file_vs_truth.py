"""glove-100-angular: the file's own distances against annbench truth, and three recalls of IDs dumped by
annbench search -dump at ef 10, 20, 40.  usage: file_vs_truth.py HDF5 DATASET_DIR DUMP_PREFIX"""
import sys

import h5py
import numpy as np

hdf5, data, dump = sys.argv[1:4]


def mat(path, dtype):
    raw = np.fromfile(path, dtype=np.uint8)
    rows, cols = np.frombuffer(raw[8:24].tobytes(), dtype="<u8")
    return np.frombuffer(raw[24:].tobytes(), dtype=dtype).reshape(int(rows), int(cols))


f = h5py.File(hdf5, "r")
train, test = f["train"][:], f["test"][:]
fd, fn = f["distances"][:], f["neighbors"][:]
td, ti = mat(f"{data}/truth-dist.f64", "<f8"), mat(f"{data}/truth-ids.i32", "<i4")
print("file: distance", f.attrs["distance"], "train", train.shape, "test", test.shape, "distances", fd.shape)

a, b = fd[:, :10].astype(np.float64), td[:, :10]
print("(a) the file's first 10 distances per query against annbench truth's")
print("    largest |file - truth|:", np.abs(a - b).max())
print("    file / truth: least", (a / b).min(), "median", np.median(a / b), "largest", (a / b).max())
print("    queries whose 10th distance differs by more than 1e-3:", int((np.abs(a[:, 9] - b[:, 9]) > 1e-3).sum()))
print("    queries whose first 10 neighbors are the same set:", sum(set(fn[i, :10]) == set(ti[i, :10]) for i in range(len(fn))))


def ab_dist(v, x):  # ann-benchmarks' angular metric (distance.py), on the file's rows
    return 1 - np.dot(v, x) / ((np.sum(v ** 2) ** 0.5) * (np.sum(x ** 2) ** 0.5))


print("(b) recall of the dumped IDs: by ID against truth's first 10; ann-benchmarks' knn rule on the file's")
print("    distances (a row counts when its distance is at most the file's 10th distance + 1e-3); annbench's counts")
for ef in (10, 20, 40):
    ids = mat(f"{dump}.ef{ef}.ids.i32", "<i4")
    counts = mat(f"{dump}.ef{ef}.counts.i32", "<i4")
    strict = sum(len(set(ids[i, :10]) & set(ti[i, :10])) for i in range(len(ids)))
    rule = sum(1 for i in range(len(ids)) for j in ids[i, :10] if j >= 0 and ab_dist(test[i], train[j]) <= fd[i][9] + 1e-3)
    n = len(ids) * 10
    print(f"    ef {ef}: by ID {strict / n:.5f}, knn rule on the file {rule / n:.5f}, annbench {counts.sum() / n:.5f}")
