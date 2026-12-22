#!/bin/bash
# run.sh <commit before> <commit after>: checks both versions of the library
# out side by side, as modules x/before and x/after, and times them on CPU 2.
set -e
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
for v in before after; do
	mkdir -p $v
	git -C "$root" archive "$1" go.mod go.sum hnsw vec | tar x -C $v
	rm -f $v/*/*_test.go
	grep -rl github.com/sHyanorn/vecindex $v | xargs sed -i "s#github.com/sHyanorn/vecindex#x/$v#g"
	shift
done
go build -o cosine.bin .
for pair in "inner product" L2 cosine; do
	taskset -c 2 ./cosine.bin -pair "$pair"
done
taskset -c 2 ./cosine.bin -open
