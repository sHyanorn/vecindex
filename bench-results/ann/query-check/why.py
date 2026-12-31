"""Where the time of the broken figures of D086 comes from: versions that differ from
the two compared in one thing each, all in turns.

usage: python3 -I why.py BEFORE AFTER > why.txt

  without   AFTER, whose check looks at the length and computes no product
  moved     BEFORE with a small function at the head of the package, which moves the code
            after it by half a cache line of 64 bytes, as other functions do in AFTER
  back      AFTER with such a function, so that its code lies in its lines as in BEFORE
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
RUNS, ROUNDS, DIM = 14, 40, 768
CASES = [(2, 10, 0, 250), (2, 100, 0, 36), (0, 10, 0, 250), (0, 100, 0, 36)]  # metric, ef, allowed, searches in a round
PAD = "\nvar padded = pad(1, 2, 3)\n\n//go:noinline\nfunc pad(a, b, c int) int { return (a*b+c)*(a+c)*(b-c)*(a^b^c)*(a|c)*(b&c)*(a-b) }\n"
DOT = "math.Sqrt(vec.Dot(q, q))"


def change(path, old, new):
    with open(path) as f:
        text = f.read()
    assert text.count(old) == 1, (path, old)
    with open(path, "w") as f:
        f.write(text.replace(old, new))


with tempfile.TemporaryDirectory() as d:
    lies = {}
    for v, commit in {"before": sys.argv[1], "after": sys.argv[2], "without": sys.argv[2], "moved": sys.argv[1], "back": sys.argv[2]}.items():
        lib = f"{d}/{v}-library"
        os.mkdir(lib)
        archive = subprocess.run(["git", "archive", commit, "go.mod", "go.sum", "hnsw", "vec"], cwd=TOP, check=True, capture_output=True).stdout
        subprocess.run(["tar", "x", "-C", lib], input=archive, check=True)
        if v == "without":
            change(f"{lib}/hnsw/hnsw.go", f"switch n := {DOT}; {{", "switch n := math.Sqrt(float64(len(q))); {")
        if v in ("moved", "back"):
            change(f"{lib}/hnsw/bytes.go", "\n// asBytes returns", PAD + "\n// asBytes returns")
        os.mkdir(f"{d}/{v}-program")
        for name in "main.go", "go.mod", "go.sum":
            shutil.copy(f"{HERE}/{name}", f"{d}/{v}-program")
        subprocess.run(["go", "mod", "edit", "-replace", f"github.com/sHyanorn/vecindex={lib}"], cwd=f"{d}/{v}-program", check=True)
        subprocess.run(["go", "build", "-o", f"{d}/{v}", "."], cwd=f"{d}/{v}-program", check=True)
        for line in subprocess.run(["go", "tool", "nm", f"{d}/{v}"], check=True, capture_output=True, text=True).stdout.splitlines():
            if line.endswith("hnsw.(*Index).searchLayer"):
                lies[v] = int(line.split()[0], 16) % 64
    print("bytes from the head of a cache line to searchLayer:", lies, flush=True)
    assert lies["before"] == lies["back"] != lies["moved"] == lies["after"] == lies["without"]
    versions = "before", "after", "without", "moved", "back"
    took = {}
    for run in range(RUNS):
        for m in 2, 0:
            args = [f"{d}/graph-{m}", str(DIM), str(m)]
            if not run:
                subprocess.run([f"{d}/before", *args], check=True)
            p = {v: subprocess.Popen([f"{d}/{v}", *args], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1) for v in random.sample(versions, len(versions))}
            for v in p:
                assert p[v].stdout.readline() == "ready\n"
            for case in (c for c in CASES if c[0] == m):
                rounds = []
                for i in range(ROUNDS + 1):
                    ns = {}
                    for v in random.sample(versions, len(versions)):
                        p[v].stdin.write(f"{case[1]} {case[2]} {i * case[3] % 1000} {case[3]}\n")
                        ns[v] = int(p[v].stdout.readline())
                    if i:
                        rounds.append(ns)
                for a, b in ("after", "before"), ("moved", "before"), ("without", "before"), ("after", "without"), ("back", "before"):
                    took.setdefault((case, a, b), []).append(median(t[a] / t[b] for t in rounds))
            for v in p:
                p[v].stdin.close()
                p[v].wait()
    print("metric", "ef", "ratio", sep="\t")
    for ((m, ef, _, _), a, b), r in took.items():
        print({0: "InnerProduct", 2: "Cosine"}[m], ef, f"{a} / {b}", f"{median(r):.3f} ({min(r):.3f} to {max(r):.3f})", sep="\t")
