#!/bin/bash
# run.sh BATCH PASSES NAME=CHECKOUT...: builds main.go in each checkout,
# then runs the builds in the order given, one after another, in PASSES
# passes, into BATCH-NAME-PASS.tsv here, and logs the start and end of each
# run in times.txt. Batch d was:
# run.sh d 3 base=../vecindex-5914407 versions=../vecindex-fa3104f
set -e
here=$(cd "$(dirname "$0")" && pwd)
batch=$1
passes=$2
shift 2
for b in "$@"; do
	(cd "${b#*=}" && go build -o "$here/iw-${b%%=*}" bench-results/ann/insert-wait/main.go)
done
for pass in $(seq "$passes"); do
	for b in "$@"; do
		name=${b%%=*}
		echo "$batch $(date -u +%FT%TZ) start $name run $pass" >>"$here/times.txt"
		"$here/iw-$name" >"$here/$batch-$name-$pass.tsv"
		echo "$batch $(date -u +%FT%TZ) end $name run $pass" >>"$here/times.txt"
	done
done
