"""Convert an ann-benchmarks or VIBE HDF5 file into a dataset directory:
train.f32 and test.f32, each row scaled to unit length in float64, and
file-ids.i32, the file's own neighbors, for `annbench check`.

usage: python -I convert.py FILE.hdf5 DIR
"""

import os
import sys

import h5py
import numpy as np

import matrix

DISTANCES = {"angular", "cosine"}


def scale(x):
    """Rows divided by their norm in float64, then rounded to float32."""
    x = np.asarray(x, dtype=np.float64)
    n = np.linalg.norm(x, axis=1)
    zero = np.flatnonzero(n == 0)
    if zero.size:
        raise ValueError(f"{zero.size} rows of length 0, first {zero[0]}: no direction to keep")
    return (x / n[:, None]).astype(np.float32)


CHUNK = 100_000  # rows scaled at a time, so a 2.5M-row file fits in memory


def write_scaled(path, ds):
    """Write dataset ds of an HDF5 file scaled, CHUNK rows at a time."""
    with open(path, "wb") as f:
        matrix.write_header(f, np.float32, ds.shape)
        for i in range(0, ds.shape[0], CHUNK):
            try:
                f.write(scale(ds[i : i + CHUNK]).astype("<f4", copy=False).tobytes())
            except ValueError as e:
                raise ValueError(f"{ds.name} rows from {i}: {e}") from None


def convert(src, out):
    os.makedirs(out, exist_ok=True)
    with h5py.File(src, "r") as f:
        dist = f.attrs.get("distance")
        if isinstance(dist, bytes):
            dist = dist.decode()
        if dist not in DISTANCES:
            raise ValueError(f"{src}: distance {dist!r}, want one of {sorted(DISTANCES)}")
        train, test, neighbors = f["train"], f["test"], f["neighbors"][:]
        if neighbors.max() > np.iinfo(np.int32).max or neighbors.max() >= train.shape[0]:
            raise ValueError(f"{src}: neighbor IDs up to {neighbors.max()} for {train.shape[0]} rows")
        write_scaled(os.path.join(out, "train.f32"), train)
        write_scaled(os.path.join(out, "test.f32"), test)
        matrix.write(os.path.join(out, "file-ids.i32"), neighbors.astype(np.int32))
        print(f"{src}: {train.shape[0]} rows, {test.shape[0]} queries, {train.shape[1]} dimensions, distance {dist}")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    convert(sys.argv[1], sys.argv[2])
