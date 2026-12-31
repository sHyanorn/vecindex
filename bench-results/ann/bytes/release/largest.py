"""How many times as large as the next the largest value of a row is, without signs:
the median over the first 20,000 rows of each set.

usage: python -I largest.py DIR... > largest.tsv    DIR as run.sh has them in data
"""

import os
import sys

import numpy as np

print("set", "largest over next", "most often the value", "in this share of the rows", sep="\t")
for d in sys.argv[1:]:
    path = os.path.join(d, "train.f32")
    rows, cols = map(int, np.fromfile(path, "<u8", 2, offset=8))
    x = np.abs(np.fromfile(path, "<f4", min(rows, 20_000) * cols, offset=24).reshape(-1, cols))
    two = np.partition(x, cols - 2, axis=1)[:, -2:]
    at = np.bincount(x.argmax(axis=1))
    print(os.path.basename(d), f"{np.median(two[:, 1] / two[:, 0]):.2f}", at.argmax(), f"{at.max() / len(x):.2f}", sep="\t")
