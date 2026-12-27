#!/bin/bash
# versions.sh DATA WORK OUT: puts the documents of docs.py into v0.11.1, 0.12.0, which
# is 711660e, the checked out version and chromem-go, 1,000 at a time, and searches
# them, in turns over three rounds. Another is first in each. It appends to OUT, and
# started again it goes on with the first run that OUT does not have.
set -e
here=$(cd "$(dirname "$0")" && pwd)
data=$(realpath "$1") work=$(realpath "$2")
touch "$3"
out=$(realpath "$3")
cd "$here"
go build -o "$work/compare-new" .
for v in v0.11.1 711660e; do
	[ -d "$work/$v" ] || git worktree add -f --detach "$work/$v" $v >&2
	rm -rf "$work/compare-program-$v"
	cp -r "$here" "$work/compare-program-$v"
	(cd "$work/compare-program-$v" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/$v" && go build -o "$work/compare-$v" .)
done
versions=(v0.11.1 711660e new chromem)
for round in 1 2 3; do
	for k in 0 1 2 3; do
		v=${versions[$(((k + round - 1) % 4))]}
		grep -q "^$round	$v	done" "$out" && continue
		sed -i "/^$round	$v	/d" "$out"
		bin=$work/compare-$v lib=store queries=1000
		[ $v = chromem ] && bin=$work/compare-new lib=chromem queries=200
		for step in put search; do
			[ $step = put ] && rm -rf "$work/db"
			sync
			sleep 1
			"$bin" -lib $lib -step $step -data "$data" -dir "$work/db" -queries $queries | sed "s/^/$round	$v	/" >>"$out"
		done
		echo "$round	$v	done" >>"$out"
	done
done
rm -rf "$work/db"
