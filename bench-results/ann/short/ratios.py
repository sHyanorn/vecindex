"""Prints the ratios of runs.tsv, or the file named, to "before" of the same round: median, lowest and highest."""
import statistics
import sys

us = {}
for line in open(sys.argv[1] if len(sys.argv) > 1 else "runs.tsv", encoding="utf-8"):
    n, version, what, t = line.split()
    us[n, version, what] = float(t)
rounds = sorted({n for n, _, _ in us})
for what in ("search", "scan"):
    for version in ("after", "again"):
        r = [us[n, version, what] / us[n, "before", what] for n in rounds]
        print(f"{what}\t{version}\t{statistics.median(r):.4f}\t{min(r):.4f}\t{max(r):.4f}\tof {len(r)} rounds")
