"""Times vecindex, hnswlib, faiss and usearch on sift-128-euclidean as D061 says.

usage: python -I bench.py prepare FILE.hdf5 DIR ROWS    the first ROWS rows, the queries and the truth
       python -I bench.py run VECINDEX DIR OUT LIBRARY... builds.tsv and passes.tsv in OUT; VECINDEX is main.go built
       python -I bench.py serve LIBRARY DIR             main.go for the others; run starts it
       python -I bench.py table MACHINE...              the tables over the OUTs
"""

import importlib
import math
import os
import statistics
import subprocess
import sys
import time

DIM, K, M, EFC = 128, 10, 16, 200
RECALLS = 0.95, 0.99
SECONDS = 5  # of a pass, at least
ROUNDS = 10
LIBRARIES = "vecindex", "go", "hnswlib", "faiss", "usearch"  # go is vecindex without its kernels in NEON (D062)


def rows(path, dtype="<f4", cols=DIM):
    import numpy as np

    return np.fromfile(path, dtype).reshape(-1, cols)


def prepare(source, d, n):
    import faiss
    import h5py
    import numpy as np

    with h5py.File(source, "r") as f:
        train, test, distances = f["train"][: int(n)], f["test"][:], f["distances"][:, K - 1]
        whole = len(train) == len(f["train"])
    # The values are whole numbers up to 218, so float32 holds each squared distance exactly.
    flat = faiss.IndexFlatL2(DIM)
    flat.add(train)
    tenth = flat.search(test, K)[0][:, K - 1]
    if whole and not np.allclose(np.sqrt(tenth), distances, rtol=1e-6):
        sys.exit("the 10th distances are not those of the file")
    os.makedirs(d)
    for name, a in ("train", train), ("test", test), ("tenth", tenth):
        a.astype("<f4").tofile(f"{d}/{name}.f32")


def hnswlib(lib, train):
    x = lib.Index(space="l2", dim=DIM)
    x.init_index(max_elements=len(train), M=M, ef_construction=EFC, random_seed=100)
    x.add_items(train, num_threads=1)

    def search(q, ef):
        x.set_ef(ef)
        return x.knn_query(q, K, num_threads=1)[0]

    return search, ""


def faiss(lib, train):
    lib.omp_set_num_threads(1)
    x = lib.IndexHNSWFlat(DIM, M)
    x.hnsw.efConstruction = EFC
    x.add(train)

    def search(q, ef):
        x.hnsw.efSearch = ef
        return x.search(q, K)[1]

    return search, lib.get_compile_options().strip()


def usearch(lib, train):
    import numpy as np

    x = lib.Index(ndim=DIM, metric="l2sq", dtype="f32", connectivity=M, expansion_add=EFC)
    x.add(np.arange(len(train)), train, threads=1)

    def search(q, ef):
        x.expansion_search = ef
        return x.search(q, K, threads=1).keys

    return search, x.hardware_acceleration


def serve(name, d):
    from importlib.metadata import version

    lib = importlib.import_module({"usearch": "usearch.index"}.get(name, name))
    train, test = rows(f"{d}/train.f32"), rows(f"{d}/test.f32")
    start = time.perf_counter()
    search, code = globals()[name](lib, train)
    print(time.perf_counter() - start, version({"faiss": "faiss-cpu"}.get(name, name)), code, flush=True)
    del train
    for line in sys.stdin:
        ef, reps = map(int, line.split())
        start = time.perf_counter_ns()
        for _ in range(reps):
            ids = search(test, ef)
        spent = time.perf_counter_ns() - start
        ids.astype("<i4").tofile(f"{d}/{name}.ids")
        print(spent, flush=True)


def run(vecindex, d, out, *libraries):
    train, test, tenth = rows(f"{d}/train.f32"), rows(f"{d}/test.f32"), rows(f"{d}/tenth.f32", cols=1)
    os.makedirs(out, exist_ok=True)
    pin = ["taskset", "-c", "1"] if sys.platform == "linux" else []
    programs = {}
    with open(f"{out}/builds.tsv", "w") as f:
        print("library", "rows", "seconds", "version", sep="\t", file=f)
        for name in libraries:
            command = [vecindex, d] if name in ("vecindex", "go") else [sys.executable, "-I", __file__, "serve", name, d]
            env = os.environ | {"OMP_NUM_THREADS": "1"} | ({"GODEBUG": "cpu.asimd=off"} if name == "go" else {})
            p = subprocess.Popen(pin + command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1, env=env)
            seconds, *version = p.stdout.readline().split()
            programs[name] = p
            print(name, len(train), f"{float(seconds):.1f}", " ".join(version), sep="\t", file=f, flush=True)

    def search(name, ef, reps=1):
        """The recall and the queries per second of a pass."""
        p = programs[name]
        p.stdin.write(f"{ef} {reps}\n")
        spent = int(p.stdout.readline())
        ids = rows(f"{d}/{'vecindex' if name == 'go' else name}.ids", "<i4", K)
        far = train[ids] - test[:, None]
        return ((far * far).sum(2) <= tenth).mean(), len(test) * reps / spent * 1e9

    points = {}  # (recall, library): the smallest ef that reaches it, and how often a pass runs the queries
    for name in libraries:
        seen = {}

        def reaches(ef, want):
            if ef not in seen:
                seen[ef] = search(name, ef)
            return seen[ef][0] >= want

        for want in RECALLS:
            low, ef = K - 1, K
            while not reaches(ef, want):
                low, ef = ef, 2 * ef
            while ef - low > 1:
                middle = (low + ef) // 2
                low, ef = (low, middle) if reaches(middle, want) else (middle, ef)
            points[want, name] = ef, math.ceil(SECONDS * seen[ef][1] / len(test))
    with open(f"{out}/passes.tsv", "w") as f:
        print("round", "want", "library", "ef", "recall", "qps", sep="\t", file=f)
        for r in range(ROUNDS):
            first = r % len(libraries)
            order = libraries[first:] + libraries[:first]
            for want in RECALLS:
                for name in order[:: -1 if r % 2 else 1]:
                    ef, reps = points[want, name]
                    recall, qps = search(name, ef, reps)
                    print(r, want, name, ef, f"{recall:.4f}", f"{qps:.1f}", sep="\t", file=f, flush=True)
    for p in programs.values():
        p.stdin.close()
        p.wait()


def table(*machines):
    def read(path):
        with open(path) as f:
            head, *lines = (line.rstrip("\n").split("\t") for line in f)
        return [dict(zip(head, line)) for line in lines]

    title = " | ".join(LIBRARIES)
    print(f"| Machine | CPU | Rows | Recall | {title} | vecindex over go | over hnswlib | over the best |\n|{'---|' * 12}")
    builds = f"| Machine | {title} |\n|{'---|' * 6}\n"
    for m in machines:
        name = os.path.basename(m.rstrip("/"))
        with open(f"{m}/machine.txt") as f:
            cpu = f.readline().strip()
        built = {b["library"]: b for b in read(f"{m}/builds.tsv")}
        builds += f"| {name} | " + " | ".join(f"{float(built[lib]['seconds']):.0f} s" if lib in built else "" for lib in LIBRARIES) + " |\n"
        for want in RECALLS:
            qps = {lib: [float(p["qps"]) for p in read(f"{m}/passes.tsv") if (float(p["want"]), p["library"]) == (want, lib)] for lib in built}

            def over(lib):
                if lib not in qps:
                    return ""
                r = [a / b for a, b in zip(qps["vecindex"], qps[lib])]
                return f"{statistics.median(r):.2f} ({min(r):.2f} to {max(r):.2f})" + (", void" if max(r) > 1.25 * min(r) else "")

            best = max(built.keys() - {"vecindex", "go"}, key=lambda lib: statistics.median(qps[lib]))
            cells = " | ".join(f"{statistics.median(qps[lib]):.0f}" if lib in qps else "" for lib in LIBRARIES)
            print(f"| {name} | {cpu} | {int(built['vecindex']['rows']):,} | {want} | {cells} | {over('go')} | {over('hnswlib')} | {best}, {over(best)} |")
    print("\n" + builds, end="")

    def kernels(path):
        with open(path) as f:
            return {line.split()[0].removeprefix("Benchmark").rsplit("-", 1)[0]: float(line.split()[2]) for line in f if line.startswith("Benchmark")}

    timed = [m for m in machines if os.path.exists(f"{m}/kernels.txt")]
    if timed:
        neon, go = ([kernels(f"{m}/{name}.txt") for m in timed] for name in ("kernels", "kernels-go"))
        print("\n| ns in NEON, the Go code over it | " + " | ".join(os.path.basename(m.rstrip("/")) for m in timed) + f" |\n|{'---|' * (len(timed) + 1)}")
        for name in max(neon, key=len):
            print(f"| {name} | " + " | ".join(f"{a[name]:.1f}, {b[name] / a[name]:.2f}" if name in a else "" for a, b in zip(neon, go)) + " |")


if __name__ == "__main__":
    {"prepare": prepare, "run": run, "serve": serve, "table": table}[sys.argv[1]](*sys.argv[2:])
