"""Prints the ratios of PLAN.md per CPU model from the folders of the jobs.

usage: table.py [--cases PREFIX] FOLDER...

A folder is one job's output of run.sh. A job's ratio is the median over its
rounds; a line has the median over the jobs, and their lowest and highest."""

import csv
import gzip
import pathlib
import re
import statistics
import sys


def main():
    args = sys.argv[1:]
    prefix = ""
    if args[0] == "--cases":
        prefix, args = args[1], args[2:]
    cells, jobs, names = {}, {}, {}  # the versions in the order of the first round
    for folder in map(pathlib.Path, args):
        machine = (folder / "machine.txt").read_text()
        cpu = re.sub(r" +", " ", re.search(r"Model name: +(.*)", machine)[1]).strip()
        cpu += ", AVX-512" if "avx512f" in machine else ", AVX2 alone"  # the host may hide it
        jobs.setdefault(cpu, []).append(folder.name)
        rounds = {}
        with gzip.open(folder / "passes.tsv.gz", "rt") as f:
            for case, size, _, _, name, before, t, after in csv.reader(f, delimiter="\t"):
                names[name] = True
                rounds.setdefault((case, int(size), name), []).append((float(before) + float(after)) / 2 / float(t))
        for (case, size, name), ratios in rounds.items():
            cells.setdefault((cpu, case, size), {}).setdefault(name, []).append(statistics.median(ratios))
    for cpu, folders in jobs.items():
        print(f"\n{cpu}: {len(folders)} jobs, {', '.join(folders)}")
        print(f"{'':34}" + "".join(f"{n:>21}" for n in names))
        for (c, case, size), by in cells.items():
            if c != cpu or not case.startswith(prefix):
                continue
            line = f"{case:28}{size or 'cache':>6}"
            for n in names:
                q = by[n]
                line += f"{f'{statistics.median(q):.3f} ({min(q):.2f}-{max(q):.2f})':>21}"
            slow = statistics.median(by[list(names)[-1]]) < 0.98  # the last is the new code
            noisy = not 0.98 <= statistics.median(by["control"]) <= 1.02
            print(line + ("  SLOWER" if slow else "") + ("  control off" if noisy else ""))


main()
