#!/bin/bash
# pauses.sh [RUNS DRAW]: every Insert into a Mutable, on the inputs of slowest.txt
# and onehot.txt and two more, by each version in turns, with nothing else running. Each run makes
# the same inserts, so the least time of an insert over the runs is what it costs,
# and the rest is what stops it.
#   pauses.sh       ten runs on draw 58, which nothing else uses; pauses.txt, for D057
#   pauses.sh 5 0   five runs on the draw of the tables, for point 4 of D055
cd "$(dirname "$0")"
near=../near-copies/near
draw=${2:-58}
parts=parts/draw-$draw
mkdir -p "$parts"
./load.sh "before the inserts of draw $draw"
for ((run = 1; run <= ${1:-10}; run++)); do
	for v in $([ $((run % 2)) = 0 ] && echo base ring || echo ring base); do
		each=$parts/each-$v-$run.txt
		[ ! -s "$each" ] || continue
		rm -f "$each.tmp"
		one() { $near-$v.bin -name $v -draw "$draw" -each "$each.tmp" "$@" 2> /dev/null; }
		one onehot > "$parts/onehot-$v-$run.txt"
		for n in 3000 8000; do one -rows $n -m 4 -efc 10 onehot; done > "$parts/more-$v-$run.txt" # noted for D059
		one slowest > "$parts/slowest-$v-16-$run.txt"
		one -m 32 -efc 500 slowest > "$parts/slowest-$v-32-$run.txt"
		mv "$each.tmp" "$each"
	done
done
./load.sh "after the inserts of draw $draw"
[ "$draw" = 0 ] || python3 pauses.py "$parts" > pauses.txt
