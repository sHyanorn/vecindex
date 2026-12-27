#!/bin/bash
# run.sh DIR STAGE: what README and docs/BENCHMARKS.md say of indexes in bytes, by the
# checked out version (D073). DIR is that of ../run.sh after its stages prepare, count
# and others. The stages: count, and timed with nothing else running.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
S=$(realpath "$1")
sets="l2:sift-128 cosine:laion-clip-512 cosine:ccnews-nomic-768 cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-1536 cosine:simplewiki-openai-3072"
beside="l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536 cosine:laion-clip-512"
at() { echo "${1%%:*}:$S/data/${1#*:}"; }
duel="$S/venv/bin/python -I $root/bench/py/bytes_duel.py"

count() {
	go build -C "$root/bench" -o "$S/product" ./cmd/bytes
	mkdir -p "$S/product-graphs"
	for s in $sets; do
		[ -e "$S/product-graphs/${s#*:}" ] || "$S/product" build -link byte -out "$S/product-graphs/${s#*:}" "$(at $s)"
	done
	for s in $sets; do
		"$S/product" recall -float32 "$S/graphs/${s#*:}-float32" -byte "$S/product-graphs/${s#*:}" "$(at $s)"
	done | awk 'NR == 1 || !/^set\t/' > recall.tsv
	"$S/product" outliers ip:"$S/data/ccnews-nomic-768" > outliers.txt
}

timed() {
	{
		lscpu | grep -E 'Model name|^CPU\(s\)|L2|L3'
		uname -r
		go version
		echo "vecindex $(git -C "$root" rev-parse HEAD)"
	} > machine.txt
	python3 -I ../lines.py "$S" > lines.txt
	for s in $sets; do
		"$S/product" open -graph "$S/graphs/${s#*:}-float32" "$(at $s)"
		"$S/product" open -graph "$S/product-graphs/${s#*:}" -codes yes "$(at $s)"
	done > memory.txt
	for s in $sets; do
		names=
		[[ " $beside " != *" $s "* ]] || names="faiss16 faiss32"
		$duel duel "$(at $s)" "$S/graphs" 15 0.95,0.98 "$S/product" "$S/graphs/${s#*:}-float32" "$S/product-graphs/${s#*:}" $names
	done > duel.txt
	"$S/product" fill l2:"$S/data/sift-128" cosine:"$S/data/ccnews-nomic-768" > fill.txt
	"$S/product" buildtime $(for s in $sets; do at $s; done) > buildtime.txt
}

cd "$here"
$2
