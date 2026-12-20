#!/bin/bash
# run.sh PASSES NAME=CHECKOUT...: builds main.go in each checkout, then runs
# the builds in the order given, one after another, in PASSES passes, into
# NAME-PASS.tsv here, and logs the start and end of each run in times.txt.
set -e
here=$(cd "$(dirname "$0")" && pwd)
passes=$1
shift
for b in "$@"; do
	(cd "${b#*=}" && go build -o "$here/ri-${b%%=*}" bench-results/ann/reinsert/main.go)
done
for pass in $(seq "$passes"); do
	for b in "$@"; do
		name=${b%%=*}
		echo "$(date -u +%FT%TZ) start $name run $pass" >>"$here/times.txt"
		"$here/ri-$name" >"$here/$name-$pass.tsv"
		echo "$(date -u +%FT%TZ) end $name run $pass" >>"$here/times.txt"
	done
done
