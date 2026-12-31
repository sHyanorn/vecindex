"""Compare two tables of the command rounds by the lines of D076:
python3 compare.py BEFORE AFTER"""

import sys


def read(path):
    rows = [line.split("\t") for line in open(path).read().splitlines()[1:]]
    return {(r[0], int(r[1])): [int(x) for x in r[2:]] for r in rows}


before, after = read(sys.argv[1]), read(sys.argv[2])
broken = 0
print("| Set | recall@10 at `ef` 10 | 50 | 200 | rows missed | amid a repair, in 1,000 |\n|---|---|---|---|---|---|")
for name in dict.fromkeys(k[0] for k in before):
    cells = [name]
    for e in range(3):
        a, b = (sum(t[name, d][e] / t[name, d][3] for d in (1, 2, 3)) / 3 for t in (before, after))
        broken += b < a - 0.002
        cells.append(f"{a:.4f}, {b:.4f}" + (" **BROKEN**" if b < a - 0.002 else ""))
    a, b = (sum(t[name, d][4] for d in (1, 2, 3)) for t in (before, after))
    rows = {"sift": 200000, "synth": 100000, "groups": 50000, "shuffled": 50000, "lengths": 30000}[name]
    bad = b > a + 0.002 * 3 * rows
    broken += bad
    cells.append(f"{a / 3:.0f}, {b / 3:.0f} of {rows:,}" + (" **BROKEN**" if bad else ""))
    cells.append(", ".join(f"{1000 * sum(t[name, d][5] for d in (1, 2, 3)) / sum(t[name, d][6] for d in (1, 2, 3)):.1f}" for t in (before, after)))
    print("| " + " | ".join(cells) + " |")
print(f"\n{broken} of 20 lines are broken. In each cell the first figure is that of {sys.argv[1]}.")
