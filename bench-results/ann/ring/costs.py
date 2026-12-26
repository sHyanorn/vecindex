# costs.py: see costs.sh. Prints tables of Markdown and what the lines of D058 say.
import collections
import glob

best = collections.defaultdict(dict)  # per input and version the least of each time
for kind in "costs", "queries-ring", "queries-same", "noted-ring", "noted-same":
    for f in glob.glob(f"parts/costs/{kind}-*.txt"):
        for line in open(f, encoding="utf-8"):
            f = line.rstrip("\n").split("\t")
            head, times = (f[2:4], f[4:]) if kind == "costs" else ([], f[2:])
            old = best[kind, f[0]].setdefault(f[1], (head, [float("inf")] * len(times)))[1]
            best[kind, f[0]][f[1]] = head, [min(a, int(b)) for a, b in zip(old, times)]
runs = len(glob.glob("parts/costs/costs-ring-*.txt"))
worst, broken = collections.defaultdict(lambda: float("-inf")), collections.defaultdict(int)


def held(line, value, limit):
    if what.startswith("around-50000-3072") and line == "lost":  # known to be above it (D060)
        line = "known"
    worst[line], broken[line] = max(worst[line], value), broken[line] + (value > limit)
    return " ✗" if value > limit else ""


print(f"The least of {runs} runs of each version in turns. Opening takes the ring so much longer for each row of the index; the line is 1 µs where the lists lose no row, and 5 µs elsewhere. `NewMutableFrom` has no line, nor has the repair of one row, which follows that of a tenth. A repair is to take at most twice as long, or 10 µs a row. Files after rounds are not for View.\n")
print("| Input | rows | lost by the lists | `View`, 711660e | the ring, more a row | `NewMutableFrom`, 711660e | the ring, more a row | `ReadMutable`, 711660e | the ring, more a row | `Repair` of a tenth, 711660e | the ring | over it | a row | of one row, 711660e | the ring | over it |")
print("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
for (kind, what), v in sorted(best.items()):
    if kind != "costs":
        continue
    (n, lost), base = v["base"]
    n, lost, ring, cells = int(n), int(lost), v["ring"][1], []
    for k, (b, r) in enumerate(zip(base, ring)):
        more = (r - b) / n / 1000
        if k == 4:  # noted, without a line
            cells += [f"{b / 1e6:.2f} ms", f"{r / 1e6:.2f} ms", f"{r / b:.2f}"]
        elif k == 3:
            mark = held("repair", r / b, max(2, 1e4 * n / b))
            if r > 2 * b:
                worst["repair a row"] = max(worst["repair a row"], r / n / 1000)
            cells += [f"{b / 1e6:.2f} ms", f"{r / 1e6:.2f} ms{mark}", f"{r / b:.2f}", f"{r / n / 1000:.2f} µs"]
        elif b == 0:
            cells += ["", ""]
        else:
            mark = held("lost" if lost else "led", more, 5 if lost else 1) if k == 0 or k == 2 and "copy" not in v else ""
            cells += [f"{b / 1e6:.2f} ms", f"{more:.2f} µs{mark}"]
    print(f"| {what} | {n:,} | {lost:,} | {' | '.join(cells)} |")
for (kind, what), v in sorted(best.items()):
    if "copy" in v:
        a, b = v["base"][1], v["copy"][1]
        n, more = int(v["base"][0][0]), [(b[k] - a[k]) / int(v["base"][0][0]) / 1000 for k in (0, 2)]
        print(f"\nA copy of 711660e takes {more[0]:.2f} µs a row longer than 711660e for {what} by `View`, and {more[1]:.2f} by `ReadMutable`, which is not judged there{'' if abs(more[0]) <= 5 else '. So this input cannot be judged'}.")
passes = 3 * len(glob.glob("parts/costs/queries-ring-*.txt"))
print(f"\nSearches of 1,000 queries over 100,000 rows: the least time of each query in {passes} passes, in the mean. The line is 1.05 times, but for random-m8 and onehot, of which 711660e loses 4,817 and 3,936 rows and which have none. The last column is the same measurement with 711660e in the place of the ring.\n")
print("| Set | 711660e | the ring over it | 711660e over itself |\n|---|---|---|---|")
for (kind, what), v in sorted(best.items()):
    if kind in ("queries-ring", "noted-ring"):
        b, r = sum(v["base"][1]), sum(v["ring"][1])
        same = best[kind.replace("ring", "same"), what]
        mark = held("search", r / b, 1.05) if kind == "queries-ring" else ""
        print(f"| {what} | {b / len(v['base'][1]) / 1000:.1f} µs | {r / b:.3f}{mark} | {sum(same['ring'][1]) / sum(same['base'][1]):.3f} |")
print()
for n, (line, text) in enumerate([
    ("opening", f"opening takes at most {worst['led']:.2f} µs a row longer where the lists suffice, and {worst['lost']:.2f} µs elsewhere"),
    ("search", f"a search takes at most {worst['search']:.3f} times as long"),
    ("repair", f"a repair takes at most {worst['repair']:.2f} times as long, and where that is more than twice at most {worst['repair a row']:.2f} µs a row"),
], 1):
    n_broken = broken["led"] + broken["lost"] if line == "opening" else broken[line]
    if line == "opening" and "known" in worst:
        text += f", but for the rows of 3,072 values around one, where it is {worst['known']:.2f} µs and " + ("above the line, which was known and is not judged" if broken["known"] else "was known to be above the line")
    print(f"D058, line {n}: {text}. {'It holds' if not n_broken else f'It is broken on {n_broken}'}.")
