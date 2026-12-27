"""Write the rows and queries of an HDF5 file as the matrix files train.f32
and test.f32 that `bytes` reads, for docs/DECISIONS.md D071: values as the
file gives them, without the rows and queries of length 0.

usage: python -I bytes_rows.py FILE.hdf5 DIR [ROWS [COLS]]
(the first ROWS rows and COLS values; 0 or none for all)
"""

import os
import sys

import h5py
import numpy as np

QUERIES = 1000
CHUNK = 50_000


def write(path, ds, rows, cols):
    with open(path, "wb") as f:
        f.write(b"annf32\n\x00" + np.array([0, cols], "<u8").tobytes())
        n = 0
        for i in range(0, rows, CHUNK):
            x = np.asarray(ds[i : min(i + CHUNK, rows), :cols], dtype="<f4")
            x = x[(x != 0).any(axis=1)]
            f.write(x.tobytes())
            n += len(x)
        f.seek(8)
        f.write(np.array([n], "<u8").tobytes())
    return n


src, out = sys.argv[1:3]
rows, cols = (list(map(int, sys.argv[3:])) + [0, 0])[:2]
os.makedirs(out, exist_ok=True)
with h5py.File(src, "r") as f:
    train, test = f["train"], f["test"]
    cols = cols or train.shape[1]
    n = write(os.path.join(out, "train.f32"), train, min(rows or train.shape[0], train.shape[0]), cols)
    q = write(os.path.join(out, "test.f32"), test, min(QUERIES, test.shape[0]), cols)
    print(f"{os.path.basename(src)}: distance {f.attrs.get('distance')}, {train.shape[0]} rows, {test.shape[0]} queries; wrote {n} rows, {q} queries, {cols} values")
