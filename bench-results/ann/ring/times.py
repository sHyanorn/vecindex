# times.py: makes time.txt, slowest.txt, onehot.txt and open.txt from what time.sh
# leaves in parts/, and tables and verdicts of them for tables.py.
import collections
import glob
import re
import statistics


def ratios():
    pairs = {}
    for name in "time-55", "time-15", "time-lost", "time-4", "time-repair", "time-million", "time-search":
        lines = [line.rstrip("\n").split("\t") for f in glob.glob(f"parts/{name}.tsv") for line in open(f, encoding="utf-8")]
        last = {}
        for f in lines:
            what, version, seconds = f[0], f[1], float(f[-1])
            if what in last and last[what][0] != version:
                last.pop(what)
                pairs[what][-1][version] = seconds
            else:
                last[what] = (version, seconds)
                pairs.setdefault(what, []).append({version: seconds})
    return pairs


def longest(pattern, runs):
    """Per input the longest Insert of each run, in ms."""
    out = collections.defaultdict(lambda: collections.defaultdict(list))
    for f in runs:
        for line in open(f, encoding="utf-8"):
            c = line.rstrip("\n").split("\t")
            m = re.search(pattern, line)
            if m:
                out[c[0] + (", " + c[2] if c[2].startswith("M ") else "")][c[1]].append((float(m[1]), line))
    return out


def main():
    with open("time.txt", "w", encoding="utf-8") as out:
        for what, p in ratios().items():
            p = [x for x in p if len(x) == 2]
            r, n = sorted(x["ring"] / x["base"] for x in p), len(p)
            unit = "µs a query" if what.startswith("searches") else "s"
            print(what, f"711660e {statistics.median(x['base'] for x in p):.2f} {unit}", f"the ring's time over it: median {statistics.median(r):.3f}, middle half {r[n // 4]:.3f} to {r[n - 1 - n // 4]:.3f}, all {r[0]:.3f} to {r[-1]:.3f}, {n} rounds", sep="\t", file=out)
    for name, pattern, runs in ("slowest.txt", r"the longest (\d+) µs", sorted(glob.glob("parts/draw-0/slowest-*-[1-5].txt"))), ("onehot.txt", r"the longest Insert ([\d.]+) ms", sorted(glob.glob("parts/draw-0/onehot-*-[1-5].txt"))):
        with open(name, "w", encoding="utf-8") as out:
            for what, versions in longest(pattern, runs).items():
                for v, r in versions.items():
                    med = sorted(r)[len(r) // 2]
                    rest = re.sub(r", the longest.*?(, \d+ lost)?$", r"\1", med[1].rstrip("\n").split("\t")[-1]) if name == "slowest.txt" else med[1].split("\t")[2]
                    print(what, v, f"the longest of {len(r)} runs {', '.join(f'{x:g}' for x, _ in sorted(r))} {'µs' if name == 'slowest.txt' else 'ms'}", rest, sep="\t", file=out)
    for f in glob.glob("parts/open.txt"):
        with open("open.txt", "w", encoding="utf-8") as out:
            out.write(open(f, encoding="utf-8").read())


def judge(name, table):
    broken, lines = [], []
    if name == "time.txt":
        for line in open(name, encoding="utf-8"):
            what, base, ring = line.rstrip("\n").split("\t")
            r = float(re.search(r"median ([\d.]+)", ring)[1])
            limit = 0 if what.startswith(("repair", "searches")) or "goroutines" in what else 1.05 if what in ("sift", "glove", "yandex") else 1.25 if what == "titles" or "300 of each" in what else 0
            lines.append([what if limit or "of" in what and not what[0].isdigit() else what, base[8:], f"{r:.3f}" + (" ✗" if limit and r > limit else ""), re.search(r"middle half (.*?),", ring)[1], f"{limit}" if limit else ""])
            if limit and r > limit:
                broken.append(("ring", "4"))
        table("## Times\n\nBuilds are on one goroutine unless they say otherwise. Point 4 sets the limits.", ["", "711660e", "`ring`'s over it, the median", "middle half", "limit"], lines)
        return broken
    for file, unit in ("slowest.txt", 1000), ("onehot.txt", 1):
        cells = collections.defaultdict(dict)
        for line in open(file, encoding="utf-8"):
            what, v, runs, rest = line.rstrip("\n").split("\t")
            x = [float(a) / unit for a in re.search(r"runs (.*) (µs|ms)", runs)[1].split(", ")]
            cells[what][v] = (statistics.median(x), re.sub(r"Insert: ", "", rest))
        for what, c in cells.items():
            b, r = c["base"], c["ring"]
            bad = r[0] > 2 * b[0]
            lines.append([what, f"{b[0]:.2f}", f"{r[0]:.2f}" + (" ✗" if bad else ""), f"{r[0] / b[0]:.2f}", b[1], r[1]])
            if bad:
                broken.append(("ring", "4, the longest `Insert`"))
    table("## The longest single `Insert` in ms, the median of five runs in turns\n\nPoint 4 of D055: at most twice 711660e's. The last two columns are of the run in the middle, for the ring's lost rows see `Unreachable` there.", ["Input", "711660e", "`ring`", "over it", "711660e, all inserts", "`ring`, all inserts"], lines)
    return broken


if __name__ == "__main__":
    main()
