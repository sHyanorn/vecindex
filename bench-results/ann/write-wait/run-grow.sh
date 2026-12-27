#!/bin/bash
# run-grow.sh DATA WORK BEFORE AFTER: once more the runs of run.sh with 1,000,000 rows and
# one document in each Put, after Grow was changed to keep its table (D079).
data=$1 work=$2
one() { # NAME PROGRAM
	rm -rf "$work/run"
	cp -r "$work/a1000" "$work/run"
	sync
	sleep 5
	busy=$(ps -eo pcpu,comm --sort=-pcpu --no-headers | awk '$1 > 5 && $2 != "ps"' | wc -l)
	echo "== round $round, $1, -n 1000000 -count 150000 -idle 5s -batch 1; $busy other programs busy"
	"$2" -data "$data" -dir "$work/run" -n 1000000 -count 150000 -idle 5s -batch 1
}
for round in 1 2 3; do
	if [ $round = 2 ]; then
		one after "$4"
		one before "$3"
	else
		one before "$3"
		one after "$4"
	fi
done
rm -rf "$work/run"
