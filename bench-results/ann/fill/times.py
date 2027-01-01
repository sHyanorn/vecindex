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


def long_rows():
    """The lines of D120: each version over d01e366 within the rounds, and the control."""
    runs = {}
    for line in (here / "runs-long.txt").read_text().splitlines():
        round_, name, version, text = line.split("\t")
        runs.setdefault(name, {}).setdefault(version, {})[int(round_)] = text
    print("""
## The form of D121 beside d01e366 (`runs-long.txt`)

200,000 rows, 1,000 in each `Put`, in five rounds, and 20,000 by `Insert` in ten. Beside
others it is three rounds. The last column is d01e366 over itself in the same rounds.

| | the line | d01e366 | with D121 | after / before | control |
|---|---|---|---|---|---|""")
    beside = "768 values beside others"
    seconds, ms = r"^([\d.]+) s", r"percentile ([\d.]+)"
    for name, title, pattern, line in (
        ("768 values", "768 values, s", seconds, 0.55),
        ("128 values", "128 values, s", seconds, 1.02),
        ("768 values in bytes", "768 values in bytes, s", seconds, 1.02),
        ("128 values in bytes", "128 values in bytes, s", seconds, 1.02),
        ("768 values by Insert", "768 values by `Insert`, s", seconds, 1.02),
        ("128 values by Insert", "128 values by `Insert`, s", seconds, 1.02),
        (beside, "a search beside 768 values, 99.9th percentile, ms", "99.9th " + ms, 1.1),
        (beside, "the same, 99th percentile, ms", "99th " + ms, None),
        (beside, "the same, median, ms", r"searches: median ([\d.]+)", None),
        (beside, "the same, longest, ms", r"longest ([\d.]+), 99.9th", None),
        (beside, "768 values beside searches, s", seconds, None),
        (beside, "another `Put` beside them, longest, ms", r"other Puts: median [\d.]+ ms, longest ([\d.]+)", None),
    ):
        before, after, again = ([float(re.search(pattern, t).group(1)) for _, t in sorted(runs[name][v].items())] for v in ("before", "after", "again"))
        cells = [f"{median(x):.2f} ({min(x):.2f} to {max(x):.2f})" for x in (before, after)]
        for x in after, again:
            ratios = [a / b for a, b in zip(x, before)]
            cells.append(f"{median(ratios):.3f} ({min(ratios):.3f} to {max(ratios):.3f})")
        print(f"| {title} | {line or 'noted'} | " + " | ".join(cells) + " |")
    print("""
What searches find after the fill (`found.txt`): recall@10, the mean over `Seed` 1, 2 and 3,
and the rows that a search for themselves misses at `ef` 1,000, the sum. The lines are
0.001 lower, and as many rows as before and twice the square root of that. The files of
the two indexes have the same SHA-256 for each set and seed.

| Set | `ef` 20 | 50 | 100 | 200 | 1,000 | rows missed | allowed |
|---|---|---|---|---|---|---|---|""")
    found = {}
    for line in (here / "found.txt").read_text().splitlines():
        version, name, seed, file, hits, *figures = line.split("\t")
        found.setdefault(name, {}).setdefault(version, []).append((file, hits, [float(x) for x in figures]))
    for name, f in found.items():
        b, a = f["before"], f["after"]
        assert [x[0] for x in b] == [x[0] for x in a]
        if "one by one" in name:
            assert [x[1] for x in b] == [x[1] for x in a]
            continue
        cells = []
        for k in range(5):
            old, new = (sum(x[2][k] for x in v) / len(v) for v in (b, a))
            broken = name != "llama-128" and new < old - 0.001
            cells.append(f"{old:.4f}, {new - old:+.4f}" + " **broken**" * broken)
        old, new = (round(sum(x[2][5] for x in v)) for v in (b, a))
        most = "noted" if name == "llama-128" else f"{old + 2 * old**0.5:.0f}"
        same = ", with the same hits" if [x[1] for x in b] == [x[1] for x in a] else ""
        print(f"| {name}{same} | " + " | ".join(cells) + f" | {old}, then {new} | {most} |")
    print("""
20,000 rows of each of these sets that go in one by one give the same file and the same
hits to the bit.""")


print("\n## The form of D069 beside 26489b8 (`runs.txt`)")
tables("runs.txt", "26489b8", "19b7b70")
print("\n## The form of D069 beside 1f494cb, on the same machine (`runs-1f494cb.txt`)")
tables("runs-1f494cb.txt", "1f494cb", "19b7b70")
print("\n## 1f494cb beside 26489b8, on another machine (`runs-first.txt`)")
tables("runs-first.txt", "26489b8", "1f494cb")
long_rows()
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
