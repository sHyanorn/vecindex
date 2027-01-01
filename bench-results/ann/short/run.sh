#!/bin/bash
# run.sh AFTER: times AFTER, a commit, against 4ffadae on CPU 2, over 10 rounds of a
# process each, and prints the ratios. Both are laid out side by side as modules x/before
# and x/after.
set -e
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
for v in before after; do
	commit=4ffadae
	[ $v = after ] && commit=$1
	mkdir $v
	git -C "$root" archive "$commit" go.mod go.sum hnsw vec | tar x -C $v
	rm $v/*/*_test.go
	grep -rl github.com/sHyanorn/vecindex $v | xargs sed -i "s#github.com/sHyanorn/vecindex#x/$v#g"
done
go build -o short.test .
rm -r before after
for round in $(seq 10); do
	taskset -c 2 ./short.test | sed "s/^/$round	/"
done >runs.tsv
rm short.test
python3 -I ratios.py | tee ratios.txt
