#!/bin/bash
# pauses.sh: tells what the longest Insert costs from what stops it, on the inputs
# of slowest.txt and onehot.txt. The two versions take turns, ten runs each, and
# nothing else runs. Each run makes the same inserts, so the least time of an insert
# over the runs is what it costs. pauses.py makes pauses.txt from the times of all.
cd "$(dirname "$0")"
near=../near-copies/near
mkdir -p parts
for run in $(seq 10); do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		out=parts/each-$v-$run.txt
		[ ! -s "$out" ] || continue
		rm -f "$out.tmp"
		$near-$v.bin -name $v -each "$out.tmp" onehot > /dev/null 2>&1
		$near-$v.bin -name $v -each "$out.tmp" slowest > /dev/null 2>&1
		$near-$v.bin -name $v -each "$out.tmp" -m 32 -efc 500 slowest > /dev/null 2>&1
		mv "$out.tmp" "$out"
	done
done
python3 pauses.py > pauses.txt
