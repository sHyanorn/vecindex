"""Matrix files as bench/ann/file.go writes them: an 8-byte magic naming the
element type, rows and columns as uint64, then the elements, little-endian."""

import os

import numpy as np

MAGIC = {np.float32: b"annf32\n\x00", np.int32: b"anni32\n\x00", np.float64: b"annf64\n\x00"}
HEADER = 24


def write_header(f, dtype, shape):
    f.write(MAGIC[dtype])
    f.write(np.array(shape, dtype="<u8").tobytes())


def write(path, a):
    a = np.ascontiguousarray(a)
    with open(path, "wb") as f:
        write_header(f, a.dtype.type, a.shape)
        f.write(a.astype(a.dtype.newbyteorder("<"), copy=False).tobytes())


def read(path, dtype, mmap=False):
    """Read a matrix file, or with mmap map it read-only."""
    with open(path, "rb") as f:
        head = f.read(HEADER)
    if head[:8] != MAGIC[dtype]:
        raise ValueError(f"{path}: magic {head[:8]!r}, want {MAGIC[dtype]!r}")
    rows, cols = (int(v) for v in np.frombuffer(head[8:], dtype="<u8"))
    dt = np.dtype(dtype).newbyteorder("<")
    if os.path.getsize(path) != HEADER + rows * cols * dt.itemsize:
        raise ValueError(f"{path}: {os.path.getsize(path)} bytes, want {HEADER + rows * cols * dt.itemsize} for {rows}×{cols}")
    if mmap:
        return np.memmap(path, dtype=dt, mode="r", offset=HEADER, shape=(rows, cols))
    return np.fromfile(path, dtype=dt, offset=HEADER).reshape(rows, cols)
