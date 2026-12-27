"""Prints tables.md: what D071 asks, from the files beside this one.

usage: python tables.py > tables.md
"""

import os
from statistics import median

os.chdir(os.path.dirname(os.path.abspath(__file__)))
LONG = ["laion-clip-512", "ccnews-nomic-768", "landmark-dino-768", "agnews-mxbai-1024", "simplewiki-openai-1536", "simplewiki-openai-3072"]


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


print("# Tables of D071\n\nMade by `tables.py`.\n\n## Recall of a scan, the ten nearest of ten scored\n")
scan, forms = {}, []
for r in lines("scan.tsv"):
    scan[r[0], r[4], r[5]] = r[6]
    forms += [r[4]] if r[4] not in forms and r[4] != "float32" else []
sets = list(dict.fromkeys(k[0] for k in scan))
print("The query in float32 / coded as the rows are.\n")
table(["Set"] + forms, [[s] + [f"{scan[s, f, 'float32']} / {scan[s, f, 'byte']}" for f in forms] for s in sets])

print("## Recall of graphs at `ef` 200\n")
rec = {(r[0], r[2], r[3], r[4]): r[5:] for r in lines("recall.tsv")}
rows = []
for s in sets:
    f, b, c = (rec[s, *k, "200"] for k in (("float32", "float32"), ("float32", "byte"), ("byte", "byte")))
    rows.append([s, f[0], b[0], c[0], f"{float(c[0]) - float(f[0]):+.4f}", b[2], c[2]])
table(["Set", "float32", "linked by float32, searched by bytes", "linked and searched by bytes", "less float32", "the second, 20 scored again", "the third, 20 scored again"], rows)

print("## Memory, MB resident\n")
mem = {}
for r in lines("memory.txt"):
    mem.setdefault(r[0], {})[r[1]] = float(r[2].split()[0])
names = ["float32", "byte", "byte, M 32", "faiss16", "faiss32", "usearch"]
table(["Set"] + names + ["byte over float32"], [[s] + [f"{m[n]:.0f}" if n in m else "" for n in names] + [f"{m['byte'] / m['float32']:.3f}"] for s, m in mem.items()])

print("## Queries a second on one thread, each at its least `ef` for the recall\n")
print("With the median and the range over the rounds of the ratio to float32, and to FAISS `HNSW32,SQ8`.\n")
rows = []
for file, m in ("duel.txt", 16), ("duel-rest.txt", 16), ("duel-m32.txt", 32):
    runs = {}
    for r in lines(file):
        runs.setdefault((r[0], r[1]), {})[r[2]] = r[3:]
    for (s, want), run in runs.items():
        for name, r in run.items():
            if m == 32 and name == "float32":
                continue
            to = [ratio(run[o][2:], r[2:]) if o in run and len(run[o]) > 1 and len(r) > 1 and name != o else "" for o in ("float32", "faiss32")]
            shown = name + (", M 32" if m == 32 and name.startswith("byte") else "")
            rows.append([s, want, shown] + ([r[0], r[1], f"{1e6 / median(map(float, r[2:])):.0f}"] if len(r) > 1 else ["", "not reached", ""]) + to)
table(["Set", "Recall wanted", "Index", "`ef`", "Recall", "Queries/s", "Over float32", "Over faiss32"], rows)

print("## Time to build 50,000 rows on one goroutine\n")
table(["Set", "Rows", "float32", "Bytes over float32"], [[r[0], r[1].split()[0], r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("buildtime.txt")])
