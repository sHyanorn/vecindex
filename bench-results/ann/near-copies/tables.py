# tables.py: prints README.md's tables from the outputs of run.sh and time.sh.
import os
import re

ORDER = ["base", "fill-prune", "fill-both", "last", "after", "detour", "detour-near-first", "detour-near"]


def read(name):
    out = {}
    if os.path.exists(name):
        for line in open(name, encoding="utf-8"):
            of, version, *rest = line.rstrip("\n").split("\t")
            out.setdefault(of, {}).setdefault(version, []).append(" ".join(rest))
    return out


def find(lines, pattern):
    for line in lines or []:
        m = re.search(pattern, line)
        if m:
            return f"{int(m[1]):,}" if m[1].isdigit() else m[1]
    return ""


def table(title, name, pattern, first="Set", rows=None):
    data = read(name)
    if not data:
        return
    shown = [v for v in ORDER if any(v in d for d in data.values())]
    print(f"\n{title}\n\n| {first} | " + " | ".join("711660e" if v == "base" else f"`{v}`" for v in shown) + " |")
    print("|" + "---|" * (len(shown) + 1))
    for of, versions in data.items():
        cells = [find(versions.get(v), pattern) for v in shown]
        if any(cells):
            size = next((find(l, r"^(\d+) rows") for l in versions.values()), "")
            print(f"| {of}{', ' + size + ' rows' if size else ''} | " + " | ".join(cells) + " |")


SELF = r"ef 100 (\d+) of \d+ rows not found by a search"
FILTER = r"filter of \d+ rows with one of each group (\d+) of"
table("Rows lost after a build on one goroutine", "groups.txt", r"(\d+) lost")
table("Of 1,000 searches for the one row of a group that a filter takes, at `ef` 100, those that miss it", "groups.txt", FILTER)
table("Rows that a search for themselves does not return among 10 at `ef` 100", "groups.txt", SELF)
table("Rows lost in a `Mutable` after 10 rounds that delete a tenth and insert it again", "churn.txt", r"10 rounds (\d+) lost")
table("Searches of 1,000 with the filter that miss, after those rounds", "churn.txt", FILTER)
table("Rows lost after a build on 4 goroutines", "parallel.txt", r"(\d+) lost")
table("Searches of 1,000 with the filter that miss, after a build on 4 goroutines", "parallel.txt", FILTER)
table("Rows lost in a `Mutable` into which 4 goroutines inserted beside searches", "writers.txt", r"(\d+) lost")
table("Rows lost", "center.txt", r"(\d+) lost")
table("Rows lost by inner product", "lengths.txt", r"(\d+) lost")
table("Rows lost of 100,000", "real.txt", r"(\d+) lost")
table("Rows of 50,000 that a search for themselves with a filter of a fifth misses", "real.txt", r"a fifth (\d+) of")
table("Those of them for which ten equal rows were returned, so that they are no misses", "real.txt", r"a fifth .*?, (\d+) of them behind")
table("Rows of 50,000 that a search for themselves at `ef` 100 misses", "real.txt", r"ef 100 (\d+) of \d+ rows not found")
table("Those of them for which ten equal rows were returned", "real.txt", r"by a search for themselves, (\d+) of them behind")
table("The start of the SHA-256 of the graph", "real.txt", r"graph (\w+)")
table("Time of a build on one goroutine over that of 711660e, median", "time.txt", r"median ([\d.]+)")
table("Time of a build on 4 goroutines over that of 711660e, median", "time-4.txt", r"median ([\d.]+)")
table("Time of a repair over that of 711660e, median", "time-repair.txt", r"median ([\d.]+)")
for of in ("M 16, efConstruction 200", "M 32, efConstruction 500"):
    table(f"The longest `Insert` in five rounds that delete a tenth and insert it again, µs, {of}", "slowest.txt", rf"{of}, in 5 rounds .*the longest (\d+)")
    table(f"The median one, {of}", "slowest.txt", rf"{of}, in 5 rounds .*median (\d+)")
    table(f"Rows lost after them, {of}", "slowest.txt", rf"{of}, in 5 rounds .*?(\d+) lost")
