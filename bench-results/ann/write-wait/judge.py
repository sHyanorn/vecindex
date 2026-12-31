"""Judge runs.txt and runs-grow.txt by the lines of D076: python3 judge.py > times.md"""

import re
import statistics as st

runs, key = {}, None
files = [("runs.txt", ""), ("runs-grow.txt", "grow ")]
for grow, line in ((g, l) for name, g in files for l in open(name)):
    if m := re.match(r"== round (\d), (\w+), (.*);", line):
        batch = re.search(r"-batch (\d+)", m[3])
        what = "delete" if "-step delete" in m[3] else "all" if "-n 100000 " in m[3] + " " else batch[1]
        key = grow + what, m[2], int(m[1])
        runs[key] = {"parts": {}}
        continue
    r = runs[key]
    if m := re.match(r"\d+ documents.* in ([\d.]+) s: (\d+) a second", line):
        r["took"], r["rate"] = float(m[1]), float(m[2])
    if m := re.match(r"(Puts|Deletes|searches \w+)(, bare)?\s.*median ([\d.]+), 99% ([\d.]+), 99.9% ([\d.]+), the five longest (.*)", line):
        name = ("bare" if m[2] else "writes") if m[1][0] in "PD" else m[1]
        r[name] = float(m[3]), float(m[5]), float(m[6].split()[-1])
    if m := re.match(r"  (\S.*?)\s+(\d+) times, .*longest ([\d.]+)", line):
        r["parts"][m[1]] = float(m[3])
    if m := re.match(r"searches a second.*: ([\d.]+), after", line):
        r["beside"] = float(m[1])


def each(what, version, get):
    return [get(runs[what, version, n]) for n in (1, 2, 3)]


def f(x):
    return f"{x:,.0f}" if x >= 100 else f"{x:.1f}" if x >= 10 else f"{x:.3f}"


def row(name, what, get, line=None):
    a, b = each(what, "before", get), each(what, "after", get)
    ratios = sorted(y / x for x, y in zip(a, b))
    mid = st.median(b)
    said = "" if line is None else ("holds" if line(mid, st.median(ratios)) else "**BROKEN**")
    print(f"| {name} | {f(st.median(a))} ({f(min(a))} to {f(max(a))}) | {f(mid)} ({f(min(b))} to {f(max(b))}) | {st.median(ratios):.3g} ({ratios[0]:.3g} to {ratios[2]:.3g}) | {said} |")


HEAD = "| | before | after | after / before | line |\n|---|---|---|---|---|"
bare, longest = (lambda r: r["bare"][0]), (lambda r: r["bare"][2])
print("Made by judge.py from runs.txt and runs-grow.txt. Each figure is the median of three rounds, with the lowest and the highest, in ms unless it says otherwise. A ratio is the median of those within the rounds. \"Bare\" leaves out the log, and the writes that begin a save or give the index more slots.\n")
print("1,000,000 rows, one document in each `Put`\n\n" + HEAD)
row("longest `Put`, bare: at most 30", "1", longest, lambda x, _: x <= 30)
row("longest `Put`, all of it: at most 600", "1", lambda r: r["writes"][2], lambda x, _: x <= 600)
row("of these, more slots", "1", lambda r: r["parts"]["more slots"])
row("of these, a save", "1", lambda r: r["parts"]["save, all that a write waits for"])
row("of these, the log", "1", lambda r: r["parts"]["log, write and sync"])
row("the `Put` in the middle, bare", "1", bare)
row("99.9% of the `Put`s, bare", "1", lambda r: r["bare"][1])
row("documents a second: at least 0.9 times", "1", lambda r: r["rate"], lambda _, q: q >= 0.9)
row("longest search: at most 1.1 times", "1", lambda r: r["searches beside"][2], lambda _, q: q <= 1.1)
row("searches a second, beside / before the writes", "1", lambda r: r["beside"])
print("\n1,000,000 rows, 1,000 documents in each `Put`\n\n" + HEAD)
row("longest `Put`, bare", "1000", longest)
row("the one in the middle, bare", "1000", bare)
row("longest over the one in the middle: at most 2", "1000", lambda r: longest(r) / bare(r), lambda x, _: x <= 2)
row("documents a second: at least as many", "1000", lambda r: r["rate"], lambda _, q: q >= 1)
row("longest search: at most 1.1 times", "1000", lambda r: r["searches beside"][2], lambda _, q: q <= 1.1)
row("searches a second, beside / before the writes", "1000", lambda r: r["beside"])
print("\n100,000 rows, one document in each `Delete`\n\n" + HEAD)
row("the `Delete` in the middle, bare: at most 1.5 times", "delete", bare, lambda _, q: q <= 1.5)
row("longest `Delete`, bare: at most 10", "delete", longest, lambda x, _: x <= 10)
print("\n100,000 documents all replaced, 1,000 in each `Put`\n\n" + HEAD)
row("all of it, in s: at most 0.6 times", "all", lambda r: r["took"], lambda _, q: q <= 0.6)
row("longest `Put`, bare", "all", longest)
row("longest search", "all", lambda r: r["searches beside"][2])
row("searches a second, beside / before the writes", "all", lambda r: r["beside"])

print("\n## Once more after a change that was made when these figures were known\n")
print("The line of 600 ms was broken, since the insert after a `Grow` made the table of equal rows anew. `Grow` keeps it now (D079). The figures above stay, and only these were taken again, with bcfde58.\n")
print("1,000,000 rows, one document in each `Put`\n\n" + HEAD)
row("longest `Put`, all of it: at most 600", "grow 1", lambda r: r["writes"][2], lambda x, _: x <= 600)
row("of these, more slots", "grow 1", lambda r: r["parts"]["more slots"])
row("of these, a save", "grow 1", lambda r: r["parts"]["save, all that a write waits for"])
row("longest `Put`, bare: at most 30", "grow 1", longest, lambda x, _: x <= 30)
row("99.9% of the `Put`s, bare", "grow 1", lambda r: r["bare"][1])
row("documents a second: at least 0.9 times", "grow 1", lambda r: r["rate"], lambda _, q: q >= 0.9)
