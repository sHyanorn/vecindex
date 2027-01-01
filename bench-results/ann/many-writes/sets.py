"""The sets of write-wait by line 2 of D115: python3 -I sets.py BEFORE AFTER"""

import sys


def read(path):
    rows = [line.split("\t") for line in open(path, encoding="utf-8").read().splitlines()[1:]]
    return {(r[0], int(r[1])): [int(x) for x in r[2:]] for r in rows}


before, after = read(sys.argv[1]), read(sys.argv[2])
broken = lines = 0
print("| Set | recall@10 at `ef` 10 | 50 | 200 | rows not found at `ef` 100 |\n|---|---|---|---|---|")
for name in dict.fromkeys(k[0] for k in before):
    cells = [name]
    for e in range(3):
        a, b = (sum(t[name, d][e] / t[name, d][3] for d in (1, 2, 3)) / 3 for t in (before, after))
        lines += 1
        broken += b < a - 0.001
        cells.append(f"{a:.4f}, {b:.4f}" + (" **BROKEN**" if b < a - 0.001 else ""))
    if "filtered" in name:
        cells.append("")
    else:
        cells.append(", ".join(f"{sum(t[name, d][4] for d in (1, 2, 3)) / 3:.0f}" for t in (before, after)))
    print("| " + " | ".join(cells) + " |")
print(f"\nBefore and after, in the mean of three draws. {broken} of {lines} lines are broken.")
