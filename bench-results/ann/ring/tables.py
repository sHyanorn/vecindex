# tables.py: makes tables.md from the files that run.sh and time.sh write, and
# applies the rule of D055 to them. A line is broken where the last column says so.
import collections
import os
import re
import statistics
import subprocess
import sys

from same import at_same, points

VERSIONS = ["base", "a", "split", "ring"]
FILES = {"base": "base", "a": "detour-mended", "split": "detour-split", "ring": "ring"}
NAMES = {"base": "711660e", "a": "`detour-mended`", "split": "`detour-split`", "ring": "`ring`"}
SHORT = {v: k for k, v in FILES.items()}
broken = collections.defaultdict(list)  # per version the points that it fails


def rows(name):
    if not os.path.exists(name):
        return
    for line in open(name, encoding="utf-8"):
        f = line.rstrip("\n").split("\t")
        if f[1] in SHORT:
            yield f[0], SHORT[f[1]], f[2:]


def table(title, head, lines):
    print(f"\n{title}\n\n| {' | '.join(head)} |\n|{'---|' * len(head)}")
    for line in lines:
        print(f"| {' | '.join(line)} |")


def grid(title, cells, point=None, fails=None, fmt="{:,}"):
    """A table of cells[row][version]. fails(row, version, cell of all) says whether a cell breaks point."""
    out = []
    for name, c in cells.items():
        line = [name]
        for v in VERSIONS:
            s = fmt.format(c[v]) if v in c else ""
            if fails and v in c and fails(name, v, c):
                s += " ✗"
                broken[v].append(point)
            line.append(s)
        out.append(line)
    table(title, ["Set"] + [NAMES[v] for v in VERSIONS], out)


def number(pattern, text):
    m = re.search(pattern, text)
    return int(m[1]) if m else None


def few(name, v, c):  # at most 4 in 10,000
    return c[v] > 4e-4 * int(re.search(r"([\d,]+) rows", name)[1].replace(",", ""))


def nine_tenths(name, v, c):
    n = int(re.search(r"([\d,]+) rows", name)[1].replace(",", ""))
    return v != "a" and "a" in c and "base" in c and c[v] > c["a"] + max(0.1 * (c["base"] - c["a"]), 0.002 * n)


print("Made by tables.py. A cell marked ✗ breaks the rule of [D055](../../../docs/DECISIONS.md).")
lost, own, filtered = (collections.defaultdict(dict) for _ in range(3))
size, group_filter = {}, collections.defaultdict(dict)
for part, when in ("groups.txt", "a build"), ("parallel.txt", "a build on 4 goroutines"):
    for name, v, f in rows(part):
        if f[0].endswith(" rows"):
            size[name] = int(f[0][:-5])
            lost[f"{name}, {size[name]:,} rows, after {when}"][v] = number(r"(\d+) lost", f[1])
        elif f[0] == "ef 100":
            own[f"{name}, {number(r'of (\d+) rows', f[1]):,} rows, after {when}"][v] = number(r"(\d+) of", f[1])
        elif "a filter of" in f[0]:
            filtered[f"{name}, after {when}"][v] = number(r"(\d+) of", f[1])
for name, v, f in rows("churn.txt"):
    if m := re.fullmatch(r"Mutable, (\d+) rounds", f[0]):
        lost[f"{name}, 49,900 rows, a `Mutable` after {m[1]} rounds"][v] = number(r"(\d+) lost", f[1])
    elif m := re.match(r"Mutable, (\d+) rounds, ef 100(, a filter)?", f[0]):
        if m[2]:
            filtered[f"{name}, a `Mutable` after {m[1]} rounds"][v] = number(r"(\d+) of", f[1])
        else:
            own[f"{name}, 49,900 rows, a `Mutable` after {m[1]} rounds"][v] = number(r"(\d+) of", f[1])
for name, v, f in rows("apart.txt"):
    own[f"{name}, a `Mutable` after {f[0].split(' ')[0]} rounds"][v] = number(r"(\d+) of", f[1])
for name, v, f in rows("writers.txt"):
    if "lost" in f[1]:
        lost[f"{name}, 49,900 rows, 4 goroutines insert into a `Mutable` beside searches"][v] = number(r"(\d+) lost", f[1])
    else:
        filtered[f"{name}, 4 goroutines insert into a `Mutable` beside searches"][v] = number(r"(\d+) of", f[1])
# "no groups" is not of rows with groups
judged = lambda name: not name.startswith("no groups") and "4 goroutines" not in name
grid("## Rows lost\n\nWhat 20 searches with `ef` at the number of rows do not return. Point 1: at most 4 in 10,000 of the groups after a build and after ten rounds.", lost, "1 (D053, 1)", lambda n, v, c: judged(n) and few(n, v, c))
real_own, real_filter = (collections.defaultdict(dict) for _ in range(2))
for name, v, f in rows("real.txt"):
    if f[0] == "ef 100":
        real_own[f"{name}, 50,000 rows"][v] = number(r"(\d+) of", f[1]) - number(r", (\d+) of them", f[1])
    elif "a fifth" in f[0]:
        real_filter[f"{name}, 50,000 rows"][v] = number(r"(\d+) of", f[1]) - number(r", (\d+) of them", f[1])
if "titles, 50,000 rows" in real_own:
    own["titles, 50,000 rows, after a build"] = real_own["titles, 50,000 rows"]
rule3 = lambda name: re.match(r"(100|300|1000) of each, moved by 0\.001|titles|one-hot", name) and "4 goroutines" not in name and not ("300 of each" in name and "after 0 rounds" in name)
grid("## Rows that a search for themselves misses, `ef` 100\n\nPoint 3, on the groups moved by 0.001, the titles and the one-hot rows.", own, "3", lambda n, v, c: rule3(n) and nine_tenths(n, v, c))
grid("## Searches of 1,000 for a row, with a filter that takes one row of each group, that miss it\n\nD053's point 2: none after a build. Point 3: at most 2 more than a027ef5 after ten rounds and after builds on 4 goroutines.", filtered, "1 (D053, 2) or 3",
     lambda n, v, c: c[v] > 0 if n.endswith("after a build") else "0 rounds" not in n.replace("10 rounds", "") and "beside" not in n and v != "a" and c[v] > c.get("a", 0) + 2)
grid("## Rows of 50,000 that a search for themselves misses with a filter that takes a fifth\n\nD053's point 2: at most 1 in 1,000 of the titles. Rows behind ten that are equal are left out.", real_filter, "1 (D053, 2)", lambda n, v, c: "titles" in n and c[v] > 50)

def beside(file, title, judge):
    """The recall of other queries, less 711660e's at the same number of distances."""
    if not os.path.exists(file):
        return
    out = subprocess.run([sys.executable, "../near-copies/compare.py", file, "base"], capture_output=True, text=True, check=True).stdout
    lines = []
    for line in out.splitlines():
        f = line.split("\t")
        d = [float(x.split(" ")[-1]) for x in f[2:]]
        bad = judge and (d[-2] < -0.002 or d[-1] < -0.001)
        if bad:
            broken[SHORT[f[1]]].append("1 (D053, 3)")
        lines.append([f[0], NAMES[SHORT[f[1]]]] + [f"{x:+.4f}" for x in d[:-2]] + [f"{d[-1]:+.4f}" + (" ✗" if bad else "")])
    table(title, ["Set", "Version", "`ef` 10", "20", "40", "80", "160", "320", "mean"], lines)


beside("real.txt", "## Recall@10 less that of 711660e at the same number of distances, the real sets\n\nD053's point 3: nowhere more than 0.002 below and 0.001 in the mean.", True)
beside("groups.txt", "## The same for 500 queries beside the groups\n\nIt decides nothing: rows of a group that are found take places among the `ef` results.", False)
if os.path.exists("uneven.txt"):
    p, out, gone = points("uneven.txt"), [], collections.defaultdict(dict)
    for line in open("uneven.txt", encoding="utf-8"):
        if m := re.match(r"(\S+), seed \d+\t(\S+)\t(\d+) rounds, (\d+) lost\tef 10\t", line):
            gone[f"{m[1]}, {m[3]} rounds"].setdefault(SHORT[m[2]], []).append(int(m[4]))
    for name, rounds in sorted({(s, r) for s, _, r, _ in p}):
        seeds = sorted({s for n, v, r, s in p if (n, v, r) == (name, "base", rounds)}, key=int)
        base = [statistics.mean(p[name, "base", rounds, s][i][1] for s in seeds) for i in range(6)]
        out.append([f"{name}, {rounds} rounds", "711660e"] + [f"{x:.4f}" for x in base])
        for v in VERSIONS[1:]:
            d = [at_same(p[name, FILES[v], rounds, s], p[name, "base", rounds, s]) for s in seeds if (name, FILES[v], rounds, s) in p]
            if len(d) < len(seeds):
                continue
            mean = [statistics.mean(x) for x in zip(*d)]
            bad = min(mean) < -(0.01 if name == "around-0.3" else 0.005)
            if bad:
                broken[v].append("2")
            out.append(["", NAMES[v]] + [f"{x:+.4f}" for x in mean[:-1]] + [f"{mean[-1]:+.4f}" + (" ✗" if bad else "")])
    table("## Recall@10 by `InnerProduct` where rows differ in length or lie around one\n\nThe mean over ten seeds; for the other versions less that of 711660e at the same number of distances. Point 2: nowhere more than 0.005 below, 0.01 on `around-0.3`.", ["Set", "Version", "`ef` 10", "20", "40", "80", "160", "320"], out)
    grid("Rows of 30,000 there that no search finds, by `Unreachable`, the mean over the seeds. They decide nothing.", {n: {v: round(statistics.mean(x)) for v, x in c.items()} for n, c in sorted(gone.items())})
center = collections.defaultdict(dict)
for name, v, f in rows("center.txt"):
    if len(f) > 1 and "lost" in f[1]:
        center[name][v] = number(r"(\d+) lost", f[1])
grid("Rows lost of 10,000 around one", dict(sorted(center.items())))
same = collections.defaultdict(dict)
for part in "groups.txt", "real.txt":
    for name, v, f in rows(part):
        if m := re.search(r"graph (\w+)", "\t".join(f)):
            same[name][v] = m[1]
grid("## Graphs\n\nThe start of the SHA-256 of `WriteAligned`'s file.", same, fmt="`{}`")
for name in "time.txt", "slowest.txt":
    if os.path.exists(name):
        broken_by = __import__("times").judge(name, table)
        for v, point in broken_by:
            broken[v].append(point)
if os.path.exists("files.txt"):
    opened = {}
    for line in open("files.txt", encoding="utf-8"):
        if m := re.search(r"\t(\S+), files of v0\.11\.1\topened the Mutable\t(\d+) lost", line):
            opened[SHORT[m[1]]] = int(m[2])
    grid("## Rows lost after opening a `Mutable` of v0.11.1\n\nPoint 5: none, with nothing called after `ReadMutable`.", {"100 of each, moved by 0.001, 29,900 rows": opened}, "5", lambda n, v, c: c[v] > 0)
if os.path.exists("pauses.txt"):
    pauses = open("pauses.txt", encoding="utf-8").read()
    print("\n## What an `Insert` costs, by D057\n\n" + pauses.strip())
print("\n## The points that each candidate breaks\n\nBy D055 as it was written.\n")
if not os.path.exists("time.txt"):
    print("Point 4 is not judged: there is no time.txt yet.\n")
for v in VERSIONS:
    print(f"- {NAMES[v]}: {', '.join(sorted(set(broken[v]))) or 'none'}")
if os.path.exists("pauses.txt"):
    left = {p for p in broken["ring"] if p != "4, the longest `Insert`"} | ({"D057"} if "It is broken" in pauses else set())
    print(f"\nBy D057, which takes the place of the second half of point 4 for `ring`: {', '.join(sorted(left)) or 'none'}.")
