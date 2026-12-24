"""Times vec's benchmarks at several commits in alternating order.

usage: kernels.py CPU ROUNDS COMMIT...

Each commit's package is tested with this tree's dot_bench_test.go, so that
all run the same benchmarks. A ratio is the first commit's time over this
one's in the same round: above 1 this one is faster."""

import collections
import os
import pathlib
import re
import shutil
import statistics
import subprocess
import sys
import tempfile

BENCH = "^Benchmark(Dot32|L2Sq32|Dot32Rows|L2Sq32Rows|DotInt8)$"


def main():
    cpu, rounds, commits = sys.argv[1], int(sys.argv[2]), sys.argv[3:]
    root = pathlib.Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], cwd=os.path.dirname(os.path.abspath(__file__)), text=True).strip())
    with tempfile.TemporaryDirectory() as tmp:
        for c in commits:
            d = pathlib.Path(tmp, c)
            d.mkdir()
            tar = subprocess.run(["git", "archive", c, "go.mod", "go.sum", "vec"], cwd=root, check=True, stdout=subprocess.PIPE).stdout
            subprocess.run(["tar", "x"], cwd=d, input=tar, check=True)
            shutil.copy(root / "vec/dot_bench_test.go", d / "vec")
            subprocess.run(["go", "test", "-c", "-o", "vec.test", "./vec"], cwd=d, check=True)
        times = collections.defaultdict(lambda: collections.defaultdict(list))
        for r in range(rounds):
            for c in commits[:: -1 if r % 2 else 1]:
                out = subprocess.run(["taskset", "-c", cpu, "./vec.test", "-test.run=^$", "-test.bench=" + BENCH, "-test.benchtime=40ms"], cwd=pathlib.Path(tmp, c), check=True, stdout=subprocess.PIPE, text=True).stdout
                for name, ns in re.findall(r"^Benchmark(\S+)\s+\d+\s+([\d.]+) ns/op", out, re.M):
                    times[name][c].append(float(ns))
    print(f"{'ratio over ' + commits[0]:24}" + "".join(f"{c:>24}" for c in commits[1:]))
    for name, by in times.items():
        line = f"{name:24}"
        for c in commits[1:]:
            q = [a / b for a, b in zip(by[commits[0]], by[c])]
            line += f"{f'{statistics.median(q):.2f} ({min(q):.2f} to {max(q):.2f})':>24}"
        print(line)


main()
