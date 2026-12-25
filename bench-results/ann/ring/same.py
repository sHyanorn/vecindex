# same.py: recall at the same number of distances, for noise.py and tables.py.
import collections
import math
import re

LINE = re.compile(r"(\S+), seed (\d+)\t(\S+)\t(\d+) rounds, (\d+) lost\tef (\d+)\trecall ([\d.]+)\t([\d.]+) distances")


def points(name):
    """The lines of `uneven` in a file: per set, version, rounds and seed the ef, the recall and the logarithm of the distances."""
    p = collections.defaultdict(list)
    for line in open(name, encoding="utf-8"):
        if m := LINE.match(line):
            p[m[1], m[3], int(m[4]), m[2]].append((int(m[6]), float(m[7]), math.log(float(m[8]))))
    return p


def at_same(points, base):
    """The recall of points less that of base at the same number of distances, between two values of ef by the logarithm of the distances. With more than base has at its last ef the recall there counts."""
    out = []
    for _, recall, x in points:
        i = min(max(sum(p[2] < x for p in base) - 1, 0), len(base) - 2)
        (_, r0, x0), (_, r1, x1) = base[i : i + 2]
        out.append(recall - (r1 if x >= x1 else r0 + (r1 - r0) * (x - x0) / (x1 - x0)))
    return out
