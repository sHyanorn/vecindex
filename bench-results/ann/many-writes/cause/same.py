"""Distances of a search at the recall that 0.16.0 has: python3 -I same.py, in this directory"""

import re


def cost(rule):
    return [(float(r), int(d)) for r, d in re.findall(r"^ef\d+\t(\S+)\t(\d+) distances", open(f"distances/{rule}.txt", encoding="utf-8").read(), re.M)]


def at(points, recall):
    """The distances at a recall on the line between the two points around it."""
    for (r0, d0), (r1, d1) in zip(points, points[1:]):
        if r0 <= recall <= r1 and r1 > r0:
            return d0 + (d1 - d0) * (recall - r0) / (r1 - r0)
    return None


print("| Set, and the links that stay | distances over those of 0.16.0, at its recall for `ef` 15, 20, 30, 40, 60, 80, 120, 200 |\n|---|---|")
for name, before, after in [("topics, all with room", "topics-0", "topics-1"), ("topics, up to the length it had", "topics-0", "topics-2"), ("glove, all with room", "glove-0", "glove-1")]:
    points = cost(after)
    print(f"| {name} | " + ", ".join(f"{at(points, r) / d:.3f}" for r, d in cost(before)[1:]) + " |")


def cycle(rule):
    """The last round of 20 that each replaced a tenth of 171,840 rows."""
    last = [line for line in open(f"out/cycle-20-{rule}.txt", encoding="utf-8") if "round 20 " in line][0]
    return [(float(r), int(d)) for r, d in re.findall(r"ef \d+: (\S+), (\d+) distances", last)]


points, before = cycle(1), cycle(0)
print("\nAfter each of 171,840 rows was replaced twice, at the recall of 0.16.0 for `ef` 50 and 200: " + ", ".join(f"{at(points, r) / d:.3f}" for r, d in before[1:]))
