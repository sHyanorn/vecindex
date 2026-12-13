"""hnswlib 0.9.0 (d9b3608): inserting a deleted label again with
replace_deleted loses labels. The replace path takes a deleted slot and
erases the label that slot held last (hnswalg.h line 984), even when that
label was itself inserted again into another slot a moment before.

usage: python -I hnswlib-replace-label.py
prints: 48 labels, missing [3, 7]
"""

import hnswlib
import numpy as np

x = np.random.default_rng(1).standard_normal((50, 8)).astype(np.float32)
p = hnswlib.Index(space="ip", dim=8)
p.init_index(max_elements=60, M=8, ef_construction=50, random_seed=100, allow_replace_deleted=True)
p.set_num_threads(1)
p.add_items(x, np.arange(50), num_threads=1)
deleted = np.array([3, 7, 11, 20])
for label in deleted:
    p.mark_deleted(int(label))
p.add_items(x[deleted], deleted, num_threads=1, replace_deleted=True)
ids = set(p.get_ids_list())
print(f"{len(ids)} labels, missing {[label for label in range(50) if label not in ids]}")
