"""Write the first 300,000 rows of Cohere's embeddings of Wikipedia, as VectorDBBench has
them, and its 1,000 queries as float32 values: python -I wikipedia.py DOWNLOADS DIR.
DOWNLOADS has train.parquet and test.parquet of
https://assets.zilliz.com/benchmark/cohere_medium_1m/"""

import sys

import numpy as np
import pyarrow.parquet as pq

for name, out, rows in ("train", "base", 300000), ("test", "query", 1000):
    with open(f"{sys.argv[2]}/{out}.f32", "wb") as f:
        for batch in pq.ParquetFile(f"{sys.argv[1]}/{name}.parquet").iter_batches(10000, columns=["emb"]):
            batch = batch.column(0)[:rows]
            batch.flatten().to_numpy().astype("<f4").tofile(f)
            rows -= len(batch)
            if rows == 0:
                break
