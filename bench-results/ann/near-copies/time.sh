#!/bin/bash
# time.sh SETS VERSION...: builds the first 20,000 rows of each set, and the
# groups, with each version in turns on one goroutine, 9 rounds with another
# version first in each. A set has a CPU to itself. Run it with nothing else
# running. Prints the time of each version over that of the first.
cd "$(dirname "$0")"
sets=$1
shift
versions=("$@")
turns() { # turns CPU ARGUMENT...
	for round in 0 1 2 3 4 5 6 7 8; do
		for i in "${!versions[@]}"; do
			v=${versions[(i + round) % ${#versions[@]}]}
			taskset -c "$1" "./near-$v.bin" -name "$v" "${@:2}" timed 2> /dev/null
		done
	done
}
{
	turns 0 -dir "$sets/sift" -metric l2 -rows 20000 &
	turns 1 -dir "$sets/glove" -metric ip -rows 20000 &
	turns 2 -dir "$sets/yandex" -metric cosine -rows 20000 &
	(turns 3 -dir "$sets/titles" -metric cosine -rows 20000; turns 3 -only groups) &
	wait
} > parts/time.txt
python3 - "${versions[@]}" > time.txt <<'P'
import statistics
import sys

times = {}
for line in open("parts/time.txt", encoding="utf-8"):
    name, version, _, seconds = line.rstrip("\n").split("\t")
    times.setdefault(name, {}).setdefault(version, []).append(float(seconds))
first, *others = sys.argv[1:]
for name, t in sorted(times.items()):
    print(name, first, f"build, median of {len(t[first])}: {statistics.median(t[first]):.2f} s", sep="\t")
    for v in others:
        r = sorted(a / b for a, b in zip(t[v], t[first]))
        print(name, v, f"time over that of {first}: median {statistics.median(r):.3f}, from {r[0]:.3f} to {r[-1]:.3f}", sep="\t")
P
