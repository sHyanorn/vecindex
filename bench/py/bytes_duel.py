"""FAISS's HNSW with SQ8 and USearch's i8 beside vecindex's prototype of one
byte a value (docs/DECISIONS.md D071), on one thread and in turns.

usage: python -I bytes_duel.py build SPACE:DIR OUT
       python -I bytes_duel.py memory SPACE:DIR OUT NAME
       python -I bytes_duel.py recall SPACE:DIR OUT NAME EF[,EF]
       python -I bytes_duel.py duel SPACE:DIR OUT ROUNDS RECALL[,RECALL] BYTES FLOATGRAPH BYTEGRAPH [NAME...]

SPACE is ip, l2 or cosine, DIR as cmd/bytes takes it, with the file that its
command truth writes. OUT is where build writes the indexes, one for each NAME:
faiss16 and faiss32 (HNSW16,SQ8 and HNSW32,SQ8) and usearch. BYTES is the
program cmd/bytes with the prototype. duel searches at the least ef that reaches
each recall and prints a line for each index: set, recall, index, ef, recall
there, and the milliseconds of all queries in each round.
"""

import os
import random
import subprocess
import sys
import time

import faiss
import numpy as np
from usearch.index import Index

K, EFC = 10, 200


def matrix(path, dtype):
    rows, cols = np.fromfile(path, "<u8", 2, offset=8)
    return np.memmap(path, dtype, "r", 24, (int(rows), int(cols)))


def resident():
    with open("/proc/self/statm") as f:
        return int(f.read().split()[1]) * os.sysconf("SC_PAGE_SIZE") / 1e6


def unit(x):
    x = np.array(x, np.float32)
    faiss.normalize_L2(x)
    return x


class Set:
    def __init__(self, arg):
        self.space, d = arg.split(":")
        self.arg = arg
        self.name = os.path.basename(d)
        self.rows, self.test = matrix(d + "/train.f32", "<f4"), np.array(matrix(d + "/test.f32", "<f4"))
        # The scores of the tenth best rows.
        self.truth = np.array(matrix(d + "/truth.f64", "<f8"))[:, 0] if os.path.exists(d + "/truth.f64") else None

    def recall(self, ids):
        found = 0
        for q, hits, t in zip(self.test.astype(np.float64), ids, self.truth):
            x = np.asarray(self.rows[hits[hits >= 0]], np.float64)
            if self.space == "l2":
                s = -((x - q) ** 2).sum(1)
            else:
                s = x @ q
                if self.space == "cosine":
                    s /= np.linalg.norm(x, axis=1)
            found += int((s >= t - 1e-12 * abs(t)).sum())
        return found / (K * len(ids))


def make(s, name):
    dim = s.rows.shape[1]
    if name == "usearch":
        # It takes values from -1 to 1 for i8, and scales to length 1 for cos.
        return Index(ndim=dim, metric={"l2": "l2sq", "ip": "ip", "cosine": "cos"}[s.space], dtype="i8", connectivity=16, expansion_add=EFC)
    index = faiss.index_factory(dim, f"HNSW{name[5:]},SQ8", faiss.METRIC_L2 if s.space == "l2" else faiss.METRIC_INNER_PRODUCT)
    index.hnsw.efConstruction = EFC
    return index


def build(s, out, names):
    for name in names:
        path = f"{out}/{s.name}-{name}"
        if os.path.exists(path):
            continue
        rows, index = unit(s.rows) if s.space == "cosine" else np.array(s.rows), make(s, name)
        began = time.time()
        if name == "usearch":
            if s.space != "cosine":
                rows /= np.abs(rows).max()
            index.add(np.arange(len(rows)), rows, threads=4)
            index.save(path)
        else:
            index.train(rows)
            index.add(rows)
            faiss.write_index(index, path)
        print(f"{s.name}\t{name}\t{os.path.getsize(path) / 1e6:.0f} MB file\tbuilt in {time.time() - began:.0f} s on 4 threads", flush=True)


def opened(s, out, name):
    path = f"{out}/{s.name}-{name}"
    if name == "usearch":
        index = make(s, name)
        index.load(path)
    else:
        index = faiss.read_index(path)
    return index


def searcher(s, out, name):
    """A function of ef that returns the seconds of a pass and its recall."""
    index = opened(s, out, name)
    queries = unit(s.test) if s.space == "cosine" else s.test
    if name == "usearch" and s.space != "cosine":
        queries = queries / np.abs(s.rows).max()

    def run(ef):
        if name == "usearch":
            index.expansion_search = ef
            began = time.perf_counter()
            ids = index.search(queries, K, threads=1).keys.astype(np.int64)
        else:
            index.hnsw.efSearch = ef
            began = time.perf_counter()
            ids = index.search(queries, K)[1]
        return time.perf_counter() - began, s.recall(ids)

    return run


def least(run, want):
    """The least ef whose recall is at least want, or None above 3,000."""
    lo, hi = K - 1, K
    while run(hi)[1] < want:
        lo, hi = hi, 2 * hi
        if hi > 3000:
            return None
    while hi - lo > max(1, lo // 50):
        mid = (lo + hi) // 2
        lo, hi = (lo, mid) if run(mid)[1] >= want else (mid, hi)
    return hi


def duel(s, out, rounds, recalls, program, by_float, by_byte, names):
    faiss.omp_set_num_threads(1)
    go = subprocess.Popen([program, "serve", "-float32", by_float, "-byte", by_byte, s.arg], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    assert go.stdout.readline() == "ready\n"

    def ours(what):
        def run(ef):
            go.stdin.write(f"{what} {ef}\n")
            go.stdin.flush()
            took, recall = go.stdout.readline().split()
            return int(took) / 1e9, float(recall)

        return run

    runs = {"float32": ours("float32 0 mmap"), "byte": ours("byte 0 mmap"), "byte, 20 again by mmap": ours("byte 20 mmap"), "byte, 20 again by read": ours("byte 20 read")}
    runs |= {name: searcher(s, out, name) for name in names}
    for want in recalls:
        ef = {name: least(run, want) for name, run in runs.items()}
        times, recall = {name: [] for name in runs}, {}
        for _ in range(rounds):
            order = [name for name in runs if ef[name]]
            random.shuffle(order)
            for name in order:
                took, recall[name] = runs[name](ef[name])
                times[name].append(took)
        for name, t in times.items():
            line = [s.name, want, name] + ([ef[name], f"{recall[name]:.4f}"] + [f"{1000 * a:.1f}" for a in t] if t else ["not reached"])
            print(*line, sep="\t", flush=True)
    go.stdin.close()
    go.wait()


command, s, out = sys.argv[1], Set(sys.argv[2]), sys.argv[3]
if command == "build":
    build(s, out, sys.argv[4:] or ["faiss16", "faiss32", "usearch"])
elif command == "memory":
    before = resident()
    index = opened(s, out, sys.argv[4])
    print(f"{s.name}\t{sys.argv[4]}\t{resident() - before:.0f} MB")
elif command == "recall":
    run = searcher(s, out, sys.argv[4])
    for ef in sys.argv[5].split(","):
        print(s.name, sys.argv[4], ef, f"{run(int(ef))[1]:.4f}", sep="\t", flush=True)
else:
    duel(s, out, int(sys.argv[4]), [float(r) for r in sys.argv[5].split(",")], *sys.argv[6:9], sys.argv[9:])
