# compare.py FILE BASE: reads near's output for several versions on some sets.
# Prints for each set and version, at each ef, its recall less that of BASE at
# the same number of distances, the least of these and their mean. BASE's recall
# there is interpolated between two values of ef by the logarithm of the
# distances.
import math
import re
import sys

runs = {}
for line in open(sys.argv[1], encoding="utf-8"):
    m = re.search(r"^(.*?)\t(.*?)\tef (\d+)\trecall ([\d.]+)\t([\d.]+) distances", line)
    if m:
        runs.setdefault(m[1], {}).setdefault(m[2], []).append((int(m[3]), float(m[4]), math.log(float(m[5]))))
for name, versions in runs.items():
    base = versions[sys.argv[2]]
    for version, points in versions.items():
        if version == sys.argv[2]:
            continue
        diffs = []
        for ef, recall, x in points:
            i = min(max(sum(p[2] < x for p in base) - 1, 0), len(base) - 2)  # beyond the ends along the last piece
            (_, r0, x0), (_, r1, x1) = base[i : i + 2]
            diffs.append((ef, recall - (r0 + (r1 - r0) * (x - x0) / (x1 - x0))))
        d = [v for _, v in diffs]
        print(name, version, *(f"ef {ef} {v:+.4f}" for ef, v in diffs), f"least {min(d):+.4f}", f"mean {sum(d) / len(d):+.4f}", sep="\t")
