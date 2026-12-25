# pauses.py: see pauses.sh. Prints a table of Markdown.
import collections
import glob
import itertools
import statistics

runs = collections.defaultdict(lambda: collections.defaultdict(list))
for f in sorted(glob.glob("parts/each-*.txt")):
    for line in open(f, encoding="utf-8"):
        what, v, times = line.rstrip("\n").split("\t")
        runs[what][v].append([int(t) for t in times.split()])


def broken(a, b):
    """In what part of all ways to take five of the runs a, and five others of b, the
    median of the longest times of b is over twice that of a."""
    n = over = 0
    for i in itertools.combinations(range(len(a)), 5):
        rest = [x for j, x in enumerate(b) if b is not a or j not in i]
        x = statistics.median(a[j] for j in i)
        for five in itertools.combinations(rest, 5):
            n, over = n + 1, over + (statistics.median(five) > 2 * x)
    return over / n


print("Times in ms. What an insert costs is the least of its times over the runs. The line is point 4's: the longest `Insert` takes at most twice as long, by the median of five runs. The last three columns say how often five runs of the second version would break it over five of the first, over all ways to take them from the runs here.")
print()
print("| Input | runs | 711660e: the insert in the middle costs | `ring` | over it | 711660e: the longest costs | `ring`: the longest costs | over it | 711660e: the longest of a run, the median | `ring` | over it | 711660e over itself | `ring` over itself | `ring` over 711660e |")
print("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
for what, versions in runs.items():
    cells = {}
    for v, r in versions.items():
        assert len({len(x) for x in r}) == 1
        least = [min(x) / 1e6 for x in zip(*r)]
        cells[v] = max(least), [max(x) / 1e6 for x in r], statistics.median(least)
    (b, bl, bh), (r, rl, rh) = cells["base"], cells["ring"]
    bm, rm = statistics.median(bl), statistics.median(rl)
    print(f"| {what} | {len(bl)} | {bh:.3f} | {rh:.3f} | {rh / bh:.2f} | {b:.3f} | {r:.3f} | {r / b:.2f}{' ✗' if r > 2 * b else ''} | {bm:.2f} | {rm:.2f} | {rm / bm:.2f}{' ✗' if rm > 2 * bm else ''} | {broken(bl, bl):.0%} | {broken(rl, rl):.0%} | {broken(bl, rl):.0%} |")
