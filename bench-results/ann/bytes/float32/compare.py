"""Line 6 of D073: float32 with the checked out version beside BEFORE, the commit
before this work, in turns.

usage: python3 compare.py BEFORE DIR > compare.txt         DIR as run.sh takes it
       python3 compare.py BEFORE DIR again > again.txt    to tell what chance does: the
           searches alone, each round in new processes, and BEFORE twice
"""

import os
import random
import shutil
import subprocess
import sys
import tempfile
from statistics import median

HERE = os.path.dirname(os.path.realpath(__file__))
before, S = sys.argv[1], os.path.realpath(sys.argv[2])
ROUNDS = 20

with tempfile.TemporaryDirectory() as d:
    subprocess.run(["go", "build", "-o", f"{d}/after", "."], cwd=HERE, check=True)
    os.mkdir(f"{d}/library")
    archive = subprocess.run(["git", "archive", before, "go.mod", "go.sum", "hnsw", "vec"], cwd=f"{HERE}/../../../..", check=True, capture_output=True).stdout
    subprocess.run(["tar", "x", "-C", f"{d}/library"], input=archive, check=True)
    shutil.copytree(HERE, f"{d}/program")
    subprocess.run(["go", "mod", "edit", "-replace", f"github.com/sHyanorn/vecindex={d}/library"], cwd=f"{d}/program", check=True)
    subprocess.run(["go", "build", "-o", f"{d}/before", "."], cwd=f"{d}/program", check=True)
    if sys.argv[3:]:
        for name in "sift-128", "ccnews-nomic-768":
            ms = {v: [] for v in ("before", "the same again", "after")}
            for i in range(ROUNDS):
                for v in random.sample(list(ms), 3):
                    p = subprocess.run([f"{d}/{'after' if v == 'after' else 'before'}", f"{S}/data/{name}", f"{S}/graphs/{name}-float32"], input="search\n" * 4, capture_output=True, text=True, check=True)
                    ms[v].append(min(map(int, p.stdout.split()[1:])) / 1e6)
            for v in "the same again", "after":
                r = sorted(b / a for b, a in zip(ms["before"], ms[v]))
                print(name, "search", f"before {median(ms['before']):.1f} ms", f"{v} {median(ms[v]):.1f} ms", f"speed of {v} over before {median(r):.3f} ({r[0]:.3f} to {r[-1]:.3f})", sep="\t", flush=True)
        sys.exit()
    for name in "sift-128", "ccnews-nomic-768":
        run = {v: subprocess.Popen([f"{d}/{v}", f"{S}/data/{name}", f"{S}/graphs/{name}-float32"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1) for v in ("before", "after")}
        for p in run.values():
            assert p.stdout.readline() == "ready\n"
        for what in "search", "insert":
            ms = {v: [] for v in run}
            for i in range(ROUNDS + 1):
                for v in random.sample(list(run), 2):
                    run[v].stdin.write(what + "\n")
                    took = int(run[v].stdout.readline()) / 1e6
                    if i:  # the first warms up
                        ms[v].append(took)
            r = sorted(b / a for b, a in zip(ms["before"], ms["after"]))
            print(name, what, *(f"{v} {median(t):.1f} ms" for v, t in ms.items()), f"speed after over before {median(r):.3f} ({r[0]:.3f} to {r[-1]:.3f}), at least 0.98 asked", sep="\t", flush=True)
        for p in run.values():
            p.stdin.close()
            p.wait()
