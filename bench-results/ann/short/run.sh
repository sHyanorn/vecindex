#!/bin/bash
# run.sh WORK: the runs for D110, in WORK, a directory outside of the repository. 4ffadae
# and the checked out version take turns on one CPU over 10 rounds, and the one that is
# first changes each round. "again" is 4ffadae a second time, and shows the noise.
set -e
cd "$(dirname "$0")"
go build -o "$1/after" .
git worktree add -f --detach "$1/tree" 4ffadae >&2
cp -r . "$1/program"
(cd "$1/program" && go mod edit -replace "github.com/sHyanorn/vecindex=$1/tree" && go build -o "$1/before" .)
cp "$1/before" "$1/again"
for round in $(seq 10); do
	versions="before after again"
	[ $((round % 2)) = 0 ] && versions="again after before"
	for v in $versions; do
		taskset -c 2 "$1/$v" | sed "s/^/$round	$v	/"
	done
done >runs.tsv
git worktree remove --force "$1/tree"
