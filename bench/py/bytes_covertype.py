"""Write Covertype, a table whose columns have different units, as the matrix files
that `bytes` reads: 100,000 rows and 1,000 others as queries, drawn at random. Four
sets, the 10 measured columns and all 54, each as they are and with every column
shifted and scaled to mean 0 and standard deviation 1.

The data is of Jock A. Blackard and Colorado State University (UCI, dataset 31).

usage: python -I bytes_covertype.py covertype.zip DIR
"""

import gzip
import os
import sys
import zipfile

import numpy as np

ROWS, QUERIES = 100_000, 1000

with zipfile.ZipFile(sys.argv[1]) as z, z.open("covtype.data.gz") as f:
    table = np.loadtxt(gzip.open(f), delimiter=",")
table = table[np.random.default_rng(1).permutation(len(table))[: ROWS + QUERIES]]
for cols in 10, 54:
    x = table[:, :cols]
    spread = x[:ROWS].std(0)
    spread[spread == 0] = 1
    for name, y in (f"covertype-{cols}", x), (f"covertype-{cols}-scaled", (x - x[:ROWS].mean(0)) / spread):
        out = os.path.join(sys.argv[2], name)
        os.makedirs(out, exist_ok=True)
        for part, rows in ("train", y[:ROWS]), ("test", y[ROWS:]):
            with open(os.path.join(out, part + ".f32"), "wb") as f:
                f.write(b"annf32\n\x00" + np.array(rows.shape, "<u8").tobytes() + rows.astype("<f4").tobytes())
