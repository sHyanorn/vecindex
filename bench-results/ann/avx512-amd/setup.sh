#!/bin/bash
# setup.sh WORK [NAME=COMMIT...]: makes the module of the measurement in WORK,
# with copies of hnsw and vec: those named, or the five that PLAN.md lists.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
old=fb9911d55fff9cec095dc2b084c0cb1449f5b291 new=258e94eef359b4f93d6ef9cf29726cba9686bc70
mkdir -p "$1"
work=$(cd "$1" && pwd)
cp -r "$here/duel" "$here/four" "$here/far" "$here/go.mod" "$work"
cp "$root/go.sum" "$work"
copy() { # NAME COMMIT
	mkdir -p "$work/lib/$1"
	git -C "$root" archive "$2" hnsw vec | tar x -C "$work/lib/$1"
	find "$work/lib/$1" -name '*_test.go' -delete
	rm -rf "$work/lib/$1/hnsw/testdata"
	grep -rl github.com/sHyanorn/vecindex "$work/lib/$1" | xargs sed -i "s#github.com/sHyanorn/vecindex#amd/lib/$1#g"
	sed "s#VARIANT#$1#g" "$here/adapter.txt" >"$work/duel/$1.go"
}
if [ $# -gt 1 ]; then
	for v in "${@:2}"; do copy "${v%%=*}" "${v#*=}"; done
	exit
fi
copy v0110 $old
copy control $old
copy avx512 $new
copy prefetch $new
copy both $new
sed -i 's/^func rowsAhead(data \[\]float32) int {$/&\n\tif len(data) >= 0 {\n\t\treturn 0\n\t}/' "$work/lib/avx512/vec/dot.go"
sed -i 's/^var useAVX512 = .*/var useAVX512 = false/' "$work/lib/prefetch/vec/dot_amd64.go"
grep -A3 '^func rowsAhead' "$work/lib/avx512/vec/dot.go"
grep '^var useAVX512' "$work"/lib/*/vec/dot_amd64.go
cp "$here/export.txt" "$work/lib/both/vec/export.go"
