#!/bin/bash
# run.sh OUT [NAME=COMMIT...]: everything that one machine measures (PLAN.md),
# into OUT. With versions named, the first is held against the others, without
# four. CASES is a regular expression for the cases to run (duel/main.go).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"
out=$(cd "$1" && pwd)
shift
work=$(mktemp -d)
{
	date -u
	lscpu | grep -E '^(Model name|CPU family|Model|Stepping|CPU\(s\)|Thread|L[123])'
	echo "flags: $(grep -m1 -oE '\b(avx2|fma|avx512f|avx512bw|avx512vl|avx512_vbmi2)\b' /proc/cpuinfo | sort -u | tr '\n' ' ')"
	free -h | sed -n 2p
	uname -r
	go version
	echo "huge pages: $(cat /sys/kernel/mm/transparent_hugepage/enabled)"
} | tee "$out/machine.txt"
"$here/setup.sh" "$work" "$@"
cd "$work"
if [ $# -gt 0 ]; then
	export VERSIONS="${*%%=*}"
else
	go build -o four.bin ./four
	for off in none avx512f avx2; do
		echo "GODEBUG=cpu.$off=off"
		GODEBUG=$([ $off = none ] || echo cpu.$off=off) ./four.bin "${FOUR:-60s}"
	done 2>&1 | tee "$out/four.txt"
fi
seed=$(($(date +%s) % 100000))
for launch in 1 2; do # the same code with its functions in another order
	go build -ldflags=-randlayout=$((seed + launch)) -o "duel$launch" ./duel
done
mkdir graphs
for kind in ip l2; do
	for size in 5 100 320; do
		[[ "search-$kind $size" =~ ${CASES:-} ]] || continue
		timeout 600 ./duel1 graph graphs $kind $size || echo "graph	$kind	$size MB	not within ten minutes"
	done
done | tee "$out/graphs.txt"
for launch in 1 2; do
	echo "launch $launch, layout $((seed + launch))"
	"./duel$launch" run graphs $launch "${ROUNDS:-20}" "$out/passes.tsv"
done | tee "$out/duel.txt"
gzip -9 "$out/passes.tsv"
