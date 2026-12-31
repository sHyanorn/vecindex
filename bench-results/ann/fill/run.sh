#!/bin/bash
# run.sh DATA WORK OUT [COMMIT]: the times of README.md. DATA has the files of sift.py, WORK is
# an empty directory on a disk, and the output is appended to OUT. 26489b8 and the
# checked out version take turns, and the one that is first changes each round.
# Started again it goes on with the first run that OUT does not have. With COMMIT, and
# another WORK, that takes the place of 26489b8, and only new stores are filled.
set -e
here=$(cd "$(dirname "$0")" && pwd)
touch "$3"
data=$(realpath "$1") work=$(realpath "$2") out=$(realpath "$3") old=${4:-26489b8}
cd "$here"
if [ ! -d "$work/$old" ]; then
	git worktree add -f --detach "$work/$old" "$old" >&2
	cp -r "$here" "$work/program"
	(cd "$work/program" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/$old" -replace "github.com/sHyanorn/vecindex/bench=$work/$old/bench" && go build -o "$work/before" .)
	go build -o "$work/after" .
fi
if [ "$old" = 26489b8 ] && [ ! -d "$work/base" ]; then
	# The store of 200,000 rows that others come to, one of 100,000 whose rows are put
	# again, and one that a process left after a Put of 20,000 more than 200,000.
	"$work/before" -data "$data" -dir "$work/base" -batch 200000 >&2
	"$work/before" -data "$data" -dir "$work/half" -n 100000 -batch 100000 >&2
	cp -r "$work/base" "$work/left"
	"$work/before" -data "$data" -dir "$work/left" -from 200000 -n 20000 -batch 20000 -leave >&2
fi
run() { # name, the store to begin with or none, then the arguments of fill
	local name=$1 store=$2 versions="before after" v
	shift 2
	[ $((round % 2)) = 0 ] && versions="after before"
	for v in $versions; do
		grep -q "^$round	$name	$v	" "$out" && continue
		rm -rf "$work/db"
		[ "$store" = none ] || cp -r "$work/$store" "$work/db"
		sync
		sleep 1
		echo "$round	$name	$v	$("$work/$v" -data "$data" -dir "$work/db" "$@")" >>"$out"
	done
}
for round in 1 2 3; do
	run "Build" none -step build
	if [ "$old" != 26489b8 ]; then
		for batch in 100 1000 200000; do
			run "new store, $batch at a time" none -batch $batch
		done
		continue
	fi
	for batch in 100 1000 200000; do
		run "new store, $batch at a time" none -batch $batch
		run "200,000 there, $batch at a time" base -from 200000 -batch $batch
	done
	run "new store, 40,000 rows one by one" none -n 40000 -batch 1
	run "200,000 there, 40,000 rows one by one" base -from 200000 -n 40000 -batch 1
	run "new store beside others, 1000 at a time" none -batch 1000 -among
	run "new store beside others, 200000 at a time" none -batch 200000 -among
	run "100,000 put again beside others, 1000 at a time" half -n 100000 -batch 1000 -among
	run "100,000 put again, 1000 at a time" half -n 100000 -batch 1000
	run "100,000 with other vectors beside others, 1000 at a time" half -n 100000 -batch 1000 -vectors 200000 -among
	run "100,000 with other vectors, 1000 at a time" half -n 100000 -batch 1000 -vectors 200000
	run "Open after a kill and a Put of 20,000" left -step open
done
rm -rf "$work/db"
