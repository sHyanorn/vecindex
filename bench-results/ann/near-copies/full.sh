#!/bin/bash
# full.sh SETS: builds the eight graphs of docs/BENCHMARKS.md, all rows at
# efConstruction 500 and M 16 and 32, with the annbench of this checkout, and
# writes to full.txt whether each is the published one. Counts the lost rows of
# the two that are not, with 711660e and with detour-near, in whole.txt, and
# writes their recall at the published values of ef to points.txt. Takes two
# hours on 4 CPUs.
cd "$(dirname "$0")"
export sets=$1 here=$PWD
mkdir -p parts
(cd ../../../bench && go build -o "$here/parts/annbench" ./cmd/annbench)
one() {
	o=parts/full-$2-m$1.json
	[ -s "$o" ] || { parts/annbench build -dir "$sets/$2" -graph "$sets/$2/new$1" -m "$1" > "$o.part" && mv "$o.part" "$o"; }
}
whole() {
	o=parts/whole-$1-$2.txt
	[ -s "$o" ] || { "./near-$2.bin" -name "$2" -dir "$sets/$1" -metric ip -efc 500 -queries 2000 real > "$o.part" && mv "$o.part" "$o"; }
}
export -f one whole
for m in 16 32; do for s in glove yandex sift nytimes; do echo "$m $s"; done; done | xargs -P 4 -L 1 bash -c 'one "$@"' _
printf '%s\n' "glove base" "glove detour-near" "nytimes base" "nytimes detour-near" | xargs -P 4 -L 1 bash -c 'whole "$@"' _
cat parts/whole-{glove,nytimes}-{base,detour-near}.txt > whole.txt
for s in glove:glove-100-angular nytimes:nytimes-256-angular; do
	d=$sets/${s%:*} o=parts/points-${s%:*}.jsonl
	[ -s "$d/truth-ids.i32" ] || parts/annbench truth -dir "$d"
	[ -s "$o" ] || parts/annbench search -dataset "${s#*:}" -dir "$d" -graph "$d/new16" -m 16 -out "$o" -preheat 0s -min-pass 0s
done
python3 full.py
