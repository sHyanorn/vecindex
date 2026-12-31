"""What the check of a query costs a search, by the ways to compute the product of the
query with itself, in turns within one process, where code and rows lie in the same
places.

usage: python3 -I inside.py 6d90ac7 > inside.txt

  Dot    as in 6d90ac7: a sum in float64, on AVX2
  Dot32  a sum in float32, on the registers that the search takes: AVX-512 here

inside-dot.txt is an earlier run of 8 runs, without Dot32 and with 128 values too.
"""

import os
import random
import shutil
import subprocess
import sys
import tempfile
from statistics import median

HERE = os.path.dirname(os.path.realpath(__file__))
TOP = subprocess.run(["git", "rev-parse", "--show-toplevel"], cwd=HERE, check=True, capture_output=True, text=True).stdout.strip()
RUNS, ROUNDS = 16, 80
METRICS = "InnerProduct", "L2", "Cosine"
CASES = [(768, 10, 0, 125), (768, 100, 0, 18)]  # as in compare.py, with half the searches in a round


def change(path, old, new):
    with open(path) as f:
        text = f.read()
    assert text.count(old) == 1, (path, old)
    with open(path, "w") as f:
        f.write(text.replace(old, new))


with tempfile.TemporaryDirectory() as d:
    os.mkdir(f"{d}/library")
    archive = subprocess.run(["git", "archive", sys.argv[1], "go.mod", "go.sum", "hnsw", "vec"], cwd=TOP, check=True, capture_output=True).stdout
    subprocess.run(["tar", "x", "-C", f"{d}/library"], input=archive, check=True)
    change(f"{d}/library/hnsw/hnsw.go", "func (x *Index) checkQuery(q []float32) error {\n", "func (x *Index) checkQuery(q []float32) error {\n\tif Way == 0 || Way == 2 && vec.Dot32(q, q) <= 1e30 {\n\t\treturn nil\n\t}\n")
    change(f"{d}/library/hnsw/hnsw.go", "// checkQuery returns", "var Way int\n\n// checkQuery returns")
    os.mkdir(f"{d}/program")
    for name in "main.go", "go.mod", "go.sum":
        shutil.copy(f"{HERE}/{name}", f"{d}/program")
    change(f"{d}/program/main.go", "\t\truntime.GC()\n", "\t\truntime.GC()\n\t\thnsw.Way = first / queries\n")
    subprocess.run(["go", "mod", "edit", "-replace", f"github.com/sHyanorn/vecindex={d}/library"], cwd=f"{d}/program", check=True)
    subprocess.run(["go", "build", "-o", f"{d}/time", "."], cwd=f"{d}/program", check=True)
    print("metric", "values", "ef", "ns without the check", "Dot / none", "Dot32 / none", sep="\t", flush=True)
    took = {}
    for run in range(RUNS):
        for dim in (768,):
            for m, metric in enumerate(METRICS):
                args = [f"{d}/time", f"{d}/graph-{dim}-{m}", str(dim), str(m)]
                if not run:
                    subprocess.run(args, check=True)
                p = subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
                assert p.stdout.readline() == "ready\n"
                for _, ef, _, count in (c for c in CASES if c[0] == dim):
                    rounds = []
                    for i in range(ROUNDS + 1):
                        ns = {}
                        for way in random.sample(range(3), 3):
                            p.stdin.write(f"{ef} 0 {way * 1000 + i * count % 1000} {count}\n")
                            ns[way] = int(p.stdout.readline()) / count
                        if i:
                            rounds.append(ns)
                    took.setdefault((metric, dim, ef), []).append([median(t[0] for t in rounds)] + [median(t[w] / t[0] for t in rounds) for w in (1, 2)])
                p.stdin.close()
                p.wait()
    for key, r in took.items():
        ns, *ratios = zip(*r)
        print(*key, f"{median(ns):.0f}", *(f"{median(x):.4f} ({min(x):.4f} to {max(x):.4f})" for x in ratios), sep="\t")
