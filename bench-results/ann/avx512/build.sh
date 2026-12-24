#!/bin/bash
# build.sh OUT HNSWLIB COMMIT...: the programs of README.md. OUT gets
# vecindex-COMMIT for each commit, and count-COMMIT, which counts distances,
# and hnswlib-avx2 and hnswlib-native from the checkout HNSWLIB.
set -e
out=$(realpath "$1") hnswlib=$(realpath "$2")
shift 2
here=$(realpath "$(dirname "$0")")
root=$(git -C "$here" rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
cp "$here"/{*.go,go.mod,go.sum} "$work"
cd "$work"
for c in "$@"; do
	rm -rf lib && mkdir lib
	git -C "$root" archive "$c" go.mod go.sum hnsw vec | tar x -C lib
	rm -f lib/*/*_test.go
	grep -rl github.com/sHyanorn/vecindex lib | xargs sed -i "s#github.com/sHyanorn/vecindex#x/lib#g"
	go build -o "$out/vecindex-$c" .
	sed -i 's/^func (x \*Index) dots(.*{$/var Distances atomic.Int64\n\n&\n\tDistances.Add(int64(len(ids)))/' lib/hnsw/hnsw.go
	go build -tags count -o "$out/count-$c" .
done
g++ -O3 -march=haswell -std=c++14 -I"$hnswlib/hnswlib" "$here/hnswlib/main.cpp" -o "$out/hnswlib-avx2"
g++ -O3 -march=native -std=c++14 -I"$hnswlib/hnswlib" "$here/hnswlib/main.cpp" -o "$out/hnswlib-native"
