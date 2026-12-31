"""Write the rows and queries of DIR, matrix files as ../../../../bench/py/bytes_rows.py
writes them, to OUT with one value more, by which L2 orders the rows as the inner
product does (D081): python -I added.py DIR OUT"""

import os
import sys

import numpy as np


def read(name):
    path = f"{sys.argv[1]}/{name}.f32"
    rows, cols = np.fromfile(path, "<u8", 2, offset=8)
    return np.fromfile(path, "<f4", offset=24).reshape(int(rows), int(cols))


def write(name, x, added):
    x = np.column_stack([x, added]).astype("<f4")
    with open(f"{sys.argv[2]}/{name}.f32", "wb") as f:
        f.write(b"annf32\n\x00" + np.array(x.shape, "<u8").tobytes() + x.tobytes())


os.makedirs(sys.argv[2])
rows, queries = read("train"), read("test")
squares = (rows.astype("f8") ** 2).sum(1)
added = np.sqrt(squares.max() - squares)
largest = np.sort(np.abs(rows), 1)[:, -1]
print(f"{sys.argv[2]}: the value is {np.median(added / largest):.1f} times as large as the largest other, in the median")
write("train", rows, added)
write("test", queries, np.zeros(len(queries)))
