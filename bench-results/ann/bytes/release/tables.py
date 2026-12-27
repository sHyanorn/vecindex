"""Prints tables.md, which docs/BENCHMARKS.md holds, from the files beside this one.

usage: python3 tables.py > tables.md
"""

import os
from statistics import median

os.chdir(os.path.dirname(os.path.abspath(__file__)))
NAMES = {"float32": "vecindex, float32", "byte": "vecindex, bytes", "faiss16": "FAISS `HNSW16,SQ8`", "faiss32": "FAISS `HNSW32,SQ8`"}


def lines(name):
    with open(name) as f:
        return [line.rstrip("\n").split("\t") for line in f if "\t" in line and not line.startswith("set\t")]


def table(head, rows):
    print("|" + "|".join(f" {h} " for h in head) + "|\n|" + "---|" * len(head))
    for r in rows:
        print("|" + "|".join(f" {c} " for c in r) + "|")
    print()


def ratio(a, b):
    r = sorted(float(x) / float(y) for x, y in zip(a, b))
    return f"{median(r):.2f} ({r[0]:.2f} to {r[-1]:.2f})"


print("Memory of a process that has opened an `Index`, and recall@10 with float32 and with bytes:\n")
mem = {(r[0], r[1]): float(r[2].split()[0]) for r in lines("memory.txt")}
recall = {(r[0], r[2], int(r[4])): r[5] for r in lines("recall.tsv")}
sets = list(dict.fromkeys(k[0] for k in mem))
rows = []
for s in sets:
    f, b = mem[s, "float32"], mem[s, "byte"]
    rows.append([s, f"{f:.0f} MB", f"{b:.0f} MB", f"{b / f:.2f}"] + [f"{recall[s, 'float32', ef]} / {recall[s, 'byte', ef]}" for ef in (80, 200, 400)])
table(["Set", "float32", "bytes", "bytes over float32", "`ef` 80", "`ef` 200", "`ef` 400"], rows)


def duel(name):
    runs = {}
    for r in lines(name):
        if r[2] in NAMES:
            runs.setdefault((r[0], r[1]), {})[r[2]] = r[3:]
    rows = []
    for (s, want), run in runs.items():
        for index, r in run.items():
            reached = len(r) > 1
            over = [ratio(run[o][2:], r[2:]) if reached and o != index and len(run.get(o, [])) > 1 else "" for o in ("float32", "faiss32")]
            rows.append([s, want, NAMES[index]] + ([r[0], f"{1e6 / median(map(float, r[2:])):.0f}"] if reached else ["", "not reached"]) + over)
    table(["Set", "Recall", "Index", "`ef`", "Queries/s", "over float32", "over FAISS `HNSW32,SQ8`"], rows)


print("Memory of a process with a store of 200,000 documents without texts, once it is open, and in use, after a tenth of them was put again beside searches:\n")
held = {}
for r in lines("fill.txt"):
    if "store of" in r[1]:
        held.setdefault(r[0], []).extend(x.split(" MB")[0] + " MB" for x in r[2:4])
table(["Set", "float32, open", "float32, in use", "bytes, open", "bytes, in use"], [[s] + v for s, v in held.items()])

print("Queries a second on one thread, each index at its least `ef` for the recall, with the median and the range of the ratios over 15 rounds:\n")
duel("duel.txt")
print("The same on a Neoverse-N2 of GitHub's, over 20 rounds:\n")
duel("arm64/duel.txt")
print("Recall@10 of an exact search by float32 and by bytes, over the first 100,000 rows of ccnews-nomic-768, whose first value was made so many times as large as the largest of the others, in the queries too:\n")
far = {}
for r in lines("outliers.txt"):
    far.setdefault((r[2], r[3]), {})[r[1]] = f"{r[4]} / {r[5]}"
table(["First value over the largest other", "Its share of the squared length", "`L2`", "`Cosine`", "`InnerProduct`"], [["as given" if t == "0" else t, share, v["l2"], v["cosine"], v["ip"]] for (t, share), v in far.items()])
print("Time with bytes over that with float32, to build an `Index` over 50,000 rows on one goroutine, and to fill a store with 200,000 rows on 4 cores:\n")
built = {r[0]: [r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("buildtime.txt")}
filled = {r[0]: [r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("fill.txt") if "rows" in r[1]}
table(["Set", "`Index`, float32", "bytes over float32", "store, float32", "bytes over float32"], [[s] + built[s] + filled.get(s, ["", ""]) for s in sets])
