#!/bin/bash
# cost.sh BEFORE WORK SET ROUNDS [ROWS.f32 DIM] times writes by the code in the directory BEFORE
# and by this one in turns, each run a process of its own, with nothing else running. WORK gets
# the graph that all runs of SET begin with. ratios.py reads what it prints.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
before=$(realpath "$1") work=$(realpath "$2") set=$3 rounds=$4
more=()
[ $# -gt 4 ] && more=(-public "$(realpath "$5")" -dim "$6")
for v in before after; do
	tree=$root
	[ $v = before ] && tree=$before
	rm -rf "$work/$v" && mkdir -p "$work/$v/hnsw" "$work/$v/program"
	cp "$here"/*.go "$here"/go.{mod,sum} "$work/$v/program" && rm "$work/$v/program/parts_test.go"
	(cd "$work/$v/program" && go mod edit -replace "github.com/sHyanorn/vecindex=$tree" && go build -o "$work/cost-$v" .)
	cp -r "$tree/go.mod" "$tree/go.sum" "$tree/hnsw" "$tree/store" "$tree/vec" "$work/$v"
	sed 1,2d "$here/parts_test.go" >"$work/$v/hnsw/parts_test.go"
	(cd "$work/$v" && go test -c -o "$work/parts-$v" ./hnsw)
done
graph=$work/$set.graph
[ -f "$graph" ] || "$work/cost-before" -cost "$graph" "${more[@]}"
for round in $(seq "$rounds"); do
	order="before after"
	[ $((round % 2)) = 0 ] && order="after before"
	for v in $order; do
		"$work/cost-$v" -cost "$graph" "${more[@]}" | sed "s/^/$set\t$round\t$v\t/"
		PARTS=$graph GOMAXPROCS=1 "$work/parts-$v" -test.run 'TestParts$' -test.v |
			sed -nE "s/^.*(parts_[14]x)\tsum_ms\t([0-9.]+)\t.*\tlongest_ms\t([0-9.]+)\t.*/$set\t$round\t$v\t\1_sum_ms\t\2\n$set\t$round\t$v\t\1_longest_ms\t\3/p"
	done
done
