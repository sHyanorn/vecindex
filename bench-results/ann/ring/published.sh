#!/bin/bash
# published.sh SETS DIR: the graphs of glove and nytimes of S4 in docs/BENCHMARKS.md
# at M 16, all rows and efConstruction 500, whose lists do not lead to 2 and 4 rows:
# recall of all queries and the hits by 711660e and by the ring on the same file.
# Writes published.txt. Takes half an hour on 2 CPUs.
cd "$(dirname "$0")/../near-copies"
mkdir -p "$2"
for s in glove nytimes; do
	(
		[ -s "$2/$s.index" ] || ./near-base.bin -name base -dir "$1/$s" -metric ip -efc 500 -workers 1 -file "$2/$s" saved > /dev/null 2>&1
		for v in base ring; do ./near-$v.bin -name $v -dir "$1/$s" -metric ip -queries 0 -ef 10,20,40,80,120,200,400,600,800 -file "$2/$s" viewed; done > "$2/$s.published"
	) &
done
wait
cat "$2"/{glove,nytimes}.published > ../ring/published.txt
