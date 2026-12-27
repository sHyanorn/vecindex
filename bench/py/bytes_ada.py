"""Write the OpenAI ada-002 vectors of the first files of dbpedia-entities-openai-1M
as the matrix files that `bytes` reads, for docs/DECISIONS.md D071. The set has no
queries: the first 1,000 rows are taken for these and left out of the others.

usage: python -I bytes_ada.py DIR FILE.parquet...
"""

import os
import sys

import numpy as np
import pyarrow.parquet as pq

QUERIES = 1000

out, files = sys.argv[1], sys.argv[2:]
os.makedirs(out, exist_ok=True)


def batches():
    for name in files:
        for b in pq.ParquetFile(name).iter_batches(4096, columns=["openai"]):
            yield b.column(0).flatten().to_numpy(zero_copy_only=False).astype("<f4").reshape(b.num_rows, -1)


def header(rows, cols):
    return b"annf32\n\x00" + np.array([rows, cols], "<u8").tobytes()


n = 0
with open(os.path.join(out, "train.f32"), "wb") as f:
    for x in batches():
        if n == 0:
            f.write(header(0, x.shape[1]))
            with open(os.path.join(out, "test.f32"), "wb") as q:
                q.write(header(QUERIES, x.shape[1]) + x[:QUERIES].tobytes())
            x = x[QUERIES:]
        f.write(x.tobytes())
        n += len(x)
    f.seek(0)
    f.write(header(n, x.shape[1]))
print(f"wrote {n} rows, {QUERIES} queries, {x.shape[1]} values")
