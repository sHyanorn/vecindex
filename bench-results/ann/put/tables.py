"""Print the tables of puts.tsv, fills.tsv and self.tsv: python3 tables.py > tables.md"""

from pathlib import Path
from statistics import median

here = Path(__file__).parent


def read(name):
    path, runs = here / name, {}
    for line in path.read_text().splitlines() if path.exists() else []:
        r, name, version, cpus, *rest = line.split("\t")
        runs.setdefault((name, cpus), {}).setdefault(version, {})[int(r)] = rest
    return runs


def span(values, digits):
    return f"{median(values):.{digits}f} ({min(values):.{digits}f} to {max(values):.{digits}f})"


def pair(old, new, column, digits):
    rounds = sorted(old.keys() & new.keys())
    a, b = ([float(v[r][column]) for r in rounds] for v in (old, new))
    return f"{span(a, digits)} | {span(b, digits)} | {span([y / x for x, y in zip(a, b)], 2)}"


cores = {"0": 1, "0,1": 2, "0-3": 4}
print("""# The tables of README.md

`tables.py` makes this file. A figure is the median of the rounds, with the lowest and the highest in brackets, and a ratio is taken within a round.""")

runs = read("puts.tsv")
for column, title in (0, "The median `Put` of 1,500, ms"), (1, "The 99th percentile, ms"):
    print(f"\n## {title}\n\n| Documents there, and what is put | Cores | v0.12.0 | 0.13.0 | ratio | along the ring |\n|---|---|---|---|---|---|")
    for (name, cpus), v in runs.items():
        old = v.get("v0.12.0") or runs[name.removesuffix(", own store"), cpus]["v0.12.0"]
        ring = " and ".join(sorted({r[4] for r in v["new"].values()}))
        print(f"| {name} | {cores[cpus]} | {pair(old, v['new'], column, 3)} | {ring} |")

runs = read("fills.tsv")
if runs:
    print("\n## Filling a new store, 1,000 documents in each `Put`\n\n| Documents | Cores | | v0.12.0 | 0.13.0 | ratio |\n|---|---|---|---|---|---|")
for (name, cpus), v in runs.items():
    for column, title in (0, "seconds"), (1, "of all cores"):
        print(f"| {name} | {cores[cpus]} | {title} | {pair(v['v0.12.0'], v['new'], column, 1)} |")

runs = read("self.tsv")
if runs:
    print("\n## Rows that a search for themselves misses, and 1,000 other queries\n\n| Documents | Version | `ef` | missed | common ones | recall@10 | median, ms | 99th percentile, ms |\n|---|---|---|---|---|---|---|---|")
for line in (here / "self.tsv").read_text().splitlines() if runs else []:
    _, name, version, _, ef, missed, common, _, recall, p50, p99, *_ = line.split("\t")
    print(f"| {name} | {version.replace('new', '0.13.0')} | {ef} | {missed} | {common} | {recall} | {p50} | {p99} |")
