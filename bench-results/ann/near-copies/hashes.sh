#!/bin/bash
# hashes.sh: runs the hash tests of 711660e on each diff and prints which pass.
cd "$(dirname "$0")"
one() {
	d=$(mktemp -d)
	git -C "$(git rev-parse --show-toplevel)" archive 711660e | tar x -C "$d"
	patch -s -d "$d" -p1 < "$1.diff"
	(cd "$d" && go test -count=1 -v -run 'Hashes$|^TestRepairStreamFiles$' ./hnsw | sed -nE "s/^--- (PASS|FAIL): (\w+).*/$1\t\2\t\1/p" | sort)
	rm -r "$d"
}
export -f one
printf '%s\n' fill-prune fill-both last after detour detour-near | xargs -P 2 -I{} bash -c 'one {} > parts/hashes-{}'
cat parts/hashes-{fill-prune,fill-both,last,after,detour,detour-near} > hashes.txt
