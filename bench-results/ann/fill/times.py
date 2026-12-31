"""Print the tables of runs.txt, parts.txt and recall.txt: python3 times.py > times.md"""

import re
from pathlib import Path
from statistics import median

here = Path(__file__).parent
print("""# The times and the recall of README.md

`times.py` makes this file. A figure is the median of three rounds, with the lowest and
the highest in brackets, and the last column is that of the ratios within the rounds.""")


def figures(runs, name, version, pattern):
    return [float(re.search(pattern, runs[name][version][r]).group(1)) for r in (1, 2, 3)]


def row(runs, name, title, pattern, digits):
    before, after = (figures(runs, name, v, pattern) for v in ("before", "after"))
    ratios = [a / b for a, b in zip(after, before)]
    cells = [f"{median(x):.{digits}f} ({min(x):.{digits}f} to {max(x):.{digits}f})" for x in (before, after)]
    print(f"| {title} | {cells[0]} | {cells[1]} | {median(ratios):.2f} ({min(ratios):.2f} to {max(ratios):.2f}) |")


def tables(file, before, after):
    runs = {}
    for line in (here / file).read_text().splitlines():
        round_, name, version, text = line.split("\t")
        runs.setdefault(name, {}).setdefault(version, {})[int(round_)] = text
    alone = [n for n in runs if "at a time" in n and "beside others" not in n]

    def table(head):
        print(f"\n| {head} | {before} | {after} | after / before |\n|---|---|---|---|")

    table("Seconds for")
    for name in runs:
        if "beside others" not in name:
            row(runs, name, name, r"^([\d.]+) s", 2)
    table("The longest `Put`, s")
    for name in alone:
        row(runs, name, name, r"longest Put ([\d.]+)", 3)
    table("Peak memory, MB")
    for name in alone:
        row(runs, name, name, r"peak memory (\d+)", 0)
    for name in runs:
        if "beside others" in name:
            table(name)
            row(runs, name, "the `Put`s, s", r"^([\d.]+) s", 2)
            if "200000" not in name:  # most searches come before the first document there
                row(runs, name, "a search, median, ms", r"searches: median ([\d.]+)", 2)
            row(runs, name, "99th percentile, ms", r"99th percentile ([\d.]+)", 2)
            row(runs, name, "longest, ms", r"percentile [\d.]+, longest ([\d.]+)", 1)
            row(runs, name, "another `Put`, longest, ms", r"other Puts: median [\d.]+ ms, longest ([\d.]+)", 0)


print("\n## The form of D069 beside 26489b8 (`runs.txt`)")
tables("runs.txt", "26489b8", "19b7b70")
print("\n## The form of D069 beside 1f494cb, on the same machine (`runs-1f494cb.txt`)")
tables("runs-1f494cb.txt", "1f494cb", "19b7b70")
print("\n## 1f494cb beside 26489b8, on another machine (`runs-first.txt`)")
tables("runs-first.txt", "26489b8", "1f494cb")
print("\n## Where the time goes, and the recall")
print("""
Of 26489b8, one run each, the share of the time in percent (`parts.txt`):

| Rows there, and in each `Put` | seconds | graph | log | sync | the rest | cores at work |
|---|---|---|---|---|---|---|""")
for line in (here / "parts.txt").read_text().splitlines():
    name, text = line.split(": ", 1)
    took = float(text.split(" s", 1)[0])
    part = {k: float(v) for k, v in re.findall(r"(graph|encode|write|sync) ([\d.]+)", text)}
    cores = float(re.search(r"used ([\d.]+) s", text).group(1))
    log = part["encode"] + part["write"]
    rest = took - part["graph"] - log - part["sync"]
    shares = " | ".join(f"{100 * x / took:.1f}" for x in (part["graph"], log, part["sync"], rest))
    print(f"| {name} | {took:.1f} | {shares} | {cores / took:.2f} |")
print("""
Recall@10 of the form of D069, the mean over three draws (`recall.txt`). The line is 0.003 lower:

| Set | `ef` | `Insert` | `InsertAll` | difference |
|---|---|---|---|---|""")
for line in (here / "recall.txt").read_text().splitlines():
    cells = line.split("\t")
    if len(cells) > 1 and cells[1] == "mean":
        print(f"| {cells[0]} | {cells[2]} | {cells[3]} | {cells[4]} | {cells[5]} |")
print("""
With small M and `EfConstruction` (`recall-small.txt` and `recall-small-1f494cb.txt`), and
what `Insert` with other levels differs by. `spread` is noted and has no line:

| M | `EfConstruction` | Set | `ef` | `Insert` | `InsertAll` | difference | that of 1f494cb | of other levels |
|---|---|---|---|---|---|---|---|---|""")
old, new = ((here / f"recall-small{x}.txt").read_text().splitlines() for x in ("-1f494cb", ""))
for a, b in zip(old, new):
    a, b = a.split("\t"), b.split("\t")
    if len(b) > 3 and b[3] == "mean":
        assert a[:6] == b[:6]
        print(f"| {b[0]} | {b[1]} | {b[2]} | {b[4]} | {b[5]} | {b[6]} | {b[7]} | {a[7]} | {b[8]} |")
