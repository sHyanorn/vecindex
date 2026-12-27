#!/bin/bash
# big.sh DATA WORK WAITS: 1,000,000 documents, with enough Puts for one repair.
for batch in 1000 1; do
	rm -rf $2/run; cp -r $2/a1000 $2/run; sync
	$3 -data $1 -dir $2/run -n 1000000 -batch $batch -count 120000 -idle 5s
	echo
done
rm -rf $2/run
