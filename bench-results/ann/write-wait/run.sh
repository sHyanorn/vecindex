#!/bin/bash
# run.sh DATA WORK BEFORE AFTER: the times of D076, three rounds with the program of the
# version before and of the one after in turns. WORK holds the stores a100 and a1000.
data=$1 work=$2
one() { # NAME PROGRAM STORE ARGS
	rm -rf "$work/run"
	cp -r "$work/$3" "$work/run"
	sync
	sleep 5
	busy=$(ps -eo pcpu,comm --sort=-pcpu --no-headers | awk '$1 > 5 && $2 != "ps"' | wc -l)
	echo "== round $round, $1, ${*:4}; $busy other programs busy"
	"$2" -data "$data" -dir "$work/run" "${@:4}"
}
for round in 1 2 3; do
	for args in "a1000 -n 1000000 -count 150000 -idle 5s -batch 1" "a1000 -n 1000000 -count 150000 -idle 5s -batch 1000" "a100 -n 100000 -count 25000 -idle 3s -step delete" "a100 -n 100000 -count 100000 -idle 3s -batch 1000"; do
		if [ $round = 2 ]; then
			one after "$4" $args
			one before "$3" $args
		else
			one before "$3" $args
			one after "$4" $args
		fi
	done
done
rm -rf "$work/run"
