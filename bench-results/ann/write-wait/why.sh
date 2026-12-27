#!/bin/bash
# why.sh DATA WORK WAITS: three rounds of 8,000 Puts of one document, one a millisecond, beside two
# goroutines that search 100,000 rows: that replace documents of another store, add new ones
# to the store searched, and replace those of the store searched.
data=$1 work=$2 waits=$3
for round in 1 2 3; do
	for kind in other new replace; do
		rm -rf $work/run $work/run2; cp -r $work/a100 $work/run; cp -r $work/a100 $work/run2; sync
		case $kind in
		other) args="-other $work/run2" ;;
		new) args="-step new" ;;
		replace) args="" ;;
		esac
		echo "round $round, $kind"
		$waits -data $data -dir $work/run $args -count 8000 -pace 1ms -idle 4s
	done
done
rm -rf $work/run $work/run2
