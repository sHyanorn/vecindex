#!/bin/bash
# prepare.sh <commit before> <commit after>: checks both versions of the
# library out side by side, as modules x/before and x/after, and builds
# copies.bin. For other commits start from a clean directory.
set -e
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
for v in before after; do
	mkdir -p "$v"
	git -C "$root" archive "$1" go.mod go.sum 'hnsw/*.go' 'hnsw/*.s' vec ':!*_test.go' | tar x -C "$v"
	grep -rl github.com/sHyanorn/vecindex "$v" | xargs sed -i "s#github.com/sHyanorn/vecindex#x/$v#g"
	shift
done
go build -o copies.bin .
