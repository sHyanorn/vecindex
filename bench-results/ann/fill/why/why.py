"""Print why.txt from the files of run.sh: python -I why.py WORK/out"""

import re
import sys
from pathlib import Path

import numpy as np

EFS = [20, 21, 22, 24, 50, 52, 55, 60, 100, 105, 110, 120, 200, 1000]
d = Path(sys.argv[1])
seeds = [s for s in range(1, 9) if all((d / f"{v}-{s}").exists() and (d / f"{v}-{s}").stat().st_size > 50000 for v in ("old", "new", "plain", "serial"))]
right, dist = {}, {}
for v in ("old", "new", "plain", "serial"):
    for s in seeds:
        lines = (d / f"{v}-{s}").read_text().splitlines()
        dist[v, s] = np.array([int(x) for x in re.findall(r"\d+", lines[0])][1:], float)
        right[v, s] = np.array([[int(x) for x in re.findall(r"\d+", l)][1:] for l in lines[1:]], float) / 10
nq = right["old", seeds[0]].shape[0]
print("seeds", seeds, "queries", nq)
pick = [EFS.index(e) for e in (20, 50, 100, 200, 1000)]
old = np.array([right["old", s].mean(0) for s in seeds])
print("ef", [EFS[k] for k in pick])
print("old mean", np.round(old[:, pick].mean(0), 5), "sd over seeds", np.round(old[:, pick].std(0, ddof=1), 5))
for v in ("new", "plain", "serial"):
    diff = np.array([right[v, s].mean(0) - right["old", s].mean(0) for s in seeds])
    byquery = np.mean([right[v, s] - right["old", s] for s in seeds], axis=0)
    print(v, "minus old", np.round(diff[:, pick].mean(0), 5), "se over queries", np.round(byquery[:, pick].std(0, ddof=1) / nq**0.5, 5), "se over seeds", np.round(diff[:, pick].std(0, ddof=1) / len(seeds) ** 0.5, 5))
    for s, x in zip(seeds, diff):
        print("   seed", s, np.round(x[pick], 5))
    # distances that v needs beyond old's for old's recall, by the line between its next ef values
    for k0 in (0, 4, 8):
        r = np.mean([right[v, s].mean(0) for s in seeds], axis=0)[k0 : k0 + 4]
        c = np.mean([dist[v, s] for s in seeds], axis=0)[k0 : k0 + 4] / nq
        o, oc = old.mean(0)[k0], np.mean([dist["old", s] for s in seeds], axis=0)[k0] / nq
        if o >= r[0]:
            need = np.interp(o, r, c)
        else:
            need = c[0] - (r[0] - o) * (c[1] - c[0]) / (r[1] - r[0])
        print(f"   ef {EFS[k0]}: old {oc:.0f} distances, {v} {c[0]:.0f} at the same ef, {need:.0f} for the same recall, {100 * (need / oc - 1):+.2f}%")
for v in ("plain", "serial"):
    byquery = np.mean([right["new", s] - right[v, s] for s in seeds], axis=0)
    print("new minus", v, np.round(byquery[:, pick].mean(0), 5), "se over queries", np.round(byquery[:, pick].std(0, ddof=1) / nq**0.5, 5))
# what the loss of the runs of D120 would cost, by the same lines of the old version
for k0, loss in (0, 0.0012), (4, 0.0015), (8, 0.0011):
    r = old.mean(0)[k0 : k0 + 4]
    c = np.mean([dist["old", s] for s in seeds], axis=0)[k0 : k0 + 4] / nq
    need = np.interp(r[0] + loss, r, c)
    print(f"ef {EFS[k0]}: to gain {loss} the old version computes {100 * (need / c[0] - 1):.2f}% more distances")
