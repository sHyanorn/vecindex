#!/bin/bash
# versions.sh DATA WORK: v0.11.1, 0.12.0, which is 711660e, and the checked out version
# each fill a store of 30,000 rows, 1,000 at a time, and end once with Close and once
# as a kill ends them. Each opens copies of all of them.
set -e
here=$(cd "$(dirname "$0")" && pwd)
data=$(realpath "$1") work=$(realpath "$2")
cd "$here"
go build -o "$work/new" .
for v in v0.11.1 711660e; do
	[ -d "$work/$v" ] || git worktree add -f --detach "$work/$v" $v >&2
	rm -rf "$work/program-$v"
	cp -r "$here" "$work/program-$v"
	(cd "$work/program-$v" && go mod edit -replace "github.com/sHyanorn/vecindex=$work/$v" -replace "github.com/sHyanorn/vecindex/bench=$work/$v/bench" && go build -o "$work/of-$v" .)
done
mv "$work/new" "$work/of-new"
for by in v0.11.1 711660e new; do
	for end in Close kill; do
		leave=
		[ $end = kill ] && leave=-leave
		rm -rf "$work/store"
		"$work/of-$by" -data "$data" -dir "$work/store" -n 30000 $leave >/dev/null
		for reader in v0.11.1 711660e new; do
			rm -rf "$work/copy"
			cp -r "$work/store" "$work/copy"
			echo "written by $by, ended by $end, opened by $reader: $("$work/of-$reader" -data "$data" -dir "$work/copy" -step open)"
		done
	done
done
rm -rf "$work/store" "$work/copy"
