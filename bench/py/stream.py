"""Runs a streaming runbook (docs/DECISIONS.md D020, D022) with diskannpy's
DynamicMemoryIndex or with hnswlib, over the steps `annbench stream-ops`
writes, and writes the rows each search returns as
<out>/search<v>/step<N>.i32, v being the search list size, for
`annbench stream-score`. <out>/steps.tsv gets a line per operation as it
ends, with its seconds and the index's seconds so far; at the end
<out>/summary.tsv gets the seconds per operation and the peak resident
memory (VmHWM).

diskannpy runs as the track's runner does (neurips23/streaming/diskann/
diskann-str.py at big-ann-benchmarks 7a41a02): labels are rows + 1, and
consolidate_delete runs before an insert that would bring live and
unconsolidated rows to max_pts. hnswlib deletes with mark_deleted and
inserts with replace_deleted; each row of the track's runbooks is inserted
once, so no label is inserted again (see cycle.py on that case).

usage: python -E -s stream.py --impl diskann|hnswlib --dir DIR --ops FILE --out DIR [options]
(not -I, which leaves this directory, and matrix.py, off the import path)
"""

import argparse
import os
import sys
import time
from importlib import metadata

import numpy as np

import matrix
from annbench import read_space


def vmhwm():
    with open("/proc/self/status") as f:
        for line in f:
            if line.startswith("VmHWM:"):
                return int(line.split()[1]) * 1024
    return -1


class Diskann:
    def __init__(self, a, dim):
        import diskannpy

        self.version = f"diskannpy {metadata.version('diskannpy')}"
        self.a = a
        self.ix = diskannpy.DynamicMemoryIndex(
            distance_metric="mips",
            vector_dtype=np.float32,
            dimensions=dim,
            max_vectors=a.max_pts,
            complexity=a.L,
            graph_degree=a.R,
            num_threads=a.consolidate_threads,
            initial_search_complexity=a.initial_search_complexity,
        )
        self.live = self.unconsolidated = 0

    def insert(self, rows, x, log):
        self.live += len(rows)
        if self.live + self.unconsolidated >= self.a.max_pts:
            t = time.monotonic()
            self.ix.consolidate_delete()
            log("consolidate", self.unconsolidated, time.monotonic() - t)
            self.unconsolidated = 0
        t = time.monotonic()
        self.ix.batch_insert(x, (rows + 1).astype(np.uint32), num_threads=self.a.insert_threads)
        log("insert", len(rows), time.monotonic() - t)

    def delete(self, rows):
        for r in rows:
            self.ix.mark_deleted(np.uint32(r + 1))
        self.live -= len(rows)
        self.unconsolidated += len(rows)

    def search(self, q, k, ls):
        ids, _ = self.ix.batch_search(q, k, ls, self.a.search_threads)
        return ids.astype(np.int64) - 1


class Hnswlib:
    def __init__(self, a, dim):
        import hnswlib

        self.version = f"hnswlib {metadata.version('hnswlib')}"
        self.p = hnswlib.Index(space="ip", dim=dim)
        self.p.init_index(max_elements=a.capacity, M=a.m, ef_construction=a.efc, random_seed=a.seed, allow_replace_deleted=True)
        self.p.set_num_threads(1)

    def insert(self, rows, x, log):
        t = time.monotonic()
        self.p.add_items(x, rows, num_threads=1, replace_deleted=True)
        log("insert", len(rows), time.monotonic() - t)

    def delete(self, rows):
        for r in rows:
            self.p.mark_deleted(int(r))

    def search(self, q, k, ef):
        self.p.set_ef(ef)
        ids, _ = self.p.knn_query(q, k=k, num_threads=1)
        return ids.astype(np.int64)


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--impl", required=True, choices=["diskann", "hnswlib"])
    ap.add_argument("--dir", required=True, help="dataset directory of train.f32 and test.f32")
    ap.add_argument("--ops", required=True, help="the steps annbench stream-ops wrote")
    ap.add_argument("--out", required=True, help="directory to write")
    ap.add_argument("--k", type=int, default=10)
    ap.add_argument("--search", default="", help="search list sizes, comma-separated: diskann's complexity, hnswlib's ef")
    ap.add_argument("--max-pts", type=int, default=0, help="diskann: max_vectors, the runbook's max_pts")
    ap.add_argument("--R", type=int, default=32, help="diskann: graph_degree")
    ap.add_argument("--L", type=int, default=100, help="diskann: complexity of inserts")
    ap.add_argument("--initial-search-complexity", type=int, default=100)
    ap.add_argument("--insert-threads", type=int, default=1)
    ap.add_argument("--search-threads", type=int, default=1)
    ap.add_argument("--consolidate-threads", type=int, default=4, help="diskann: the index's num_threads")
    ap.add_argument("--m", type=int, default=16, help="hnswlib: M")
    ap.add_argument("--efc", type=int, default=200, help="hnswlib: ef_construction")
    ap.add_argument("--capacity", type=int, default=0, help="hnswlib: max_elements")
    ap.add_argument("--seed", type=int, default=100, help="hnswlib: random_seed")
    a = ap.parse_args(argv)
    if a.impl == "diskann" and a.max_pts <= 0 or a.impl == "hnswlib" and a.capacity <= 0:
        ap.error("diskann needs --max-pts, hnswlib --capacity")
    lists = [int(v) for v in a.search.split(",") if v]
    if not lists:
        ap.error("--search is required")
    if (space := read_space(a.dir)) != "angular":
        raise ValueError(f"{a.dir}: space {space}: stream.py scores by inner product and takes angular sets only")
    train = matrix.read(os.path.join(a.dir, "train.f32"), np.float32, mmap=True)
    test = np.ascontiguousarray(matrix.read(os.path.join(a.dir, "test.f32"), np.float32))
    with open(a.ops) as f:
        head, *lines = f.read().splitlines()
    if head != "step\toperation\tstart\tend":
        raise ValueError(f"{a.ops}: header {head!r}")
    ix = (Diskann if a.impl == "diskann" else Hnswlib)(a, train.shape[1])
    for v in lists:
        os.makedirs(os.path.join(a.out, f"search{v}"), exist_ok=True)
    steps = open(os.path.join(a.out, "steps.tsv"), "w")
    steps.write("step\toperation\tlist\trows\tseconds\tindex_seconds\n")
    total, by_op, step = 0.0, {}, 0

    def log(op, rows, secs, lst=""):
        nonlocal total
        total += secs
        by_op[op] = by_op.get(op, 0.0) + secs
        steps.write(f"{step}\t{op}\t{lst}\t{rows}\t{secs:.3f}\t{total:.3f}\n")
        steps.flush()

    for line in lines:
        s, op, start, end = line.split("\t")
        step, start, end = int(s), int(start), int(end)
        rows = np.arange(start, end, dtype=np.int64)
        if op == "insert":
            ix.insert(rows, np.ascontiguousarray(train[start:end]), log)
        elif op == "delete":
            t = time.monotonic()
            ix.delete(rows)
            log("delete", len(rows), time.monotonic() - t)
        elif op == "search":
            for v in lists:
                t = time.monotonic()
                ids = ix.search(test, a.k, v)
                log("search", len(test), time.monotonic() - t, v)
                ids[(ids < 0) | (ids >= train.shape[0])] = -1
                matrix.write(os.path.join(a.out, f"search{v}", f"step{step}.i32"), ids.astype(np.int32))
        else:
            raise ValueError(f"step {step}: operation {op!r}")
    steps.close()
    peak = vmhwm()
    with open(os.path.join(a.out, "summary.tsv"), "w") as f:
        f.write("impl\tparams\tindex_seconds\t" + "\t".join(f"{op}_seconds" for op in sorted(by_op)) + "\tvmhwm_bytes\n")
        own = {"diskann": ["max_pts", "R", "L", "initial_search_complexity", "insert_threads", "search_threads", "consolidate_threads"],
               "hnswlib": ["m", "efc", "capacity", "seed"]}[a.impl]
        params = " ".join(f"{k}={getattr(a, k)}" for k in ["k", "search", *own])
        f.write(f"{ix.version}, numpy {np.__version__}\t{params}\t{total:.3f}\t" + "\t".join(f"{by_op[op]:.3f}" for op in sorted(by_op)) + f"\t{peak}\n")
    print(f"{a.impl}: index {total:.1f} s, " + ", ".join(f"{op} {by_op[op]:.1f} s" for op in sorted(by_op)) + f", peak resident memory (VmHWM) {peak} bytes")


if __name__ == "__main__":
    main(sys.argv[1:])
