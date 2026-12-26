#!/bin/bash
# inserts.sh: what an Insert of rows of 1,536 values around one costs with M 4 and
# efConstruction 10, by ten runs of 711660e and the ring in turns, with nothing else
# running. The time of an insert is its least over the runs. Writes inserts.txt.
cd "$(dirname "$0")"
near=../near-copies/near
mkdir -p parts/inserts
./load.sh "before the inserts around one"
for run in {1..10}; do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		out=parts/inserts/each-$v-$run.txt
		[ -s "$out" ] || {
			for n in 3000 10000 30000; do $near-$v.bin -name $v -only around-$n-1536-5 -m 4 -efc 10 -each "$out.tmp" inserts; done
			mv "$out.tmp" "$out"
		} 2> /dev/null
	done
done
./load.sh "after the inserts around one"
python3 - > inserts.txt <<'P'
import collections, glob, statistics
runs = collections.defaultdict(list)
for f in glob.glob("parts/inserts/each-*.txt"):
    for line in open(f, encoding="utf-8"):
        what, v, times = line.rstrip("\n").split("\t")
        runs[what, v].append([int(t) for t in times.split()])
for what in sorted({w for w, _ in runs}, key=lambda w: int(w.split("-")[1])):
    b, r = ([min(t) / 1e6 for t in zip(*runs[what, v])] for v in ("base", "ring"))
    for name, f in ("the insert in the middle", statistics.median), ("the one that costs most", max):
        print(what, f"{len(runs[what, 'ring'])} runs", name, f"711660e {f(b):.3f} ms", f"the ring {f(r):.3f} ms", f"{f(r) / f(b):.2f} times", sep="\t")
P
