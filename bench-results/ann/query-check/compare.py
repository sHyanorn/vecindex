"""The line of D086: a search of the checked out version beside one of BEFORE, the
commit before this work, in turns.

usage: python3 -I compare.py BEFORE > compare.txt
       python3 -I compare.py BEFORE 14 > compare-14.txt    with twice the runs, as D086
           asks where chance was larger than the line

BEFORE runs twice, as "before" and as "again", which tells what chance does. Each of
RUNS runs has a new process for each of the three. In a round each makes the same
searches, in a random order. A figure is the median over the runs of the median ratio
within the rounds, and its range that of the runs.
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
RUNS, ROUNDS = int((sys.argv[2:] or [7])[0]), 40
METRICS = "InnerProduct", "L2", "Cosine"
# dim, ef, allowed rows, and searches in a round, about 15 ms
CASES = [(128, 10, 0, 1000), (128, 100, 0, 140), (768, 10, 0, 250), (768, 100, 0, 36), (128, 100, 10, 20000), (768, 100, 10, 12000)]

with tempfile.TemporaryDirectory() as d:
    subprocess.run(["go", "build", "-o", f"{d}/after", "."], cwd=HERE, check=True)
    os.mkdir(f"{d}/library")
    archive = subprocess.run(["git", "archive", sys.argv[1], "go.mod", "go.sum", "hnsw", "vec"], cwd=TOP, check=True, capture_output=True).stdout
    subprocess.run(["tar", "x", "-C", f"{d}/library"], input=archive, check=True)
    shutil.copytree(HERE, f"{d}/program")
    subprocess.run(["go", "mod", "edit", "-replace", f"github.com/sHyanorn/vecindex={d}/library"], cwd=f"{d}/program", check=True)
    subprocess.run(["go", "build", "-o", f"{d}/before", "."], cwd=f"{d}/program", check=True)
    shutil.copy(f"{d}/before", f"{d}/again")
    ratios = {}
    for run in range(RUNS):
        for dim in 128, 768:
            for m, metric in enumerate(METRICS):
                args = [f"{d}/graph-{dim}-{m}", str(dim), str(m)]
                if not run:
                    subprocess.run([f"{d}/before", *args], check=True)
                names = random.sample(["before", "again", "after"], 3)
                p = {v: subprocess.Popen([f"{d}/{v}", *args], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1) for v in names}
                for v in names:
                    assert p[v].stdout.readline() == "ready\n"
                for case in (c for c in CASES if c[0] == dim):
                    _, ef, allowed, count = case
                    rounds = []
                    for i in range(ROUNDS + 1):
                        took = {}
                        for v in random.sample(names, 3):
                            p[v].stdin.write(f"{ef} {allowed} {i * count % 1000} {count}\n")
                            took[v] = int(p[v].stdout.readline()) / count
                        if i:  # the first warms up
                            rounds.append(took)
                    ratios.setdefault((metric, case), []).append(
                        (median(t["after"] / t["before"] for t in rounds), median(t["again"] / t["before"] for t in rounds), median(t["before"] for t in rounds)))
                for v in names:
                    p[v].stdin.close()
                    p[v].wait()
    print("metric", "values", "ef", "allowed", "ns before", "after / before", "again / before", "line", sep="\t")
    for (metric, (dim, ef, allowed, _)), r in sorted(ratios.items(), key=lambda x: (x[0][1][2], x[0])):
        after, again, ns = zip(*r)
        line = "none"
        if not allowed:
            line = "holds" if median(after) <= 1.01 else "broken"
            if not 0.99 <= median(again) <= 1.01:
                line = "void"
        print(metric, dim, ef, allowed or "all", f"{median(ns):.0f}", *(f"{median(x):.3f} ({min(x):.3f} to {max(x):.3f})" for x in (after, again)), line, sep="\t")
