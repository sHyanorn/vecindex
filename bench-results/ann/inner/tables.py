"""Prints tables.md from the files beside this one.

usage: python tables.py > tables.md
"""

import os
from statistics import median

os.chdir(os.path.dirname(os.path.abspath(__file__)))
EFS = ["80", "200", "400", "2560"]


def lines(name):
    with open(name) as f:
        return [line.rstrip("\n").split("\t") for line in f]


def table(head, rows):
    print("|" + "|".join(f" {h} " for h in head) + "|\n|" + "---|" * len(head))
    for r in rows:
        print("|" + "|".join(f" {c} " for c in r) + "|")
    print()


about = lines("sets.tsv")[1:]
sets = [r[0] for r in about]
recall = {tuple(r[:3]): r[3] for r in lines("recall.tsv") if len(r) == 4}

print("# Graphs by inner product\n\nMade by `tables.py`.\n\n## The sets\n")
print("The lengths are over the median. The cosines are medians: of a query to its nearest row, and of a row to its nearest other.\n")
table(["Set", "Rows", "Values", "Length, 1st percentile", "99th", "Longest", "Cosine of a query", "Of a row", "Mahalanobis' distance of queries over that of rows", "Of the ten best, among the ten by cosine", "Rows that are the answers to 1,000 queries"], about)

print("## Recall@10 by `InnerProduct`\n")
print("On the rows as they are / scaled to length 1, which 0.12.0 was not run on. M 16, and FAISS's `HNSW32` with twice the links.\n")
names = {"ip": "vecindex", "0.12.0 ip": "0.12.0", "hnswlib": "hnswlib 0.9.0", "faiss16": "FAISS `HNSW16`", "faiss32": "FAISS `HNSW32`"}
rows = []
for s in sets:
    for ef in EFS:
        both = [" / ".join(recall[t, n, ef] for t in (s, s + "-unit") if (t, n, ef) in recall) for n in names]
        rows.append([s, ef] + both)
table(["Set", "`ef`"] + list(names.values()), rows)

print("## What a user can do\n")
print("Queries a second on one thread, and over the scan's with the lowest and highest of the rounds. 0.12.0 was not timed.\n")
took = {tuple(r[:3]): [float(t) for t in r[3:]] for r in lines("duel.tsv")}
ways = [("ip", "", "`InnerProduct`"), ("l2", "", "one more value, `L2`"), ("cosine", "", "one more value, `Cosine`"), ("ip", "-unit", "length 1, the order by cosine")]
rows = []
for s in sets:
    scan = took[s, "scan", ""]
    rows.append([s, "scan", "", recall[s, "scan", ""], "", f"{200_000 / median(scan):.0f}", ""])
    for form, unit, name in ways:
        for ef in EFS:
            t = took[s + unit, form, ef]
            r = sorted(a / b for a, b in zip(took[s + unit, "scan", ""], t))
            rows.append([s, name, ef, recall[s + unit, form, ef], recall.get((s + unit, "0.12.0 " + form, ef), ""), f"{200_000 / median(t):.0f}", f"{median(r):.3g} ({r[0]:.3g} to {r[-1]:.3g})"])
table(["Set", "Way", "`ef`", "Recall", "0.12.0's", "Queries/s", "Over the scan"], rows)
