#!/bin/bash
# run.sh DIR STAGE: what README and docs/BENCHMARKS.md say of indexes in bytes, by the
# checked out version (D073). DIR is that of ../run.sh after its stages prepare, count
# and others. The stages: more, count, and timed with nothing else running.
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
S=$(realpath "$1")
sets="l2:sift-128 cosine:laion-clip-512 cosine:ccnews-nomic-768 cosine:landmark-dino-768 l2:agnews-mxbai-1024 cosine:simplewiki-openai-1536 cosine:simplewiki-openai-3072"
untimed="cosine:glove-100 cosine:nytimes-256 cosine:yandex-200 ip:llama-128 ip:yi-128 cosine:ada-002-1536"
scaled="l2:covertype-10 l2:covertype-10-scaled l2:covertype-54 l2:covertype-54-scaled"
beside="l2:sift-128 cosine:ccnews-nomic-768 cosine:simplewiki-openai-1536 cosine:laion-clip-512"
at() { echo "${1%%:*}:$S/data/${1#*:}"; }
duel="$S/venv/bin/python -I $root/bench/py/bytes_duel.py"

more() { # sets that no earlier measurement had, which lose much
	local d=$S/data py="$S/venv/bin/python -I $root/bench/py"
	"$S/venv/bin/pip" install -q pyarrow==27.0.0
	while read -r sum name url; do
		mkdir "$d/$name-download"
		curl -sfL --retry 5 -o "$d/$name-download/${url##*/}" "$url"
		echo "$sum  $d/$name-download/${url##*/}" | sha256sum -c
	done < "$here/sets.txt"
	$py/bytes_rows.py "$d"/yi-128-download/*.hdf5 "$d/yi-128"
	$py/bytes_ada.py "$d/ada-002-1536" "$d"/ada-*-download/*.parquet
	$py/bytes_covertype.py "$d"/covertype-download/covertype.zip "$d"
	go build -C "$root/bench" -o "$S/product" ./cmd/bytes
	for s in ip:yi-128 cosine:ada-002-1536; do "$S/product" build -out "$S/graphs/${s#*:}-float32" "$(at $s)"; done
}

count() {
	go build -C "$root/bench" -o "$S/product" ./cmd/bytes
	mkdir -p "$S/product-graphs"
	for s in $sets $untimed; do
		[ -e "$S/product-graphs/${s#*:}" ] || "$S/product" build -link byte -out "$S/product-graphs/${s#*:}" "$(at $s)"
	done
	for s in $sets $untimed; do
		"$S/product" recall -float32 "$S/graphs/${s#*:}-float32" -byte "$S/product-graphs/${s#*:}" "$(at $s)"
	done | awk 'NR == 1 || !/^set\t/' > recall.tsv
	"$S/product" exact $(for s in $sets $untimed $scaled; do at $s; done) > exact.tsv
	$S/venv/bin/python -I largest.py $(for s in $sets $untimed $scaled; do echo "$S/data/${s#*:}"; done) > largest.tsv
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
	for s in $sets $untimed; do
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
