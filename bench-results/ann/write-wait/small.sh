#!/bin/bash
# small.sh DATA WORK WAITS: 100,000 documents, with enough Puts for two repairs.
for batch in 1 1000; do
	rm -rf $2/run; cp -r $2/a100 $2/run; sync
	$3 -data $1 -dir $2/run -n 100000 -batch $batch -count 25000 -idle 5s
	echo
done
rm -rf $2/run
