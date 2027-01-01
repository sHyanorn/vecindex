"""Write rows 500,000 to 699,999 of train.parquet (../wikipedia.py) as the index's and rows
730,000 to 734,999 as queries, none of which the runs of D120 use:
python -I rows.py DOWNLOADS DIR"""

import sys

import numpy as np
import pyarrow.parquet as pq

at = 0
parts = {"base": (500000, 700000), "query": (730000, 735000)}
files = {name: open(f"{sys.argv[2]}/{name}.f32", "wb") for name in parts}
for batch in pq.ParquetFile(f"{sys.argv[1]}/train.parquet").iter_batches(10000, columns=["emb"]):
    for name, (first, end) in parts.items():
        batch.column(0)[max(0, first - at) : max(0, end - at)].flatten().to_numpy().astype("<f4").tofile(files[name])
    at += len(batch)
    if at >= 735000:
        break
