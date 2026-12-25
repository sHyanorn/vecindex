#!/bin/bash
# prepare.sh NAME COMMIT [DIFF]: builds near-NAME.bin, main.go with the library
# of COMMIT, changed by DIFF if one is given, and inject/count.go beside it.
set -e
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
mkdir "$work/lib"
git -C "$root" archive "$2" go.mod go.sum 'hnsw/*.go' 'hnsw/*.s' vec ':!*_test.go' | tar x -C "$work/lib"
[ -z "$3" ] || patch -s -d "$work/lib" -p1 < "$3"
cp inject/count.go "$work/lib/hnsw"
grep -rl github.com/sHyanorn/vecindex "$work/lib" | xargs sed -i "s#github.com/sHyanorn/vecindex#x/lib#g"
cp go.mod go.sum main.go "$work"
cp -r why "$work"
(cd "$work" && go build -o near.bin . && if [ "$1" = trace ]; then go build -o near.bin ./why; fi)
mv "$work/near.bin" "near-$1.bin"
