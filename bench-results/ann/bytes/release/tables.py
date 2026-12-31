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

print("What the bytes cost and what more hits give back, as recall@10. First of an exact search by bytes, among the first 3,000 rows of a set and among all. Then of a search of the graph at `ef` 200, with float32, with bytes, and with bytes where 20, 50 or 100 hits were asked for and scored again by float32, as the caller can do with vectors of their own:\n")
exact, graph = {}, {}
for r in lines("exact.tsv"):
    exact.setdefault(r[0], []).append(r[1:])
for r in lines("recall.tsv"):
    if r[4] == "200":
        graph[r[0], r[2]] = r[5:]
rows = []
for s, (few, full) in exact.items():
    found = [graph[s, "float32"][0], *(graph[s, "byte"][i] for i in (0, 2, 4, 5))] if (s, "byte") in graph else [""] * 5
    rows.append([s, f"{int(full[0]):,}", few[1], full[1], full[2], full[3]] + found)
table(["Set", "Rows", "exact, 3,000 rows", "exact, all rows", "of 20", "of 50", "graph, float32", "graph, bytes", "of 20", "of 50", "of 100"], rows)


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


def arm64(run):
    """The CPU, the code, and bytes over float32 and over FAISS, in one run on arm64."""
    with open(f"{run}/machine.txt") as f:
        about = f.read()
    of = {(r[1], r[2]): r[5:] for r in lines(f"{run}/duel.txt")}
    over = [ratio(of[at, o], of[at, "byte"]) for at, o in (("0.95", "float32"), ("0.98", "float32"), ("0.98", "faiss32"))]
    return [about.split("Model name:")[1].split()[0], about.split("vecindex ")[1][:7], *over]


def turns(run):
    """Bytes over float32 by the code of 6d2ee69 and by that of the run, which took turns."""
    of = {}
    for r in lines(f"{run}/beside.txt"):
        of.setdefault((r[0], r[3]), []).extend(r[6:])
    return [ratio(of[p, "float32"], of[p, "byte"]) for p in ("bytes-6d2ee69", "bytes")]


HEAD = ["CPU", "Code", "over float32 at 0.95", "over float32 at 0.98", "over FAISS `HNSW32,SQ8` at 0.98"]
print("Queries with bytes on GitHub's arm64 machines, over sift-128. Each line is one run on one machine, with the ratios over 20 rounds. Line 5 of D073 is judged by the second. On the last three machines the code of 6d2ee69 and that of the line also ran in turns, over 30 rounds at recall 0.98:\n")
table(HEAD + ["6d2ee69 in turns, over float32", "this code in turns, over float32"], [arm64(run) + ["", ""] for run in ("arm64-6d2ee69", "arm64")] + [arm64(run) + turns(run) for run in ("arm64-again/1", "arm64-again/2", "arm64-again/3")])
print("The same over the first 100,000 rows of ccnews-nomic-768:\n")
table(HEAD, [arm64(f"arm64-long/{i}") for i in (1, 2, 3)])
print("Recall@10 of an exact search by float32 and by bytes, over the first 100,000 rows of ccnews-nomic-768, whose first value was made so many times as large as the largest of the others, in the queries too:\n")
far = {}
for r in lines("outliers.txt"):
    far.setdefault((r[2], r[3]), {})[r[1]] = f"{r[4]} / {r[5]}"
table(["First value over the largest other", "Its share of the squared length", "`L2`", "`Cosine`", "`InnerProduct`"], [["as given" if t == "0" else t, share, v["l2"], v["cosine"], v["ip"]] for (t, share), v in far.items()])
print("Time with bytes over that with float32, to build an `Index` over 50,000 rows on one goroutine, and to fill a store with 200,000 rows on 4 cores:\n")
built = {r[0]: [r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("buildtime.txt")}
filled = {r[0]: [r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("fill.txt") if "rows" in r[1]}
table(["Set", "`Index`, float32", "bytes over float32", "store, float32", "bytes over float32"], [[s] + built[s] + filled.get(s, ["", ""]) for s in built])
