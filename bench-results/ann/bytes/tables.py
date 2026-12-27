"""Prints tables.md: what D071 asks, from the files beside this one.

usage: python tables.py > tables.md
"""

import os
import re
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
rec = {(r[0], r[2], r[3], r[4]): r[5:] for file in ("recall.tsv", "recall-dim.tsv") for r in lines(file)}
rows = []
for s in sets:
    f, b, c = (rec[s, *k, "200"] for k in (("float32", "float32"), ("float32", "byte"), ("byte", "byte")))
    d = rec.get((s, "float32", "dim", "200"), [""])[0]
    rows.append([s, f[0], b[0], c[0], f"{float(c[0]) - float(f[0]):+.4f}", b[2], c[2], d, d and f"{float(d) - float(f[0]):+.4f}"])
table(["Set", "float32", "linked by float32, searched by bytes", "linked and searched by bytes", "less float32", "the second, 20 scored again", "the third, 20 scored again", "linked by float32, searched by `dim`", "less float32"], rows)

other = {(r[0], r[1], r[2]): r[3] for r in lines("others.txt") if r[2] in ("200", "800")}
beside = list(dict.fromkeys(k[0] for k in other))
print("## Recall of FAISS and USearch at `ef` 200 / 800\n")
rows = []
for s in beside:
    ours = [" / ".join(rec[s, link, by, ef][0] for ef in ("200", "800")) for link, by in (("float32", "float32"), ("byte", "byte"))]
    rows.append([s] + ours + [" / ".join(other[s, n, ef] for ef in ("200", "800")) for n in ("faiss16", "faiss32", "usearch")])
table(["Set", "float32", "byte", "faiss16", "faiss32", "usearch"], rows)

print("## What the forms do not fit: a scan, the ten nearest of ten scored\n")
print("100,000 rows of ccnews-nomic-768, changed. The query is coded as the rows are. By L2 / Cosine / InnerProduct.\n")
bad = {(r[0], r[1], r[4]): r[6] for r in lines("misfits.tsv") if r[5] == "byte"}
table(["Rows"] + forms, [[w] + [" / ".join(bad[w, m, f] for m in ("l2", "cosine", "ip")) for f in forms] for w in dict.fromkeys(k[0] for k in bad)])

print("## Memory, MB resident\n")
mem = {}
for r in lines("memory.txt"):
    mem.setdefault(r[0], {})[r[1]] = float(r[2].split()[0])
names = ["float32", "byte", "byte, M 32", "faiss16", "faiss32", "usearch"]
table(["Set"] + names + ["byte over float32"], [[s] + [f"{m[n]:.0f}" if n in m else "" for n in names] + [f"{m['byte'] / m['float32']:.3f}"] for s, m in mem.items()])

print("## Queries a second on one thread, each at its least `ef` for the recall\n")
print("With the median and the range over the rounds of the ratio to float32, and to FAISS `HNSW32,SQ8`.\n")
rows, reads = [], []
for file, m in ("duel.txt", 16), ("duel-rest.txt", 16), ("duel-m32.txt", 32), ("duel-avx2.txt", 0):
    runs = {}
    for r in lines(file):
        runs.setdefault((r[0], r[1]), {})[r[2]] = r[3:]
    for (s, want), run in runs.items():
        none, read, mapped = (run["byte" + b][2:] for b in ("", ", 20 again by read", ", 20 again by mmap"))
        if m:
            reads.append([s, want, m, ratio(none, read) if none else "", ratio(read, mapped)])
        for name, r in run.items():
            if m == 32 and name == "float32" or m == 0 and "again" in name:
                continue
            to = [ratio(run[o][2:], r[2:]) if o in run and len(run[o]) > 1 and len(r) > 1 and name != o else "" for o in ("float32", "faiss32")]
            shown = name + (", M 32" if m == 32 and name.startswith("byte") else "" if m else ", without AVX-512")
            rows.append([s, want, shown] + ([r[0], r[1], f"{1e6 / median(map(float, r[2:])):.0f}"] if len(r) > 1 else ["", "not reached", ""]) + to)
table(["Set", "Recall wanted", "Index", "`ef`", "Recall", "Queries/s", "Over float32", "Over faiss32"], rows)

print("## What 20 rows scored again cost, each at its least `ef` for the recall\n")
print("The queries of the second over those of the first. The file is in the page cache.\n")
table(["Set", "Recall wanted", "M", "Bytes alone, then by read", "By read, then by mmap"], reads)
print("With the file not in the page cache, the median of a query in ms, the lowest and highest of three rounds:\n")
cold = {}
for r in lines("cold.txt"):
    cold.setdefault(r[0], {}).setdefault(r[2].split()[-1], []).append(float(r[3].split()[1]))
table(["Set", "Bytes alone", "By read", "By mmap"], [[s] + [f"{min(c[k])} to {max(c[k])}" for k in ("none", "read", "mmap")] for s, c in cold.items()])

print("## Kernels, ns a row of 32 rows scored in one call\n")
print("The median of five. `int16` is `DotInt8` of today's `vec`, a row of int8 with a query of int16. In brackets how many times as fast as float32.\n")
runs = {}
for line in open("kernels.txt"):
    if line.startswith("GODEBUG="):
        cpu = {"": "AVX-512", "cpu.avx512f=off": "AVX2", "cpu.avx2=off": "Go"}[line.strip()[8:]]
    elif b := re.match(r"BenchmarkRows/(\d+)/(\d+)KB/(\S+)-\d+ .* ([\d.]+) ns/row", line):
        runs.setdefault((cpu, int(b[1]), int(b[2])), {}).setdefault(b[3], []).append(float(b[4]))
byte = {"AVX-512": "byte-vnni", "AVX2": "byte-avx2", "Go": "byte-go"}
rows = []
for (cpu, dim, kb), k in runs.items():
    k = {n: median(v) for n, v in k.items()}
    rows.append([cpu, dim, "32 KB" if kb == 32 else "512 MB", f"{k['float32']:.1f}"] + [f"{k[n]:.1f} ({k['float32'] / k[n]:.2f})" for n in ("byte-int16", byte[cpu])])
table(["CPU", "Values", "Rows held", "float32", "int16", "byte"], rows)

print("## The kernels of vec, ns a row of 32 rows scored in one call\n")
print("`DotBytesRows` beside `Dot32Rows` (D074), the median of the runs, at random places in 32 KB and in 512 MB of rows. The amd64 machine is that of `machine.txt`, the arm64 one a Neoverse-V3.\n")
names = {"": "best", "cpu.avx512f=off": "AVX2", "cpu.avx2=off": "Go", "cpu.asimd=off": "Go"}
rows = []
for cpu, best in ("amd64", "AVX-512 for float32, AVX2 for bytes"), ("arm64", "NEON"):
    runs = {}
    for line in open(f"vec-{cpu}.txt"):
        if line.startswith("GODEBUG="):
            code = names[line.strip()[8:]].replace("best", best)
        elif b := re.match(r"Benchmark(\w+)/(\w+)/(\d+)-\d+\s+\d+\s+([\d.]+) ns/op", line):
            runs.setdefault((code, b[2], b[3]), {}).setdefault(b[1], []).append(float(b[4]) / 32)
    for (code, held, dim), k in runs.items():
        if len(k) == 2:
            f, b = median(k["Dot32Rows"]), median(k["DotBytesRows"])
            rows.append([cpu, code, dim, held, f"{f:.1f}", f"{b:.1f}", f"{f / b:.2f}"])
table(["CPU", "Code", "Values", "Rows held", "float32", "bytes", "times as fast"], rows)

print("## Time to build 50,000 rows on one goroutine\n")
table(["Set", "Rows", "float32", "Bytes over float32"], [[r[0], r[1].split()[0], r[2].split(" ", 1)[1], r[3].split("float32 ")[1]] for r in lines("buildtime.txt")])
