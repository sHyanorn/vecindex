#!/bin/bash
# run.sh WORK BEFORE AFTER ROUNDS FIGURES: times the commit AFTER beside the commit BEFORE
# and prints a line for each figure whose name the regular expression FIGURES matches: the
# set, the figure, the milliseconds of BEFORE a round, AFTER / BEFORE in time, the median
# and the range of the rounds, and BEFORE / BEFORE. WORK/data holds the sets as
# bench/py/bytes_rows.py writes them: sift-128, glove-100, nytimes-256 and
# ccnews-nomic-768. The graphs, over 100,000 rows of each, are kept in WORK/graphs.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
work=$(realpath "$1") rounds=$4 figures=$5
program=$work/program-$2-$3
rm -rf "$program"
mkdir -p "$program" "$work/graphs"
printf 'module duel\n\ngo 1.26.0\n' >"$program/go.mod"
for copy in "before $2" "again $2" "after $3"; do
	read -r name commit <<<"$copy"
	mkdir -p "$program/lib/$name" "$program/$name"
	git -C "$root" archive "$commit" go.mod go.sum hnsw vec | tar x -C "$program/lib/$name"
	rm -rf "$program/lib/$name"/*/*_test.go "$program/lib/$name/hnsw/testdata"
	grep -rl sHyanorn/vecindex "$program/lib/$name" | xargs sed -i "s#github.com/sHyanorn/vecindex#example.com/$name#g"
	sed "s/VERSION/$name/g" "$here/version.go.txt" >"$program/$name/version.go"
	printf '\nrequire example.com/%s v0.0.0\n\nreplace example.com/%s => ./lib/%s\n' "$name" "$name" "$name" >>"$program/go.mod"
	cp "$program/lib/$name/go.sum" "$program/go.sum"
done
cp "$here/main.go" "$program"
(cd "$program" && GOFLAGS=-mod=mod go build -o duel .)
for set in 2 l2:sift-128 cosine:glove-100 cosine:nytimes-256 cosine:ccnews-nomic-768; do
	dir=$set rows=100000
	[ "$set" = 2 ] && rows=10000 || dir=${set%%:*}:$work/data/${set#*:}
	"$program/duel" "$dir" $rows "$rounds" "$work/graphs" "$figures"
done
rm -rf "$program"
