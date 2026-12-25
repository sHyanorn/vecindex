#!/bin/bash
# pair.sh NAME COMMIT COMMIT: builds pair-NAME.bin, ../near-copies/pair with the
# libraries of the two commits.
set -e
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
cp ../near-copies/pair/{go.mod,go.sum,main.go} "$work"
for v in "a $2" "b $3"; do
	mkdir "$work/${v% *}"
	git -C "$root" archive "${v#* }" go.mod go.sum 'hnsw/*.go' 'hnsw/*.s' vec ':!*_test.go' | tar x -C "$work/${v% *}"
	grep -rl github.com/sHyanorn/vecindex "$work/${v% *}" | xargs sed -i "s#github.com/sHyanorn/vecindex#x/${v% *}#g"
done
(cd "$work" && go build -o pair.bin .)
mv "$work/pair.bin" "pair-$1.bin"
