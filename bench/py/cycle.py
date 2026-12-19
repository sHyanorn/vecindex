"""FreshDiskANN's cycle test with hnswlib (docs/DECISIONS.md D021): a static
build over the first rows of a dataset directory, then per round the rows of
`annbench cycle`'s schedule deleted with mark_deleted and inserted again
with replace_deleted, which takes the deleted slots. Each round inserts the
rows under new labels, row + round × rows: replace_deleted erases the label
a reused slot held last (hnswalg.h line 984 at d9b3608), which loses a
label that was deleted and has just been inserted again into another slot.
After the build and after each round it writes the live nodes a search
cannot reach (not reached on layer 0 from the entry point, through deleted
nodes too) and the rows the test queries return at each ef, which
`annbench cycle-score` scores.

usage: python -E -s cycle.py --dir DIR --schedule FILE --out PREFIX
(not -I, which leaves this directory, and matrix.py, off the import path)
"""

import argparse
import sys
import time

import hnswlib
import numpy as np

import matrix
from annbench import read_space


def unreachable(p):
    """Live nodes not reached on layer 0 from the entry point."""
    st = p.__getstate__()[0]
    n, size, m0 = st["cur_element_count"], st["size_data_per_element"], st["max_M0"]
    raw = np.frombuffer(st["data_level0"].tobytes(), dtype=np.uint8)[: n * size].reshape(n, size)
    head = raw[:, :4].copy().view("<u4")[:, 0]
    count = (head & 0xFFFF).astype(np.int64)
    deleted = (raw[:, 2] & 1) == 1
    links = raw[:, 4 : 4 + 4 * m0].copy().view("<u4").astype(np.int64)
    links[np.arange(m0)[None, :] >= count[:, None]] = -1
    seen = np.zeros(n, dtype=bool)
    frontier = np.array([st["enterpoint_node"]], dtype=np.int64)
    seen[frontier] = True
    while frontier.size:
        nb = links[frontier].ravel()
        nb = np.unique(nb[nb >= 0])
        nb = nb[~seen[nb]]
        seen[nb] = True
        frontier = nb
    return int((~seen & ~deleted).sum()), int(deleted.sum()), n


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--dir", required=True)
    ap.add_argument("--rows", type=int, default=100000)
    ap.add_argument("--schedule", required=True)
    ap.add_argument("--m", type=int, default=16)
    ap.add_argument("--efc", type=int, default=200)
    ap.add_argument("--ef", default="40,100")
    ap.add_argument("--k", type=int, default=10)
    ap.add_argument("--capacity", type=int, default=0, help="slots; 0 for rows + rows/4")
    ap.add_argument("--out", required=True, help="prefix of the TSV and IDs files")
    a = ap.parse_args(argv)
    efs = [int(v) for v in a.ef.split(",")]
    if (space := read_space(a.dir)) != "angular":
        raise ValueError(f"{a.dir}: space {space}: cycle.py scores by inner product and takes angular sets only")
    train = matrix.read(f"{a.dir}/train.f32", np.float32, mmap=True)[: a.rows]
    test = np.ascontiguousarray(matrix.read(f"{a.dir}/test.f32", np.float32))
    sched = matrix.read(a.schedule, np.int32)
    capacity = a.capacity or a.rows + a.rows // 4
    p = hnswlib.Index(space="ip", dim=train.shape[1])
    p.init_index(max_elements=capacity, M=a.m, ef_construction=a.efc, random_seed=100, allow_replace_deleted=True)
    p.set_num_threads(1)
    ids = {ef: [] for ef in efs}
    lines = ["impl\tround\tlive\tdeleted\tslots\tround_s\tunreachable\t" + "\t".join(f"search_s@ef{ef}" for ef in efs)]

    def record(r, secs):
        unr, ndel, n = unreachable(p)
        line = f"hnswlib\t{r}\t{n - ndel}\t{ndel}\t{n}\t{secs:.3f}\t{unr}"
        for ef in efs:
            p.set_ef(ef)
            t = time.monotonic()
            got, _ = p.knn_query(test, k=a.k, num_threads=1)
            line += f"\t{time.monotonic() - t:.3f}"
            ids[ef].append((got % a.rows).astype(np.int32))
            matrix.write(f"{a.out}-ef{ef}.i32", np.concatenate(ids[ef]))
        lines.append(line)
        print(line, flush=True)
        with open(f"{a.out}.tsv", "w") as f:
            f.write("\n".join(lines) + "\n")

    t = time.monotonic()
    p.add_items(np.ascontiguousarray(train), np.arange(a.rows), num_threads=1)
    record(0, time.monotonic() - t)
    label = np.arange(a.rows, dtype=np.int64)  # per row, its current label
    for r, rows in enumerate(sched, start=1):
        t = time.monotonic()
        for row in rows:
            p.mark_deleted(int(label[row]))
        label[rows] = rows + r * a.rows
        p.add_items(np.ascontiguousarray(train[rows]), label[rows], num_threads=1, replace_deleted=True)
        record(r, time.monotonic() - t)


if __name__ == "__main__":
    main(sys.argv[1:])
