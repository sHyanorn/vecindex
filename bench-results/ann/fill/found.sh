#!/bin/bash
# found.sh DATA WORK > found.txt: what searches find after a fill by d01e366 (before) and by
# the checked out version (after), for lines 2 and 3 of D120. DATA is that of run-long.sh
# with llama of llama-128 beside the others, and WORK its WORK, whose programs it uses.
# The first lines are of 20,000 rows that went in one by one.
set -e
for one in "sift sift 128 1" "cosine wikipedia 768 2" "inner-product wikipedia 768 0" "llama-128 llama 128 0"; do
	set -- "$1" "$2" $one
	for v in before after; do
		echo "$v	$("$2/found-$v" -one "$3, one by one" "$1/$4" "$5" "$6" 20000 1)"
	done
done
for all in "sift sift 128 1" "cosine wikipedia 768 2" "inner-product wikipedia 768 0" "llama-128 llama 128 0"; do
	set -- "$1" "$2" $all
	for v in before after; do
		"$2/found-$v" "$3" "$1/$4" "$5" "$6" 200000 | sed "s/^/$v	/"
	done
done
