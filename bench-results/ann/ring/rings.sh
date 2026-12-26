#!/bin/bash
# rings.sh SETS DIR: makes each ring that the tables need by e4bd885 and by 1a377bd, the
# version after it, over the same graph, and compares them entry by entry (rings.diff,
# D060). DIR is that of costs.sh. Writes rings.txt: for each kind of input how many
# rings were made and how many differ, and each that does.
cd "$(dirname "$0")/../near-copies"
sets=$1 dir=$2
./prepare.sh rings 1a377bd ../ring/rings.diff
tmp=$(mktemp -d "$dir/rings.XXXX")
trap 'rm -r "$tmp"' EXIT
one() { RINGS=$1 ./near-rings.bin "${@:2}" > /dev/null 2>&1 || echo "failed: ${*:2}"; }
export -f one
{
	for g in 1-0 10-0.001 34-0.001 100-0.001 300-1e-06 300-0.0001 300-0.001 300-0.01 300-0.1 1000-0.001; do echo "-only $g groups"; done
	for g in 100-0.001 300-0.001 1000-0.001; do echo "-only $g -workers 4 groups"; done
	for g in 300-0.001 1000-0.001; do echo "-draw 1 -only $g -ef 20 groups"; done
	for d in 0 1 2 3 4 5 6 7 8 9 10 11 12; do echo "-draw $d churn"; done
	for m in apart writers center; do echo "$m"; done
	echo "-only copies-10001-384 -ef 100 selves"
	echo "-queries 1 beside"
	for s in lengths-16 lengths-32 lengths-64 around-0.15 around-0.3; do for h in 1,2,3 4,5,6 7,8,9,10 11,12,13; do echo "-only $s -seeds $h uneven"; done; done
	for s in sift:l2 glove:ip nytimes:ip yandex:cosine titles:cosine; do echo "-dir $sets/${s%:*} -metric ${s#*:} -rows 100000 -queries 2000 real"; echo "-dir $sets/${s%:*} -metric ${s#*:} -rows 20000 timed"; done
	for s in groups center lengths; do echo "-only $s timed"; done
	for s in glove nytimes; do echo "-dir $sets/$s -metric ip -queries 10 -ef 10 -file $dir/published/$s viewed"; done
	echo "-dir $sets/glove -metric ip -rows 100000 -queries 10 -ef 10 -file $dir/speed/glove viewed"
	echo "-dir $sets/sift -metric l2 -rows 100000 -queries 10 -ef 10 -file $dir/speed/sift viewed"
	for a in "random-100000-64" "random-100000-128" "random-100000-128 -m 8" "onehot-4000-4000"; do echo "-workers 4 -file $tmp/${a// /} -only $a saved"; done
	echo "-dir $sets/titles -metric cosine -rows 100000 -queries 10 -ef 10 -file $dir/speed/titles viewed"
} | xargs -P 4 -L 1 bash -c 'one '"$tmp/rings"' "$@"' _
RINGS=$tmp/rings ./near-rings.bin -keep "$dir/costs" costs > /dev/null
mkdir "$tmp/index" "$tmp/mutable"
RINGS=$tmp/rings ./near-rings.bin -dir "$tmp/index" save > /dev/null 2>&1
RINGS=$tmp/rings ./near-rings.bin -dir "$tmp/index" open > /dev/null 2>&1
python3 ../ring/rings.py "$tmp/rings" "$sets" "$dir" > ../ring/rings.txt
