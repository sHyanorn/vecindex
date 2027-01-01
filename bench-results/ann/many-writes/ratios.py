"""The tables of cost.sh by line 3 of D115: python3 -I ratios.py COSTS.tsv..."""

import sys
from collections import defaultdict
from statistics import median

runs = defaultdict(dict)  # set, name of the figure: (round, version): values
for path in sys.argv[1:]:
    for line in open(path, encoding="utf-8"):
        name, turn, version, figure, *values = line.rstrip("\n").split("\t")
        runs[name, figure][int(turn), version] = [float(v) for v in values]

NAMES = {
    "single_ms": "a write of one row, ms",
    "thousand_ms": "a write of 1,000 rows, ms",
    "parts_1x_sum_ms": "a repair in parts, one core, ms",
    "parts_1x_longest_ms": "its longest part, ms",
    "parts_4x_longest_ms": "the longest part of `Repair`, ms",
}
print("| Set | | before | after | ratio | lowest and highest |\n|---|---|---|---|---|---|")
for (name, figure), got in runs.items():
    if figure not in NAMES:
        continue
    rounds = sorted({r for r, _ in got})
    before, after = ([got[r, v][0] for r in rounds] for v in ("before", "after"))
    ratios = [b / a for a, b in zip(before, after)]
    print(f"| {name} | {NAMES[figure]} | {median(before):.4g} | {median(after):.4g} | {median(ratios):.3f} | {min(ratios):.3f}, {max(ratios):.3f} |")


def at(points, recall):
    """The time at a recall on the line between the two points around it."""
    for (r0, t0), (r1, t1) in zip(points, points[1:]):
        if r0 <= recall <= r1 and r1 > r0:
            return t0 + (t1 - t0) * (recall - r0) / (r1 - r0)
    return None


print("\n| Set | `ef` | before: recall@10, µs | after | time at the recall of before, ratio | lowest and highest |\n|---|---|---|---|---|---|")
for name in dict.fromkeys(n for n, _ in runs):
    figures = [f for n, f in runs if n == name and f.startswith("search_us_ef")]
    rounds = sorted({r for r, _ in runs[name, figures[0]]})
    for f in figures:
        ratios = []
        for r in rounds:
            points = sorted((runs[name, g][r, "after"][1], runs[name, g][r, "after"][0]) for g in figures)
            took, recall = runs[name, f][r, "before"]
            if t := at(points, recall):
                ratios.append(t / took)
        cells = [" ".join(f"{x:.4f}" if i else f"{x:.1f}" for i, x in enumerate(median(runs[name, f][r, v][k] for r in rounds) for k in (0, 1))) for v in ("before", "after")]
        cells = [f"{c.split()[1]}, {c.split()[0]}" for c in cells]
        ratio = f"{median(ratios):.3f} | {min(ratios):.3f}, {max(ratios):.3f}" if len(ratios) == len(rounds) else "out of range |"
        print(f"| {name} | {f[len('search_us_ef'):]} | {cells[0]} | {cells[1]} | {ratio} |")
