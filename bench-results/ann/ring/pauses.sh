#!/bin/bash
# pauses.sh [RUNS]: every Insert into a Mutable, on the inputs of slowest.txt and
# onehot.txt, ten runs of each version in turns, with nothing else running. Point 4
# of D055 goes by the first five. Each run makes the same inserts, so the least time
# of an insert over the runs is what it costs, and the rest is what stops it.
# pauses.py makes pauses.txt from the times of all.
cd "$(dirname "$0")"
near=../near-copies/near
mkdir -p parts
for ((run = 1; run <= ${1:-10}; run++)); do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		each=parts/each-$v-$run.txt
		[ ! -s "$each" ] || continue
		rm -f "$each.tmp"
		$near-$v.bin -name $v -each "$each.tmp" onehot > "parts/onehot-$v-$run.txt" 2> /dev/null
		$near-$v.bin -name $v -each "$each.tmp" slowest > "parts/slowest-$v-16-$run.txt" 2> /dev/null
		$near-$v.bin -name $v -each "$each.tmp" -m 32 -efc 500 slowest > "parts/slowest-$v-32-$run.txt" 2> /dev/null
		mv "$each.tmp" "$each"
	done
done
[ "${1:-10}" -lt 10 ] || python3 pauses.py > pauses.txt
