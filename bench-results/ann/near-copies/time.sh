#!/bin/bash
# time.sh SETS: times versions in turns, with another one first in each round.
# Run it with nothing else running.
#   time.txt         builds on one goroutine of the first 20,000 rows of each set
#                    and of 49,900 rows in groups, three sets at once, by the
#                    time of the CPU: 55 rounds on the sets that may take 1.05
#                    times as long at most, 15 on the others, and 3 with detour;
#                    and of 10,000 rows around one by inner product, 15 rounds
#   time-4.txt       the same builds on 4 goroutines, one after the other
#   time-repair.txt  repairs of the first 50,000 rows of a set, of which a tenth
#                    is deleted, on 4 goroutines, and of all rows of sift
#   slowest.txt      every Insert into a Mutable on rows of which many are at one
#                    distance, and on others, one version after the other
#   onehot.txt       the longest Insert and the rows lost on the rows of
#                    TestFullLists
cd "$(dirname "$0")"
sets=$1
turns() { # turns ROUNDS "VERSION..." PROGRAM ARGUMENT...
	local versions round i v
	read -ra versions <<< "$2"
	for ((round = 0; round < $1; round++)); do
		for i in "${!versions[@]}"; do
			v=${versions[(i + round) % ${#versions[@]}]}
			$pin "./near-$v.bin" -name "$v" "${@:3}" 2> /dev/null
		done
	done
}
each() { # each ROUNDS "VERSION..." WORKERS SET...
	local s
	for s in "${@:4}"; do
		if [ "$s" = groups ] || [ "$s" = center ]; then turns "$1" "$2" -workers "$3" -only "$s" timed; else
			turns "$1" "$2" -workers "$3" -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 20000 timed
		fi
	done
}
ratios() { # ratios FILE OUT
	python3 - "$1" > "$2" <<'P'
import statistics
import sys

times = {}
for line in open(sys.argv[1], encoding="utf-8"):
    name, version, _, seconds = line.rstrip("\n").split("\t")
    times.setdefault(name, []).append((version, float(seconds)))
for name, t in times.items():
    ratios = {}
    for (v, a), (w, b) in zip(t[::2], t[1::2]):  # a round is base and another
        (v, a, b) = (w, b, a) if v == "base" else (v, a, b)
        ratios.setdefault(v, []).append(a / b)
    base = [s for v, s in t if v == "base"]
    print(name, "base", f"{statistics.median(base):.2f} s, the median of {len(base)}", sep="\t")
    for v, r in ratios.items():
        r.sort()
        n = len(r)
        print(name, v, f"time over that of base: median {statistics.median(r):.3f}, middle half {r[n // 4]:.3f} to {r[n - 1 - n // 4]:.3f}, all {r[0]:.3f} to {r[-1]:.3f}, {n} rounds", sep="\t")
P
}
three() { # three FILE ROUNDS "VERSION..." SET SET SET
	[ ! -s "parts/$1.tsv" ] || return
	for i in 0 1 2; do (pin="taskset -c $i" each "$2" "$3" 1 "${@:4+i:1}") & done > "parts/$1.tmp"
	wait
	mv "parts/$1.tmp" "parts/$1.tsv"
}
three time-55 55 "base detour-near" sift:l2 glove:ip yandex:cosine
three time-15 15 "base detour-near" nytimes:ip titles:cosine groups
three time-detour 3 "base detour" sift:l2 glove:ip yandex:cosine
if [ ! -s parts/time-center.tsv ]; then
	pin="taskset -c 1" each 15 "base detour-near" 1 center > parts/time-center.tmp && mv parts/time-center.tmp parts/time-center.tsv
fi
pin=
if [ ! -s parts/time-4.tsv ]; then
	each 15 "base detour-near" 4 sift:l2 glove:ip yandex:cosine nytimes:ip titles:cosine groups > parts/time-4.tmp && mv parts/time-4.tmp parts/time-4.tsv
fi
if [ ! -s parts/time-repair.tsv ]; then
	for s in sift:l2 glove:ip titles:cosine; do
		[ -s "parts/${s%:*}" ] || ./near-base.bin -workers 4 -dir "$sets/${s%:*}" -metric "${s#*:}" -rows 50000 -file "parts/${s%:*}" pending 2> /dev/null
		turns 45 "base detour-near" -file "parts/${s%:*}" repairs
	done > parts/time-repair.tmp && mv parts/time-repair.tmp parts/time-repair.tsv
fi
for c in "16 200 base" "16 200 detour-near-first" "16 200 detour-near" "32 500 base" "32 500 detour-near"; do
	read -r m efc v <<< "$c"
	o=parts/slowest-$v-$m.txt
	[ -s "$o" ] || { "./near-$v.bin" -name "$v" -m "$m" -efc "$efc" slowest 2> /dev/null > "$o.part" && mv "$o.part" "$o"; }
done
cat parts/slowest-{base,detour-near-first,detour-near}-16.txt parts/slowest-{base,detour-near}-32.txt > slowest.txt
for v in base detour-near-first detour-near; do ./near-$v.bin -name $v onehot; done > onehot.txt
if [ ! -s parts/time-million.tsv ]; then
	[ -s parts/sift-1M ] || ./near-base.bin -workers 4 -dir "$sets/sift" -metric l2 -file parts/sift-1M pending 2> /dev/null
	turns 5 "base detour-near" -file parts/sift-1M repairs > parts/time-million.tmp && mv parts/time-million.tmp parts/time-million.tsv
fi
cat parts/time-55.tsv parts/time-15.tsv parts/time-detour.tsv parts/time-center.tsv > parts/time-all.tsv
ratios parts/time-all.tsv time.txt
ratios parts/time-4.tsv time-4.txt
cat parts/time-repair.tsv parts/time-million.tsv > parts/time-repairs.tsv
ratios parts/time-repairs.tsv time-repair.txt
