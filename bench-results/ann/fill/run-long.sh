#!/bin/bash
# run-long.sh DATA WORK PART OUT: the times of D120. DATA has sift with the files of sift.py
# and wikipedia with those of wikipedia.py, WORK is an empty directory on a disk, PART is
# fill, insert, among or more, three more rounds of among, and the output is appended to OUT. d01e366 (before), the checked out
# version (after) and d01e366 once more (again) take turns, and another one is first in
# each round. Started again it goes on with the first run that OUT does not have.
set -e
here=$(cd "$(dirname "$0")" && pwd)
touch "$4"
data=$(realpath "$1") work=$(realpath "$2") part=$3 out=$(realpath "$4") old=d01e366
cd "$here"
if [ ! -d "$work/$old" ]; then
	git worktree add -f --detach "$work/$old" "$old" >&2
	cp -r "$here" "$work/program"
	(cd "$work/program" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/$old" -replace "github.com/sHyanorn/vecindex/bench=$work/$old/bench" && go build -o "$work/before" . && go build -o "$work/found-before" ./found)
	cp "$work/before" "$work/again"
	go build -o "$work/after" .
	go build -o "$work/found-after" ./found
fi
run() { # name, set, then the arguments of fill
	local name=$1 set=$2 orders=("before after again" "after again before" "again before after") v
	shift 2
	for v in ${orders[$((round % 3))]}; do
		grep -q "^$round	$name	$v	" "$out" && continue
		rm -rf "$work/db"
		sync
		sleep 1
		echo "$round	$name	$v	$("$work/$v" -data "$data/$set" -dir "$work/db" "$@")" >>"$out"
	done
}
long="wikipedia -dim 768 -metric 2"
case $part in
fill)
	for round in 1 2 3 4 5; do
		run "768 values" $long
		run "128 values" sift
		run "768 values in bytes" $long -bytes
		run "128 values in bytes" sift -bytes
	done
	;;
insert)
	for round in 1 2 3 4 5 6 7 8 9 10; do
		run "768 values by Insert" $long -step insert -n 20000
		run "128 values by Insert" sift -step insert -n 20000
	done
	;;
among | more)
	rounds="1 2 3"
	[ $part = among ] || rounds="4 5 6"
	for round in $rounds; do
		run "768 values beside others" $long -among
	done
	;;
esac
rm -rf "$work/db"
