"""The ANN benchmark's runner for hnswlib and faiss (docs/BENCHMARKS.md): it
builds a graph on one thread and runs passes over the queries, appending one
JSON record per pass with the fields of bench/ann/pass.go.

usage:
  python -E -s annbench.py build  --impl hnswlib|faiss --dir DIR --m 16 --efc 500 --graph FILE
  python -E -s annbench.py search --impl hnswlib|faiss --dataset NAME --dir DIR --graph FILE
                                  --m 16 --efc 500 [--ef 10,20,...] [--rep N] [--batch] [--min-pass 10]
                                  [--preheat 30] --out FILE.jsonl
Not -I, which leaves this directory off the import path. Set
OMP_NUM_THREADS=1 as well: faiss reads it when it loads.
"""

import argparse
import datetime
import hashlib
import importlib.metadata
import json
import os
import sys
import time

import numpy as np

import matrix
from recall_ref import get_recall_values, knn_threshold

WARMUP = 1000  # queries run before a pass, untimed (bench/ann/pass.go)
MIN_PASS = 10.0  # seconds a pass's timed calls add up to at least: the query set runs again, whole, until they do
MIN_PREHEAT = 30.0  # seconds of untimed search with the first ef after loading, before the first pass
SENTINEL_EVERY = 500
SENTINEL_CALLS = 2000  # numpy calls of the sentinel; the pilot records its time
EFS = "10,20,40,80,120,200,400,600,800"
CHUNK = 100_000

_rng = np.random.default_rng(3)
_sa, _sb = _rng.standard_normal((2, 512)).astype(np.float32)


def sentinel():
    """Time a fixed loop of numpy dot products, in nanoseconds."""
    t0 = time.perf_counter_ns()
    s = np.float32(0)
    for _ in range(SENTINEL_CALLS):
        s += np.dot(_sa, _sb)
    return time.perf_counter_ns() - t0


def now():
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def read_space(d):
    """The set's distance from its space file, angular without one, as bench/ann/truth.go's ReadSpace."""
    try:
        with open(os.path.join(d, "space")) as f:
            space = f.read().strip()
    except FileNotFoundError:
        return "angular"
    if space not in ("angular", "euclidean"):
        raise ValueError(f"{d}: space {space!r}, want angular or euclidean")
    return space


def load_set(d):
    """Map the rows and read the queries, and check both as the set's space
    wants them, CHUNK rows at a time: unit rows for an angular set, finite
    values for a euclidean one. The check maps every page of the rows."""
    space = read_space(d)
    train = matrix.read(os.path.join(d, "train.f32"), np.float32, mmap=True)
    test = matrix.read(os.path.join(d, "test.f32"), np.float32)
    for name, a in (("train", train), ("test", test)):
        for s in range(0, a.shape[0], CHUNK):
            x = np.asarray(a[s : s + CHUNK], dtype=np.float64)
            if space == "euclidean":
                bad = np.flatnonzero(~np.isfinite(x).all(axis=1))
                if bad.size:
                    raise ValueError(f"{name} row {s + int(bad[0])} holds a NaN or infinite value")
                continue
            n = np.linalg.norm(x, axis=1)
            bad = np.flatnonzero(~(np.abs(n - 1) <= 1e-5))
            if bad.size:
                i = int(bad[0])
                raise ValueError(f"{name} row {s + i} has norm {n[i]}: rows must be scaled to unit length")
    return train, test


class Hnswlib:
    """hnswlib's space cosine, or l2 for a euclidean set, as ann-benchmarks' wrapper calls it."""

    name = "hnswlib"

    def __init__(self, space="angular"):
        self.space = {"angular": "cosine", "euclidean": "l2"}[space]

    @staticmethod
    def version():
        return importlib.metadata.version("hnswlib")

    def build(self, train, m, efc, path):
        import hnswlib

        p = hnswlib.Index(space=self.space, dim=train.shape[1])
        p.init_index(max_elements=train.shape[0], ef_construction=efc, M=m, random_seed=100)
        p.set_num_threads(1)
        p.add_items(train, np.arange(train.shape[0]), num_threads=1)
        p.save_index(path)

    def load(self, train, path):
        import hnswlib

        self.p = hnswlib.Index(space=self.space, dim=train.shape[1])
        self.p.load_index(path, max_elements=train.shape[0])
        self.p.set_num_threads(1)
        if self.p.get_current_count() != train.shape[0]:
            raise ValueError(f"{path} holds {self.p.get_current_count()} rows, want {train.shape[0]}")

    def set_ef(self, ef):
        self.p.set_ef(ef)

    def search(self, q, k):
        return self.p.knn_query(q, k=k)[0]


class Faiss:
    """faiss IndexHNSWFlat (L2, on the unit rows of an angular set), as ann-benchmarks' wrapper builds it."""

    name = "faiss"

    def __init__(self, space="angular"):
        pass

    @staticmethod
    def version():
        import faiss

        return faiss.__version__

    def build(self, train, m, efc, path):
        import faiss

        faiss.omp_set_num_threads(1)
        ix = faiss.IndexHNSWFlat(train.shape[1], m)
        ix.hnsw.efConstruction = efc
        ix.add(train)
        faiss.write_index(ix, path)

    def load(self, train, path):
        import faiss

        faiss.omp_set_num_threads(1)
        self.ix = faiss.read_index(path)
        if self.ix.ntotal != train.shape[0]:
            raise ValueError(f"{path} holds {self.ix.ntotal} rows, want {train.shape[0]}")

    def set_ef(self, ef):
        self.ix.hnsw.efSearch = ef

    def search(self, q, k):
        return self.ix.search(q, k)[1]


IMPLS = {"hnswlib": Hnswlib, "faiss": Faiss}


def file_sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()


def allowed_cpus():
    try:
        with open("/proc/self/status") as f:
            for line in f:
                if line.startswith("Cpus_allowed_list:"):
                    return line.split(":", 1)[1].strip()
    except OSError:
        pass
    return ""


def preheat(ix, test, k, seconds):
    """Search every query, untimed, and the query set again, whole, until the
    seconds have passed. Returns the runs and their nanoseconds."""
    runs, t0 = 0, time.perf_counter_ns()
    while time.perf_counter_ns() - t0 < seconds * 1e9:
        for i in range(test.shape[0]):
            ix.search(test[i : i + 1], k)
        runs += 1
    return runs, time.perf_counter_ns() - t0


def run_pass(ix, test, k, batch, min_pass=0.0):
    """Warm up, then search every query: one timed call per query, run after
    run of the query set until the calls add up to min_pass seconds, or in
    batch mode one call per run, with a sentinel between two. Returns the IDs
    of the first run (-1 for none), the per-call times, the runs and the
    sentinels. A later run that returns other IDs raises: both comparators are
    deterministic."""
    for i in range(WARMUP):
        j = i % test.shape[0]
        ix.search(test[j : j + 1], k)
    sentinels = [sentinel()]
    ids = np.full((test.shape[0], k), -1, dtype=np.int32)
    if batch:
        times, runs = [], 0
        while runs == 0 or sum(times) < min_pass * 1e9:
            if runs > 0:
                sentinels.append(sentinel())
            t0 = time.perf_counter_ns()
            got = ix.search(test, k)
            times.append(time.perf_counter_ns() - t0)
            if runs == 0:
                ids[:, : got.shape[1]] = got
            elif not np.array_equal(got, ids[:, : got.shape[1]]):
                raise ValueError(f"batch run {runs + 1} returned other IDs than the first run")
            runs += 1
    else:
        times, total, runs, row = [], 0, 0, np.empty(k, dtype=np.int32)
        while runs == 0 or total < min_pass * 1e9:
            for i in range(test.shape[0]):
                if times and len(times) % SENTINEL_EVERY == 0:
                    sentinels.append(sentinel())
                q = test[i : i + 1]
                t0 = time.perf_counter_ns()
                got = ix.search(q, k)
                d = time.perf_counter_ns() - t0
                times.append(d)
                total += d
                if runs == 0:
                    ids[i, : got.shape[1]] = got[0]
                    continue
                row.fill(-1)
                row[: got.shape[1]] = got[0]
                if not np.array_equal(row, ids[i]):
                    raise ValueError(f"query {i}: run {runs + 1} returned {row.tolist()}, the first run {ids[i].tolist()}")
            runs += 1
    sentinels.append(sentinel())
    return ids, np.asarray(times, dtype=np.int64), runs, sentinels


def timing(times, searched, batch):
    """Total nanoseconds, QPS (queries searched over the total) and p50 and
    p99 by nearest rank, 0 for a batch pass, whose calls hold every query."""
    total = int(times.sum())
    st = np.sort(times)
    return total, searched / (total / 1e9), 0 if batch else nearest_rank(st, 50), 0 if batch else nearest_rank(st, 99)


def counts(train, test, truth_dist, ids, k, space="angular"):
    """Per-query counts by ann-benchmarks' get_recall_values, on distances in
    float64 as bench/ann/truth.go's: 1 - inner product (Dist), or for a
    euclidean set the Euclidean distance (L2Dist)."""
    run = []
    for i in range(test.shape[0]):
        row = ids[i, :k]
        row = row[row >= 0]
        x, q = train[row].astype(np.float64), test[i].astype(np.float64)
        run.append(np.linalg.norm(x - q, axis=1) if space == "euclidean" else 1 - x @ q)
    return get_recall_values(truth_dist, run, k, knn_threshold)[2].astype(np.int64)


def nearest_rank(sorted_times, pct):
    r = (pct * len(sorted_times) + 99) // 100
    return int(sorted_times[max(r, 1) - 1])


def cmd_build(a):
    train, _ = load_set(a.dir)
    impl = IMPLS[a.impl](read_space(a.dir))
    t0 = time.perf_counter()
    impl.build(train, a.m, a.efc, a.graph)
    print(json.dumps({"impl": a.impl, "version": impl.version(), "m": a.m, "ef_construction": a.efc, "rows": int(train.shape[0]),
                      "graph": a.graph, "graph_sha256": file_sha256(a.graph), "seconds": time.perf_counter() - t0, "end": now()}))


def cmd_search(a):
    train, test = load_set(a.dir)
    truth = matrix.read(os.path.join(a.dir, "truth-dist.f64"), np.float64)
    if truth.shape[1] < a.k:
        raise ValueError(f"truth holds {truth.shape[1]} neighbors per query, want at least {a.k}")
    efs = [int(e) for e in a.ef.split(",")]
    space = read_space(a.dir)
    impl = IMPLS[a.impl](space)
    impl.load(train, a.graph)
    graph = file_sha256(a.graph)
    impl.set_ef(efs[0])
    pre_runs, pre_ns = preheat(impl, test, a.k, a.preheat)
    with open(a.out, "a") as out:
        for ef in efs:
            impl.set_ef(ef)
            start = now()
            ids, times, runs, sentinels = run_pass(impl, test, a.k, a.batch, a.min_pass)
            c = counts(train, test, truth, ids, a.k, space)
            total, qps, p50, p99 = timing(times, test.shape[0] * runs, a.batch)
            rec = {
                "lang": "python", "slot": a.slot, "impl": a.impl, "version": impl.version(), "dataset": a.dataset,
                "m": a.m, "ef_construction": a.efc, "ef": ef, "k": a.k, "mode": "batch" if a.batch else "single",
                "timed": a.rep > 0, "rep": a.rep, "deterministic": True, "graph_sha256": graph,
                "queries": int(test.shape[0]), "repeats": runs, "warmup": WARMUP, "preheat_ns": pre_ns, "preheat_repeats": pre_runs,
                "total_ns": total, "qps": qps, "p50_ns": p50, "p99_ns": p99,
                "recall": float(np.mean(c) / float(a.k)),
                "results_sha256": hashlib.sha256(ids.astype("<i4").tobytes()).hexdigest(),
                "sentinel_ns": [int(s) for s in sentinels], "cpus": allowed_cpus(), "start": start, "end": now(),
            }
            out.write(json.dumps(rec) + "\n")
            out.flush()
            print(f"{a.dataset} {a.impl} M {a.m} ef {ef} rep {a.rep}: recall {rec['recall']:.4f}, {rec['qps']:.0f} QPS, {runs} runs")


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    for name in ("build", "search"):
        p = sub.add_parser(name)
        p.add_argument("--impl", choices=sorted(IMPLS), required=True)
        p.add_argument("--dir", required=True)
        p.add_argument("--graph", required=True)
        p.add_argument("--m", type=int, default=16)
        p.add_argument("--efc", type=int, default=500)
    s = sub.choices["search"]
    s.add_argument("--dataset", required=True)
    s.add_argument("--ef", default=EFS)
    s.add_argument("--k", type=int, default=10)
    s.add_argument("--rep", type=int, default=0)
    s.add_argument("--slot", default="", help="name of the timed slot; sentinels are compared within a slot")
    s.add_argument("--batch", action="store_true")
    s.add_argument("--min-pass", type=float, default=MIN_PASS, help="least seconds of a pass's timed calls")
    s.add_argument("--preheat", type=float, default=MIN_PREHEAT, help="least seconds of untimed search with the first ef after loading")
    s.add_argument("--out", required=True)
    a = ap.parse_args(argv)
    {"build": cmd_build, "search": cmd_search}[a.cmd](a)


if __name__ == "__main__":
    main(sys.argv[1:])
