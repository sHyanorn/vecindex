#!/bin/bash
# parts.sh DATA WORK: where the time of a fill goes in ff5d54b. parts.diff makes that
# version print the seconds that its writes spent in each part when a store closes,
# with those of the process on all cores.
set -e
here=$(cd "$(dirname "$0")" && pwd)
data=$(realpath "$1") work=$(realpath "$2")
if [ ! -d "$work/parts" ]; then
	cd "$here"
	git worktree add -f --detach "$work/parts" ff5d54b >&2
	(cd "$work/parts" && git apply "$here/parts.diff")
	cp -r "$here" "$work/program-parts"
	(cd "$work/program-parts" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/parts" -replace "github.com/sHyanorn/vecindex/bench=$work/parts/bench" && go build -o "$work/of-parts" .)
fi
for store in none base; do
	from=0
	[ $store = base ] && from=200000
	for batch in 1 100 1000 200000; do
		rm -rf "$work/db"
		[ $store = none ] || cp -r "$work/$store" "$work/db"
		sync
		echo "$from there, $batch at a time: $("$work/of-parts" -data "$data" -dir "$work/db" -from $from -batch $batch | tr '\n' ' ')"
	done
done
rm -rf "$work/db"
