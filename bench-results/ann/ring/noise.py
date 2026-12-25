# noise.py: how far another draw of the levels moves 711660e on the sets of
# near-copies/main.go uneven, with the same rows, queries and deletes. Reads
# parts/noise-*.txt of near-copies, which noise.sh writes. Prints per set and
# number of rounds the mean recall at each ef, the standard deviation over the
# seeds of the difference at the same number of distances, and its mean.
import collections
import glob
import statistics

from same import at_same, points

runs = collections.defaultdict(dict)
for name in glob.glob("../near-copies/parts/noise-*.txt"):
    for (s, version, rounds, seed), p in points(name).items():
        runs[s, rounds][int(seed), version] = p
for (name, rounds), r in sorted(runs.items()):
    seeds = sorted({s for s, _ in r})
    d = [at_same(r[s, "base+100"], r[s, "base+0"]) for s in seeds]
    print(f"{name}, {rounds} rounds, {len(seeds)} seeds", *(f"ef {ef}: {statistics.mean(r[s, 'base+0'][i][1] for s in seeds):.4f}, deviation {statistics.stdev(x[i] for x in d):.4f}, mean {statistics.mean(x[i] for x in d):+.4f}" for i, ef in enumerate(p[0] for p in r[seeds[0], "base+0"])), sep="\t")
