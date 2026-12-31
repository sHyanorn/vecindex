# pauses.py [DIR [DIR]]: see pauses.sh. Prints a table of Markdown from the first DIR,
# or parts, and with a second how near its runs come to the line.
import collections
import glob
import itertools
import statistics
import sys


def read(folder):
    runs = collections.defaultdict(lambda: collections.defaultdict(list))
    for f in sorted(glob.glob(f"{folder}/each-*.txt")):
        for line in open(f, encoding="utf-8"):
            what, v, times = line.rstrip("\n").split("\t")
            runs[what][v].append([int(t) for t in times.split()])
    return runs


runs = read(sys.argv[1] if len(sys.argv) > 1 else "parts")


def longest(r):
    """What the longest insert costs by the runs r, in ms."""
    return max(map(min, zip(*r))) / 1e6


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


print("Times in ms. What an insert costs is the least of its times over the runs. The last three columns are about the line of point 4 of D055, that the longest `Insert` takes at most twice as long by the median of five runs. They say how often five runs of the second version would break it over five of the first, over all ways to take them from the runs here.")
print()
print("| Input | runs | 711660e: the insert in the middle costs | `ring` | over it | 711660e: the longest costs | `ring`: the longest costs | over it | 711660e: the longest of a run, the median | `ring` | over it | 711660e over itself | `ring` over itself | `ring` over 711660e |")
print("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")
none, costs, stops = [1, 1, 1], [], []
for what, versions in runs.items():
    cells = {}
    for v, r in versions.items():
        assert len({len(x) for x in r}) == 1
        least = [min(x) / 1e6 for x in zip(*r)]
        cells[v] = max(least), [max(x) / 1e6 for x in r], statistics.median(least)
    (b, bl, bh), (r, rl, rh) = cells["base"], cells["ring"]
    bm, rm = statistics.median(bl), statistics.median(rl)
    costs.append(r / b)
    stops.append(rm / bm)
    line = broken(bl, bl), broken(rl, rl), broken(bl, rl)
    none = [n * (1 - p) for n, p in zip(none, line)]
    print(f"| {what} | {len(bl)} | {bh:.3f} | {rh:.3f} | {rh / bh:.2f} | {b:.3f} | {r:.3f} | {r / b:.2f}{' ✗' if r > 2 * b else ''} | {bm:.2f} | {rm:.2f} | {rm / bm:.2f} | {line[0]:.0%} | {line[1]:.0%} | {line[2]:.0%} |")
print()
print(f"So on at least one of the {len(runs)} inputs, if they are independent, 711660e would break the line over itself in {1 - none[0]:.0%} of all cases, `ring` over itself in {1 - none[1]:.0%}, and `ring` over 711660e in {1 - none[2]:.0%}.")
over, mean = sum(c > 2 for c in costs), statistics.geometric_mean(stops)
print()
print(f"D057: the longest insert of the ring costs {min(costs):.2f} to {max(costs):.2f} times 711660e's, more than twice on {over} of {len(runs)} inputs. The longest insert of a run, by the median of the runs, takes {mean:.3f} times as long in the geometric mean over the inputs, where 1.25 is the limit. {'It holds' if not over and mean <= 1.25 else 'It is broken'}.")
print()
print("How near that is, which D057 does not judge. By any five of the runs, the same five of both versions, the longest insert of the ring costs more than twice as much:")
print()
for what, v in runs.items():
    fives = [longest([v["ring"][j] for j in i]) / longest([v["base"][j] for j in i]) for i in itertools.combinations(range(len(v["base"])), 5)]
    if max(fives) > 2:
        print(f"- {what}: in {sum(f > 2 for f in fives) / len(fives):.0%} of all ways to take five, {statistics.median(fives):.2f} times in the median")
if len(sys.argv) > 2:  # five runs on another draw
    print()
    print("By the five runs in turns on draw 0, those of `slowest-second.txt` and `onehot-second.txt`, it does so on:")
    print()
    for what, v in read(sys.argv[2]).items():
        if longest(v["ring"]) > 2 * longest(v["base"]):
            print(f"- {what}: {longest(v['ring']):.3f} for {longest(v['base']):.3f}, {longest(v['ring']) / longest(v['base']):.2f} times")
