"""Convert an ann-benchmarks or VIBE HDF5 file into a dataset directory:
train.f32 and test.f32, file-ids.i32, the file's own neighbors, for
`annbench check`, and space, the set's distance. For an angular or cosine
file each row is scaled to unit length in float64; rows and queries of
length 0, which have no direction, are dropped and the file's neighbor IDs
renumbered (docs/DECISIONS.md D013). A euclidean file's rows are written as
the file gives them (D029).

usage: python -E -s convert.py FILE.hdf5 DIR
(not -I, which leaves this directory, and matrix.py, off the import path)
"""

import os
import sys

import h5py
import numpy as np

import matrix

SPACES = {"angular": "angular", "cosine": "angular", "euclidean": "euclidean"}  # the file's distance: the set's space

CHUNK = 100_000  # rows read at a time, so a large file fits in memory


def norms(ds):
    """The float64 norm of every row of ds, CHUNK rows at a time."""
    return np.concatenate([np.linalg.norm(np.asarray(ds[i : i + CHUNK], dtype=np.float64), axis=1) for i in range(0, ds.shape[0], CHUNK)])


def scale(x):
    """Rows divided by their norm in float64, then rounded to float32."""
    x = np.asarray(x, dtype=np.float64)
    return (x / np.linalg.norm(x, axis=1)[:, None]).astype(np.float32)


def write_rows(path, ds, keep, f32):
    """Write the rows of ds that keep marks, through f32, CHUNK rows at a time."""
    with open(path, "wb") as f:
        matrix.write_header(f, np.float32, (int(keep.sum()), ds.shape[1]))
        for i in range(0, ds.shape[0], CHUNK):
            f.write(f32(ds[i : i + CHUNK][keep[i : i + CHUNK]]).astype("<f4", copy=False).tobytes())


def convert(src, out):
    os.makedirs(out, exist_ok=True)
    with h5py.File(src, "r") as f:
        dist = f.attrs.get("distance")
        if isinstance(dist, bytes):
            dist = dist.decode()
        if dist not in SPACES:
            raise ValueError(f"{src}: distance {dist!r}, want one of {sorted(SPACES)}")
        space = SPACES[dist]
        train, test = f["train"], f["test"]
        if space == "angular":
            keep_train, keep_test, f32 = norms(train) > 0, norms(test) > 0, scale
        else:
            keep_train, keep_test, f32 = np.ones(train.shape[0], bool), np.ones(test.shape[0], bool), lambda x: np.asarray(x, dtype=np.float32)
        neighbors = f["neighbors"][:][keep_test]
        if neighbors.min() < 0 or neighbors.max() >= train.shape[0]:
            raise ValueError(f"{src}: neighbor IDs from {neighbors.min()} to {neighbors.max()} for {train.shape[0]} rows")
        if not keep_train[neighbors].all():
            raise ValueError(f"{src}: the file's neighbors include rows of length 0")
        new_id = np.cumsum(keep_train) - 1  # a kept row's ID among the kept rows
        write_rows(os.path.join(out, "train.f32"), train, keep_train, f32)
        write_rows(os.path.join(out, "test.f32"), test, keep_test, f32)
        matrix.write(os.path.join(out, "file-ids.i32"), new_id[neighbors].astype(np.int32))
        with open(os.path.join(out, "space"), "w") as sf:
            sf.write(space + "\n")
        print(
            f"{src}: {keep_train.sum()} rows, {keep_test.sum()} queries, {train.shape[1]} dimensions, distance {dist}; "
            f"dropped as of length 0: {(~keep_train).sum()} rows, {(~keep_test).sum()} queries"
        )


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    convert(sys.argv[1], sys.argv[2])
